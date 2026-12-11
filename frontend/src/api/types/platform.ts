// The types api/platform.ts sends and receives.
// The platform itself: the release a workspace runs and its notes, and
// the site administrator's views of workspaces and users. A declaration
// the F1 spec does not name joins this module (or its types module).
// Code outside src/api imports these from api/client, which re-exports
// this module (refactor plan F1, K12).

import type { Org } from './orgs';

// The running release as the API parsed it out of the notes it was built
// with: the version, its bullets grouped for a reader, and every earlier
// release for the What's new page. Uncached, so an open tab can notice a
// newer release behind the same URL.
/** One group of notes within a release: New features, Bug fixes, and so on. */
export interface ReleaseCategory {
  name: string;
  notes: string[];
}

/** One release, as the server parsed it out of the notes it was built with. */
export interface ReleaseEntry {
  version: string;
  date: string;
  notes: string[];
  categories: ReleaseCategory[];
  markdown: string;
  /** Set when the release is a stable release: the day it became one. */
  stable_since?: string;
}

/**
 * The newest stable release (docs/release-policy.md): one of the releases,
 * designated once it has soaked, with the notes of every release since the
 * previous stable one merged group by group.
 */
export interface StableRelease {
  version: string;
  since: string;
  previous: string;
  notes: string[];
  categories: ReleaseCategory[];
}

export interface ReleaseInfo {
  version: string;
  date: string;
  notes: string[];
  categories: ReleaseCategory[];
  markdown: string;
  /**
   * Every release, newest first. The server sends the parsed sections, not
   * the notes file: the file also carries what has not shipped yet, which is
   * nobody's business but a contributor's.
   */
  releases: ReleaseEntry[];
  /** The newest stable release; null until one is designated. */
  stable: StableRelease | null;
  /** Whether this is the shared service or a dedicated instance. */
  deployment: 'shared' | 'dedicated';
}

// --- Platform administration (REQ-154, REQ-155) -----------------------------

export interface AdminWorkspace extends Org {
  members: number;
}

export interface AdminUser {
  id: string;
  name: string;
  email: string;
  auth_provider: string;
  is_admin: boolean;
  created_at: string;
}

// GET /api/v1/admin/metrics/users: the platform admin's user dashboard.
export interface UserDashboardPoint {
  day: string;
  count: number;
}

export interface VisitorBreakdownRow {
  name: string;
  visitors: number;
  conversions: number;
}

// GET /api/v1/admin/metrics/visitors: the public site's visitors and their
// conversion to accounts (Go's usermetrics.VisitorDashboard).
export interface VisitorDashboard {
  generated_at: string;
  visitors_today: number;
  visitors_7d: number;
  visitors_30d: number;
  new_visitors_7d: number;
  new_visitors_30d: number;
  new_visitors_prev_30d: number;
  conversions_30d: number;
  conversion_rate_30d: number;
  conversions_prev_30d: number;
  conversion_rate_prev_30d: number;
  signups_30d: number;
  tracked_signups_30d: number;
  visitors: UserDashboardPoint[];
  new_visitors: UserDashboardPoint[];
  conversions: UserDashboardPoint[];
  landing_pages: VisitorBreakdownRow[];
  sources: VisitorBreakdownRow[];
  countries: VisitorBreakdownRow[];
}

// POST /api/v1/public/visits: one page load. The server keeps the path as
// a template, the referrer's site only and the visitor id in its own cookie.
export interface SiteVisit {
  path: string;
  referrer: string;
  utm_source: string;
}

export interface UserDashboard {
  generated_at: string;
  total_users: number;
  new_users_7d: number;
  new_users_30d: number;
  new_users_prev_30d: number;
  dau: number;
  wau: number;
  mau: number;
  stickiness: number;
  lost_users: number;
  newly_lost_30d: number;
  lost_after_days: number;
  signups: UserDashboardPoint[];
  active: UserDashboardPoint[];
  auth_providers: { name: string; count: number }[];
  countries: { country: string; users: number; active_30d: number }[];
  unknown_country: number;
  cohorts: { month: string; size: number; retained: number[] }[];
}

// GET /api/v1/admin/metrics/usage: how much each workspace and person uses
// OpenV, counts only (Go's usermetrics.Usage). Each series is one count per
// rolling week, oldest first, the last ending today.
export type UsageTrend = 'accelerating' | 'steady' | 'slowing' | 'new' | 'dormant' | 'idle';

export interface UsagePace {
  recent: number;
  previous: number;
  change: number;
  trend: UsageTrend;
}

export interface WorkspaceUsage {
  id: string;
  projects: number;
  requirements: number;
  test_cases: number;
  other_artifacts: number;
  links: number;
  test_runs: number;
  test_results: number;
  comments: number;
  members: number;
  active_members_30d: number;
  changes: number[];
  last_activity?: string;
  pace: UsagePace;
}

export interface UserUsage {
  id: string;
  workspaces: { workspace_id: string; role: string }[];
  changes: number[];
  active_days: number[];
  last_active?: string;
  pace: UsagePace;
}

export interface AdminUsage {
  generated_at: string;
  weeks: string[];
  pace_weeks: number;
  workspaces: WorkspaceUsage[];
  users: UserUsage[];
}

// GET /api/v1/admin/metrics/adoption: how each person has taken OpenV up,
// counts and dates only (Go's usermetrics.Adoption). `created` maps an
// artifact type to how many the person created; `milestones` maps each
// first step reached to its day (YYYY-MM-DD).
export type AdoptionMilestone =
  | 'signed_up'
  | 'joined_project'
  | 'first_requirement'
  | 'first_hazard'
  | 'first_test_case'
  | 'first_link'
  | 'first_test_result'
  | 'first_baseline'
  | 'invited_someone'
  | 'returned';

export interface PersonAdoption {
  id: string;
  signed_up: string;
  projects: number;
  owned_projects: number;
  workspaces_active: number;
  created: Record<string, number>;
  links: number;
  test_results: number;
  baselines: number;
  comments: number;
  invitations: number;
  changes: number;
  via_runner_key: number;
  changes_recent: number;
  active_days: number;
  milestones: Partial<Record<AdoptionMilestone, string>>;
}

export interface AdminAdoption {
  generated_at: string;
  milestones: AdoptionMilestone[];
  recent_days: number;
  people: PersonAdoption[];
}

// GET /api/v1/admin/metrics/adoption/{id}: one person's drill-down. Their
// projects are numbered, never named.
export interface AdoptionAction {
  event_type: string;
  total: number;
  recent: number;
  via_runner_key: number;
  last: string;
}

export interface AdoptionProject {
  number: number;
  workspace_id?: string;
  role?: string;
  created: Record<string, number>;
  changes: number;
  first_change?: string;
  last_change?: string;
}

export interface PersonAdoptionDetail extends PersonAdoption {
  recent_days: number;
  active_days_recent: number;
  actions: AdoptionAction[];
  projects_detail: AdoptionProject[];
}
