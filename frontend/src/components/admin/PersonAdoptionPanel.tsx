import React, { useEffect, useState } from 'react';
import { adminAPI, type AdminUser, type AdminWorkspace, type AdoptionMilestone, type PersonAdoptionDetail } from '../../api/client';
import { apiErrorMessage } from '../../api/errors';
import { MILESTONE_LABELS, createdEntries, daysBetween, eventLabel, typeLabel } from './adoptionModel';
import { Stat, td, th } from './dashboardParts';

// One person's adoption drill-down: their first steps on a timeline of days
// after signing up, what they created by type, their changes by kind and
// channel, and their projects, numbered by when they came to each and never
// named.

interface Props {
  userId: string;
  user?: AdminUser;
  workspaces: AdminWorkspace[];
  milestones: AdoptionMilestone[];
  onClose: () => void;
}

const muted: React.CSSProperties = { color: 'var(--text-muted)', fontSize: 12 };
const h3: React.CSSProperties = { fontSize: 14, margin: '14px 0 6px' };

const after = (from: string, to?: string) => {
  if (!to) return null;
  const d = daysBetween(from, to);
  return d <= 0 ? 'day 0' : `day ${d}`;
};

const Created: React.FC<{ created: Record<string, number> }> = ({ created }) => {
  const entries = createdEntries(created);
  if (!entries.length) return <span style={muted}>nothing</span>;
  return (
    <>
      {entries.map(([type, n]) => (
        <span key={type} style={{ marginRight: 8, whiteSpace: 'nowrap' }}>
          {n} <span style={muted}>{typeLabel(type)}</span>
        </span>
      ))}
    </>
  );
};

export const PersonAdoptionPanel: React.FC<Props> = ({ userId, user, workspaces, milestones, onClose }) => {
  const [detail, setDetail] = useState<PersonAdoptionDetail | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    adminAPI
      .personAdoption(userId)
      .then((r) => setDetail(r.data))
      .catch((err) => setError(apiErrorMessage(err, 'Could not load this person')));
  }, [userId]);

  const workspaceName = (id?: string) => (id ? (workspaces.find((w) => w.id === id)?.name ?? 'another workspace') : '—');
  const name = user?.name || user?.email || userId;

  return (
    <div className="card" role="region" aria-label={`Adoption of ${name}`} style={{ padding: 14, marginTop: 14, borderColor: 'var(--accent)' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
        <h3 style={{ margin: 0, fontSize: 16, flex: '1 1 auto' }}>
          {name} {user?.email && user.name && <span style={muted}>{user.email}</span>}
        </h3>
        <button type="button" onClick={onClose} style={{ width: 'auto', padding: '4px 10px', fontSize: 13, cursor: 'pointer' }}>
          Close
        </button>
      </div>
      {error ? (
        <div style={{ color: 'var(--danger-text)', fontSize: 13 }}>{error}</div>
      ) : !detail ? (
        <div style={muted}>Loading…</div>
      ) : (
        <>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(130px, 1fr))', gap: 8, marginTop: 10 }}>
            <Stat label="Signed up" value={detail.signed_up} />
            <Stat label="Days signed in" value={detail.active_days} hint={`${detail.active_days_recent} in the last ${detail.recent_days}`} />
            <Stat label="Projects" value={detail.projects} hint={`${detail.owned_projects} owned`} />
            <Stat label="Changes" value={detail.changes} hint={`${detail.changes_recent} in the last ${detail.recent_days}`} />
            <Stat label="By runner key" value={detail.via_runner_key} hint="MCP server and scripts" />
          </div>

          <h4 style={h3}>First steps</h4>
          <ol style={{ margin: 0, paddingLeft: 18, fontSize: 13 }}>
            {milestones.map((m) => {
              const at = detail.milestones[m];
              return (
                <li key={m} style={{ color: at ? 'var(--text)' : 'var(--text-muted)' }}>
                  {MILESTONE_LABELS[m] ?? m}: {at ? <>{at} <span style={muted}>({after(detail.signed_up, at)})</span></> : 'not yet'}
                </li>
              );
            })}
          </ol>

          <h4 style={h3}>Created</h4>
          <div style={{ fontSize: 13 }}>
            <Created created={detail.created} />
            <span style={muted}>
              {' '}· {detail.links} links · {detail.test_results} test results · {detail.baselines} baselines · {detail.comments} comments ·{' '}
              {detail.invitations} invitations
            </span>
          </div>

          <h4 style={h3}>Changes by kind</h4>
          <div className="table-scroll">
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={th}>Kind</th>
                  <th style={{ ...th, textAlign: 'right' }}>All time</th>
                  <th style={{ ...th, textAlign: 'right' }}>Last {detail.recent_days} days</th>
                  <th style={{ ...th, textAlign: 'right' }}>By runner key</th>
                  <th style={th}>Last</th>
                </tr>
              </thead>
              <tbody>
                {detail.actions.map((a) => (
                  <tr key={a.event_type}>
                    <td style={td}>{eventLabel(a.event_type)}</td>
                    <td style={{ ...td, textAlign: 'right' }}>{a.total}</td>
                    <td style={{ ...td, textAlign: 'right' }}>{a.recent}</td>
                    <td style={{ ...td, textAlign: 'right' }}>{a.via_runner_key}</td>
                    <td style={{ ...td, ...muted }}>{a.last}</td>
                  </tr>
                ))}
                {detail.actions.length === 0 && (
                  <tr>
                    <td style={td} colSpan={5}>
                      No changes yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <h4 style={h3}>Projects</h4>
          <div className="table-scroll">
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={th}>Project</th>
                  <th style={th}>Workspace</th>
                  <th style={th}>Role</th>
                  <th style={th}>Created</th>
                  <th style={{ ...th, textAlign: 'right' }}>Changes</th>
                  <th style={th}>Active</th>
                </tr>
              </thead>
              <tbody>
                {detail.projects_detail.map((p) => (
                  <tr key={p.number}>
                    <td style={td}>Project {p.number}</td>
                    <td style={td}>{workspaceName(p.workspace_id)}</td>
                    <td style={{ ...td, ...muted }}>{p.role || 'not a member'}</td>
                    <td style={{ ...td, fontSize: 12 }}>
                      <Created created={p.created} />
                    </td>
                    <td style={{ ...td, textAlign: 'right' }}>{p.changes}</td>
                    <td style={{ ...td, ...muted }}>{p.first_change ? `${p.first_change} – ${p.last_change}` : 'no changes'}</td>
                  </tr>
                ))}
                {detail.projects_detail.length === 0 && (
                  <tr>
                    <td style={td} colSpan={6}>
                      In no project yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
};
