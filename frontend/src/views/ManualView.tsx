import React, { useEffect, useMemo, useState } from 'react';
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { MANUAL_CHAPTERS, ManualChapter, getChapter, headingId } from '../manual';
import { useViewport } from '../hooks/useViewport';
import { useReleasePrerender } from '../prerenderHandoff';

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/** Flatten react-markdown heading children into plain text for anchor ids. */
const nodeText = (node: React.ReactNode): string => {
  if (node == null || typeof node === 'boolean') return '';
  if (typeof node === 'string' || typeof node === 'number') return String(node);
  if (Array.isArray(node)) return node.map(nodeText).join('');
  if (React.isValidElement(node)) return nodeText((node.props as any).children);
  return '';
};

/** The h2 headings of a chapter, for the sidebar's in-page TOC. */
const chapterHeadings = (chapter: ManualChapter): { id: string; text: string }[] =>
  chapter.content
    .split('\n')
    .filter((line) => /^## /.test(line))
    .map((line) => {
      const text = line.replace(/^## /, '').trim();
      return { id: headingId(text), text };
    });

/** A screenshot, its alt text shown beneath it as the caption. */
const ManualFigure = ({ src, alt }: { src?: string; alt?: string }) => (
  <span className="manual-figure">
    <img src={src} alt={alt ?? ''} loading="lazy" />
    {alt && (
      <span className="manual-figure-caption" aria-hidden="true">
        {alt}
      </span>
    )}
  </span>
);

interface SearchHit {
  chapter: ManualChapter;
  /** Heading of the matched section ('' = chapter intro). */
  section: string;
  sectionId: string;
  snippet: string;
}

/** Case-insensitive search across all chapters, section by section. */
const searchManual = (query: string): SearchHit[] => {
  const q = query.trim().toLowerCase();
  if (q.length < 2) return [];
  const hits: SearchHit[] = [];
  for (const chapter of MANUAL_CHAPTERS) {
    // Split the chapter into sections at any heading line.
    const lines = chapter.content.split('\n');
    let section = '';
    let body: string[] = [];
    const flush = () => {
      const text = body.join('\n');
      const haystack = (section + '\n' + text).toLowerCase();
      const at = haystack.indexOf(q);
      if (at >= 0) {
        // Build a plain-text snippet around the first match in the body.
        const plain = text
          .replace(/!\[(.*?)\]\(.*?\)/g, '')
          .replace(/[#*>`|]/g, '')
          .replace(/\[(.*?)\]\(.*?\)/g, '$1')
          .replace(/\s+/g, ' ')
          .trim();
        const idx = plain.toLowerCase().indexOf(q);
        const start = Math.max(0, (idx >= 0 ? idx : 0) - 70);
        const end = Math.min(plain.length, (idx >= 0 ? idx + q.length : 0) + 110);
        const snippet =
          (start > 0 ? '…' : '') + plain.slice(start, end).trim() + (end < plain.length ? '…' : '');
        hits.push({
          chapter,
          section,
          sectionId: section ? headingId(section) : '',
          snippet,
        });
      }
      body = [];
    };
    for (const line of lines) {
      const m = /^(#{1,3}) (.*)$/.exec(line);
      if (m) {
        flush();
        section = m[1] === '#' ? '' : m[2].trim();
      } else {
        body.push(line);
      }
    }
    flush();
  }
  return hits;
};

/** Highlight query matches inside a snippet. */
const Highlighted: React.FC<{ text: string; query: string }> = ({ text, query }) => {
  const q = query.trim().toLowerCase();
  if (!q) return <>{text}</>;
  const parts: React.ReactNode[] = [];
  let rest = text;
  let key = 0;
  while (rest.length > 0) {
    const at = rest.toLowerCase().indexOf(q);
    if (at < 0) {
      parts.push(rest);
      break;
    }
    if (at > 0) parts.push(rest.slice(0, at));
    parts.push(
      <mark key={key++} style={{ background: 'var(--tint-yellow)', padding: '0 1px' }}>
        {rest.slice(at, at + q.length)}
      </mark>
    );
    rest = rest.slice(at + q.length);
  }
  return <>{parts}</>;
};

// ---------------------------------------------------------------------------
// View
// ---------------------------------------------------------------------------

// In-app user manual: sidebar TOC (chapters + in-page headings), client-side
// search across all chapters, and next/prev chapter navigation. Deep-linkable
// as /manual/:chapterSlug (and #heading anchors within a chapter).
export const ManualView: React.FC = () => {
  // First, so the pre-rendered snapshot is gone before the effects below
  // scroll to a heading in the live page.
  useReleasePrerender();
  const { chapterSlug } = useParams<{ chapterSlug: string }>();
  const navigate = useNavigate();
  const location = useLocation();
  const [query, setQuery] = useState('');
  // Phones and tablets: the contents column becomes a drawer behind a menu
  // button in a top bar, closing once a chapter or section is chosen.
  const compact = useViewport().isCompact;
  const [tocOpen, setTocOpen] = useState(false);

  const chapter = (chapterSlug && getChapter(chapterSlug)) || MANUAL_CHAPTERS[0];
  const index = MANUAL_CHAPTERS.findIndex((c) => c.slug === chapter.slug);
  const prev = index > 0 ? MANUAL_CHAPTERS[index - 1] : null;
  const next = index < MANUAL_CHAPTERS.length - 1 ? MANUAL_CHAPTERS[index + 1] : null;

  // Unknown slug → canonicalize to the first chapter's URL.
  useEffect(() => {
    if (chapterSlug && !getChapter(chapterSlug)) {
      navigate('/manual', { replace: true });
    }
  }, [chapterSlug, navigate]);

  // Scroll to the top on chapter change, or to the #anchor if one is present.
  useEffect(() => {
    if (location.hash) {
      const el = document.getElementById(location.hash.slice(1));
      if (el) {
        el.scrollIntoView();
        return;
      }
    }
    document.getElementById('manual-scroll')?.scrollTo(0, 0);
  }, [chapter.slug, location.hash]);

  const results = useMemo(() => searchManual(query), [query]);
  const searching = query.trim().length >= 2;

  const headings = useMemo(() => chapterHeadings(chapter), [chapter]);

  const heading = (Tag: 'h1' | 'h2' | 'h3') => (props: { children?: React.ReactNode }) => {
    const text = nodeText(props.children);
    return <Tag id={headingId(text)}>{props.children}</Tag>;
  };

  const openHit = (hit: SearchHit) => {
    setQuery('');
    navigate(`/manual/${hit.chapter.slug}${hit.sectionId ? `#${hit.sectionId}` : ''}`);
  };

  const tocVisible = !compact || tocOpen;

  return (
    <div className="app-shell" style={{ display: 'flex', flexDirection: compact ? 'column' : 'row', overflow: 'hidden' }}>
      {compact && (
        <header
          className="safe-area-top"
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 4,
            minHeight: 48,
            paddingRight: 8,
            background: 'var(--sidebar-bg)',
            color: 'var(--sidebar-text)',
            flexShrink: 0,
          }}
        >
          <button
            type="button"
            aria-label="Contents"
            aria-expanded={tocOpen}
            onClick={() => setTocOpen((o) => !o)}
            style={{ width: 48, height: 48, background: 'none', border: 'none', color: 'var(--sidebar-text)', fontSize: 22, cursor: 'pointer', flexShrink: 0 }}
          >
            ☰
          </button>
          <div style={{ flex: 1, minWidth: 0, fontSize: 15, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
            {searching ? 'OpenV Manual' : chapter.title}
          </div>
          <Link to="/projects" style={{ fontSize: 13, color: 'var(--sidebar-text-dim)', textDecoration: 'none', padding: '12px 8px', minHeight: 40, display: 'inline-flex', alignItems: 'center' }}>
            App
          </Link>
        </header>
      )}
      {compact && tocOpen && (
        <div onClick={() => setTocOpen(false)} style={{ position: 'fixed', inset: 0, zIndex: 899 }} />
      )}
      {/* Sidebar */}
      <aside
        aria-label="Manual contents"
        style={{
          width: compact ? 'min(300px, 85vw)' : 260,
          minWidth: compact ? 'min(300px, 85vw)' : 260,
          background: 'var(--sidebar-bg)',
          color: 'var(--sidebar-text)',
          display: tocVisible ? 'flex' : 'none',
          flexDirection: 'column',
          ...(compact
            ? { position: 'fixed', left: 0, top: 0, bottom: 0, zIndex: 900, boxShadow: '2px 0 8px rgba(0,0,0,0.25)' }
            : {}),
        }}
        onClick={(e) => {
          // Choosing a chapter or section is the reason to have opened the
          // drawer, so a tapped link closes it.
          if (compact && (e.target as HTMLElement).closest('a')) setTocOpen(false);
        }}
      >
        <div style={{ padding: '16px 14px', borderBottom: '1px solid var(--sidebar-border)' }}>
          {compact && (
            <button
              type="button"
              aria-label="Close contents"
              onClick={() => setTocOpen(false)}
              style={{ float: 'right', width: 44, height: 44, margin: '-10px -10px 0 0', background: 'none', border: 'none', color: 'var(--sidebar-text-dim)', fontSize: 20, cursor: 'pointer' }}
            >
              ✕
            </button>
          )}
          <div style={{ fontWeight: 700, fontSize: 16 }}>OpenV Manual</div>
          <Link
            to="/projects"
            style={{ fontSize: 12, color: 'var(--sidebar-text-faint)', textDecoration: 'none' }}
          >
            ← Back to projects
          </Link>
        </div>
        <div style={{ padding: '10px 14px', borderBottom: '1px solid var(--sidebar-border)' }}>
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search the manual…"
            style={{
              width: '100%',
              padding: '7px 10px',
              borderRadius: 4,
              border: '1px solid var(--sidebar-border)',
              background: 'var(--sidebar-menu-bg)',
              color: 'var(--sidebar-text)',
              fontSize: 13,
            }}
          />
        </div>
        <nav style={{ flex: 1, overflowY: 'auto', padding: '8px 0' }}>
          {MANUAL_CHAPTERS.map((c, i) => {
            const active = c.slug === chapter.slug && !searching;
            return (
              <React.Fragment key={c.slug}>
                <Link
                  to={`/manual/${c.slug}`}
                  style={{
                    display: 'block',
                    padding: '8px 16px',
                    color: active ? 'var(--accent-fg)' : 'var(--sidebar-text-dim)',
                    background: active ? 'var(--accent)' : 'transparent',
                    textDecoration: 'none',
                    fontSize: 13.5,
                  }}
                >
                  <span style={{ color: active ? '#d6eaf8' : 'var(--sidebar-text-faint)', marginRight: 8 }}>
                    {i + 1}.
                  </span>
                  {c.title}
                </Link>
                {active && headings.length > 0 && (
                  <div style={{ padding: '2px 0 6px' }}>
                    {headings.map((h) => (
                      <Link
                        key={h.id}
                        to={`/manual/${c.slug}#${h.id}`}
                        style={{
                          display: 'block',
                          padding: '5px 16px 5px 38px',
                          lineHeight: '14px',
                          color: 'var(--sidebar-text-faint)',
                          textDecoration: 'none',
                          fontSize: 12,
                        }}
                      >
                        {h.text}
                      </Link>
                    ))}
                  </div>
                )}
              </React.Fragment>
            );
          })}
        </nav>
      </aside>

      {/* Content */}
      <main
        id="manual-scroll"
        style={{ flex: 1, overflowY: 'auto', background: 'var(--bg-app)' }}
      >
        <div style={{ maxWidth: 860, margin: '0 auto', padding: compact ? 12 : 24 }}>
          {searching ? (
            <div className="card">
              <h3 style={{ marginBottom: 4 }}>
                {results.length === 0
                  ? 'No results'
                  : `${results.length} result${results.length === 1 ? '' : 's'}`}{' '}
                for "{query.trim()}"
              </h3>
              <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
                Click a result to open its chapter.
              </p>
              {results.map((hit, i) => (
                <div
                  key={i}
                  onClick={() => openHit(hit)}
                  style={{
                    border: '1px solid var(--border-soft)',
                    borderRadius: 4,
                    padding: '10px 12px',
                    marginBottom: 8,
                    cursor: 'pointer',
                    background: 'var(--surface)',
                  }}
                >
                  <div style={{ fontSize: 13, fontWeight: 600, color: 'var(--text)' }}>
                    {hit.chapter.title}
                    {hit.section && (
                      <span style={{ color: 'var(--text-muted)', fontWeight: 400 }}> › {hit.section}</span>
                    )}
                  </div>
                  <div style={{ fontSize: 12.5, color: 'var(--text-body)', marginTop: 4, lineHeight: 1.5 }}>
                    <Highlighted text={hit.snippet} query={query} />
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <>
              <div className="card markdown-content" style={{ padding: compact ? '16px 14px' : '24px 32px' }}>
                <ReactMarkdown
                  remarkPlugins={[remarkGfm]}
                  components={{
                    h1: heading('h1'),
                    h2: heading('h2'),
                    h3: heading('h3'),
                    img: ManualFigure,
                  }}
                >
                  {chapter.content}
                </ReactMarkdown>
              </div>
              <div
                style={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  gap: 12,
                  marginBottom: 32,
                  flexWrap: 'wrap',
                }}
              >
                <div>
                  {prev && (
                    <Link
                      to={`/manual/${prev.slug}`}
                      className="button-secondary button"
                      style={{ textDecoration: 'none', display: 'inline-block' }}
                    >
                      ← {prev.title}
                    </Link>
                  )}
                </div>
                <div>
                  {next && (
                    <Link
                      to={`/manual/${next.slug}`}
                      className="button"
                      style={{
                        textDecoration: 'none',
                        display: 'inline-block',
                        background: 'var(--accent)',
                      }}
                    >
                      {next.title} →
                    </Link>
                  )}
                </div>
              </div>
            </>
          )}
        </div>
      </main>
    </div>
  );
};

export default ManualView;
