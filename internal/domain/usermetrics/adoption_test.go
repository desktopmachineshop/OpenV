package usermetrics

import (
	"errors"
	"testing"
	"time"
)

type adoptionRepoFake struct {
	signUps map[string]time.Time
	tallies []EventTally
	roles   []ProjectRole
	days    map[string]SignInDays
	asked   []string
}

func (f *adoptionRepoFake) SignUps(id string) (map[string]time.Time, error) {
	f.asked = append(f.asked, id)
	out := map[string]time.Time{}
	for k, v := range f.signUps {
		if id == "" || k == id {
			out[k] = v
		}
	}
	return out, nil
}

func (f *adoptionRepoFake) EventTallies(id string, _ time.Time) ([]EventTally, error) {
	out := []EventTally{}
	for _, t := range f.tallies {
		if id == "" || t.UserID == id {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *adoptionRepoFake) ProjectRoles(id string) ([]ProjectRole, error) {
	out := []ProjectRole{}
	for _, r := range f.roles {
		if id == "" || r.UserID == id {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *adoptionRepoFake) SignInDays(id string, _ time.Time) (map[string]SignInDays, error) {
	out := map[string]SignInDays{}
	for k, v := range f.days {
		if id == "" || k == id {
			out[k] = v
		}
	}
	return out, nil
}

func at(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func adoptionFixture() *adoptionRepoFake {
	second := at("2026-11-03")
	return &adoptionRepoFake{
		signUps: map[string]time.Time{"ann": at("2026-11-01"), "bob": at("2026-11-20")},
		tallies: []EventTally{
			{UserID: "ann", ProjectID: "p1", OrgID: "o1", EventType: "artifact.created", Kind: KindArtifactCreated, ArtifactType: typeRequirement, Channel: ChannelApp, Count: 5, Recent: 2, First: at("2026-11-02"), Last: at("2026-11-25")},
			{UserID: "ann", ProjectID: "p1", OrgID: "o1", EventType: "artifact.created", Kind: KindArtifactCreated, ArtifactType: typeRequirement, Channel: ChannelRunnerKey, Count: 3, Recent: 3, First: at("2026-11-20"), Last: at("2026-11-26")},
			{UserID: "ann", ProjectID: "p2", OrgID: "o1", EventType: "artifact.created", Kind: KindArtifactCreated, ArtifactType: typeHazard, Channel: ChannelApp, Count: 2, First: at("2026-11-04"), Last: at("2026-11-04")},
			{UserID: "ann", ProjectID: "p1", OrgID: "o1", EventType: "link.created", Kind: KindLink, Channel: ChannelApp, Count: 4, First: at("2026-11-05"), Last: at("2026-11-06")},
			{UserID: "ann", ProjectID: "p1", OrgID: "o1", EventType: "artifact.updated", Channel: ChannelApp, Count: 10, Recent: 1, First: at("2026-11-02"), Last: at("2026-11-27")},
			{UserID: "ann", OrgID: "o1", EventType: "org.invitation_sent", Kind: KindInvitation, Channel: ChannelApp, Count: 1, First: at("2026-11-07"), Last: at("2026-11-07")},
			{UserID: "ann", ProjectID: "p1", OrgID: "o1", EventType: "artifact.created", Kind: KindArtifactCreated, ArtifactType: "", Channel: ChannelApp, Count: 1, First: at("2026-11-02"), Last: at("2026-11-02")},
		},
		roles: []ProjectRole{
			{UserID: "ann", ProjectID: "p1", OrgID: "o1", Role: "owner", Since: at("2026-11-01")},
			{UserID: "ann", ProjectID: "p3", OrgID: "o2", Role: "viewer", Since: at("2026-11-10")},
		},
		days: map[string]SignInDays{"ann": {Days: 9, Recent: 4, Second: &second}, "bob": {Days: 1, Recent: 1}},
	}
}

// A person's row counts what they created by type, their links, projects
// and channel, and dates each milestone they reached and no other.
func TestAdoptionSummarises(t *testing.T) {
	s := NewDefaultAdoptionService(adoptionFixture())
	s.now = func() time.Time { return at("2026-12-01") }
	a, err := s.Adoption()
	if err != nil {
		t.Fatal(err)
	}
	if len(a.People) != 2 || a.People[0].ID != "bob" {
		t.Fatalf("people, newest sign-up first: %+v", a.People)
	}
	ann := a.People[1]
	if ann.Created[typeRequirement] != 8 || ann.Created[typeHazard] != 2 || ann.Created["other"] != 1 {
		t.Errorf("created = %v", ann.Created)
	}
	if ann.Links != 4 || ann.Invitations != 1 || ann.Projects != 3 || ann.OwnedProjects != 1 || ann.Workspaces != 1 {
		t.Errorf("counts = %+v", ann)
	}
	if ann.Changes != 26 || ann.ViaRunnerKey != 3 || ann.Recent != 6 || ann.ActiveDays != 9 {
		t.Errorf("changes = %d via key %d recent %d days %d", ann.Changes, ann.ViaRunnerKey, ann.Recent, ann.ActiveDays)
	}
	want := map[string]string{
		MilestoneSignedUp: "2026-11-01", MilestoneJoinedProject: "2026-11-01", MilestoneFirstRequirement: "2026-11-02",
		MilestoneFirstHazard: "2026-11-04", MilestoneFirstLink: "2026-11-05", MilestoneInvitedSomeone: "2026-11-07",
		MilestoneReturned: "2026-11-03",
	}
	if len(ann.Milestones) != len(want) {
		t.Errorf("milestones = %v", ann.Milestones)
	}
	for k, v := range want {
		if ann.Milestones[k] != v {
			t.Errorf("%s = %q, want %q", k, ann.Milestones[k], v)
		}
	}
	bob := a.People[0]
	if len(bob.Milestones) != 1 || bob.Projects != 0 || len(bob.Created) != 0 {
		t.Errorf("bob = %+v", bob)
	}
}

// The drill-down asks for one person only, folds their actions by type and
// numbers their projects by when they came to them, without the ids.
func TestAdoptionPerson(t *testing.T) {
	repo := adoptionFixture()
	s := NewDefaultAdoptionService(repo)
	s.now = func() time.Time { return at("2026-12-01") }
	p, err := s.Person("ann")
	if err != nil {
		t.Fatal(err)
	}
	for _, asked := range repo.asked {
		if asked != "ann" {
			t.Errorf("read for %q", asked)
		}
	}
	if p.Actions[0].EventType != "artifact.created" || p.Actions[1].EventType != "artifact.updated" || p.Actions[1].Total != 10 {
		t.Errorf("actions = %+v", p.Actions)
	}
	var created ActionCount
	for _, a := range p.Actions {
		if a.EventType == "artifact.created" {
			created = a
		}
	}
	if created.Total != 11 || created.ViaRunnerKey != 3 || created.Recent != 5 || created.Last != "2026-11-26" {
		t.Errorf("artifact.created = %+v", created)
	}
	if len(p.ProjectsDetail) != 3 {
		t.Fatalf("projects = %+v", p.ProjectsDetail)
	}
	first, second, third := p.ProjectsDetail[0], p.ProjectsDetail[1], p.ProjectsDetail[2]
	if first.Number != 1 || first.Role != "owner" || first.Created[typeRequirement] != 8 || first.Changes != 23 {
		t.Errorf("project 1 = %+v", first)
	}
	if second.Created[typeHazard] != 2 || second.Role != "" || second.First != "2026-11-04" {
		t.Errorf("project 2 = %+v", second)
	}
	if third.Role != "viewer" || third.WorkspaceID != "o2" || third.Changes != 0 || third.First != "" {
		t.Errorf("project 3 = %+v", third)
	}
	if p.RecentActive != 4 || p.RecentDays != RecentDays {
		t.Errorf("recent = %d of %d", p.RecentActive, p.RecentDays)
	}

	if _, err := s.Person("nobody"); !errors.Is(err, ErrUnknownPerson) {
		t.Errorf("unknown person: %v", err)
	}
	if _, err := s.Person(""); !errors.Is(err, ErrUnknownPerson) {
		t.Errorf("empty id: %v", err)
	}
}
