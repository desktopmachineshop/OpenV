import React from 'react';
import type { FunnelStep } from './adoptionModel';

// The adoption view's funnel: one bar per first step, its length the share
// of the cohort who reached it, with the count and the median days after
// signing up beside it.

const days = (n: number | null) => (n === null ? '' : n === 0 ? 'same day' : n === 1 ? '1 day' : `${n} days`);

export const AdoptionFunnel: React.FC<{ steps: FunnelStep[]; cohort: number }> = ({ steps, cohort }) => (
  <table aria-label="First steps reached" style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
    <thead>
      <tr style={{ fontSize: 12, color: 'var(--text-muted)', textAlign: 'left' }}>
        <th style={{ fontWeight: 600, padding: '4px 8px 4px 0' }}>Step</th>
        <th style={{ fontWeight: 600, padding: 4, width: '45%' }}>Reached</th>
        <th style={{ fontWeight: 600, padding: 4, textAlign: 'right' }}>People</th>
        <th style={{ fontWeight: 600, padding: '4px 0 4px 8px', textAlign: 'right' }} title="Median time from signing up, among those who reached the step">
          Median time
        </th>
      </tr>
    </thead>
    <tbody>
      {steps.map((s) => (
        <tr key={s.key}>
          <td style={{ padding: '4px 8px 4px 0', whiteSpace: 'nowrap' }}>{s.label}</td>
          <td style={{ padding: 4 }}>
            <div
              role="meter"
              aria-label={s.label}
              aria-valuemin={0}
              aria-valuemax={cohort}
              aria-valuenow={s.reached}
              title={`${s.reached} of ${cohort}`}
              style={{ height: 14, background: 'var(--border-soft)', borderRadius: 3, overflow: 'hidden' }}
            >
              <div style={{ width: `${Math.round(s.share * 100)}%`, height: '100%', background: 'var(--accent)' }} />
            </div>
          </td>
          <td style={{ padding: 4, textAlign: 'right', fontVariantNumeric: 'tabular-nums', whiteSpace: 'nowrap' }}>
            {s.reached} <span style={{ color: 'var(--text-muted)' }}>({Math.round(s.share * 100)}%)</span>
          </td>
          <td style={{ padding: '4px 0 4px 8px', textAlign: 'right', color: 'var(--text-muted)', whiteSpace: 'nowrap' }}>{days(s.medianDays)}</td>
        </tr>
      ))}
    </tbody>
  </table>
);
