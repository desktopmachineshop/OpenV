# OpenV — agent working conventions

## Source of truth

The live OpenV instance is the source of truth for **what** this platform
must do:

- **Instance**: https://openv.app (API: https://api.openv.app)
- **Workspace**: Desktop Machine Shop
- **Project**: OpenV (requirements, traceability links, V&V evidence)

The requirements are split in two projects, as the code is split across
repositories (`docs/plans/hosted-edition-separation.md`). **OpenV** holds
what the open-source product does, for every install. **OpenV - Hosted**
holds what only openv.app adds: billing and plan tiers, per-workspace
release channels, the community product pool, the open-source showcase,
visitor analytics and the marketing site. Work on those goes there, and
links between the two cross projects. Both carry the refs the single
project had, but each mints new refs from its own counters, so a new ref
names an artifact only within its project: say which project when citing
one across the split.

Repository instruction files — this file and `.github/instructions/*.md` —
define only **how** to work: architecture rules, coding style, process.
Where a requirement statement in a repo file disagrees with the live OpenV
project, the OpenV project wins. `examples/openv-multi-agent-suite/`
is the historical bootstrap seed, not a live document.

## Keeping the requirements project current

Any change that alters what the platform does — a new capability, a changed
behavior, a dropped feature — must be reflected in the OpenV project
(OpenV - Hosted, for a hosted-only change) as part of the same piece of
work, not batched for later:

- add or update artifacts (requirements, design items, test cases) and their
  traceability links;
- record verification evidence (test runs) when a requirement's verification
  lands;
- capture a baseline after any coherent set of changes.

Two paths reach the live project, and both authenticate with the same
workspace runner key:

- The **`openv` MCP tools** (`.mcp.json` starts `openv-mcp` in this repo) are
  the normal way to do the work in session: `get_project_map` to orient,
  `create_artifact` / `update_artifact` / `create_link` to edit,
  `create_test_run` + `record_test_result` + `close_test_run` for evidence,
  `get_vv_coverage` and `get_vv_gaps` to check V&V, `create_baseline` to
  snapshot. Writes made
  with a runner key land directly — they are your edits, not agent proposals.
- **`scripts/openv/sync.py`** — stdlib-only Python 3, so it runs from any
  machine or session with no build step — covers the rest: `bootstrap`,
  `vv`, `status`, `export`, and `sync.py api METHOD PATH [JSON]` for any
  endpoint without a tool or subcommand.

Requirement **wording** follows the project's quality rule set, not personal
taste: `get_quality_rules` names the convention in force (the OpenV
project writes ISO/IEC/IEEE 29148 "shall": *the system shall …*), and
`get_quality_findings` lints a draft before you save it. Note that the
`priority` attribute is MoSCoW — `must` / `should` / `could` — which is a
separate vocabulary from the normative keyword in the body; do not mix them.

See `docs/requirements-maintenance.md` for the process and
`docs/api-spec.md` for the endpoints.

Credentials come from environment variables: `OPENV_API_URL` plus
`OPENV_API_TOKEN`, a workspace runner key minted under Settings → Runners →
Workspace keys. It is scoped to one workspace, stored hashed, and revocable,
so prefer it to `OPENV_EMAIL` / `OPENV_PASSWORD` — those are still accepted,
and are required only by `register` and `bootstrap`, which create accounts
and workspaces. Never commit any of them. In Claude Code cloud sessions they
belong in the cloud environment configuration, which must also allow network
egress to `*.up.railway.app`; variables are injected at session start, so a
new one only reaches the next session.

## Deployment

Railway deploys the `release` branch, not `master`. Merges to `master`
deploy nothing; shipping means running the **Promote to release** workflow
(`.github/workflows/promote-release.yml`). See `docs/railway.md`.

Every pull request adds a customer-facing bullet under `## Unreleased` in
`RELEASE_NOTES.md` (what a workspace member will notice, not how it was
built), filed under `### New features`, `### Security fixes`,
`### Maintenance updates` or `### Bug fixes`; the *Release notes* CI job
refuses one that does not, or one that sits under no group, unless the PR
carries the `no-release-notes` label. Promotion cuts those bullets into a new semantic-version section the
app announces to every account, and the group they are in decides the bump:
a new feature is a minor release, security fixes, maintenance and fixes
alone are a patch, and a release with a security fix also becomes the
stable release the day it ships.
See `CONTRIBUTING.md` for the shape and `docs/railway.md` for the pipeline.

The release structure (nightly and stable channels, staging, what each plan
gets) is `docs/release-policy.md`. A bullet under `### New features` is a
change stable-channel workspaces wait for: it registers a feature key in
`internal/domain/release/features.go` with the version it ships in and
gates its code and UI on that key. The monthly *Cut stable release*
workflow designates a soaked release as the stable one by a marker line
under its heading; nothing else about the notes changes.

**Never run Promote to release without the maintainer explicitly asking for
that release.** Each promotion rebuilds both Railway services, which
currently costs more in build minutes than real usage does. Releases are
batched — nightly or weekly — at the maintainer's discretion. Merging to
`master` is the normal end of a piece of work: say what is merged and
waiting, then leave promotion alone unless asked. Approval to merge is not
approval to promote.

## GitHub Actions in November 2026

Until 1 December 2026, GitHub Actions does not start jobs on the private
repositories (`OpenV-hosted`, `dms-id`, `OpenD-hosted`): a run fails within
seconds and leaves no log (first seen on 14 November; the cause is on the
GitHub account, not in the code). This repository is public and its
Actions work, so its CI still gates every merge and every promotion. The
maintainer's instruction of 17 November 2026, for this month only, is to
skip the Actions that fail this way:

- **Promote to release** cuts and tags the release, opens the pull request
  on `OpenV-hosted`'s `release` branch, then fails at *Ship the release to
  openv.app*, because that step waits for CI there. Finish it by hand:
  merge `OpenV-hosted`'s `main` into the pull request's branch if `main`
  has changes to ship (keep the branch's `OPENV_VERSION`), run both jobs
  of that repository's `ci.yml` yourself on the result, merge the pull
  request with a merge commit, then check that `api.openv.app/health` and
  `openv.app/build.json` name the release commit.
- This changes nothing about when to promote: only when the maintainer
  asks for that release.

Delete this section in December, or as soon as a run on `OpenV-hosted`
completes normally.

## The user manual

The user manual travels with the code (`docs/docs-maintenance.md`). It is
the OpenD project in `manual/`, built into the server image with one
release line per minor version, so each workspace reads the manual for the
version it is on. `docs/plans/opend-help.md` moves the app's help onto it.

- **A pull request that changes what users see updates the manual.** That
  means a new feature, a page, a feature key or a changed behaviour. The
  *Docs* CI job refuses one that doesn't, unless it carries the
  `no-docs-change` label.
- **Until the help drawer moves, edit the chapters.** The chapters are in
  `frontend/src/manual/chapters`. Then run
  `python3 scripts/manual/docs.py sync` to regenerate `manual/`.
- **The manual on master describes master.** Context keys are an
  interface: add them, never rename them.
- **Promotion carries the docs.** It refuses a master whose *Docs* check is
  red. The release commit stamps `manual/opend.config.yaml`. The shipped
  commit goes to `docs/<major.minor>`, which later images bundle as an older
  line.
- **Before asking for a release,** read the manual's topic for each new
  feature going out. Never push to a `docs/*` branch by hand: corrections
  land on master and are cherry-picked onto the lines still served.

## Where things live

`docs/areas.json` divides the repository into 12 areas, each a slice of the
product through every layer, with a glossary of the words the UI and the
code use differently (workspace and org, crew and team, runner and worker).
`go run ./internal/tools/areas which <path>` names the area a file belongs
to, or a new one would. Eleven directories hold an area guide, a `README.md`
(a map, the invariants, recipes for the common changes, the guards) and a
`CLAUDE.md` (what to run before finishing there, and what not to do):

- `cmd/server/`: the composition root and its boot stages
- `internal/api/`: the handlers, routes and HTTP plumbing
- `internal/persistence/postgres/`: the repositories and migrations
- `internal/domain/`: the domain packages
- `internal/runner/`: the runner, and `internal/mcp/` with it
- `internal/notify/`: notifications and the other background services
- `frontend/src/`: the app
- `frontend/src/api/`: the API client
- `e2e/`: the Playwright journeys
- `scripts/`: the scripts, `.github/workflows/` and the `Makefile` gates
- `manual/`: the user manual, an OpenD project

## Before you finish

From the repository root, after the area's own commands in its `CLAUDE.md`:

- `make check-fast` while working: gofmt, go vet, the changed Go packages
  and their importers, the architecture rules, the frontend type check, the
  CSS order and a build with its bundle check, in under a minute with no
  Docker.
- `make check` before pushing: the gates CI runs, without Docker. Set
  `OPENV_TEST_DATABASE_URL` to a throwaway Postgres to include the database
  tests, the boot harness and the API tour; pass `NO_RELEASE_NOTES=1` for a
  pull request labelled `no-release-notes`, and the labels of a refactor in
  `LABELS`, as in
  `make check NO_RELEASE_NOTES=1 LABELS="refactor refactor:tooling no-release-notes"`.
  Likewise `NO_DOCS_CHANGE=1` for a pull request labelled `no-docs-change`,
  and `SKIP_OPEND=1` offline (OpenD's validation of the manual needs
  network the first time).
- After a change to the Refactor guard or its lists:
  `python3 scripts/refactor/refactor_guard_test.py`.
