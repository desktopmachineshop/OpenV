#!/usr/bin/env python3
"""The user manual's rules, as CI and the release workflows apply them.

The manual is an OpenD project in manual/ (docs/docs-maintenance.md). Until
the help drawer reads it from OpenD (docs/plans/opend-help.md), the chapters
the app serves stay in frontend/src/manual/chapters, and manual/topics and
manual/maps are generated from them: edit the chapter, then run `sync`.

  sync [--check]           regenerate manual/topics, manual/maps and
                           manual/redirects.json from the chapters; --check
                           fails instead when they are out of date
  check-pr --base REF      a pull request that changes what users see also
                           changes the manual, or carries no-docs-change
  line NOTES               the docs line (major.minor) of the newest release
  stamp NOTES CONFIG       set CONFIG's `release:` to that line

Stdlib-only Python 3, like every script in scripts/.
"""

import argparse
import html
import json
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))
import release_notes as rn  # noqa: E402

ROOT = Path(__file__).resolve().parent.parent.parent
CHAPTERS = 'frontend/src/manual/chapters'
MANUAL = 'manual'
APP = 'openv-web'
SITE = 'https://openv.app'

# Chapter order and slugs, as in frontend/src/manual/index.ts: the slugs are
# the old /manual/<slug> deep links that redirects.json maps to topics.
ORDER = [
    ('getting-started', 'gettingStarted'),
    ('projects', 'projects'),
    ('product-overview', 'productOverview'),
    ('artifacts', 'artifacts'),
    ('links', 'links'),
    ('guided-wizard', 'guidedWizard'),
    ('board', 'board'),
    ('agents', 'agents'),
    ('runs-runners', 'runsRunners'),
    ('automations', 'automations'),
    ('interviews', 'interviews'),
    ('vv', 'vv'),
    ('releases', 'releases'),
    ('gantt', 'gantt'),
    ('project-pages', 'projectPages'),
    ('org-settings', 'orgSettings'),
    ('platform-admin', 'platformAdmin'),
    ('troubleshooting', 'troubleshooting'),
]

# Context keys of the openv-web app (manual/help-contexts.yaml). A chapter's
# keys go on its overview topic, a section's on the topic its `##` heading
# becomes, found by heading id. A key falls back to its parents, so
# vv.runs opens the vv topic wherever vv.runs has none.
CHAPTER_KEYS = {
    'getting-started': ['start'],
    'projects': ['projects'],
    'product-overview': ['overview'],
    'artifacts': ['requirements'],
    'links': ['links'],
    'guided-wizard': ['guided'],
    'board': ['board'],
    'agents': ['agents'],
    'runs-runners': ['agent-runs'],
    'automations': ['automations'],
    'interviews': ['interviews'],
    'vv': ['vv'],
    'releases': ['releases'],
    'gantt': ['gantt'],
    'project-pages': [],
    'org-settings': ['settings', 'org.settings'],
    'platform-admin': ['admin'],
    'troubleshooting': ['troubleshooting', 'activity'],
}
SECTION_KEYS = {
    ('artifacts', 'baselines'): ['baselines'],
    ('artifacts', 'review-status'): ['review'],
    ('artifacts', 'figures'): ['requirements.figures'],
    ('artifacts', 'history'): ['requirements.history'],
    ('artifacts', 'editing-versions-history'): ['requirements.versions'],
    ('links', 'the-traceability-matrix'): ['matrix'],
    ('board', 'creating-a-card'): ['board.add-card'],
    ('board', 'to-dos-small-jobs-kept-off-the-board'): ['todos', 'org.todos'],
    ('vv', 'evidence-for-physical-and-manual-tests'): ['evidence'],
    ('vv', 'test-runs'): ['vv.runs'],
    ('vv', 'baselines'): ['vv.baselines'],
    ('runs-runners', 'runs-with-no-project-workspace-runs'): ['org.runs'],
    ('runs-runners', 'pending-approvals-proposal-review'): ['agent-runs.approvals'],
    ('runs-runners', 'runner-types'): ['org.settings.runners'],
    ('org-settings', 'members'): ['org.settings.members'],
    ('org-settings', 'ai-providers-admin-only'): ['org.settings.providers'],
    ('projects', 'project-access-members'): ['settings.members'],
    ('projects', 'share-links'): ['settings.share-links'],
    ('guided-wizard', 'the-vv-assistant-chat'): ['guided.assistant'],
    ('getting-started', 'finding-your-way-around'): ['start.navigation'],
    ('getting-started', 'keyboard-shortcuts'): ['start.shortcuts'],
    ('links', 'impact-analysis'): ['impact'],
    # Finer keys the app sends as activity signals: data-help-key on a form,
    # field or button and data-help-pane on a tab or dialog
    # (frontend/src/hooks/useHelpActivity.ts). Keys are an interface, rule 5
    # of docs/docs-maintenance.md.
    ('projects', 'creating-a-project'): ['projects.create'],
    ('projects', 'downloading-a-project'): ['projects.download'],
    ('projects', 'import'): ['projects.import'],
    ('projects', 'deleting-a-project'): ['settings.danger'],
    ('artifacts', 'creating-and-organizing-artifacts'): ['requirements.create'],
    ('artifacts', 'moving-through-the-document'): ['requirements.navigate'],
    ('artifacts', 'referencing-figures-and-linked-artifacts'): ['requirements.references'],
    ('artifacts', 'making-room'): ['requirements.layout'],
    ('artifacts', 'table-and-tree'): ['requirements.views'],
    # requirements.layers stays: the Layers view is retired, and its key opens
    # the Tree diagram that replaced it.
    ('artifacts', 'the-tree-diagram'): ['requirements.tree', 'requirements.layers'],
    ('artifacts', 'the-detail-panel'): ['requirements.detail'],
    ('artifacts', 'search-filters'): ['requirements.search', 'search'],
    ('links', 'creating-links'): ['links.create'],
    ('links', 'viewing-links'): ['links.view'],
    ('board', 'driving-agents-from-the-board'): ['board.agents'],
    ('board', 'the-card-drawer'): ['board.card'],
    ('board', 'moving-cards'): ['board.move'],
    # crew: the Crew Builder's key, retired onto the agent hierarchy that
    # replaced it (rule 5 of docs/docs-maintenance.md); its crew.* children
    # fall back to it.
    ('agents', 'the-agent-hierarchy'): ['agents.hierarchy', 'crew'],
    ('agents', 'the-agent-list'): ['agents.list'],
    ('agents', 'launching-a-run'): ['agents.launch'],
    ('agents', 'the-agent-editor'): ['agents.editor'],
    ('agents', 'every-agent-needs-an-allowlist'): ['agents.allowlist'],
    ('agents', 'write-mode-proposal-vs-direct'): ['agents.write-mode'],
    ('agents', 'repository-access'): ['agents.repos'],
    ('agents', 'default-model-providers'): ['agents.model'],
    ('automations', 'kinds-of-automation'): ['automations.kinds'],
    ('automations', 'trigger-events'): ['automations.triggers'],
    ('automations', 'creating-an-automation'): ['automations.create'],
    ('automations', 'running-and-reviewing'): ['automations.runs'],
    ('runs-runners', 'the-runs-page'): ['agent-runs.list'],
    ('runs-runners', 'per-project-agent-auth'): ['settings.agents'],
    ('runs-runners', 'repositories'): ['settings.repos'],
    ('guided-wizard', 'starting-resuming-modifying'): ['guided.session'],
    ('guided-wizard', 'the-eight-steps'): ['guided.steps'],
    ('interviews', 'creating-an-interview'): ['interviews.create'],
    ('interviews', 'sharing-invite-links'): ['interviews.invite', 'interviews.email-invite'],
    ('interviews', 'reviewing-sessions'): ['interviews.sessions'],
    # overview.links was the Quick links section, which the merged Overview
    # replaced; the key stays, on the section that took its place.
    ('product-overview', 'where-the-project-stands'): ['overview.links'],
    ('product-overview', 'cover-photo'): ['overview.cover'],
    ('product-overview', 'product-definition'): ['overview.product'],
    ('product-overview', 'success-metrics'): ['overview.metrics'],
    ('product-overview', 'constraints'): ['overview.constraints'],
    ('product-overview', 'personas-user-needs'): ['overview.personas'],
    ('product-overview', 'user-interviews'): ['overview.interviews'],
    ('vv', 'coverage-rollup'): ['vv.coverage'],
    ('vv', 'gaps'): ['vv.gaps'],
    ('vv', 'the-pdf-report'): ['vv.report'],
    ('releases', 'planning-releases'): ['releases.list', 'releases.add', 'releases.form'],
    ('releases', 'targeting-requirements'): ['requirements.releases'],
    ('releases', 'release-progress'): ['releases.progress'],
    ('releases', 'the-burn-up'): ['releases.burnup'],
    ('gantt', 'reading-the-chart'): ['gantt.chart', 'gantt.summary'],
    ('gantt', 'scheduling-tasks'): ['gantt.task', 'gantt.add-task'],
    ('gantt', 'relationships-between-tasks'): ['gantt.relationships', 'gantt.recalculate'],
    ('gantt', 'duration-and-effort'): ['gantt.schedule'],
    ('gantt', 'the-critical-path'): ['gantt.critical'],
    ('gantt', 'listing-ordering-and-editing-tasks'): ['gantt.view'],
    ('gantt', 'working-days'): ['gantt.working-days', 'gantt.holidays'],
    ('gantt', 'automatic-scheduling-and-constraints'): ['gantt.scheduling'],
    ('gantt', 'resources-cost-and-levelling'): ['gantt.resources', 'gantt.planned', 'gantt.defaults'],
    ('gantt', 'tracking-progress-against-a-baseline'): ['gantt.tracking'],
    ('gantt', 'progress-from-to-dos-and-sub-tasks'): ['gantt.todos'],
    ('gantt', 'milestones-and-their-criteria'): ['gantt.milestone', 'gantt.add-milestone', 'gantt.milestone-links'],
    ('gantt', 'assigning-tasks-to-a-milestone'): ['gantt.milestone-tasks', 'gantt.task-milestone'],
    ('gantt', 'exporting-the-plan'): ['gantt.export'],
    ('gantt', 'other-views-of-the-plan'): ['gantt.views'],
    ('gantt', 'all-projects-and-links-between-them'): ['gantt.master'],
    ('project-pages', 'home'): ['home', 'home.figures', 'home.needs', 'home.activity', 'home.projects', 'home.proposals'],
    ('project-pages', 'design'): ['design', 'design.tree', 'design.detail', 'design.attributes', 'design.trace'],
    ('project-pages', 'tests'): ['tests', 'tests.runs', 'tests.cases'],
    ('project-pages', 'baselines-page'): ['baselines.timeline', 'baselines.compare', 'baselines.plan', 'baselines.changes', 'baselines.diff'],
}


class DocsError(Exception):
    pass


# --- sync: markdown chapters -> DITA ----------------------------------------


def heading_id(text):
    """Mirrors headingId() in frontend/src/manual/index.ts."""
    t = re.sub(r'[^a-z0-9\s-]', '', text.lower()).strip()
    return re.sub(r'\s+', '-', t)


def chapter_markdown(source):
    """The markdown of a chapter module: its `const content = `...`` string."""
    body = source.split('const content = `', 1)[1].rsplit('`;', 1)[0]
    return body.replace('\\`', '`').replace('\\$', '$').replace('\\\\', '\\')


INLINE = re.compile(r'`([^`]+)`|\*\*(.+?)\*\*|\*(.+?)\*|\[([^\]]+)\]\(([^)]+)\)')


def inline(text):
    out, i = [], 0
    for m in INLINE.finditer(text):
        out.append(html.escape(text[i:m.start()], quote=False))
        code, bold, ital, ltext, href = m.groups()
        if code is not None:
            out.append(f'<codeph>{html.escape(code, quote=False)}</codeph>')
        elif bold is not None:
            out.append(f'<b>{inline(bold)}</b>')
        elif ital is not None:
            out.append(f'<i>{inline(ital)}</i>')
        else:
            url = SITE + href if href.startswith('/') else href
            out.append(f'<xref href="{html.escape(url)}" scope="external" format="html">{inline(ltext)}</xref>')
        i = m.end()
    out.append(html.escape(text[i:], quote=False))
    return ''.join(out)


LIST_ITEM = re.compile(r'^(\s*)([-*]|\d+\.)\s+(.*)$')

# A screenshot on a line of its own: ![Caption](/manual-images/<chapter>/<name>.webp).
# The images are the frontend's static files (frontend/public/manual-images),
# so the topic points at them by path, as the app's own manual does, and the
# help server keeps only images under that path (internal/domain/help).
FIGURE = re.compile(r'^!\[([^\]]+)\]\((/manual-images/[a-z0-9/_-]+\.(?:webp|png))\)\s*$')


def blocks(lines, indent='    '):
    """Markdown block lines -> DITA body elements, one per line."""
    out, i = [], 0
    while i < len(lines):
        line = lines[i]
        if not line.strip():
            i += 1
        elif line.startswith('!['):
            m = FIGURE.match(line)
            if not m:
                raise DocsError(f'a figure is ![Caption](/manual-images/<chapter>/<name>.webp) on its own line: {line}')
            caption, src = m.groups()
            out.append(f'{indent}<fig>')
            out.append(f'{indent}  <title>{inline(caption)}</title>')
            out.append(f'{indent}  <image href="{html.escape(src)}" scope="external" placement="break"><alt>{html.escape(re.sub(r'[*`]', '', caption), quote=False)}</alt></image>')
            out.append(f'{indent}</fig>')
            i += 1
        elif line.startswith('### '):
            j = i + 1
            while j < len(lines) and not lines[j].startswith('### '):
                j += 1
            out.append(f'{indent}<section id="{heading_id(line[4:])}">')
            out.append(f'{indent}  <title>{inline(line[4:].strip())}</title>')
            out.extend(blocks(lines[i + 1:j], indent + '  '))
            out.append(f'{indent}</section>')
            i = j
        elif line.startswith('|'):
            rows = []
            while i < len(lines) and lines[i].startswith('|'):
                cells = [c.strip() for c in lines[i].strip().strip('|').split('|')]
                if not all(re.fullmatch(r':?-{3,}:?', c) for c in cells):
                    rows.append(cells)
                i += 1
            out.append(f'{indent}<simpletable>')
            for n, row in enumerate(rows):
                tag = 'sthead' if n == 0 else 'strow'
                out.append(f'{indent}  <{tag}>' + ''.join(f'<stentry>{inline(c)}</stentry>' for c in row) + f'</{tag}>')
            out.append(f'{indent}</simpletable>')
        elif line.startswith('>'):
            text = []
            while i < len(lines) and lines[i].startswith('>'):
                text.append(lines[i][1:].strip())
                i += 1
            out.append(f'{indent}<note>{inline(" ".join(text))}</note>')
        elif LIST_ITEM.match(line):
            j = i
            items = []
            while j < len(lines) and (
                LIST_ITEM.match(lines[j])
                or (lines[j].startswith(' ') and lines[j].strip())
                or (not lines[j].strip() and j + 1 < len(lines) and lines[j + 1].startswith(' '))
            ):
                items.append(lines[j])
                j += 1
            out.extend(list_xml(items, indent))
            i = j
        else:
            para = []
            while (
                i < len(lines)
                and lines[i].strip()
                and not lines[i].startswith(('|', '>', '### ', '!['))
                and not LIST_ITEM.match(lines[i])
            ):
                para.append(lines[i].strip())
                i += 1
            out.append(f'{indent}<p>{inline(" ".join(para))}</p>')
    return out


def list_xml(lines, indent):
    first = LIST_ITEM.match(lines[0])
    base = len(first.group(1))
    tag = 'ol' if first.group(2)[0].isdigit() else 'ul'
    items = []  # [first line, [following lines]]
    for line in lines:
        m = LIST_ITEM.match(line)
        if m and len(m.group(1)) == base:
            items.append([m.group(3).strip(), []])
        else:
            items[-1][1].append(line)
    out = [f'{indent}<{tag}>']
    for text, rest in items:
        words, child = [text], []
        for k, line in enumerate(rest):
            m = LIST_ITEM.match(line)
            if m and len(m.group(1)) > base:
                child = [c for c in rest[k:] if c.strip()]
                break
            if line.strip():
                words.append(line.strip())
        if child:
            out.append(f'{indent}  <li>{inline(" ".join(words))}')
            out.extend(list_xml(child, indent + '    '))
            out.append(f'{indent}  </li>')
        else:
            out.append(f'{indent}  <li>{inline(" ".join(words))}</li>')
    out.append(f'{indent}</{tag}>')
    return out


def topic(tid, title, lines, keys):
    """A concept topic. Its first paragraph is the short description when it
    is short and plain prose: the help drawer and search show it."""
    paras = '\n'.join(lines).strip().split('\n\n', 1)
    first = paras[0].replace('\n', ' ').strip()
    short, rest = None, lines
    if first and not first.startswith(('|', '>', '#', '-', '*', '![')) and not re.match(r'\d+\. ', first) and len(first) <= 320:
        short = first
        rest = (paras[1] if len(paras) > 1 else '').split('\n')
    xml = [
        '<?xml version="1.0" encoding="UTF-8"?>',
        '<!DOCTYPE concept PUBLIC "-//OASIS//DTD DITA Concept//EN" "concept.dtd">',
        f'<concept id="{tid}">',
        f'  <title>{inline(title)}</title>',
    ]
    if short:
        xml.append(f'  <shortdesc>{inline(short)}</shortdesc>')
    if keys:
        xml.append('  <prolog>')
        xml.extend(f'    <resourceid appname="{APP}" appid="{k}"/>' for k in keys)
        xml.append('  </prolog>')
    body = blocks(rest)
    if body:
        xml += ['  <conbody>', *body, '  </conbody>']
    else:
        xml.append('  <conbody/>')
    xml.append('</concept>')
    return '\n'.join(xml) + '\n'


def generate(chapters_dir):
    """{relative path under manual/: content} for every generated file."""
    files, links, refs, seen = {}, {}, [], set()
    for slug, name in ORDER:
        md = chapter_markdown((chapters_dir / f'{name}.ts').read_text()).strip('\n').split('\n')
        if not md[0].startswith('# '):
            raise DocsError(f'{name}.ts: a chapter starts with its "# " title')
        parts = [['', []]]
        for line in md[1:]:
            if line.startswith('## '):
                parts.append([line[3:].strip(), []])
            else:
                parts[-1][1].append(line)
        files[f'topics/{slug}/index.dita'] = topic(slug, md[0][2:].strip(), parts[0][1], CHAPTER_KEYS.get(slug, []))
        links[f'/manual/{slug}'] = f'topics/{slug}/index'
        refs.append(f'  <topicref href="../topics/{slug}/index.dita">')
        for heading, lines in parts[1:]:
            hid = heading_id(heading)
            if (slug, hid) in seen:
                raise DocsError(f'{name}.ts: two sections are headed "{heading}"')
            seen.add((slug, hid))
            files[f'topics/{slug}/{hid}.dita'] = topic(hid, heading, lines, SECTION_KEYS.get((slug, hid), []))
            links[f'/manual/{slug}#{hid}'] = f'topics/{slug}/{hid}'
            refs.append(f'    <topicref href="../topics/{slug}/{hid}.dita"/>')
        refs.append('  </topicref>')
    stale = sorted(f'{s}#{h}' for s, h in SECTION_KEYS if (s, h) not in seen)
    if stale:
        raise DocsError('SECTION_KEYS names sections no chapter has: ' + ', '.join(stale))
    files['maps/manual.ditamap'] = (
        '<?xml version="1.0" encoding="UTF-8"?>\n'
        '<!DOCTYPE map PUBLIC "-//OASIS//DTD DITA Map//EN" "map.dtd">\n'
        '<!-- Generated by scripts/manual/docs.py sync from frontend/src/manual/chapters. -->\n'
        '<map>\n  <title>OpenV User Manual</title>\n\n' + '\n'.join(refs) + '\n</map>\n'
    )
    for old, target in RETIRED_LINKS.items():
        links.setdefault(old, target)
    files['redirects.json'] = json.dumps(links, indent=2) + '\n'
    return files


GENERATED = ('topics', 'maps', 'redirects.json')

# Deep links of chapters the manual no longer has, to the topic that
# replaced each: the Crews chapter went with crews, onto Agents.
RETIRED_LINKS = {
    '/manual/crews': 'topics/agents/the-agent-hierarchy',
    '/manual/crews#managing-crews': 'topics/agents/the-agent-hierarchy',
    '/manual/crews#the-canvas': 'topics/agents/the-agent-hierarchy',
    '/manual/crews#adding-nodes': 'topics/agents/the-agent-hierarchy',
    '/manual/crews#connecting-nodes': 'topics/agents/the-agent-hierarchy',
    '/manual/crews#crews-elsewhere-in-the-app': 'topics/agents/the-agent-hierarchy',
}


def existing(manual):
    found = {}
    for top in GENERATED:
        p = manual / top
        if p.is_file():
            found[top] = p.read_text()
        elif p.is_dir():
            for f in sorted(p.rglob('*')):
                if f.is_file():
                    found[f.relative_to(manual).as_posix()] = f.read_text()
    return found


def cmd_sync(args):
    root = Path(args.root)
    manual = root / MANUAL
    want = generate(root / CHAPTERS)
    have = existing(manual)
    if args.check:
        drift = sorted(p for p in set(want) | set(have) if want.get(p) != have.get(p))
        if drift:
            raise DocsError(
                'manual/ is out of date with frontend/src/manual/chapters: '
                + ', '.join(drift[:5]) + (' …' if len(drift) > 5 else '')
                + '. Run: python3 scripts/manual/docs.py sync'
            )
        print(f'manual/ matches the chapters ({len(want)} files)')
        return
    for top in GENERATED:
        p = manual / top
        if p.is_dir():
            shutil.rmtree(p)
        elif p.exists():
            p.unlink()
    for rel, content in want.items():
        (manual / rel).parent.mkdir(parents=True, exist_ok=True)
        (manual / rel).write_text(content)
    print(f'wrote {len(want)} files under manual/')


# --- check-pr: the docs travel with the code --------------------------------

# Paths whose change means users see something different: a page added,
# moved or retitled, or a release feature registered.
USER_FACING = ('frontend/src/pages.ts', 'internal/domain/release/features.go')
DOCS = ('frontend/src/manual/', 'manual/')


def docs_required(changed, base_notes, head_notes):
    """The reasons this change needs a manual update, or [] when it has one
    or needs none."""
    if any(p.startswith(DOCS) for p in changed):
        return []
    reasons = [f'{p} changed' for p in USER_FACING if p in changed]
    base_unreleased = rn.parse(base_notes, strict=False)[0] if base_notes.strip() else []
    head_unreleased = rn.parse(head_notes, strict=False)[0] if head_notes.strip() else []
    reasons += [
        f'new feature in RELEASE_NOTES.md: {bullet}'
        for group, bullet in head_unreleased
        if group == rn.FEATURES and (group, bullet) not in base_unreleased
    ]
    return reasons


def git(*args, root):
    return subprocess.run(['git', *args], cwd=root, check=True, capture_output=True, text=True).stdout


def cmd_check_pr(args):
    root = Path(args.root)
    changed = [p for p in git('diff', '--name-only', args.base, 'HEAD', root=root).split('\n') if p]
    try:
        base_notes = git('show', f'{args.base}:RELEASE_NOTES.md', root=root)
    except subprocess.CalledProcessError:
        base_notes = ''
    reasons = docs_required(changed, base_notes, (root / 'RELEASE_NOTES.md').read_text())
    if reasons:
        raise DocsError(
            'this pull request changes what users see but not the user manual:\n  '
            + '\n  '.join(reasons)
            + '\nUpdate the manual (docs/docs-maintenance.md), or label the pull request '
            "'no-docs-change' if the manual already says the right thing."
        )
    print('the manual is updated, or nothing users see changed')


# --- line and stamp: one docs line per minor release ------------------------


def docs_line(notes_text):
    version = rn.current_version(notes_text)
    if not version or not rn.VERSION.match(version):
        raise DocsError('RELEASE_NOTES.md names no released version')
    major, minor, _ = version.split('.')
    return f'{major}.{minor}'


RELEASE_LINE = re.compile(r"^release: .*$", re.M)


def stamp(config_text, line):
    if not RELEASE_LINE.search(config_text):
        raise DocsError('opend.config.yaml has no `release:` line to stamp')
    return RELEASE_LINE.sub(f"release: '{line}'", config_text, count=1)


def cmd_line(args):
    print(docs_line(Path(args.notes).read_text()))


def cmd_stamp(args):
    config = Path(args.config)
    line = docs_line(Path(args.notes).read_text())
    config.write_text(stamp(config.read_text(), line))
    print(f'{config}: release {line}')


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('--root', default=str(ROOT), help=argparse.SUPPRESS)
    sub = p.add_subparsers(dest='cmd', required=True)
    s = sub.add_parser('sync')
    s.add_argument('--check', action='store_true')
    s.set_defaults(func=cmd_sync)
    s = sub.add_parser('check-pr')
    s.add_argument('--base', required=True)
    s.set_defaults(func=cmd_check_pr)
    s = sub.add_parser('line')
    s.add_argument('notes')
    s.set_defaults(func=cmd_line)
    s = sub.add_parser('stamp')
    s.add_argument('notes')
    s.add_argument('config')
    s.set_defaults(func=cmd_stamp)
    args = p.parse_args(argv)
    try:
        args.func(args)
    except (DocsError, rn.NotesError) as e:
        print(f'docs: {e}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
