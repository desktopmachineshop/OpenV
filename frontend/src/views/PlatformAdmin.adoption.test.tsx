import React, { act } from 'react';
import { createRoot, Root } from 'react-dom/client';
import { mockApi } from '../test/mockApi';
import { PlatformAdmin } from './PlatformAdmin';
import { useAppStore } from '../state/store';

// The adoption view (FeatureAdminAdoption): a sign-up cohort, how many of
// it reached each first step and how soon, a row per person with what they
// created by type, and one person's drill-down with their projects
// numbered, never named.

vi.mock('react-router-dom', () => ({
  Navigate: ({ to }: any) => require('react').createElement('div', { 'data-navigate': String(to) }),
}));
vi.mock('../components/Navbar', () => ({ Navbar: () => null }));
vi.mock('../components/admin/UserDashboard', () => ({ UserDashboard: () => null }));
vi.mock('../hooks/useViewport', () => ({ useViewport: () => ({ isCompact: false }) }));
vi.mock('../hooks/useFeature', () => ({ useFeature: (key: string) => key === 'admin-adoption' }));
vi.mock('../components/ui', () => ({
  ErrorBanner: ({ message }: any) => (message ? <div role="alert">{message}</div> : null),
  useConfirm: () => () => Promise.resolve(true),
}));

const today = new Date().toISOString().slice(0, 10);
const longAgo = '2025-01-01';
const milestones = ['signed_up', 'joined_project', 'first_requirement', 'first_hazard', 'first_test_case', 'first_link', 'first_test_result', 'first_baseline', 'invited_someone', 'returned'];
const blank = { projects: 0, owned_projects: 0, workspaces_active: 0, created: {}, links: 0, test_results: 0, baselines: 0, comments: 0, invitations: 0,
  changes: 0, via_runner_key: 0, changes_recent: 0, active_days: 1 };
const asked: string[] = [];

vi.mock('../api/client', async (orig) =>
  mockApi(await orig(), {
    adminAPI: {
      workspaces: () =>
        Promise.resolve({ data: [{ id: 'w-acme', name: 'Acme', slug: 'acme', plan: 'enterprise', type: 'company', members: 2, created_at: '2026-01-01T00:00:00Z' }] }),
      users: () =>
        Promise.resolve({
          data: [
            { id: 'root', name: 'Root', email: 'root@example.com', auth_provider: 'password', is_admin: true, created_at: '' },
            { id: 'dave', name: 'Dave', email: 'dave@example.com', auth_provider: 'password', is_admin: false, created_at: '' },
          ],
        }),
      adoption: () =>
        Promise.resolve({
          data: {
            generated_at: '',
            milestones,
            recent_days: 30,
            people: [
              { ...blank, id: 'dave', signed_up: today, projects: 2, owned_projects: 1, created: { requirement: 12, hazard: 3 }, links: 9,
                changes: 40, via_runner_key: 10, changes_recent: 40,
                milestones: { signed_up: today, joined_project: today, first_requirement: today, first_hazard: today } },
              { ...blank, id: 'root', signed_up: longAgo, milestones: { signed_up: longAgo } },
            ],
          },
        }),
      personAdoption: (id: string) => {
        asked.push(id);
        return Promise.resolve({
          data: {
            ...blank, id, signed_up: today, projects: 2, owned_projects: 1, created: { requirement: 12, hazard: 3 }, links: 9,
            changes: 40, via_runner_key: 10, changes_recent: 40, recent_days: 30, active_days_recent: 1,
            milestones: { signed_up: today, joined_project: today, first_requirement: today, first_hazard: today },
            actions: [{ event_type: 'artifact.created', total: 15, recent: 15, via_runner_key: 10, last: today }],
            projects_detail: [
              { number: 1, workspace_id: 'w-acme', role: 'owner', created: { requirement: 12 }, changes: 30, first_change: today, last_change: today },
              { number: 2, workspace_id: 'w-other', created: { hazard: 3 }, changes: 10, first_change: today, last_change: today },
            ],
          },
        });
      },
    },
  })
);

(globalThis as any).IS_REACT_ACT_ENVIRONMENT = true;

let container: HTMLDivElement;
let root: Root;

beforeEach(() => {
  useAppStore.setState({ currentUser: { id: 'root', email: 'root@example.com', is_admin: true } as any });
  container = document.createElement('div');
  document.body.appendChild(container);
  act(() => {
    root = createRoot(container);
  });
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  useAppStore.setState({ currentUser: null });
});

const flush = async () => {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
};

const click = async (el: Element | null) => {
  await act(async () => {
    (el as HTMLElement).click();
  });
  await flush();
};

describe('PlatformAdmin adoption view', () => {
  it('shows the cohort funnel and a person, and opens their drill-down with projects numbered', async () => {
    await act(async () => {
      root.render(<PlatformAdmin />);
    });
    await flush();
    const section = container.querySelector('#adoption')!;
    expect(section).not.toBeNull();
    // The last 30 days by default: Dave signed up today, Root long ago.
    const rows = Array.from(section.querySelectorAll(':scope > .table-scroll tbody tr'));
    expect(rows).toHaveLength(1);
    expect(rows[0].textContent).toContain('dave@example.com');
    expect(rows[0].textContent).toContain('12 Requirement');
    expect(rows[0].textContent).toContain('3 Hazard');
    expect(rows[0].textContent).toContain('25% by key');
    expect(rows[0].textContent).toContain('3/9');
    const meter = section.querySelector('[role="meter"][aria-label="Recorded a hazard"]')!;
    expect(meter.getAttribute('aria-valuenow')).toBe('1');

    await act(async () => {
      const select = section.querySelector('select[aria-label="Sign-up window"]') as HTMLSelectElement;
      select.value = '0';
      select.dispatchEvent(new Event('change', { bubbles: true }));
    });
    expect(section.querySelectorAll(':scope > .table-scroll tbody tr')).toHaveLength(2);

    await click(rows[0].querySelector('button[aria-expanded="false"]'));
    expect(asked).toEqual(['dave']);
    const panel = section.querySelector('[role="region"][aria-label="Adoption of Dave"]')!;
    expect(panel.textContent).toContain('Artifact created');
    expect(panel.textContent).toContain('Project 1');
    expect(panel.textContent).toContain('Acme');
    expect(panel.textContent).toContain('another workspace');
    expect(panel.textContent).toContain('Captured a baseline: not yet');
  });
});
