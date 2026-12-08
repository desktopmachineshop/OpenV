package api

import (
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorilla/mux"

	"github.com/openv/requirements-platform/internal/domain/help"
	"github.com/openv/requirements-platform/internal/domain/orgs"
	"github.com/openv/requirements-platform/internal/domain/release"
)

// helpBundles writes a help bundle for each docs line into a directory, as
// scripts/manual/help-bundle.sh does, and loads it. Each line's one topic is
// titled with its line, so a test can see which line a workspace read.
func helpBundles(t *testing.T, lines ...string) *help.Service {
	t.Helper()
	dir := t.TempDir()
	for _, l := range lines {
		page := func(title string) map[string]any {
			return map[string]any{"title": title, "shortdesc": "", "html": "<p>x</p>", "text": "x"}
		}
		b := map[string]any{
			"format": 1, "base": "https://manual.openv.invalid/", "line": l, "release": l, "title": "OpenV",
			"apps": map[string]any{help.App: map[string]any{
				"routes": []map[string]any{{"key": "projects.settings", "segments": []string{"projects", "*", "settings"}}},
				"keys": map[string]map[string]string{
					"vv":                {"topic_id": "topics/vv/index"},
					"projects.settings": {"topic_id": "topics/projects/settings"},
					"settings.members":  {"topic_id": "topics/projects/project-access-members"},
				},
			}},
			"topics": map[string]any{
				"topics/vv/index":                        page("openv " + l),
				"topics/projects/settings":               page("Project settings"),
				"topics/projects/project-access-members": page("Project access"),
			},
		}
		f, err := os.Create(filepath.Join(dir, l+".json.gz"))
		if err != nil {
			t.Fatal(err)
		}
		zw := gzip.NewWriter(f)
		_ = json.NewEncoder(zw).Encode(b)
		_ = zw.Close()
		_ = f.Close()
	}
	s, err := help.Load(dir)
	if err != nil || s == nil {
		t.Fatalf("help.Load = %v, %v", s, err)
	}
	return s
}

// helpFixture is featureFixture with the manual-help gate shipped in 0.2.0,
// so a stable workspace on 0.2.0 and a nightly one have it.
func helpFixture(t *testing.T, plan, stableRelease string) *Handler {
	t.Helper()
	h, _ := featureFixture(t, plan, stableRelease)
	release.Registry = append(release.Registry, release.Feature{Key: release.FeatureManualHelp, ShippedIn: "0.2.0"})
	return h
}

func helpReq(t *testing.T, userID, query string) *http.Request {
	ctx := featuresReq(t, http.MethodGet, userID, "").Context()
	r := httptest.NewRequest(http.MethodGet, "/api/v1/orgs/org-1/help/context?"+query, nil).WithContext(ctx)
	return mux.SetURLVars(r, map[string]string{"id": "org-1"})
}

// TestHelpContextReadsTheWorkspacesDocsLine: a stable workspace on 0.2.0
// reads the 0.2 manual; a nightly workspace reads the manual of the release
// the server runs, 0.3.
func TestHelpContextReadsTheWorkspacesDocsLine(t *testing.T) {
	docs := helpBundles(t, "0.2", "0.3")
	for _, tc := range []struct{ plan, stable, want string }{
		{orgs.PlanBusiness, "0.2.0", "openv 0.2"},
		{orgs.PlanSingle, "", "openv 0.3"},
	} {
		h := helpFixture(t, tc.plan, tc.stable)
		h.HelpService = docs
		w := httptest.NewRecorder()
		h.GetHelpContext(w, helpReq(t, "member", "key=vv"))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", tc.plan, w.Code, w.Body.String())
		}
		var topic help.Topic
		_ = json.Unmarshal(w.Body.Bytes(), &topic)
		if topic.Title != tc.want {
			t.Errorf("%s on %q read %q, want %q", tc.plan, tc.stable, topic.Title, tc.want)
		}
	}
}

// TestHelpIsOffWithoutADocsSite: no help bundles in the image answers 404, and
// a caller outside the workspace is refused before that.
func TestHelpIsOffWithoutADocsSite(t *testing.T) {
	h := helpFixture(t, orgs.PlanBusiness, "0.2.0")
	w := httptest.NewRecorder()
	h.GetHelpContext(w, helpReq(t, "member", "key=vv"))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	w = httptest.NewRecorder()
	h.GetHelpContext(w, helpReq(t, "stranger", "key=vv"))
	if w.Code == http.StatusOK || w.Code == http.StatusNotFound && strings.Contains(w.Body.String(), "help is not configured") {
		t.Fatalf("a stranger got past the membership check: %d %s", w.Code, w.Body.String())
	}
}

func TestHelpContextNeedsKeyOrPath(t *testing.T) {
	h := helpFixture(t, orgs.PlanBusiness, "0.2.0")
	h.HelpService = helpBundles(t, "0.3")
	w := httptest.NewRecorder()
	h.GetHelpContext(w, helpReq(t, "member", ""))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

// TestHelpWaitsForTheWorkspacesChannel: a stable workspace whose stable
// release predates the feature keeps the shipped help, bundles or not.
func TestHelpWaitsForTheWorkspacesChannel(t *testing.T) {
	h, _ := featureFixture(t, orgs.PlanBusiness, "0.2.0")
	release.Registry = append(release.Registry, release.Feature{Key: release.FeatureManualHelp, ShippedIn: "0.3.0"})
	h.HelpService = helpBundles(t, "0.3")
	w := httptest.NewRecorder()
	h.GetHelpContext(w, helpReq(t, "member", "key=vv"))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 before the stable release carries the feature", w.Code)
	}
}

// TestHelpContextUsesActivityOnceTheChannelHasIt: the focused section, the
// last button and the tab choose the topic with the page once the member's
// channel has help-activity, values that are not context keys are ignored,
// and a stable workspace whose release predates the feature still gets help
// for the page alone.
func TestHelpContextUsesActivityOnceTheChannelHasIt(t *testing.T) {
	docs := helpBundles(t, "0.2")
	const ask = "path=/projects/p1/settings&focus=settings.share-links&action=a%20b&pane=settings.members"
	for _, tc := range []struct{ shipped, signal, title string }{
		{"0.2.0", "pane", "Project access"},
		{"0.3.0", "view", "Project settings"},
	} {
		h := helpFixture(t, orgs.PlanBusiness, "0.2.0")
		release.Registry = append(release.Registry, release.Feature{Key: release.FeatureHelpActivity, ShippedIn: tc.shipped})
		h.HelpService = docs
		w := httptest.NewRecorder()
		h.GetHelpContext(w, helpReq(t, "member", ask))
		if w.Code != http.StatusOK {
			t.Fatalf("shipped %s: status %d: %s", tc.shipped, w.Code, w.Body.String())
		}
		var topic help.Topic
		_ = json.Unmarshal(w.Body.Bytes(), &topic)
		if topic.Signal != tc.signal || topic.Title != tc.title {
			t.Errorf("shipped %s: answered %q by %q, want %q by %q", tc.shipped, topic.Title, topic.Signal, tc.title, tc.signal)
		}
	}
}
