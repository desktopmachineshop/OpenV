package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openv/requirements-platform/internal/domain/orgs"
	"github.com/openv/requirements-platform/internal/domain/usermetrics"
	"github.com/openv/requirements-platform/internal/domain/users"
)

type usageFake struct{}

func (usageFake) Usage() (*usermetrics.Usage, error) {
	return &usermetrics.Usage{
		Weeks:      []string{"2026-11-10"},
		PaceWeeks:  usermetrics.PaceWeeks,
		Workspaces: []usermetrics.WorkspaceUsage{{ID: "org-1", WorkspaceCounts: usermetrics.WorkspaceCounts{Requirements: 4}, Pace: usermetrics.Pace{Trend: usermetrics.TrendNew}}},
		Users:      []usermetrics.UserUsage{},
	}, nil
}

// The usage view is a platform admin's: counts and paces, nobody else's.
func TestAdminUsageMetrics(t *testing.T) {
	h, _ := newAdminHandler(t)
	h.UsageMetrics = usageFake{}
	for name, user := range map[string]*users.User{"visitor": nil, "member": {ID: "dave"}} {
		w := httptest.NewRecorder()
		h.AdminUsageMetrics(w, adminReq(http.MethodGet, "/api/v1/admin/metrics/usage", "", user, nil))
		if w.Code != http.StatusUnauthorized && w.Code != http.StatusForbidden {
			t.Errorf("%s: status = %d", name, w.Code)
		}
	}
	// A stable-channel workspace with no stable release yet waits for it.
	w := httptest.NewRecorder()
	h.AdminUsageMetrics(w, adminReq(http.MethodGet, "/api/v1/admin/metrics/usage", "", &users.User{ID: "root", IsAdmin: true}, nil))
	if w.Code != http.StatusForbidden {
		t.Errorf("before its release: status = %d", w.Code)
	}
	h.OrgService = &adminOrgFake{fakeOrgService: fakeOrgService{plan: orgs.PlanFree}, ids: []string{"org-1"}}
	w = httptest.NewRecorder()
	h.AdminUsageMetrics(w, adminReq(http.MethodGet, "/api/v1/admin/metrics/usage", "", &users.User{ID: "root", IsAdmin: true}, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("admin: status = %d %s", w.Code, w.Body.String())
	}
	for _, want := range []string{`"requirements":4`, `"trend":"new"`, `"pace_weeks":4`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("body lacks %s: %s", want, w.Body.String())
		}
	}

	h.UsageMetrics = nil
	w = httptest.NewRecorder()
	h.AdminUsageMetrics(w, adminReq(http.MethodGet, "/api/v1/admin/metrics/usage", "", &users.User{ID: "root", IsAdmin: true}, nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("no service: status = %d", w.Code)
	}
}

type adoptionFake struct{}

func (adoptionFake) Adoption() (*usermetrics.Adoption, error) {
	return &usermetrics.Adoption{
		Milestones: usermetrics.Milestones,
		RecentDays: usermetrics.RecentDays,
		People: []usermetrics.PersonAdoption{{ID: "ann", SignedUp: "2026-11-01", Created: map[string]int{"hazard": 3},
			Milestones: map[string]string{usermetrics.MilestoneFirstHazard: "2026-11-02"}}},
	}, nil
}

func (adoptionFake) Person(id string) (*usermetrics.PersonDetail, error) {
	if id != "ann" {
		return nil, usermetrics.ErrUnknownPerson
	}
	return &usermetrics.PersonDetail{
		PersonAdoption: usermetrics.PersonAdoption{ID: "ann", Created: map[string]int{"requirement": 7}},
		ProjectsDetail: []usermetrics.ProjectActivity{{Number: 1, Created: map[string]int{"requirement": 7}}},
	}, nil
}

// The adoption view and its drill-down are a platform admin's, once the
// admin's workspace has the feature; an unknown person is a 404.
func TestAdminAdoptionMetrics(t *testing.T) {
	h, _ := newAdminHandler(t)
	h.AdoptionMetrics = adoptionFake{}
	root := &users.User{ID: "root", IsAdmin: true}
	get := func(path, id string, user *users.User) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		var vars map[string]string
		if id != "" {
			vars = map[string]string{"id": id}
		}
		req := adminReq(http.MethodGet, path, "", user, vars)
		if id != "" {
			h.AdminPersonAdoption(w, req)
		} else {
			h.AdminAdoptionMetrics(w, req)
		}
		return w
	}
	for name, user := range map[string]*users.User{"visitor": nil, "member": {ID: "dave"}} {
		for _, id := range []string{"", "ann"} {
			if w := get("/api/v1/admin/metrics/adoption", id, user); w.Code != http.StatusUnauthorized && w.Code != http.StatusForbidden {
				t.Errorf("%s %q: status = %d", name, id, w.Code)
			}
		}
	}
	if w := get("/api/v1/admin/metrics/adoption", "", root); w.Code != http.StatusForbidden {
		t.Errorf("before its release: status = %d", w.Code)
	}
	h.OrgService = &adminOrgFake{fakeOrgService: fakeOrgService{plan: orgs.PlanFree}, ids: []string{"org-1"}}
	w := get("/api/v1/admin/metrics/adoption", "", root)
	if w.Code != http.StatusOK {
		t.Fatalf("admin: status = %d %s", w.Code, w.Body.String())
	}
	for _, want := range []string{`"created":{"hazard":3}`, `"first_hazard":"2026-11-02"`, `"recent_days":30`, `"milestones":["signed_up"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("body lacks %s: %s", want, w.Body.String())
		}
	}
	w = get("/api/v1/admin/metrics/adoption/ann", "ann", root)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"projects_detail":[{"number":1`) {
		t.Errorf("person: %d %s", w.Code, w.Body.String())
	}
	if w := get("/api/v1/admin/metrics/adoption/nobody", "nobody", root); w.Code != http.StatusNotFound {
		t.Errorf("unknown person: status = %d", w.Code)
	}
	h.AdoptionMetrics = nil
	if w := get("/api/v1/admin/metrics/adoption", "", root); w.Code != http.StatusServiceUnavailable {
		t.Errorf("no service: status = %d", w.Code)
	}
}
