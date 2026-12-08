// Writes one docs line of the user manual as a help bundle: the JSON the
// server's in-app help answers from (internal/domain/help), so OpenV needs no
// docs site. Run by help-bundle.sh, which builds OpenD first:
//
//   node help-bundle.mjs <opend-dir> <manual-dir> <out.json.gz> [git-ref]
//
// With a git ref (docs/0.36) the manual is read from that ref of the
// repository <manual-dir> is in, without checking it out.
//
// The bundle holds what OpenD's help API answered anonymous readers of the
// public site: the free plan's manual, for the line's version. Every topic is
// rendered, filtered and checked here with OpenD's own code, so the server
// only looks things up.
import { writeFile } from 'node:fs/promises';
import { gzipSync } from 'node:zlib';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

const [opendDir, manualDir, out, ref] = process.argv.slice(2);
if (!opendDir || !manualDir || !out) {
  console.error('usage: node help-bundle.mjs <opend-dir> <manual-dir> <out.json.gz> [git-ref]');
  process.exit(2);
}

const load = (pkg) => import(pathToFileURL(join(resolve(opendDir), 'packages', pkg, 'dist', 'index.js')).href);
const { buildRelease, readDirectory, readGitRef } = await load('build');
const { compileRoutes, readerPolicy, viewRelease } = await load('filter');
const { navNeighbours, renderTopic } = await load('render-html');
const { displayText, firstChild } = await load('model');

/** Bumped when the bundle's shape changes; the server refuses other formats. */
const FORMAT = 1;
/** Links between topics are rendered under this base; the server turns them into in-drawer links. */
const BASE = 'https://manual.openv.invalid/';
/** The plan whose manual every workspace reads, as on the public docs site. */
const PRODUCTS = ['free'];

// git runs in the manual's folder, so paths are relative to it; the folder
// only has to exist in the work tree, not be checked out at the ref.
const tree = ref ? await readGitRef(resolve(manualDir), ref) : await readDirectory(resolve(manualDir));

const build = buildRelease(tree);
const release = build.release;
const errors = build.diagnostics.filter((d) => d.severity === 'error');
if (!release || errors.length) {
  for (const d of errors) console.error(`${d.file ?? ''}: ${d.code}: ${d.message}`);
  console.error(`help-bundle: the manual${ref ? ` at ${ref}` : ''} did not build`);
  process.exit(1);
}

const line = String(release.release).split('.').slice(0, 2).join('.');
const view = viewRelease(
  release,
  [...build.buildPolicies, readerPolicy({ products: PRODUCTS, features: [], version: line })],
  { resolveChoices: true },
);

/** Whether an element with this id is in the tree (a fragment is kept only then). */
const hasId = (node, id) =>
  node.type === 'element' && (node.attrs.id === id || node.children.some((c) => hasId(c, id)));

const topics = {};
for (const topicId of view.topicIds()) {
  const topic = view.topic(topicId);
  const shortdesc = firstChild(topic.body, 'shortdesc');
  topics[topicId] = {
    title: topic.title,
    shortdesc: shortdesc ? displayText(shortdesc) : '',
    html: renderTopic(view, topic, { base: BASE }),
    related: navNeighbours(view, topicId).map((e) => ({ topic_id: e.topicId, title: e.title })),
    // Plain text, for search.
    text: displayText(topic.body),
  };
}

const apps = {};
for (const [name, app] of Object.entries(release.contexts ?? {})) {
  // Each key's target is the first one this reader may see, as OpenD's
  // resolveContext picks it, so the server never needs the conditions.
  const keys = {};
  for (const [key, targets] of Object.entries(app.keys)) {
    const target = targets.find((t) => view.includes(t.conditions) && view.isVisible(t.topicId));
    if (!target) continue;
    const body = view.topic(target.topicId)?.body;
    keys[key] = { topic_id: target.topicId };
    if (target.fragment && body && hasId(body, target.fragment)) keys[key].fragment = target.fragment;
  }
  apps[name] = {
    default: app.default ?? '',
    // Already in match order: the most specific route first.
    routes: compileRoutes(app.routes).map((r) => ({
      key: r.key,
      segments: r.segments.map((s) => (s.kind === 'literal' ? s.value : s.kind === 'one' ? '*' : '**')),
    })),
    keys,
  };
}

const bundle = { format: FORMAT, base: BASE, line, release: release.release, title: release.title, apps, topics };
await writeFile(out, gzipSync(JSON.stringify(bundle), { level: 9 }));
console.log(`help-bundle: ${line} (${Object.keys(topics).length} topics${ref ? `, from ${ref}` : ''}) -> ${out}`);
