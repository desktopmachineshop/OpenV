// Package help serves the user manual's context help from bundles built into
// the image (docs/plans/opend-help.md).
//
// The manual (manual/) is an OpenD docs project. At build time,
// scripts/manual/help-bundle.sh runs OpenD over it and writes one bundle per
// docs line: every topic rendered and filtered for the free plan, as the
// public docs site showed it, each context key's topic, and the routes of
// help-contexts.yaml. This package only looks things up in them: the context
// resolution and search below follow OpenD's (its resolveContext and
// searchView), so the drawer answers as the docs site did, with no docs site
// to run.
package help

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// App is the help-contexts app name the manual's topics declare
// (manual/help-contexts.yaml).
const App = "openv-web"

// ErrNotFound is returned when the manual has nothing for a request: no
// topic for the context, no such topic, or no docs line at all.
var ErrNotFound = errors.New("help: not found")

// ErrUnavailable is returned when a bundle cannot be read; the app then
// falls back to the help it ships.
var ErrUnavailable = errors.New("help: docs unavailable")

// bundleFormat is the bundle shape this package reads
// (scripts/manual/help-bundle.mjs); other formats are refused.
const bundleFormat = 1

// fallbackMax is how many older lines are tried for a line with no bundle.
const fallbackMax = 12

// Profile is what decides which docs a workspace reads: the docs line of the
// release it is on.
type Profile struct {
	Line string // docs line, major.minor: "0.23"
}

// Line is the docs line of a release version: "0.23.1" -> "0.23".
func Line(version string) string {
	parts := strings.SplitN(strings.TrimPrefix(version, "v"), ".", 3)
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts[:2] {
		if _, err := strconv.Atoi(p); err != nil {
			return ""
		}
	}
	return parts[0] + "." + parts[1]
}

// previousLine is the line before line within its major ("0.23" -> "0.22"),
// or "" for the first.
func previousLine(line string) string {
	major, minor, ok := strings.Cut(line, ".")
	n, err := strconv.Atoi(minor)
	if !ok || err != nil || n == 0 {
		return ""
	}
	return major + "." + strconv.Itoa(n-1)
}

// newer reports whether line a is newer than line b.
func newer(a, b string) bool {
	am, an, _ := strings.Cut(a, ".")
	bm, bn, _ := strings.Cut(b, ".")
	ami, _ := strconv.Atoi(am)
	bmi, _ := strconv.Atoi(bm)
	if ami != bmi {
		return ami > bmi
	}
	ani, _ := strconv.Atoi(an)
	bni, _ := strconv.Atoi(bn)
	return ani > bni
}

// Related is a topic near another in the manual's navigation.
type Related struct {
	TopicID string `json:"topic_id"`
	Title   string `json:"title"`
}

// Topic is one topic of the manual, as the drawer shows it.
type Topic struct {
	// Key and Via say how a context resolved: the key itself, a parent, or
	// the app's default. Empty for a topic asked for by id.
	Key string `json:"key,omitempty"`
	Via string `json:"via,omitempty"`
	// Signal says which part of the request answered: "focus", "action",
	// "pane" or "view"; empty when the app's default did, or for a topic
	// asked for by id.
	Signal    string    `json:"signal,omitempty"`
	Fragment  string    `json:"fragment,omitempty"`
	TopicID   string    `json:"topic_id"`
	Title     string    `json:"title"`
	Shortdesc string    `json:"shortdesc"`
	HTML      string    `json:"html"`
	Related   []Related `json:"related"`
	// Line is the docs line served, which is older than the one asked for
	// when the image has no bundle for that line.
	Line string `json:"line"`
}

// Hit is one search result.
type Hit struct {
	TopicID string `json:"topic_id"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
}

// Results is a search's answer.
type Results struct {
	Query string `json:"query"`
	Hits  []Hit  `json:"hits"`
	Line  string `json:"line"`
}

// Request is what a context asks help for: the view, as a key or an app
// path, and optionally what the reader is doing in it. The signals are tried
// most specific first (focus, then action, then pane, then the view), each
// with its parents, as OpenD does (its ADR 0018, "Help for the field, button
// or pane in use").
type Request struct {
	Key  string // the view's context key; Path is used when it is empty
	Path string // the app path, mapped to a key by help-contexts.yaml
	// Focus is the field or control that has focus or is selected now.
	Focus string
	// Action is the button or command pressed last.
	Action string
	// Pane is the tab, pane or dialog last worked in.
	Pane string
}

// MaxSignal is the longest context key or path a request may carry; longer
// values are ignored, as OpenD ignores them.
const MaxSignal = 256

// ValidSignal reports whether v can be used as an activity signal: a
// context key of letters, digits, dots, dashes and underscores, as the
// manual's resourceids are, no longer than MaxSignal.
func ValidSignal(v string) bool {
	if v == "" || len(v) > MaxSignal {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._-", r)) {
			return false
		}
	}
	return true
}

// Service answers help from the bundles in one directory.
type Service struct {
	dir    string
	lines  map[string]*line // by docs line, read on first use
	newest string
}

// line is one docs line's bundle, read and checked once.
type line struct {
	file string
	once sync.Once
	b    *bundle
	err  error
}

// bundle is what help-bundle.mjs writes for one docs line.
type bundle struct {
	Format  int                     `json:"format"`
	Base    string                  `json:"base"`
	Line    string                  `json:"line"`
	Release string                  `json:"release"`
	Title   string                  `json:"title"`
	Apps    map[string]*app         `json:"apps"`
	Topics  map[string]*bundleTopic `json:"topics"`
	search  []searchEntry
}

type app struct {
	Default string `json:"default"`
	// Routes in match order, most specific first; each segment is a
	// lower-case literal, "*" (one segment) or "**" (the rest, last only).
	Routes []struct {
		Key      string   `json:"key"`
		Segments []string `json:"segments"`
	} `json:"routes"`
	// Keys maps each context key to the topic this reader sees for it.
	Keys map[string]struct {
		TopicID  string `json:"topic_id"`
		Fragment string `json:"fragment"`
	} `json:"keys"`
}

type bundleTopic struct {
	Title     string    `json:"title"`
	Shortdesc string    `json:"shortdesc"`
	HTML      string    `json:"html"`
	Related   []Related `json:"related"`
	Text      string    `json:"text"`
}

// Load returns the service for the bundles in dir (<line>.json.gz), or nil
// when dir has none: help is then off and the app keeps the help it ships.
// Bundles are read when a line is first asked for.
func Load(dir string) (*Service, error) {
	if dir == "" {
		return nil, nil
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.json.gz"))
	if err != nil {
		return nil, err
	}
	s := &Service{dir: dir, lines: map[string]*line{}}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".json.gz")
		if Line(name+".0") != name {
			continue
		}
		s.lines[name] = &line{file: f}
		if s.newest == "" || newer(name, s.newest) {
			s.newest = name
		}
	}
	if len(s.lines) == 0 {
		return nil, nil
	}
	return s, nil
}

// Lines are the docs lines the service has bundles for, newest first.
func (s *Service) Lines() []string {
	out := make([]string, 0, len(s.lines))
	for l := range s.lines {
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return newer(out[i], out[j]) })
	return out
}

// bundleFor is the bundle for the profile's line: that line's own, else the
// newest older one, else (for a line older than every bundle, or none) the
// newest line, as the public docs site answered a version it did not offer.
func (s *Service) bundleFor(p Profile) (*bundle, error) {
	name := p.Line
	for i := 0; name != "" && i <= fallbackMax; i++ {
		if l, ok := s.lines[name]; ok {
			return l.read()
		}
		name = previousLine(name)
	}
	if l, ok := s.lines[s.newest]; ok {
		return l.read()
	}
	return nil, ErrNotFound
}

func (l *line) read() (*bundle, error) {
	l.once.Do(func() {
		l.b, l.err = readBundle(l.file)
		if l.err != nil {
			l.err = fmt.Errorf("%w: %s: %v", ErrUnavailable, filepath.Base(l.file), l.err)
		}
	})
	return l.b, l.err
}

func readBundle(file string) (*bundle, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(zr, 64<<20))
	if err != nil {
		return nil, err
	}
	var b bundle
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	if b.Format != bundleFormat {
		return nil, fmt.Errorf("bundle format %d, want %d", b.Format, bundleFormat)
	}
	base := strings.TrimRight(b.Base, "/")
	isTopic := func(id string) bool { _, ok := b.Topics[id]; return ok }
	for id, t := range b.Topics {
		t.HTML = Sanitize(t.HTML, base, isTopic)
		if t.Related == nil {
			t.Related = []Related{}
		}
		b.search = append(b.search, newSearchEntry(id, t))
	}
	sort.Slice(b.search, func(i, j int) bool { return b.search[i].topicID < b.search[j].topicID })
	return &b, nil
}

// topic is the answer for one topic of b.
func (b *bundle) topic(id string) (*Topic, bool) {
	t, ok := b.Topics[id]
	if !ok {
		return nil, false
	}
	return &Topic{TopicID: id, Title: t.Title, Shortdesc: t.Shortdesc, HTML: t.HTML,
		Related: append([]Related{}, t.Related...), Line: b.Line}, true
}

// Context is the topic for a request: its activity signals first, then its
// key, or its app path when key is empty.
func (s *Service) Context(p Profile, req Request) (*Topic, error) {
	b, err := s.bundleFor(p)
	if err != nil {
		return nil, err
	}
	r, ok := b.resolve(req)
	if !ok {
		return nil, ErrNotFound
	}
	t, ok := b.topic(r.topicID)
	if !ok {
		return nil, ErrNotFound
	}
	t.Key, t.Via, t.Signal, t.Fragment = r.key, r.via, r.signal, r.fragment
	return t, nil
}

// TopicByID is one topic by its page id, such as "topics/vv/test-runs".
func (s *Service) TopicByID(p Profile, id string) (*Topic, error) {
	if !validTopicID(id) {
		return nil, ErrNotFound
	}
	b, err := s.bundleFor(p)
	if err != nil {
		return nil, err
	}
	t, ok := b.topic(id)
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func validTopicID(id string) bool {
	if id == "" || len(id) > 300 || strings.Contains(id, "..") || strings.HasPrefix(id, "/") {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("/-_.", r)) {
			return false
		}
	}
	return true
}

// resolved is where a context request led.
type resolved struct {
	topicID, fragment, key, via, signal string
}

// resolve finds the help topic for a request, as OpenD's resolveContext
// does: the signals most specific first (focus, action, pane, then the view
// by key or path), each falling back to its parents before the next is
// tried, except parents it shares with a later signal, which wait for that
// signal's turn; then the app's default and its parents.
func (b *bundle) resolve(req Request) (resolved, bool) {
	a, ok := b.Apps[App]
	if !ok {
		return resolved{}, false
	}
	viewKey := ""
	if req.Key != "" {
		viewKey = req.Key
	} else if req.Path != "" {
		viewKey = a.match(req.Path)
	}
	type signal struct{ key, name string }
	var signals []signal
	for _, s := range []signal{{req.Focus, "focus"}, {req.Action, "action"}, {req.Pane, "pane"}} {
		if s.key != "" && len(s.key) <= MaxSignal {
			signals = append(signals, s)
		}
	}
	if viewKey != "" && len(viewKey) <= MaxSignal {
		signals = append(signals, signal{viewKey, "view"})
	}
	type attempt struct{ key, via, signal string }
	var attempts []attempt
	for i, s := range signals {
		later := map[string]bool{}
		for _, l := range signals[i+1:] {
			for _, k := range keyAncestry(l.key) {
				later[k] = true
			}
		}
		for depth, k := range keyAncestry(s.key) {
			if depth > 0 && later[k] {
				break
			}
			via := "key"
			if depth > 0 {
				via = "parent"
			}
			attempts = append(attempts, attempt{k, via, s.name})
		}
	}
	if a.Default != "" {
		for _, k := range keyAncestry(a.Default) {
			attempts = append(attempts, attempt{k, "default", ""})
		}
	}
	tried := map[string]bool{}
	for _, at := range attempts {
		if tried[at.key] {
			continue
		}
		tried[at.key] = true
		if t, ok := a.Keys[at.key]; ok {
			return resolved{topicID: t.TopicID, fragment: t.Fragment, key: at.key, via: at.via, signal: at.signal}, true
		}
	}
	return resolved{}, false
}

// keyAncestry is a key and its parents: "a.b.c" -> [a.b.c a.b a].
func keyAncestry(key string) []string {
	parts := strings.Split(key, ".")
	out := make([]string, len(parts))
	for i := range parts {
		out[i] = strings.Join(parts[:len(parts)-i], ".")
	}
	return out
}

// match is the key of the most specific route matching path, or "".
func (a *app) match(path string) string {
	parts := pathSegments(path)
	for _, r := range a.Routes {
		if routeMatches(r.Segments, parts) {
			return r.Key
		}
	}
	return ""
}

func routeMatches(segments, path []string) bool {
	for i, seg := range segments {
		if seg == "**" {
			return true
		}
		if i >= len(path) {
			return false
		}
		if seg != "*" && seg != path[i] {
			return false
		}
	}
	return len(segments) == len(path)
}

// pathSegments splits an app path into lower-cased segments, ignoring the
// query, the fragment and empty segments.
func pathSegments(path string) []string {
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	var out []string
	for _, s := range strings.Split(path, "/") {
		if s == "" {
			continue
		}
		if d, err := url.PathUnescape(s); err == nil {
			s = d
		}
		out = append(out, strings.ToLower(s))
	}
	return out
}

// searchEntry is one topic's text, lower-cased once for matching.
type searchEntry struct {
	topicID, title, shortdesc string
	body                      []rune
	lowerTitle, lowerShort    string
	lowerBody                 []rune
}

func newSearchEntry(id string, t *bundleTopic) searchEntry {
	body := []rune(t.Text)
	lower := []rune(strings.ToLower(t.Text))
	if len(lower) != len(body) {
		// Lower-casing changed the length: quote the lower-cased text.
		body = lower
	}
	return searchEntry{topicID: id, title: t.Title, shortdesc: t.Shortdesc, body: body,
		lowerTitle: strings.ToLower(t.Title), lowerShort: strings.ToLower(t.Shortdesc), lowerBody: lower}
}

// searchLimit is the most hits a search answers.
const searchLimit = 10

// Search searches the line's topics as OpenD's searchView does: every term
// of two or more letters or digits must appear; titles weigh most, then
// short descriptions, then body text. Unlike searchView, a term matches its
// other word forms too ("invite" finds "invitation"; see stem), as the docs
// site's Postgres English search did.
func (s *Service) Search(p Profile, query string) (*Results, error) {
	b, err := s.bundleFor(p)
	if err != nil {
		return nil, err
	}
	out := &Results{Query: query, Hits: []Hit{}, Line: b.Line}
	terms := searchTerms(query)
	if len(terms) == 0 {
		return out, nil
	}
	type scored struct {
		hit   Hit
		score int
	}
	var hits []scored
	for _, e := range b.search {
		score := 0
		all := true
		for _, term := range terms {
			n := countIn(e.lowerTitle, term)*10 + countIn(e.lowerShort, term)*3 + countIn(string(e.lowerBody), term)
			if n == 0 {
				all = false
				break
			}
			score += n
		}
		if all {
			hits = append(hits, scored{Hit{TopicID: e.topicID, Title: e.title, Snippet: e.snippet(terms)}, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return strings.ToLower(hits[i].hit.Title) < strings.ToLower(hits[j].hit.Title)
	})
	for i, h := range hits {
		if i == searchLimit {
			break
		}
		out.Hits = append(out.Hits, h.hit)
	}
	return out, nil
}

// searchTerms are the distinct stems (stem) of the lower-cased words of two
// or more letters or digits in a query, in order.
func searchTerms(query string) []string {
	seen := map[string]bool{}
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		if len([]rune(w)) < 2 {
			continue
		}
		if w = stem(w); !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

// stemSuffixes are the English endings stem removes, longest first.
var stemSuffixes = []string{"ations", "ation", "ings", "ing", "ies", "ied", "ed", "es", "s", "e", "y"}

// stem cuts one common English ending off a search term, keeping at least
// four letters, so that the term, matched as a substring, also finds its
// other forms: "invite" and "invitations" both become "invit", "members"
// "member", "baselines" "baselin". Short words stay whole ("mode", "runs").
func stem(term string) string {
	for _, suf := range stemSuffixes {
		if rest, ok := strings.CutSuffix(term, suf); ok && len([]rune(rest)) >= 4 {
			return rest
		}
	}
	return term
}

// countIn counts non-overlapping occurrences of needle, up to 20.
func countIn(haystack, needle string) int {
	n := 0
	for i := strings.Index(haystack, needle); i != -1 && n < 20; {
		n++
		next := strings.Index(haystack[i+len(needle):], needle)
		if next == -1 {
			break
		}
		i += len(needle) + next
	}
	return n
}

// snippet is the body text around the first term found, else the short
// description, else the start of the body.
func (e searchEntry) snippet(terms []string) string {
	at := -1
	for _, t := range terms {
		if i := runeIndex(e.lowerBody, []rune(t)); i >= 0 && (at == -1 || i < at) {
			at = i
		}
	}
	if at == -1 {
		if e.shortdesc != "" {
			return e.shortdesc
		}
		return string(e.body[:min(len(e.body), 160)])
	}
	start := max(0, at-60)
	end := min(len(e.body), at+100)
	out := strings.TrimSpace(string(e.body[start:end]))
	if start > 0 {
		out = "…" + out
	}
	if end < len(e.body) {
		out += "…"
	}
	return out
}

func runeIndex(haystack, needle []rune) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j, r := range needle {
			if haystack[i+j] != r {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
