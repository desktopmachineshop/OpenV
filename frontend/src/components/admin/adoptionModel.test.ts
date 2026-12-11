import { describe, expect, it } from 'vitest';
import type { AdminUser, AdoptionMilestone, PersonAdoption } from '../../api/client';
import { createdEntries, createdTotal, daysBetween, eventLabel, funnel, inCohort, joinAdoption, stepsReached, typeLabel } from './adoptionModel';

const MILESTONES: AdoptionMilestone[] = ['signed_up', 'joined_project', 'first_requirement', 'first_link', 'returned'];

const person = (id: string, signedUp: string, milestones: PersonAdoption['milestones'] = {}, created: Record<string, number> = {}): PersonAdoption => ({
  id,
  signed_up: signedUp,
  projects: 0,
  owned_projects: 0,
  workspaces_active: 0,
  created,
  links: 0,
  test_results: 0,
  baselines: 0,
  comments: 0,
  invitations: 0,
  changes: 0,
  via_runner_key: 0,
  changes_recent: 0,
  active_days: 0,
  milestones: { signed_up: signedUp, ...milestones },
});

const ann = person('ann', '2026-12-01', { joined_project: '2026-12-01', first_requirement: '2026-12-03', returned: '2026-12-02' }, { hazard: 2, requirement: 5, 'test-case': 0 });
const bob = person('bob', '2026-12-08', { joined_project: '2026-12-09', first_requirement: '2026-12-09' });
const cy = person('cy', '2026-10-01');
const now = new Date('2026-12-09T12:00:00Z');

describe('inCohort', () => {
  it('keeps those who signed up within the window, today included; 0 keeps everyone', () => {
    expect(inCohort([ann, bob, cy], 7, now).map((p) => p.id)).toEqual(['bob']);
    expect(inCohort([ann, bob, cy], 30, now).map((p) => p.id)).toEqual(['ann', 'bob']);
    expect(inCohort([ann, bob, cy], 0, now)).toHaveLength(3);
  });
});

describe('funnel', () => {
  it('counts who reached each step, their share, and the median days after signing up', () => {
    const steps = funnel([ann, bob, cy], MILESTONES);
    expect(steps.map((s) => [s.key, s.reached])).toEqual([
      ['signed_up', 3],
      ['joined_project', 2],
      ['first_requirement', 2],
      ['first_link', 0],
      ['returned', 1],
    ]);
    expect(steps[1].share).toBeCloseTo(2 / 3);
    expect(steps[0].medianDays).toBeNull();
    expect(steps[1].medianDays).toBe(1); // 0 and 1 day: rounded midpoint
    expect(steps[2].medianDays).toBe(2); // 2 and 1
    expect(steps[3].medianDays).toBeNull();
    expect(funnel([], MILESTONES)[0].share).toBe(0);
  });

  it('counts the steps after signing up a person reached', () => {
    expect(stepsReached(ann, MILESTONES)).toBe(3);
    expect(stepsReached(cy, MILESTONES)).toBe(0);
  });
});

describe('labels and counts', () => {
  it('orders created types as the catalog does and drops zeros', () => {
    expect(createdEntries({ hazard: 2, zzz: 1, requirement: 5, 'test-case': 0 })).toEqual([
      ['requirement', 5],
      ['hazard', 2],
      ['zzz', 1],
    ]);
    expect(createdTotal(ann.created)).toBe(7);
    expect(typeLabel('test-case')).toBe('Test Case');
    expect(typeLabel('new-kind')).toBe('new kind');
  });

  it('names kinds of change in words', () => {
    expect(eventLabel('artifact.created')).toBe('Artifact created');
    expect(eventLabel('org.invitation_sent')).toBe('Invitation sent');
    expect(eventLabel('plan.task_moved')).toBe('plan task moved');
  });

  it('measures whole days', () => {
    expect(daysBetween('2026-11-30', '2026-12-02')).toBe(2);
  });
});

describe('joinAdoption', () => {
  const users: AdminUser[] = [
    { id: 'ann', name: 'Ann Lee', email: 'ann@example.com', auth_provider: 'password', is_admin: false, created_at: '' },
    { id: 'bob', name: 'Bob', email: 'bob@corp.test', auth_provider: 'google', is_admin: false, created_at: '' },
  ];
  it('joins each person to their account and searches name and email', () => {
    expect(joinAdoption([ann, bob], users, '').map((r) => r.user?.name)).toEqual(['Ann Lee', 'Bob']);
    expect(joinAdoption([ann, bob], users, 'CORP').map((r) => r.person.id)).toEqual(['bob']);
    expect(joinAdoption([cy], users, '')[0].user).toBeUndefined();
  });
});
