package help

import (
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// allowed is every element a manual topic may keep, with the attributes it
// may keep. Anything else is dropped with its content (script, style,
// iframe, form, object) or unwrapped to its children (the rest).
var allowed = map[atom.Atom][]string{
	atom.Article: {"id", "class"}, atom.Section: {"id", "class"}, atom.Div: {"id", "class"},
	atom.Nav: {"class"}, atom.Aside: {"class"}, atom.Figure: {"id"}, atom.Figcaption: nil,
	atom.H1: {"id"}, atom.H2: {"id"}, atom.H3: {"id"}, atom.H4: {"id"}, atom.H5: {"id"}, atom.H6: {"id"},
	atom.P: {"id", "class"}, atom.Ul: nil, atom.Ol: {"start"}, atom.Li: {"id"},
	atom.Dl: nil, atom.Dt: nil, atom.Dd: nil,
	atom.Table: {"class"}, atom.Caption: nil, atom.Thead: nil, atom.Tbody: nil, atom.Tfoot: nil,
	atom.Tr: nil, atom.Th: {"colspan", "rowspan", "scope"}, atom.Td: {"colspan", "rowspan"},
	atom.Strong: nil, atom.B: nil, atom.Em: nil, atom.I: nil, atom.U: nil, atom.S: nil,
	atom.Code: nil, atom.Pre: nil, atom.Kbd: nil, atom.Samp: nil, atom.Var: nil,
	atom.Sup: nil, atom.Sub: nil, atom.Span: {"class"}, atom.Q: nil, atom.Cite: nil,
	atom.Blockquote: nil, atom.Br: nil, atom.Hr: nil,
	atom.A: {"href"}, atom.Img: {"src", "alt"},
}

// manualImage is the one source an image may have: a screenshot the
// frontend serves from its own origin (frontend/public/manual-images), as
// scripts/manual/docs.py writes it. The help panel is on that origin, so the
// app's Content-Security-Policy (img-src 'self') lets it load, and nothing
// in a topic can make the browser fetch from anywhere else.
var manualImage = regexp.MustCompile(`^/manual-images/[a-z0-9/_-]+\.(webp|png)$`)

// dropped elements go with everything inside them.
var dropped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Iframe: true, atom.Object: true, atom.Embed: true,
	atom.Form: true, atom.Input: true, atom.Button: true, atom.Select: true, atom.Textarea: true,
	atom.Template: true, atom.Noscript: true, atom.Svg: true, atom.Math: true, atom.Link: true, atom.Meta: true,
	atom.Picture: true, atom.Video: true, atom.Audio: true,
}

// Sanitize keeps only the allowed markup of a rendered manual topic. Links
// to other topics (pages under base, the bundle's link base, for which
// isTopic is true) become in-drawer links with data-help-topic, the topic's
// page id, and a same-page href; other https links open in a new tab;
// nothing else survives, and an image only from the frontend's
// /manual-images/ (an image without one is dropped).
func Sanitize(fragment, base string, isTopic func(id string) bool) string {
	nodes, err := html.ParseFragment(strings.NewReader(fragment), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return ""
	}
	var b strings.Builder
	for _, n := range nodes {
		clean(n, base, isTopic, &b)
	}
	return b.String()
}

func clean(n *html.Node, base string, isTopic func(string) bool, b *strings.Builder) {
	switch n.Type {
	case html.TextNode:
		b.WriteString(html.EscapeString(n.Data))
		return
	case html.ElementNode:
	default:
		return
	}
	if dropped[n.DataAtom] {
		return
	}
	if n.DataAtom == atom.Img {
		writeImage(n, b)
		return
	}
	attrs, ok := allowed[n.DataAtom]
	if !ok || n.DataAtom == 0 {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			clean(c, base, isTopic, b)
		}
		return
	}
	kept := keepAttrs(n, attrs, base, isTopic)
	b.WriteString("<" + n.Data)
	for _, a := range kept {
		b.WriteString(" " + a.Key + `="` + html.EscapeString(a.Val) + `"`)
	}
	b.WriteString(">")
	if n.DataAtom == atom.Br || n.DataAtom == atom.Hr {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		clean(c, base, isTopic, b)
	}
	b.WriteString("</" + n.Data + ">")
}

// writeImage writes an image whose src is one of the manual's screenshots,
// with its alternative text, and drops any other.
func writeImage(n *html.Node, b *strings.Builder) {
	src, alt := "", ""
	for _, a := range n.Attr {
		switch {
		case a.Namespace != "":
		case a.Key == "src":
			src = a.Val
		case a.Key == "alt":
			alt = a.Val
		}
	}
	if !manualImage.MatchString(src) {
		return
	}
	b.WriteString(`<img src="` + html.EscapeString(src) + `" alt="` + html.EscapeString(alt) + `" loading="lazy">`)
}

// keepAttrs returns the attributes n keeps.
func keepAttrs(n *html.Node, names []string, base string, isTopic func(string) bool) []html.Attribute {
	kept := []html.Attribute{}
	for _, a := range n.Attr {
		if a.Namespace != "" || !contains(names, a.Key) {
			continue
		}
		switch a.Key {
		case "href":
			link, ok := cleanLink(a.Val, base, isTopic)
			if !ok {
				continue
			}
			kept = append(kept, link...)
			continue
		case "id", "class":
			if strings.ContainsAny(a.Val, "<>\"'`") {
				continue
			}
		}
		kept = append(kept, a)
	}
	return kept
}

// cleanLink returns the attributes a link keeps: in-page anchors as they
// are, another topic as an in-drawer link (data-help-topic, and
// data-help-fragment for a section), any other https link with a new-tab
// target. A link to anything else under base is dropped.
func cleanLink(href, base string, isTopic func(string) bool) ([]html.Attribute, bool) {
	if strings.HasPrefix(href, "#") {
		return []html.Attribute{{Key: "href", Val: href}}, true
	}
	if rest, ok := strings.CutPrefix(href, base+"/"); ok {
		page, fragment, _ := strings.Cut(rest, "#")
		id, ok := strings.CutSuffix(page, ".html")
		if !ok || !validTopicID(id) || !isTopic(id) {
			return nil, false
		}
		attrs := []html.Attribute{{Key: "href", Val: "#" + fragment}, {Key: "data-help-topic", Val: id}}
		if fragment != "" {
			attrs = append(attrs, html.Attribute{Key: "data-help-fragment", Val: fragment})
		}
		return attrs, true
	}
	u, err := url.Parse(href)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, false
	}
	return []html.Attribute{{Key: "href", Val: href}, {Key: "target", Val: "_blank"}, {Key: "rel", Val: "noopener noreferrer"}}, true
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
