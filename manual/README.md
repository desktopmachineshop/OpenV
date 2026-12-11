# manual: the OpenV user manual

The user manual as an [OpenD](https://github.com/desktopmachineshop/OpenD)
DITA project, one release line per OpenV minor version. The server image
carries it as help bundles (`scripts/manual/help-bundle.sh`), from which
the server answers the topics the app's help opens by context key. `docs/plans/opend-help.md` is the plan that moves the app's help onto
it, and `docs/docs-maintenance.md` the rules for keeping it current.
`go run ./internal/tools/areas which <path>` names a file's area.

## Areas

| Area (`docs/areas.json`) | Files here |
|---|---|
| frontend-shell | `**` |

## Map

| Glob | What it holds |
|---|---|
| `opend.config.yaml` | the project: title, map, `release:` (the major.minor line this branch documents, stamped by Promote to release), the `product` values (OpenV plan families) |
| `help-contexts.yaml` | the `openv-web` app's routes to context keys, and its default key `start` |
| `preview-contexts.yaml` | sample readers for `opend preview manual --as <name>`, one per plan family |
| `../scripts/manual/help-bundle.sh` | writes the bundles the server reads (`OPENV_HELP_DIR`, default `./help`): this tree's line and the older `docs/*` lines |
| `filters/publish.ditaval` | the build-time filter: `audience="internal"` never publishes |
| `maps/manual.ditamap` | the navigation: one chapter topic per chapter, its sections beneath it (generated) |
| `topics/<chapter>/index.dita` | a chapter's introduction (generated) |
| `topics/<chapter>/<section>.dita` | one topic per `##` section of a chapter (generated) |
| `../frontend/public/manual-images/<chapter>/*.webp` | the screenshots the chapters show, served by the frontend at `/manual-images/` |
| `redirects.json` | each old `/manual/<slug>` and `/manual/<slug>#<heading>` link and the topic page it becomes (generated) |

## Invariants

- **One source.** Until the help drawer reads from OpenD, the app serves the
  markdown chapters in `frontend/src/manual/chapters`, and the generated
  files here are `scripts/manual/docs.py sync`'s output from them. Edit
  the chapter, then sync; never edit a generated file by hand. Once the
  drawer ships, the chapters go and the topics here become the source.
- **Context keys are stable.** A key in `resourceid` or
  `help-contexts.yaml` is what the app sends; renaming one breaks help
  for every release that sends it. Keys are dotted from general to specific
  (`vv.runs`), and fall back to their parents.
- **Docs describe the code beside them.** The manual on master documents
  master; each released line is a branch, `docs/<major.minor>`.

## Recipes

**Change the manual.** Edit the chapter in `frontend/src/manual/chapters`,
then `python3 scripts/manual/docs.py sync` and
`scripts/manual/validate.sh`.

**Add a screenshot.** Save it as WebP under
`frontend/public/manual-images/<chapter>/<name>.webp` (the frontend serves
it at `/manual-images/...`, so the CSP's `img-src 'self'` allows it), then
put it on a line of its own in the chapter, after the paragraph or list it
illustrates, with a blank line on either side:
`![The caption, one sentence.](/manual-images/<chapter>/<name>.webp)`.
The caption is the image's alt text and shows beneath it. `docs.py sync`
makes it a `<fig>`, and refuses an image from anywhere else; the help
server keeps only images under `/manual-images/` (`internal/domain/help`).
Take it from a stack seeded with fictional data (the CNC mill sample and
made-up people at `example.com`), at a 1280×800 viewport, scale factor 1,
light theme, locale en-GB, and crop to the part of the screen the text
describes.

Where the text tells the reader to press something, mark it: an orange
outline with a numbered badge on each control the text names, and the
caption naming them in the same order (`① Edit, ② the ⋯ menu, …`). When the
control is small or far from the screenshot showing it, add a close-up
after the instruction: a crop around the marked control and a little of
what surrounds it, taken at scale factor 2 so it stays sharp when shown
larger.

**Give a section a context key.** Add it to `CHAPTER_KEYS` or
`SECTION_KEYS` in `scripts/manual/docs.py`, sync, and (for a page) map the
page's route in `help-contexts.yaml`.

**Give a tab, section or button its own help.** Tag the section that
describes it with a key (above), then put the key on the element in the
app: `data-help-pane="settings.members"` on a tab and its panel,
`data-help-key="settings.share-links"` on a section, field or button. The
help panel sends them as OpenD's activity signals (focus, then the last
button pressed, then the tab, then the page) and opens the most specific
one the manual has (`frontend/src/hooks/useHelpActivity.ts`). An untagged
child key falls back to its parent, so a tab can be marked before its topic
exists.

**See what the help panel serves.** `scripts/manual/help-bundle.sh help`
writes the bundles into `./help`, which a server started from the
repository root reads.

**Read it as a reader would.** `opend preview manual --as business`, with
the OpenD CLI that `scripts/manual/validate.sh` builds into `.cache/opend`:
`node .cache/opend/packages/cli/dist/bin.js preview manual`.

## Guards

- **Generated files match the chapters.**
  `python3 scripts/manual/docs.py sync --check` (also in `make check-fast`)
- **OpenD validates the project**, 0 errors and 0 warnings.
  `scripts/manual/validate.sh`
- **A pull request that changes what users see changes the manual.**
  `python3 scripts/manual/docs.py check-pr --base <merge base>`, or the
  `no-docs-change` label
