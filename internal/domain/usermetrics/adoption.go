package usermetrics

// Adoption: the platform admin's view of how each person has taken OpenV
// up. Where Usage paces a person's changes week by week, Adoption says what
// those changes were: how many requirements, hazards, test cases and other
// artifacts the person created, how many links, test results, baselines and
// comments, in how many projects, and when they first reached each step of
// getting going (a project, a requirement, a link, a test result, a baseline,
// an invitation, a second day).
//
// Like Usage it reads only counts, dates and the product's own vocabulary:
// the activity log's event types, the artifact type an artifact.created
// event carries, project roles and signed-in days. No title, body,
// reference or project name is read, so an admin sees how somebody works
// without seeing what they work on. A person's projects are numbered, not
// named.
//
// A person's change is an event whose actor is that person, signed in
// ("user:<id>") or through their personal runner key, as the openv MCP
// server and scripts are ("worker:<org>:user:<id>"); the second is counted
// as through a runner key. An agent's change is the agent's, not the
// person's who started it.

import (
	"errors"
	"sort"
	"time"
)

// Milestones, in the order a person usually reaches them.
const (
	MilestoneSignedUp         = "signed_up"
	MilestoneJoinedProject    = "joined_project"
	MilestoneFirstRequirement = "first_requirement"
	MilestoneFirstHazard      = "first_hazard"
	MilestoneFirstTestCase    = "first_test_case"
	MilestoneFirstLink        = "first_link"
	MilestoneFirstTestResult  = "first_test_result"
	MilestoneFirstBaseline    = "first_baseline"
	MilestoneInvitedSomeone   = "invited_someone"
	// MilestoneReturned is the second day the person signed in.
	MilestoneReturned = "returned"
)

// Milestones lists the milestone keys in funnel order.
var Milestones = []string{
	MilestoneSignedUp, MilestoneJoinedProject, MilestoneFirstRequirement, MilestoneFirstHazard,
	MilestoneFirstTestCase, MilestoneFirstLink, MilestoneFirstTestResult, MilestoneFirstBaseline,
	MilestoneInvitedSomeone, MilestoneReturned,
}

// The artifact types the milestones name: the stored strings of
// artifacts.Type*, repeated so the package need not import artifacts.
const (
	typeRequirement = "requirement"
	typeHazard      = "hazard"
	typeTestCase    = "test-case"
)

// Kinds of change the view counts on their own. The repository names an
// event's kind from its type: artifact.created, link.created,
// testrun.recorded, baseline.captured, chatter.created and
// org.invitation_sent; every other type has no kind.
const (
	KindArtifactCreated = "artifact_created"
	KindLink            = "link"
	KindTestResult      = "test_result"
	KindBaseline        = "baseline"
	KindComment         = "comment"
	KindInvitation      = "invitation"
)

// Channels a person's change came through.
const (
	ChannelApp       = "app"
	ChannelRunnerKey = "runner_key"
)

// ErrUnknownPerson is answered for an account that does not exist.
var ErrUnknownPerson = errors.New("no such account")

// RecentDays is the window of a count's "lately" figure.
const RecentDays = 30

// EventTally is one aggregate of a person's events: those of one type, in
// one project, through one channel, and for artifact.created of one
// artifact type.
type EventTally struct {
	UserID       string
	ProjectID    string // "" for an event with no project
	OrgID        string // "" when neither the event nor its project names one
	EventType    string
	Kind         string // one of the Kind* constants, or ""
	ArtifactType string // KindArtifactCreated only
	Channel      string
	Count        int
	Recent       int // within the last RecentDays days
	First        time.Time
	Last         time.Time
}

// ProjectRole is a person's membership of a project.
type ProjectRole struct {
	UserID    string
	ProjectID string
	OrgID     string
	Role      string
	Since     time.Time
}

// SignInDays summarises the days a person signed in.
type SignInDays struct {
	Days   int
	Recent int        // within the last RecentDays days
	Second *time.Time // the second day, if there was one
}

// AdoptionRepository answers the adoption view's aggregates. Each method
// takes a user id to answer for that person only, or "" for everyone.
type AdoptionRepository interface {
	SignUps(userID string) (map[string]time.Time, error)
	EventTallies(userID string, recentSince time.Time) ([]EventTally, error)
	ProjectRoles(userID string) ([]ProjectRole, error)
	SignInDays(userID string, recentSince time.Time) (map[string]SignInDays, error)
}

// PersonAdoption is one person's row of the adoption view.
type PersonAdoption struct {
	ID       string `json:"id"`
	SignedUp string `json:"signed_up"`
	// Projects counts the projects the person belongs to or changed
	// something in; OwnedProjects those they own.
	Projects      int `json:"projects"`
	OwnedProjects int `json:"owned_projects"`
	Workspaces    int `json:"workspaces_active"`
	// Created counts the artifacts the person created, by artifact type.
	Created     map[string]int `json:"created"`
	Links       int            `json:"links"`
	TestResults int            `json:"test_results"`
	Baselines   int            `json:"baselines"`
	Comments    int            `json:"comments"`
	Invitations int            `json:"invitations"`
	// Changes counts every event the person made; ViaRunnerKey those made
	// through their personal runner key; Recent those of the last
	// RecentDays days.
	Changes      int `json:"changes"`
	ViaRunnerKey int `json:"via_runner_key"`
	Recent       int `json:"changes_recent"`
	ActiveDays   int `json:"active_days"`
	// Milestones maps each milestone reached to its day (YYYY-MM-DD).
	Milestones map[string]string `json:"milestones"`
}

// ActionCount is how often a person made one kind of change.
type ActionCount struct {
	EventType    string `json:"event_type"`
	Total        int    `json:"total"`
	Recent       int    `json:"recent"`
	ViaRunnerKey int    `json:"via_runner_key"`
	Last         string `json:"last"`
}

// ProjectActivity is a person's work in one project, which is numbered,
// never named.
type ProjectActivity struct {
	Number      int            `json:"number"`
	WorkspaceID string         `json:"workspace_id,omitempty"`
	Role        string         `json:"role,omitempty"`
	Created     map[string]int `json:"created"`
	Changes     int            `json:"changes"`
	First       string         `json:"first_change,omitempty"`
	Last        string         `json:"last_change,omitempty"`
}

// PersonDetail is GET /api/v1/admin/metrics/adoption/{id}.
type PersonDetail struct {
	PersonAdoption
	RecentDays     int               `json:"recent_days"`
	RecentActive   int               `json:"active_days_recent"`
	Actions        []ActionCount     `json:"actions"`
	ProjectsDetail []ProjectActivity `json:"projects_detail"`
}

// Adoption is GET /api/v1/admin/metrics/adoption.
type Adoption struct {
	GeneratedAt string           `json:"generated_at"`
	Milestones  []string         `json:"milestones"`
	RecentDays  int              `json:"recent_days"`
	People      []PersonAdoption `json:"people"`
}

// AdoptionService builds the adoption view.
type AdoptionService interface {
	Adoption() (*Adoption, error)
	Person(userID string) (*PersonDetail, error)
}

// DefaultAdoptionService implements AdoptionService.
type DefaultAdoptionService struct {
	repo AdoptionRepository
	now  func() time.Time
}

// NewDefaultAdoptionService creates the service.
func NewDefaultAdoptionService(repo AdoptionRepository) *DefaultAdoptionService {
	return &DefaultAdoptionService{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

// personData is everything read about the people answered for.
type personData struct {
	signUps map[string]time.Time
	tallies map[string][]EventTally
	roles   map[string][]ProjectRole
	days    map[string]SignInDays
}

func (s *DefaultAdoptionService) load(userID string) (*personData, error) {
	recentSince := day(s.now()).AddDate(0, 0, -(RecentDays - 1))
	signUps, err := s.repo.SignUps(userID)
	if err != nil {
		return nil, err
	}
	// One person's drill-down reads nothing more for an account that does
	// not exist.
	if _, ok := signUps[userID]; userID != "" && !ok {
		return nil, ErrUnknownPerson
	}
	tallies, err := s.repo.EventTallies(userID, recentSince)
	if err != nil {
		return nil, err
	}
	roles, err := s.repo.ProjectRoles(userID)
	if err != nil {
		return nil, err
	}
	days, err := s.repo.SignInDays(userID, recentSince)
	if err != nil {
		return nil, err
	}
	d := &personData{signUps: signUps, tallies: map[string][]EventTally{}, roles: map[string][]ProjectRole{}, days: days}
	for _, t := range tallies {
		d.tallies[t.UserID] = append(d.tallies[t.UserID], t)
	}
	for _, r := range roles {
		d.roles[r.UserID] = append(d.roles[r.UserID], r)
	}
	return d, nil
}

// Adoption implements AdoptionService.
func (s *DefaultAdoptionService) Adoption() (*Adoption, error) {
	d, err := s.load("")
	if err != nil {
		return nil, err
	}
	out := &Adoption{GeneratedAt: s.now().Format(time.RFC3339), Milestones: Milestones, RecentDays: RecentDays, People: []PersonAdoption{}}
	for id := range d.signUps {
		out.People = append(out.People, summarise(id, d))
	}
	sort.Slice(out.People, func(i, j int) bool {
		if out.People[i].SignedUp != out.People[j].SignedUp {
			return out.People[i].SignedUp > out.People[j].SignedUp
		}
		return out.People[i].ID < out.People[j].ID
	})
	return out, nil
}

// Person implements AdoptionService.
func (s *DefaultAdoptionService) Person(userID string) (*PersonDetail, error) {
	if userID == "" {
		return nil, ErrUnknownPerson
	}
	d, err := s.load(userID)
	if err != nil {
		return nil, err
	}
	out := &PersonDetail{
		PersonAdoption: summarise(userID, d),
		RecentDays:     RecentDays,
		RecentActive:   d.days[userID].Recent,
		Actions:        actions(d.tallies[userID]),
		ProjectsDetail: projectsOf(d.tallies[userID], d.roles[userID]),
	}
	return out, nil
}

func dateString(t time.Time) string { return day(t).Format("2006-01-02") }

// earliest keeps the earlier of a recorded day and t.
func earliest(m map[string]time.Time, key string, t time.Time) {
	if old, ok := m[key]; !ok || t.Before(old) {
		m[key] = t
	}
}

// summarise builds one person's row from what was read.
func summarise(id string, d *personData) PersonAdoption {
	p := PersonAdoption{ID: id, Created: map[string]int{}, Milestones: map[string]string{}}
	reached := map[string]time.Time{}
	if t, ok := d.signUps[id]; ok {
		p.SignedUp = dateString(t)
		reached[MilestoneSignedUp] = t
	}
	projects := map[string]bool{}
	workspaces := map[string]bool{}
	for _, r := range d.roles[id] {
		projects[r.ProjectID] = true
		if r.Role == "owner" {
			p.OwnedProjects++
		}
		earliest(reached, MilestoneJoinedProject, r.Since)
	}
	for _, t := range d.tallies[id] {
		p.Changes += t.Count
		p.Recent += t.Recent
		if t.Channel == ChannelRunnerKey {
			p.ViaRunnerKey += t.Count
		}
		if t.ProjectID != "" {
			projects[t.ProjectID] = true
			earliest(reached, MilestoneJoinedProject, t.First)
		}
		if t.OrgID != "" {
			workspaces[t.OrgID] = true
		}
		switch t.Kind {
		case KindArtifactCreated:
			key := t.ArtifactType
			if key == "" {
				key = "other"
			}
			p.Created[key] += t.Count
			switch t.ArtifactType {
			case typeRequirement:
				earliest(reached, MilestoneFirstRequirement, t.First)
			case typeHazard:
				earliest(reached, MilestoneFirstHazard, t.First)
			case typeTestCase:
				earliest(reached, MilestoneFirstTestCase, t.First)
			}
		case KindLink:
			p.Links += t.Count
			earliest(reached, MilestoneFirstLink, t.First)
		case KindTestResult:
			p.TestResults += t.Count
			earliest(reached, MilestoneFirstTestResult, t.First)
		case KindBaseline:
			p.Baselines += t.Count
			earliest(reached, MilestoneFirstBaseline, t.First)
		case KindComment:
			p.Comments += t.Count
		case KindInvitation:
			p.Invitations += t.Count
			earliest(reached, MilestoneInvitedSomeone, t.First)
		}
	}
	if days, ok := d.days[id]; ok {
		p.ActiveDays = days.Days
		if days.Second != nil {
			reached[MilestoneReturned] = *days.Second
		}
	}
	p.Projects = len(projects)
	p.Workspaces = len(workspaces)
	for k, t := range reached {
		p.Milestones[k] = dateString(t)
	}
	return p
}

// actions folds a person's tallies by event type, most frequent first.
func actions(tallies []EventTally) []ActionCount {
	by := map[string]*ActionCount{}
	last := map[string]time.Time{}
	for _, t := range tallies {
		a := by[t.EventType]
		if a == nil {
			a = &ActionCount{EventType: t.EventType}
			by[t.EventType] = a
		}
		a.Total += t.Count
		a.Recent += t.Recent
		if t.Channel == ChannelRunnerKey {
			a.ViaRunnerKey += t.Count
		}
		if t.Last.After(last[t.EventType]) {
			last[t.EventType] = t.Last
		}
	}
	out := make([]ActionCount, 0, len(by))
	for k, a := range by {
		a.Last = dateString(last[k])
		out = append(out, *a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].EventType < out[j].EventType
	})
	return out
}

// projectsOf answers a person's projects, numbered from 1 in the order the
// person first came to them; the project id itself is not answered, so the
// numbering cannot be joined back to a project.
func projectsOf(tallies []EventTally, roles []ProjectRole) []ProjectActivity {
	type acc struct {
		ProjectActivity
		start       time.Time
		first, last time.Time
	}
	by := map[string]*acc{}
	get := func(id, org string) *acc {
		a := by[id]
		if a == nil {
			a = &acc{ProjectActivity: ProjectActivity{Created: map[string]int{}}}
			by[id] = a
		}
		if a.WorkspaceID == "" {
			a.WorkspaceID = org
		}
		return a
	}
	for _, r := range roles {
		a := get(r.ProjectID, r.OrgID)
		a.Role = r.Role
		if a.start.IsZero() || r.Since.Before(a.start) {
			a.start = r.Since
		}
	}
	for _, t := range tallies {
		if t.ProjectID == "" {
			continue
		}
		a := get(t.ProjectID, t.OrgID)
		a.Changes += t.Count
		if t.Kind == KindArtifactCreated {
			key := t.ArtifactType
			if key == "" {
				key = "other"
			}
			a.Created[key] += t.Count
		}
		if a.first.IsZero() || t.First.Before(a.first) {
			a.first = t.First
		}
		if t.Last.After(a.last) {
			a.last = t.Last
		}
		if a.start.IsZero() || t.First.Before(a.start) {
			a.start = t.First
		}
	}
	list := make([]*acc, 0, len(by))
	ids := make(map[*acc]string, len(by))
	for id, a := range by {
		list = append(list, a)
		ids[a] = id
	}
	sort.Slice(list, func(i, j int) bool {
		if !list[i].start.Equal(list[j].start) {
			return list[i].start.Before(list[j].start)
		}
		return ids[list[i]] < ids[list[j]]
	})
	out := make([]ProjectActivity, 0, len(list))
	for i, a := range list {
		p := a.ProjectActivity
		p.Number = i + 1
		if !a.first.IsZero() {
			p.First = dateString(a.first)
			p.Last = dateString(a.last)
		}
		out = append(out, p)
	}
	return out
}
