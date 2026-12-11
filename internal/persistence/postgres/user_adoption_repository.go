package postgres

import (
	"database/sql"
	"time"

	"github.com/openv/requirements-platform/internal/domain/usermetrics"
)

// The adoption view's aggregates (usermetrics.AdoptionRepository). Like the
// usage view's, every query answers ids, counts, dates and the product's
// own vocabulary: an event's type and, for artifact.created, the one
// payload key artifact_type. No title, body, reference or project name
// leaves here, and no other payload key is read.
//
// A person's events are those whose actor is "user:<id>" (signed in) or
// "worker:<org>:user:<id>" (their personal runner key). Each method takes a
// user id, or "" for everyone.

// adoptionTalliesSQL folds a person's events by project, type, artifact
// type and channel, with the kind usermetrics counts it as. $1 is the start of the recent window, $2 the user id
// or ”.
const adoptionTalliesSQL = `
	WITH e AS (
		SELECT CASE WHEN e.actor LIKE 'user:%' THEN substr(e.actor, 6)
				ELSE split_part(e.actor, ':user:', 2) END AS uid,
			CASE WHEN e.actor LIKE 'user:%' THEN 'app' ELSE 'runner_key' END AS channel,
			e.project_id, COALESCE(e.org_id, p.org_id) AS org_id, e.event_type,
			CASE e.event_type
				WHEN 'artifact.created' THEN 'artifact_created'
				WHEN 'link.created' THEN 'link'
				WHEN 'testrun.recorded' THEN 'test_result'
				WHEN 'baseline.captured' THEN 'baseline'
				WHEN 'chatter.created' THEN 'comment'
				WHEN 'org.invitation_sent' THEN 'invitation'
				ELSE '' END AS kind,
			CASE WHEN e.event_type = 'artifact.created' THEN COALESCE(e.payload->>'artifact_type', '') ELSE '' END AS artifact_type,
			e.created_at
		FROM domain_events e LEFT JOIN projects p ON p.id = e.project_id
		WHERE e.actor LIKE 'user:%' OR e.actor LIKE 'worker:%:user:%')
	SELECT uid, COALESCE(project_id::text, ''), COALESCE(org_id::text, ''), event_type, kind, artifact_type, channel,
		COUNT(*), COUNT(*) FILTER (WHERE created_at >= $1::date), MIN(created_at), MAX(created_at)
	FROM e
	WHERE uid <> '' AND ($2 = '' OR uid = $2)
	GROUP BY 1, 2, 3, 4, 5, 6, 7`

// EventTallies answers each person's events folded for the adoption view.
func (r *UserMetricsRepository) EventTallies(userID string, recentSince time.Time) ([]usermetrics.EventTally, error) {
	rows, err := r.db.Query(adoptionTalliesSQL, dateOnly(recentSince), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []usermetrics.EventTally{}
	for rows.Next() {
		var t usermetrics.EventTally
		if err := rows.Scan(&t.UserID, &t.ProjectID, &t.OrgID, &t.EventType, &t.Kind, &t.ArtifactType, &t.Channel,
			&t.Count, &t.Recent, &t.First, &t.Last); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// SignUps answers each account's creation time; for an id that is not a
// UUID, none, as no account has it.
func (r *UserMetricsRepository) SignUps(userID string) (map[string]time.Time, error) {
	if userID != "" && !isUUID(userID) {
		return map[string]time.Time{}, nil
	}
	return scanLatest(r.db.Query(`SELECT id::text, created_at FROM users WHERE $1 = '' OR id::text = $1`, userID))
}

// ProjectRoles answers each person's project memberships.
func (r *UserMetricsRepository) ProjectRoles(userID string) ([]usermetrics.ProjectRole, error) {
	rows, err := r.db.Query(`
		SELECT m.user_id::text, m.project_id::text, COALESCE(p.org_id::text, ''), m.role, m.created_at
		FROM project_members m JOIN projects p ON p.id = m.project_id
		WHERE $1 = '' OR m.user_id::text = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []usermetrics.ProjectRole{}
	for rows.Next() {
		var p usermetrics.ProjectRole
		if err := rows.Scan(&p.UserID, &p.ProjectID, &p.OrgID, &p.Role, &p.Since); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SignInDays answers how many days each person signed in, how many of them
// since recentSince, and their second day.
func (r *UserMetricsRepository) SignInDays(userID string, recentSince time.Time) (map[string]usermetrics.SignInDays, error) {
	rows, err := r.db.Query(`
		WITH d AS (
			SELECT user_id, day, row_number() OVER (PARTITION BY user_id ORDER BY day) AS n
			FROM user_activity_days WHERE $2 = '' OR user_id::text = $2)
		SELECT user_id::text, COUNT(*), COUNT(*) FILTER (WHERE day >= $1::date), MIN(day) FILTER (WHERE n = 2)
		FROM d GROUP BY 1
	`, dateOnly(recentSince), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]usermetrics.SignInDays{}
	for rows.Next() {
		var id string
		var s usermetrics.SignInDays
		var second sql.NullTime
		if err := rows.Scan(&id, &s.Days, &s.Recent, &second); err != nil {
			return nil, err
		}
		if second.Valid {
			t := second.Time
			s.Second = &t
		}
		out[id] = s
	}
	return out, rows.Err()
}
