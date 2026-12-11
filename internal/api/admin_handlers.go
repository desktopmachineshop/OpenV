package api

// Platform administration (REQ-155): the page a platform admin uses to
// see every workspace and move it between plans, and to grant or remove
// platform-admin standing. Platform admin is users.is_admin: the first
// account ever registered has it, and from here it is handed on.

import (
	"errors"
	"net/http"
	"sort"

	"github.com/gorilla/mux"

	"github.com/openv/requirements-platform/internal/domain/orgs"
	"github.com/openv/requirements-platform/internal/domain/release"
	"github.com/openv/requirements-platform/internal/domain/usermetrics"
	"github.com/openv/requirements-platform/internal/domain/users"
)

func (h *Handler) registerAdminRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/admin/workspaces", h.AdminListWorkspaces).Methods("GET")
	router.HandleFunc("/api/v1/admin/users", h.AdminListUsers).Methods("GET")
	router.HandleFunc("/api/v1/admin/users/{id}/admin", h.AdminSetUserAdmin).Methods("PUT")
	router.HandleFunc("/api/v1/admin/metrics/users", h.AdminUserMetrics).Methods("GET")
	router.HandleFunc("/api/v1/admin/metrics/visitors", h.AdminVisitorMetrics).Methods("GET")
	router.HandleFunc("/api/v1/admin/metrics/usage", h.AdminUsageMetrics).Methods("GET")
	router.HandleFunc("/api/v1/admin/metrics/adoption", h.AdminAdoptionMetrics).Methods("GET")
	router.HandleFunc("/api/v1/admin/metrics/adoption/{id}", h.AdminPersonAdoption).Methods("GET")
	router.HandleFunc("/api/v1/public/visits", h.RecordSiteVisit).Methods("POST")
}

// adminWorkspace is one row of the workspace listing.
type adminWorkspace struct {
	*orgs.Org
	Members int `json:"members"`
}

// AdminListWorkspaces answers every live workspace with its plan and
// member count, oldest first.
func (h *Handler) AdminListWorkspaces(w http.ResponseWriter, r *http.Request) {
	if h.requirePlatformAdmin(w, r, "platform admins only", http.StatusUnauthorized) == nil {
		return
	}
	ids, err := h.OrgService.ListAll()
	if err != nil {
		respondInternal(w, r, "failed to list workspaces", err)
		return
	}
	out := make([]adminWorkspace, 0, len(ids))
	for _, id := range ids {
		org, err := h.OrgService.Get(id)
		if err != nil || org == nil {
			continue
		}
		row := adminWorkspace{Org: org}
		if members, err := h.OrgService.ListMembers(id); err == nil {
			row.Members = len(members)
		}
		out = append(out, row)
	}
	writeJSONOK(w, out)
}

// adminUser is one row of the people listing: what an admin needs to pick
// somebody out, and nothing a member's own settings would keep private.
type adminUser struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	AuthProvider string `json:"auth_provider"`
	IsAdmin      bool   `json:"is_admin"`
	CreatedAt    string `json:"created_at"`
}

func toAdminUser(u *users.User) adminUser {
	return adminUser{ID: u.ID, Name: u.Name, Email: u.Email, AuthProvider: u.AuthProvider, IsAdmin: u.IsAdmin, CreatedAt: u.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")}
}

// AdminListUsers answers every account, admins first then by name.
func (h *Handler) AdminListUsers(w http.ResponseWriter, r *http.Request) {
	if h.requirePlatformAdmin(w, r, "platform admins only", http.StatusUnauthorized) == nil {
		return
	}
	list, err := h.UserService.ListUsers()
	if err != nil {
		respondInternal(w, r, "failed to list users", err)
		return
	}
	out := make([]adminUser, 0, len(list))
	for _, u := range list {
		out = append(out, toAdminUser(u))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsAdmin != out[j].IsAdmin {
			return out[i].IsAdmin
		}
		return out[i].Name < out[j].Name
	})
	writeJSONOK(w, out)
}

// AdminSetUserAdmin grants or removes platform-admin standing: {"is_admin"}
// → the user. An admin cannot demote themselves (somebody else does that),
// and the last admin cannot be demoted at all.
func (h *Handler) AdminSetUserAdmin(w http.ResponseWriter, r *http.Request) {
	caller := h.requirePlatformAdmin(w, r, "platform admins only", http.StatusUnauthorized)
	if caller == nil {
		return
	}
	var req struct {
		IsAdmin bool `json:"is_admin"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id := mux.Vars(r)["id"]
	if id == caller.ID && !req.IsAdmin {
		writeJSONError(w, http.StatusBadRequest, "you cannot remove your own platform-admin standing; ask another platform admin")
		return
	}
	u, err := h.UserService.SetAdmin(id, req.IsAdmin)
	if err != nil {
		switch {
		case errors.Is(err, users.ErrUserNotFound):
			writeJSONError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, users.ErrLastAdmin):
			writeJSONError(w, http.StatusBadRequest, err.Error())
		default:
			respondInternal(w, r, "failed to update platform-admin standing", err)
		}
		return
	}
	writeJSONOK(w, toAdminUser(u))
}

// AdminUserMetrics answers the user dashboard: sign-ups, active and lost
// users, sign-in methods, countries and monthly retention.
func (h *Handler) AdminUserMetrics(w http.ResponseWriter, r *http.Request) {
	if h.requirePlatformAdmin(w, r, "platform admins only", http.StatusUnauthorized) == nil {
		return
	}
	if h.UserMetricsService == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "user metrics are not available")
		return
	}
	d, err := h.UserMetricsService.Dashboard()
	if err != nil {
		respondInternal(w, r, "failed to build the user dashboard", err)
		return
	}
	respondJSON(w, http.StatusOK, d)
}

// AdminUsageMetrics answers the usage view: per workspace what it holds
// (counts only, never an artifact's content) and its weekly changes, per
// person their workspaces, weekly changes and signed-in days, each with a
// pace. It waits for the admin's active workspace's release
// (FeatureAdminUsage).
func (h *Handler) AdminUsageMetrics(w http.ResponseWriter, r *http.Request) {
	if h.requirePlatformAdmin(w, r, "platform admins only", http.StatusUnauthorized) == nil {
		return
	}
	if !h.featureEnabled(r, ActiveOrg(r), release.FeatureAdminUsage) {
		writeJSONError(w, http.StatusForbidden, "the usage view is not in your workspace's release yet")
		return
	}
	if h.UsageMetrics == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "usage metrics are not available")
		return
	}
	u, err := h.UsageMetrics.Usage()
	if err != nil {
		respondInternal(w, r, "failed to build the usage view", err)
		return
	}
	respondJSON(w, http.StatusOK, u)
}

// adoptionService answers the adoption service once the caller is a
// platform admin whose active workspace has the adoption view, writing the
// refusal and answering nil otherwise.
func (h *Handler) adoptionService(w http.ResponseWriter, r *http.Request) usermetrics.AdoptionService {
	if h.requirePlatformAdmin(w, r, "platform admins only", http.StatusUnauthorized) == nil {
		return nil
	}
	if !h.featureEnabled(r, ActiveOrg(r), release.FeatureAdminAdoption) {
		writeJSONError(w, http.StatusForbidden, "the adoption view is not in your workspace's release yet")
		return nil
	}
	if h.AdoptionMetrics == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "adoption metrics are not available")
		return nil
	}
	return h.AdoptionMetrics
}

// AdminAdoptionMetrics answers the adoption view: for every person, the
// day they reached each first step and their counts by artifact type, by
// kind of change and by channel. Counts and dates only, never what any
// artifact says or what any project is called (FeatureAdminAdoption).
func (h *Handler) AdminAdoptionMetrics(w http.ResponseWriter, r *http.Request) {
	svc := h.adoptionService(w, r)
	if svc == nil {
		return
	}
	a, err := svc.Adoption()
	if err != nil {
		respondInternal(w, r, "failed to build the adoption view", err)
		return
	}
	respondJSON(w, http.StatusOK, a)
}

// AdminPersonAdoption answers one person's drill-down: their row of the
// adoption view, their changes by kind and their projects, numbered rather
// than named.
func (h *Handler) AdminPersonAdoption(w http.ResponseWriter, r *http.Request) {
	svc := h.adoptionService(w, r)
	if svc == nil {
		return
	}
	d, err := svc.Person(mux.Vars(r)["id"])
	if err != nil {
		if errors.Is(err, usermetrics.ErrUnknownPerson) {
			writeJSONError(w, http.StatusNotFound, err.Error())
			return
		}
		respondInternal(w, r, "failed to build the person's adoption", err)
		return
	}
	respondJSON(w, http.StatusOK, d)
}
