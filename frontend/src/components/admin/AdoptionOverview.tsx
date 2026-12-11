import React, { useEffect, useMemo, useState } from 'react';
import { adminAPI, type AdminAdoption, type AdminUser, type AdminWorkspace } from '../../api/client';
import { apiErrorMessage } from '../../api/errors';
import { AdoptionFunnel } from './AdoptionFunnel';
import { PersonAdoptionPanel } from './PersonAdoptionPanel';
import { COHORTS, createdEntries, createdTotal, funnel, inCohort, joinAdoption, stepsReached, typeLabel } from './adoptionModel';
import { Stat, percent, td, th } from './dashboardParts';

// AdoptionOverview is the Platform admin page's adoption view
// (FeatureAdminAdoption): how people take OpenV up once they sign up. A
// cohort chosen by sign-up date, how many of it reached each first step and
// how soon, and a row per person with what they created by type, in how
// many projects, and through which channel; Details opens one person's
// drill-down. Counts and dates only: never what an artifact says or what a
// project is called.

interface Props {
  compact: boolean;
  users: AdminUser[] | null;
  workspaces: AdminWorkspace[] | null;
  /** Bumped by the page after a change, so the counts are read again. */
  reload: number;
}

const muted: React.CSSProperties = { color: 'var(--text-muted)', fontSize: 12 };
const control: React.CSSProperties = { padding: '5px 8px', fontSize: 13, width: 'auto', minWidth: 130 };

export const AdoptionOverview: React.FC<Props> = ({ compact, users, workspaces, reload }) => {
  const [adoption, setAdoption] = useState<AdminAdoption | null>(null);
  const [error, setError] = useState('');
  const [cohortDays, setCohortDays] = useState(30);
  const [search, setSearch] = useState('');
  const [selected, setSelected] = useState<string | null>(null);

  useEffect(() => {
    if (!reload) return;
    adminAPI
      .adoption()
      .then((r) => setAdoption(r.data))
      .catch((err) => setError(apiErrorMessage(err, 'Could not load adoption')));
  }, [reload]);

  const cohort = useMemo(() => (adoption ? inCohort(adoption.people, cohortDays) : []), [adoption, cohortDays]);
  const steps = useMemo(() => (adoption ? funnel(cohort, adoption.milestones) : []), [adoption, cohort]);
  const rows = useMemo(() => joinAdoption(cohort, users ?? [], search), [cohort, users, search]);
  const reachedOf = (key: string) => steps.find((s) => s.key === key);
  const selectedUser = users?.find((u) => u.id === selected);

  return (
    <section className="card" id="adoption" style={{ padding: compact ? 14 : 20, marginBottom: 16 }}>
      <h2 style={{ margin: '0 0 6px', fontSize: 18 }}>Adoption</h2>
      <p style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 0 }}>
        How people take OpenV up after they sign up: which first steps they reach and how soon, and what they create.
        Counts and dates only, never what an artifact says or what a project is called. A change through a person's own
        runner key (the MCP server, scripts) counts as theirs; an agent's change does not.
      </p>
      {error ? (
        <div style={{ color: 'var(--danger-text)', fontSize: 13 }}>{error}</div>
      ) : !adoption || !users ? (
        <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>Loading…</div>
      ) : (
        <>
          <div role="search" style={{ display: 'flex', flexWrap: 'wrap', gap: 8, alignItems: 'center', marginBottom: 12 }}>
            <select aria-label="Sign-up window" value={cohortDays} style={control} onChange={(e) => setCohortDays(Number(e.target.value))}>
              {COHORTS.map((c) => (
                <option key={c.days} value={c.days}>
                  {c.label}
                </option>
              ))}
            </select>
            <input type="search" aria-label="Search adoption by person" placeholder="Name or email" value={search}
              onChange={(e) => setSearch(e.target.value)} style={{ ...control, flex: '1 1 160px' }} />
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: compact ? '1fr 1fr' : 'repeat(4, 1fr)', gap: 10, marginBottom: 14 }}>
            <Stat label="People" value={cohort.length} />
            <Stat label="Started on a project" value={percent(reachedOf('joined_project')?.share ?? 0)} />
            <Stat label="Wrote a requirement" value={percent(reachedOf('first_requirement')?.share ?? 0)} />
            <Stat label="Came back another day" value={percent(reachedOf('returned')?.share ?? 0)} />
          </div>
          {cohort.length > 0 && <AdoptionFunnel steps={steps} cohort={cohort.length} />}
          {selected && (
            <PersonAdoptionPanel key={selected} userId={selected} user={selectedUser} workspaces={workspaces ?? []}
              milestones={adoption.milestones} onClose={() => setSelected(null)} />
          )}
          <div className="table-scroll" style={{ marginTop: 14 }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={th}>Person</th>
                  <th style={{ ...th, width: 96 }}>Signed up</th>
                  <th style={{ ...th, width: 70, textAlign: 'right' }}>Projects</th>
                  <th style={th}>Created</th>
                  <th style={{ ...th, width: 60, textAlign: 'right' }}>Links</th>
                  <th style={{ ...th, width: 80, textAlign: 'right' }} title="Changes in the last 30 days, and the share made through a runner key">
                    Changes
                  </th>
                  <th style={{ ...th, width: 70, textAlign: 'right' }}>Steps</th>
                  <th style={{ ...th, width: 80 }} />
                </tr>
              </thead>
              <tbody>
                {rows.map(({ person: p, user }) => (
                  <tr key={p.id} aria-selected={selected === p.id}>
                    <td style={td}>
                      <div>{user?.name || '—'}</div>
                      <div style={muted}>{user?.email ?? p.id}</div>
                    </td>
                    <td style={{ ...td, ...muted }}>{p.signed_up}</td>
                    <td style={{ ...td, textAlign: 'right' }} title={`${p.owned_projects} owned`}>
                      {p.projects}
                    </td>
                    <td style={{ ...td, fontSize: 12 }}>
                      {createdTotal(p.created) === 0 ? (
                        <span style={muted}>nothing yet</span>
                      ) : (
                        createdEntries(p.created).map(([type, n]) => (
                          <span key={type} style={{ marginRight: 8, whiteSpace: 'nowrap' }}>
                            {n} <span style={muted}>{typeLabel(type)}</span>
                          </span>
                        ))
                      )}
                    </td>
                    <td style={{ ...td, textAlign: 'right' }}>{p.links}</td>
                    <td style={{ ...td, textAlign: 'right' }}>
                      {p.changes_recent}
                      {p.via_runner_key > 0 && <div style={muted}>{percent(p.via_runner_key / Math.max(1, p.changes))} by key</div>}
                    </td>
                    <td style={{ ...td, textAlign: 'right' }}>
                      {stepsReached(p, adoption.milestones)}/{adoption.milestones.length - 1}
                    </td>
                    <td style={td}>
                      <button type="button" style={{ ...control, minWidth: 0, cursor: 'pointer' }} aria-expanded={selected === p.id}
                        onClick={() => setSelected(selected === p.id ? null : p.id)}>
                        {selected === p.id ? 'Close' : 'Details'}
                      </button>
                    </td>
                  </tr>
                ))}
                {rows.length === 0 && (
                  <tr>
                    <td style={td} colSpan={8}>
                      Nobody signed up in this window.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </>
      )}
    </section>
  );
};
