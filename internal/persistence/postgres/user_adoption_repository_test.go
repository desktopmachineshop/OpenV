package postgres

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// The adoption view's aggregates: a person's events, signed in or through
// their runner key, folded by project, type, artifact type and channel;
// nobody else's, no agent's or system's; their project roles; and their
// signed-in days with the second one.
func TestAdoptionAggregates(t *testing.T) {
	db := testDB(t)
	initTestSchema(t, db)
	repo := NewUserMetricsRepository(db)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	org, proj, user, other := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	exec(`INSERT INTO organizations (id, name, slug) VALUES ($1, 'W', $2)`, org, org)
	exec(`INSERT INTO projects (id, name, org_id) VALUES ($1, 'P', $2)`, proj, org)
	exec(`INSERT INTO users (id, email, name, auth_provider, created_at) VALUES
		($1, $2, 'U', 'password', '2026-11-01'), ($3, $4, 'O', 'password', '2026-11-02')`, user, user+"@example.com", other, other+"@example.com")
	exec(`INSERT INTO project_members (project_id, user_id, role, created_at) VALUES ($1, $2, 'owner', '2026-11-01 10:00')`, proj, user)
	exec(`INSERT INTO user_activity_days (user_id, day) VALUES ($1, '2026-11-01'), ($1, '2026-11-04'), ($1, CURRENT_DATE), ($2, '2026-11-02')`, user, other)
	exec(`INSERT INTO domain_events (id, event_type, org_id, project_id, actor, payload, created_at) VALUES
		($1, 'artifact.created', NULL, $5, $13, '{"artifact_type":"requirement","title":"secret"}', '2026-11-02'),
		($2, 'artifact.created', $4, $5, $13, '{"artifact_type":"requirement","title":"secret"}', NOW()),
		($3, 'artifact.created', $4, $5, $14, '{"artifact_type":"hazard"}', NOW()),
		($7, 'link.created', $4, $5, $13, '{}', '2026-11-05'),
		($8, 'link.created', $4, $5, 'agent:run', '{}', NOW()),
		($9, 'artifact.updated', $4, $5, 'system', '{}', NOW()),
		($10, 'artifact.created', $4, $5, $15, '{"artifact_type":"requirement"}', NOW()),
		($11, 'org.invitation_sent', $4, NULL, $16, '{}', NOW()),
		($6::uuid, 'org.member_added', $4, NULL, 'system', '{}', NOW()),
		($12::uuid, 'org.member_added', $4, NULL, 'system', '{}', NOW())`,
		uuid.NewString(), uuid.NewString(), uuid.NewString(), org, proj, uuid.NewString(),
		uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(),
		"user:"+user, "worker:"+org+":user:"+user, "worker:"+org, "user:"+other)

	recent := time.Now().UTC().AddDate(0, 0, -29)
	tallies, err := repo.EventTallies(user, recent)
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ typ, art, ch string }
	got := map[key][2]int{}
	for _, tl := range tallies {
		if tl.UserID != user || tl.ProjectID != proj || tl.OrgID != org {
			t.Errorf("tally for the wrong person, project or workspace: %+v", tl)
		}
		wantKind := map[string]string{"artifact.created": "artifact_created", "link.created": "link"}[tl.EventType]
		if tl.Kind != wantKind {
			t.Errorf("%s: kind = %q, want %q", tl.EventType, tl.Kind, wantKind)
		}
		got[key{tl.EventType, tl.ArtifactType, tl.Channel}] = [2]int{tl.Count, tl.Recent}
	}
	want := map[key][2]int{
		{"artifact.created", "requirement", "app"}:   {2, 1},
		{"artifact.created", "hazard", "runner_key"}: {1, 1},
		{"link.created", "", "app"}:                  {1, 0},
	}
	if len(got) != len(want) {
		t.Errorf("tallies = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%v = %v, want %v", k, got[k], v)
		}
	}
	all, err := repo.EventTallies("", recent)
	if err != nil {
		t.Fatal(err)
	}
	sawOther := false
	for _, tl := range all {
		if tl.UserID == other && tl.EventType == "org.invitation_sent" && tl.ProjectID == "" && tl.OrgID == org {
			sawOther = true
		}
	}
	if !sawOther {
		t.Errorf("everyone's tallies lack the other person's invitation: %+v", all)
	}

	signUps, err := repo.SignUps(user)
	if err != nil {
		t.Fatal(err)
	}
	if len(signUps) != 1 || signUps[user].Format("2006-01-02") != "2026-11-01" {
		t.Errorf("sign-ups = %v", signUps)
	}
	for _, bad := range []string{"not-a-uuid", "a\x00b"} {
		if none, err := repo.SignUps(bad); err != nil || len(none) != 0 {
			t.Errorf("sign-ups of %q = %v, %v", bad, none, err)
		}
	}
	roles, err := repo.ProjectRoles(user)
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 1 || roles[0].Role != "owner" || roles[0].OrgID != org {
		t.Errorf("roles = %+v", roles)
	}
	days, err := repo.SignInDays("", recent)
	if err != nil {
		t.Fatal(err)
	}
	u := days[user]
	if u.Days != 3 || u.Recent != 1 || u.Second == nil || u.Second.Format("2006-01-02") != "2026-11-04" {
		t.Errorf("signed-in days = %+v", u)
	}
	if o := days[other]; o.Days != 1 || o.Second != nil {
		t.Errorf("other's days = %+v", o)
	}
}
