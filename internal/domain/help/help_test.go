package help

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const base = "https://manual.openv.invalid/"

// testBundle is a small bundle as help-bundle.mjs writes it, for one line.
func testBundle(line string) map[string]any {
	return map[string]any{
		"format": 1, "base": base, "line": line, "release": line, "title": "OpenV",
		"apps": map[string]any{
			App: map[string]any{
				"default": "home",
				"routes": []map[string]any{
					{"key": "projects.settings", "segments": []string{"projects", "*", "settings"}},
					{"key": "projects.detail", "segments": []string{"projects", "*"}},
					{"key": "vv", "segments": []string{"vv", "**"}},
				},
				"keys": map[string]any{
					"home":                 map[string]any{"topic_id": "topics/index"},
					"projects":             map[string]any{"topic_id": "topics/projects/index"},
					"projects.settings":    map[string]any{"topic_id": "topics/projects/settings"},
					"settings.members":     map[string]any{"topic_id": "topics/projects/members", "fragment": "invite"},
					"settings":             map[string]any{"topic_id": "topics/settings"},
					"vv":                   map[string]any{"topic_id": "topics/vv/test-runs"},
					"vv.runs.record":       map[string]any{"topic_id": "topics/vv/record"},
					"unrelated.share-link": map[string]any{"topic_id": "topics/share"},
				},
			},
		},
		"topics": map[string]any{
			"topics/index":             topic("Welcome "+line, "Start here.", "OpenV keeps requirements."),
			"topics/projects/index":    topic("Projects", "", "A project holds artifacts."),
			"topics/projects/settings": topic("Project settings", "", "Rename or archive a project."),
			"topics/projects/members":  topic("Project access", "", "Invite members to a project."),
			"topics/settings":          topic("Settings", "", "Workspace settings."),
			"topics/share":             topic("Share links", "", "Share a read-only view."),
			"topics/vv/record":         topic("Record results", "", "Record a test result."),
			"topics/vv/test-runs": map[string]any{
				"title": "Test runs", "shortdesc": "Runs.", "text": "A test run records results for test cases.",
				"html": `<article><p onclick="x()">See <a href="` + base + `topics/vv/gaps.html#g">gaps</a>` +
					`<script>alert(1)</script><img src="` + base + `x.png"></p></article>`,
				"related": []map[string]string{{"topic_id": "topics/vv/gaps", "title": "Gaps"}},
			},
			"topics/vv/gaps": topic("Gaps", "Find what is not verified.", strings.Repeat("word ", 40)+
				"verification gaps are requirements with no passing test "+strings.Repeat("tail ", 40)),
		},
	}
}

func topic(title, shortdesc, text string) map[string]any {
	return map[string]any{"title": title, "shortdesc": shortdesc, "text": text, "html": "<p>" + text + "</p>"}
}

func writeBundle(t *testing.T, dir, name string, b any) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	zw := gzip.NewWriter(f)
	if err := json.NewEncoder(zw).Encode(b); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, lines ...string) *Service {
	t.Helper()
	dir := t.TempDir()
	for _, l := range lines {
		writeBundle(t, dir, l+".json.gz", testBundle(l))
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestLoadIsOffWithoutBundles(t *testing.T) {
	for _, dir := range []string{"", t.TempDir(), filepath.Join(t.TempDir(), "missing")} {
		s, err := Load(dir)
		if s != nil || err != nil {
			t.Errorf("Load(%q) = %v, %v; want nil, nil", dir, s, err)
		}
	}
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "notes.json.gz"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "0.3.json"), []byte("x"), 0o644)
	if s, _ := Load(dir); s != nil {
		t.Error("files that are not line bundles must be ignored")
	}
}

func TestLines(t *testing.T) {
	s := load(t, "0.9", "0.10", "1.0", "0.2")
	if got := strings.Join(s.Lines(), " "); got != "1.0 0.10 0.9 0.2" {
		t.Errorf("Lines() = %q", got)
	}
}

func TestContextByKeyAndSanitizes(t *testing.T) {
	s := load(t, "0.3")
	got, err := s.Context(Profile{Line: "0.3"}, Request{Key: "vv"})
	if err != nil {
		t.Fatal(err)
	}
	if got.TopicID != "topics/vv/test-runs" || got.Key != "vv" || got.Via != "key" || got.Signal != "view" || got.Line != "0.3" {
		t.Errorf("topic = %+v", got)
	}
	want := `<article><p>See <a href="#g" data-help-topic="topics/vv/gaps" data-help-fragment="g">gaps</a></p></article>`
	if got.HTML != want {
		t.Errorf("html\n got %s\nwant %s", got.HTML, want)
	}
	if len(got.Related) != 1 || got.Related[0].TopicID != "topics/vv/gaps" {
		t.Errorf("related = %+v", got.Related)
	}
}

func TestContextResolution(t *testing.T) {
	s := load(t, "0.3")
	for _, tc := range []struct {
		name                       string
		req                        Request
		topic, key, via, sig, frag string
	}{
		{"key's parent", Request{Key: "projects.archive"}, "topics/projects/index", "projects", "parent", "view", ""},
		{"path route", Request{Path: "/projects/P1/settings?tab=x"}, "topics/projects/settings", "projects.settings", "key", "view", ""},
		{"path wildcard rest", Request{Path: "/vv/runs/r1"}, "topics/vv/test-runs", "vv", "key", "view", ""},
		{"path route without its own key falls to the parent", Request{Path: "/projects/p1"}, "topics/projects/index", "projects", "parent", "view", ""},
		{"unknown path is the default", Request{Path: "/nowhere"}, "topics/index", "home", "default", "", ""},
		{"unknown key is the default", Request{Key: "nothing.here"}, "topics/index", "home", "default", "", ""},
		{"pane beats the view, with its fragment", Request{Path: "/projects/p1/settings", Pane: "settings.members"},
			"topics/projects/members", "settings.members", "key", "pane", "invite"},
		{"focus beats the pane", Request{Key: "vv", Focus: "unrelated.share-link", Pane: "settings.members"},
			"topics/share", "unrelated.share-link", "key", "focus", ""},
		{"action's own key", Request{Key: "home", Action: "vv.runs.record"}, "topics/vv/record", "vv.runs.record", "key", "action", ""},
		{"a parent shared with the view waits for the view",
			Request{Key: "vv.runs", Action: "vv.unknown"}, "topics/vv/test-runs", "vv", "parent", "view", ""},
		{"a parent not shared is used by its signal",
			Request{Key: "projects", Pane: "settings.unknown"}, "topics/settings", "settings", "parent", "pane", ""},
		{"overlong signal is ignored", Request{Key: "vv", Focus: strings.Repeat("a", MaxSignal+1)}, "topics/vv/test-runs", "vv", "key", "view", ""},
	} {
		got, err := s.Context(Profile{Line: "0.3"}, tc.req)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if got.TopicID != tc.topic || got.Key != tc.key || got.Via != tc.via || got.Signal != tc.sig || got.Fragment != tc.frag {
			t.Errorf("%s: got %s key=%s via=%s signal=%s fragment=%s; want %s key=%s via=%s signal=%s fragment=%s",
				tc.name, got.TopicID, got.Key, got.Via, got.Signal, got.Fragment, tc.topic, tc.key, tc.via, tc.sig, tc.frag)
		}
	}
}

func TestNoDefaultAndNoMatchIsNotFound(t *testing.T) {
	dir := t.TempDir()
	b := testBundle("0.3")
	b["apps"].(map[string]any)[App].(map[string]any)["default"] = ""
	writeBundle(t, dir, "0.3.json.gz", b)
	s, _ := Load(dir)
	if _, err := s.Context(Profile{Line: "0.3"}, Request{Key: "nothing"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestLineFallback(t *testing.T) {
	s := load(t, "0.20", "0.23", "0.25")
	for asked, served := range map[string]string{
		"0.23": "0.23", // its own
		"0.24": "0.23", // the newest older line
		"0.30": "0.25",
		"0.19": "0.25", // older than every bundle: the newest
		"0.40": "0.25", // too far ahead for the walk back: the newest
		"":     "0.25",
	} {
		got, err := s.Context(Profile{Line: asked}, Request{Key: "home"})
		if err != nil {
			t.Fatalf("%q: %v", asked, err)
		}
		if got.Line != served || got.Title != "Welcome "+served {
			t.Errorf("line %q served %q (%s), want %q", asked, got.Line, got.Title, served)
		}
	}
	// A line too far ahead for the walk back falls to the newest too.
	s = load(t, "0.1", "0.2")
	if got, _ := s.Context(Profile{Line: "0.30"}, Request{Key: "home"}); got.Line != "0.2" {
		t.Errorf("served %q, want 0.2", got.Line)
	}
}

func TestUnreadableBundleIsUnavailable(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "0.3.json.gz"), []byte("not gzip"), 0o644)
	b := testBundle("0.4")
	b["format"] = 2
	writeBundle(t, dir, "0.4.json.gz", b)
	s, err := Load(dir)
	if err != nil || s == nil {
		t.Fatalf("Load = %v, %v", s, err)
	}
	for _, l := range []string{"0.3", "0.4"} {
		if _, err := s.Context(Profile{Line: l}, Request{Key: "home"}); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: err = %v, want ErrUnavailable", l, err)
		}
	}
}

func TestTopicByID(t *testing.T) {
	s := load(t, "0.3")
	got, err := s.TopicByID(Profile{Line: "0.3"}, "topics/vv/gaps")
	if err != nil || got.Title != "Gaps" || got.Key != "" || got.Via != "" || got.Related == nil {
		t.Fatalf("TopicByID = %+v, %v", got, err)
	}
	for _, id := range []string{"", "topics/none", "../etc/passwd", "/topics/vv/gaps", "topics/vv/gaps?x", strings.Repeat("a", 301)} {
		if _, err := s.TopicByID(Profile{Line: "0.3"}, id); !errors.Is(err, ErrNotFound) {
			t.Errorf("TopicByID(%q) err = %v, want ErrNotFound", id, err)
		}
	}
}

func TestSearch(t *testing.T) {
	s := load(t, "0.3")
	res, err := s.Search(Profile{Line: "0.3"}, "Test")
	if err != nil {
		t.Fatal(err)
	}
	if res.Line != "0.3" || res.Query != "Test" || len(res.Hits) == 0 || res.Hits[0].TopicID != "topics/vv/test-runs" {
		t.Fatalf("results = %+v", res)
	}
	// A term finds its other forms.
	res, _ = s.Search(Profile{Line: "0.3"}, "recording")
	if len(res.Hits) != 2 {
		t.Errorf("recording: hits = %+v, want the two topics with record", res.Hits)
	}
	// Every term must match; a one-letter term is ignored.
	res, _ = s.Search(Profile{Line: "0.3"}, "verification a gaps")
	if len(res.Hits) != 1 || res.Hits[0].TopicID != "topics/vv/gaps" {
		t.Fatalf("hits = %+v", res.Hits)
	}
	snip := res.Hits[0].Snippet
	if !strings.HasPrefix(snip, "…") || !strings.HasSuffix(snip, "…") || !strings.Contains(snip, "verification gaps") {
		t.Errorf("snippet = %q", snip)
	}
	for _, q := range []string{"", "a", "?!", "zebra"} {
		res, err := s.Search(Profile{Line: "0.3"}, q)
		if err != nil || res.Hits == nil || len(res.Hits) != 0 {
			t.Errorf("Search(%q) = %+v, %v; want no hits", q, res, err)
		}
	}
}

func TestSearchRanksTitlesFirstAndLimits(t *testing.T) {
	dir := t.TempDir()
	b := testBundle("0.3")
	topics := b["topics"].(map[string]any)
	for i := range 15 {
		topics["topics/many/"+string(rune('a'+i))] = topic("Other "+string(rune('a'+i)), "", "mentions widget once")
	}
	topics["topics/widget"] = topic("Widget", "", "about it")
	writeBundle(t, dir, "0.3.json.gz", b)
	s, _ := Load(dir)
	res, _ := s.Search(Profile{Line: "0.3"}, "widget")
	if len(res.Hits) != searchLimit || res.Hits[0].TopicID != "topics/widget" {
		t.Fatalf("hits = %d, first %+v", len(res.Hits), res.Hits[0])
	}
	if res.Hits[1].Title != "Other a" {
		t.Errorf("ties are by title: second = %q", res.Hits[1].Title)
	}
}

func TestLine(t *testing.T) {
	for in, want := range map[string]string{"0.23.1": "0.23", "v1.2.3": "1.2", "0.23": "0.23", "1": "", "x.y": "", "": ""} {
		if got := Line(in); got != want {
			t.Errorf("Line(%q) = %q, want %q", in, got, want)
		}
	}
	if previousLine("0.1") != "0.0" || previousLine("0.0") != "" || previousLine("x") != "" {
		t.Error("previousLine")
	}
	if !newer("0.10", "0.9") || newer("0.9", "1.0") || newer("0.3", "0.3") {
		t.Error("newer")
	}
}

func TestPathSegments(t *testing.T) {
	if got := strings.Join(pathSegments("/Projects//p%201/settings?x=1#y"), "|"); got != "projects|p 1|settings" {
		t.Errorf("pathSegments = %q", got)
	}
}

func TestSanitize(t *testing.T) {
	b := strings.TrimSuffix(base, "/")
	cases := map[string]string{
		`<p>a &amp; <b>b</b></p>`:                                 `<p>a &amp; <b>b</b></p>`,
		`<p><a href="javascript:alert(1)">x</a></p>`:              `<p><a>x</a></p>`,
		`<p><a href="#s">x</a></p>`:                               `<p><a href="#s">x</a></p>`,
		`<p><a href="https://example.com">x</a></p>`:              `<p><a href="https://example.com" target="_blank" rel="noopener noreferrer">x</a></p>`,
		`<p><a href="` + base + `topics/a/b.html">x</a></p>`:      `<p><a href="#" data-help-topic="topics/a/b">x</a></p>`,
		`<p><a href="` + base + `search.html">x</a></p>`:          `<p><a>x</a></p>`,
		`<p><a href="` + base + `topics/a/c.html">x</a></p>`:      `<p><a>x</a></p>`,
		`<div><style>p{}</style><iframe src="x"></iframe>t</div>`: `<div>t</div>`,
		`<p class="a&quot;b" id="ok" style="color:red">x</p>`:     `<p id="ok">x</p>`,
		`<p><img src="` + base + `a.png" alt="A">t</p>`:           `<p>t</p>`,
		`<figure><figcaption>The board</figcaption><div class="image-break"><img src="/manual-images/board/board.webp" alt="The &lt;b&gt; board" onerror="x()" width="9"></div></figure>`: `<figure><figcaption>The board</figcaption><div class="image-break"><img src="/manual-images/board/board.webp" alt="The &lt;b&gt; board" loading="lazy"></div></figure>`,
		`<p><img src="https://example.com/manual-images/a.webp">t</p>`: `<p>t</p>`,
		`<p><img src="/manual-images/../api/v1/x.png">t</p>`:           `<p>t</p>`,
		`<p><img src="/manual-images/a.svg">t</p>`:                     `<p>t</p>`,
		`<p><img src="//evil.example/manual-images/a.png">t</p>`:       `<p>t</p>`,
		`<custom-el><p>kept</p></custom-el>`:                           `<p>kept</p>`,
		`<svg><script>alert(1)</script></svg><p>z</p>`:                 `<p>z</p>`,
	}
	for in, want := range cases {
		if got := Sanitize(in, b, func(id string) bool { return id == "topics/a/b" }); got != want {
			t.Errorf("Sanitize(%s)\n got %s\nwant %s", in, got, want)
		}
	}
}

func TestValidSignal(t *testing.T) {
	for v, want := range map[string]bool{"settings.share-links": true, "a_b": true, "": false, "a b": false,
		"a/b": false, "<x>": false, strings.Repeat("a", MaxSignal): true, strings.Repeat("a", MaxSignal+1): false} {
		if got := ValidSignal(v); got != want {
			t.Errorf("ValidSignal(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestStem(t *testing.T) {
	for in, want := range map[string]string{"invite": "invit", "invitations": "invit", "members": "member",
		"baselines": "baselin", "running": "runn", "mode": "mode", "runs": "runs", "matrix": "matrix", "copied": "copi"} {
		if got := stem(in); got != want {
			t.Errorf("stem(%q) = %q, want %q", in, got, want)
		}
	}
}
