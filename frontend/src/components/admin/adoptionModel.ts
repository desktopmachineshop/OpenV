import type { AdminUser, AdoptionMilestone, PersonAdoption } from '../../api/client';
import { ARTIFACT_TYPE_CATALOG } from '../../generated/contract';
import { EVENT_TYPE_LABELS, humanWord } from '../activityEvents';

// The adoption view's model: who signed up in a window, how far each got
// through the first steps and how soon, and the words the view uses for
// milestones, artifact types and kinds of change. Pure, so it is tested
// without a page.

export const MILESTONE_LABELS: Record<AdoptionMilestone, string> = {
  signed_up: 'Signed up',
  joined_project: 'Joined or started a project',
  first_requirement: 'Wrote a requirement',
  first_hazard: 'Recorded a hazard',
  first_test_case: 'Wrote a test case',
  first_link: 'Made a trace link',
  first_test_result: 'Recorded a test result',
  first_baseline: 'Captured a baseline',
  invited_someone: 'Invited someone',
  returned: 'Came back another day',
};

/** The sign-up windows the view offers; 0 is everyone. */
export const COHORTS: { days: number; label: string }[] = [
  { days: 7, label: 'Signed up in the last 7 days' },
  { days: 30, label: 'Signed up in the last 30 days' },
  { days: 90, label: 'Signed up in the last 90 days' },
  { days: 0, label: 'Everyone' },
];

const DAY = 86400000;
const utcDay = (d: string) => Date.parse(`${d}T00:00:00Z`);
const todayUTC = (now: Date) => Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate());

/** Whole days from one YYYY-MM-DD to another. */
export const daysBetween = (from: string, to: string): number => Math.round((utcDay(to) - utcDay(from)) / DAY);

/** The people who signed up in the last `days` days, today included; everyone for 0. */
export const inCohort = (people: PersonAdoption[], days: number, now: Date = new Date()): PersonAdoption[] => {
  if (!days) return people;
  const from = todayUTC(now) - (days - 1) * DAY;
  return people.filter((p) => p.signed_up && utcDay(p.signed_up) >= from);
};

export interface FunnelStep {
  key: AdoptionMilestone;
  label: string;
  reached: number;
  share: number;
  /** Median whole days from sign-up to the step, among those who reached it. */
  medianDays: number | null;
}

const median = (xs: number[]): number | null => {
  if (!xs.length) return null;
  const s = [...xs].sort((a, b) => a - b);
  const m = Math.floor(s.length / 2);
  return s.length % 2 ? s[m] : Math.round((s[m - 1] + s[m]) / 2);
};

/** How many of the people reached each milestone, and how soon after signing up. */
export const funnel = (people: PersonAdoption[], milestones: AdoptionMilestone[]): FunnelStep[] =>
  milestones.map((key) => {
    const days: number[] = [];
    for (const p of people) {
      const at = p.milestones[key];
      if (at && p.signed_up) days.push(Math.max(0, daysBetween(p.signed_up, at)));
    }
    return {
      key,
      label: MILESTONE_LABELS[key] ?? humanWord(key),
      reached: days.length,
      share: people.length ? days.length / people.length : 0,
      medianDays: key === 'signed_up' ? null : median(days),
    };
  });

/** How many of the milestones after signing up a person has reached. */
export const stepsReached = (p: PersonAdoption, milestones: AdoptionMilestone[]): number =>
  milestones.filter((m) => m !== 'signed_up' && p.milestones[m]).length;

const TYPE_LABELS: Record<string, string> = Object.fromEntries(ARTIFACT_TYPE_CATALOG.map((t) => [t.value, t.label]));
const TYPE_ORDER: string[] = ARTIFACT_TYPE_CATALOG.map((t) => t.value);

export const typeLabel = (type: string): string => TYPE_LABELS[type] ?? humanWord(type);

/** A `created` map as [type, count] pairs in the catalog's order, unknown types last. */
export const createdEntries = (created: Record<string, number>): [string, number][] =>
  Object.entries(created)
    .filter(([, n]) => n > 0)
    .sort(([a], [b]) => {
      const ia = TYPE_ORDER.indexOf(a);
      const ib = TYPE_ORDER.indexOf(b);
      return (ia < 0 ? 99 : ia) - (ib < 0 ? 99 : ib) || a.localeCompare(b);
    });

export const createdTotal = (created: Record<string, number>): number =>
  Object.values(created).reduce((a, b) => a + b, 0);

const MORE_EVENT_LABELS: Record<string, string> = {
  'org.invitation_sent': 'Invitation sent',
  'org.invitation_accepted': 'Invitation accepted',
  'org.member_added': 'Workspace member added',
  'org.member_removed': 'Workspace member removed',
  'org.member_role_changed': 'Workspace role changed',
  'org.team_member_added': 'Added to a people team',
  'org.team_member_removed': 'Removed from a people team',
};

export const eventLabel = (type: string): string => EVENT_TYPE_LABELS[type] ?? MORE_EVENT_LABELS[type] ?? humanWord(type.replace('.', ' '));

export interface AdoptionRow {
  person: PersonAdoption;
  user?: AdminUser;
}

/** Each person with their account, narrowed by a name or email search. */
export const joinAdoption = (people: PersonAdoption[], users: AdminUser[], search: string): AdoptionRow[] => {
  const byId = new Map(users.map((u) => [u.id, u]));
  const q = search.trim().toLowerCase();
  return people
    .map((person) => ({ person, user: byId.get(person.id) }))
    .filter((r) => !q || `${r.user?.name ?? ''} ${r.user?.email ?? ''}`.toLowerCase().includes(q));
};
