# Plan: OpenV help on OpenD, one click from every screen

Move the user manual and the in-app help onto OpenD-hosted docs, served for
the release each workspace is on, and retire the manual compiled into the
frontend. Status: **in progress**.

**Changed in December 2026: no docs site.** OpenD-hosted is shut down to
save its running cost, so the help no longer comes from openv.opend.app.
OpenD still builds the manual, at image build time:
`scripts/manual/help-bundle.sh` (run by `Dockerfile.api`) renders this
tree's line and the older `docs/*` lines, up to 12, for the free plan, as
the public site showed them, into one bundle per line. The server reads them
from `OPENV_HELP_DIR` (default `./help`) and answers `/help/context`,
`/help/topic` and `/help/search` itself (`internal/domain/help`, a port of
OpenD's context resolution and search, with light stemming in place of the
site's Postgres search). `OPENV_DOCS_URL`, `OPENV_DOCS_EMBED_SECRET` and
`OPENV_DOCS_ADMIN_TOKEN` are gone, and the drawer's "Open in the docs" link
with them. Decisions 1 to 5 still hold, with the bundles in place of the
site's API; decision 6 (a public site) and workstream A are withdrawn, and
G's redirect target is to be decided. The text below is the plan as it was.

Decided:
- the docs source lives in this repository under `manual/`;
- docs.openv.app is a public site that shows the latest line by default,
  with a version menu to switch lines;
- help is drawn natively in OpenV's own drawer, through OpenV's backend;
- the docs site is a **shared** OpenD-hosted site (plan `oss`, OpenD-hosted
  ADR 0004) at `https://openv.opend.app`: shared plans take no custom
  domain, which the native drawer does not need, since OpenV's server is
  the only caller;
- **no secrets cross between the two:** OpenV reads the site's public view,
  anonymously, asking for the workspace's line. The only setting is
  `OPENV_DOCS_URL`. Per-plan content (an embed secret and a reader per
  profile, decision 2) stays available for when the manual needs it.

## Where we start

- **The manual** is 16 markdown chapters compiled into the frontend
  (`frontend/src/manual`). `ManualView` serves them at `/manual` with
  substring search in the browser. openv-hosted pre-renders them for the
  sitemap and `llms.txt`.
- **Context help** is `HelpSidebar`, a summary card per page.
  - It shows 13 topics from `helpTopics.ts`; "Learn more" opens a whole
    chapter in a new tab.
  - These project pages have no topic: evidence, impact, review, todos
    and team.
  - These Navbar pages have no "?" button: org settings, runs, admin and
    What's new.
- **OpenD** already provides what we need:
  - context keys on topics (`resourceid`), each falling back to its parent
    and then to the app default, and never to a topic the reader can't see;
  - per-reader filtering by products, features and version;
  - a JSON help API (`/api/v1/help/context`, `/topics`, `/search`) behind
    short-lived HS256 embed tokens signed by the host app's backend;
  - activity signals (OpenD ADR 0018): beside the view, a context request
    may name the `focus` (the field or section in use), the `action` (the
    button pressed last) and the `pane` (the tab or dialog). OpenD tries
    them in that order, each with its parents, before the view, never
    reveals a hidden topic through one, and says which `signal` answered.

## Decisions

1. **Draw help natively, through OpenV's backend.** *(Decided.)* The browser
   calls only OpenV; OpenV's API calls OpenD's JSON help API and returns
   sanitized topics that render in OpenV's own drawer.
   - What it buys: OpenV's CSP and `X-Frame-Options` are untouched, no
     third-party cookie is needed, and the embed secret never reaches the
     browser.
   - The alternative is OpenD's iframe panel. It is quicker to ship, but
     needs `frame-src`/`script-src` for the docs origin and is styled by
     the docs theme, not by the app.
2. **Service readers per profile** *(optional; off without
   `OPENV_DOCS_EMBED_SECRET`)*. OpenD only exchanges tokens for
   registered readers, and what a reader may see is set per organization.
   So OpenV signs tokens for one reader per *profile*, not per user.
   - A profile is the docs version × the plan family.
   - Each profile is one OpenD organization with entitlements
     `{version, products: [plan]}`, upserted through OpenD's
     entitlement-sync API on first use.
   - There is no per-user sync, and responses are cacheable per profile.
3. **Source in this repository, `manual/`.** *(Decided.)* The docs change
   in the same pull request as the code. CI holds the two together.
   Releases publish the docs.
4. **Keys come from `pages.ts`.** Each page sends its context key. In-page
   help links send child keys (`vv.coverage`), which fall back to the
   page's key until their topic exists.
5. **Help follows the activity on the page.** *(Decided, done.)* The app
   uses OpenD's activity signals rather than a finer `key` per element.
   - `frontend/src/hooks/useHelpActivity.ts` does what OpenD's widget does
     for an iframe host: capturing `focusin` and `click` listeners read
     `data-help-key` (focus, and action on a press inside it) and
     `data-help-pane`, ignore anything inside `data-help-ui` (the panel and
     the ? buttons), and start afresh on each route.
   - The drawer sends them with the path; the proxy forwards those that are
     context keys (at most 256 characters) and passes back `signal`.
   - While open, the drawer follows a change after 250 ms, and stops once
     the reader follows a link or searches, until the route changes or it
     opens again (OpenD's "until the reader takes over").
   - Only author-chosen keys leave the page, never field values or text.
   - Gated by the `help-activity` feature key, on the route and the panel.
   - Marked: the forms, fields, buttons, tabs, dialogs and drawers of every
     page with a help panel, each with the key of the manual section that
     describes it (`SECTION_KEYS` in `scripts/manual/docs.py`), or a child
     of one that falls back to it. Read-only content is left unmarked.
     `HelpLink`s (decision 4) stay for explicit "what is this?" links;
     activity covers where the reader already is.
6. **Public site.** *(Decided.)* docs.openv.app serves anonymous visitors
   the public entitlements: the free plan, on the line labelled *latest* by
   default, with the version menu to read any other public line. That keeps
   the manual's search traffic and serves self-hosters.

## Versions

- **The docs version is the version the workspace is on:**
  - nightly: the latest release;
  - stable: the stable release;
  - a member with preview on: the next stable release;
  - dedicated and self-hosted instances: their `OPENV_VERSION`.
- **One docs line per minor version.** Promote to release stamps
  `release:` and pushes the shipped commit to `docs/<major.minor>`, which
  OpenD publishes (`releaseRefs: ['docs/*']`). A patch release moves its
  line on. Master is never published.
- **Release gating needs no conditions:** the 0.21 line only describes
  0.21. If a line is not live yet, the backend falls back to the newest
  older live line and says which it shows.
- **The public site** uses OpenD's version picker (OpenD ADR 0016), a
  `<details>` menu that works without script. The repository is on `minor`
  release lines (OpenD PR #39), so a chosen version serves that minor's
  own build. The picker is in `live` mode and the public version is
  `latest`, so the site follows releases by itself: each `docs/<minor>`
  build joins the menu and becomes the default once live. Nothing in the
  release workflow calls the docs site.
- **The in-app help** asks the public help API for `version=<line>`; the
  site answers from that line, or from its default when the line is not
  live yet, and names the line it served in `OpenD-Release-Line`.
- **Inside the app** there is no menu: the drawer reads *"Docs for OpenV
  0.21 · stable channel"*, with a link to other versions on the public site.

## The experience: one click from every screen

| Surface | One click opens |
|---|---|
| "?" in every shell, and the `?` / F1 key | the current page's topic, in the drawer |
| `HelpLink` beside section headings, empty states, dialogs, wizard steps | that element's key (`vv.coverage`, `guided.step.scope`) |
| Quality findings, `QualityBadge` | the rule's topic (`quality.rule.<id>`) |
| Error toasts, run failure classes | `errors.<code>` |
| Disabled and plan-gated controls | why it is off and how to get it (`plans.*`) |
| "?" while working in a tab, section or field marked `data-help-pane` / `data-help-key` | that tab's, section's or button's topic, falling back to the page's (decision 5) |

- **The drawer** shows the topic, scrolled to its section, with "In this
  section" and search over what this workspace may see. It follows the
  route, and the tab, section and button in use, while it is open.
- **"Open full manual"** goes to an in-app `/manual/<topicId>` reader with
  the navigation tree, never a new tab.

## Workstreams

| | Work | Repo | State |
|---|---|---|---|
| A | OpenD-hosted **shared** tenant `openv` (plan `oss`) at `https://openv.opend.app`:<br>• repo `desktopmachineshop/OpenV` through the GitHub app, `docsPath: manual`, `releaseRefs: ['docs/*']`<br>• public; minor release lines; picker `live`, public version `latest`, all declared in `manual/opend.config.yaml`<br>• `OPENV_DOCS_URL` on OpenV's Railway service, nothing else | openv-hosted ops | tenant **created**, GitHub app installed; the site connects itself and takes its settings from the `site:` block of `manual/opend.config.yaml` (OpenD ADR 0017) |
| B | The manual as DITA: one topic per section, context keys, `help-contexts.yaml`, `redirects.json` for the old links | openv | **done**, generated from the chapters until D ships |
| C | Help proxy (`internal/domain/help`, the `help-docs` capability, `OPENV_DOCS_*`):<br>• `GET /api/v1/orgs/{id}/help/{context,topic,search}` (nav to come)<br>• profile and version, embed token, allowlist sanitize, links rewritten to `/manual/…`, image proxy<br>• per-profile cache, graceful "help unavailable" | openv | **done**, without the image proxy and nav; off until `OPENV_DOCS_URL` is set (public mode without the embed secret) |
| D' | Turn it on: the `manual-help` feature key on the routes and the panel, its release note, the manual's help section, and public mode (no secret) for the help service | openv | **done** in the switch-on PR |
| D | Frontend:<br>• `HelpSidebar` on the proxy<br>• `HelpLink` and `useHelp()`, "?" on every shell<br>• `help.key` in `pages.ts`<br>• native `/manual` reader<br>• behind the `opend-help` feature key | openv | **drawer done** (`DocsHelp` in `HelpSidebar`, on the `help-docs` capability); `HelpLink`, "?" on every shell, the `/manual` reader and the feature key to do. The key and its release note come with the PR that turns help on for openv.app, once A exists |
| E1 | `GET /api/v1/help/nav` for embed tokens | opend | **done** (OpenD #39) |
| E2 | Public context redirect `/context/<app>/<key>`, at the version the request is served, for self-hosted OpenV | opend | **done** (OpenD #39) |
| E3 | Release lines by `minor` as well as `major`, per repository | opend | **done** (OpenD #39) |
| E4 | The public version menu | opend | **done** by OpenD's own version picker (#34); OpenV's release workflow sets its list and the public version once the tenant (A) exists |
| F | Guards: the *Docs* job, `make check`/`check-fast`, the promote steps (`docs/docs-maintenance.md`) | openv | **done**; key resolution for `pages.ts` and `HelpLink` comes with D |
| G | Retire:<br>• delete `frontend/src/manual`, `helpTopics.ts` and the site pre-render of the manual, here and in openv-hosted<br>• 301 `/manual/*` to docs.openv.app; sitemap and `llms.txt` there<br>• flip the source to `manual/` and drop `docs.py sync` | openv, openv-hosted | after stable carries `opend-help` |
| D2 | Activity signals: `useHelpActivity`, the drawer following it, `focus`/`action`/`pane` through the proxy, `data-help-*` markup on every page with a help panel, behind `help-activity` | openv | **done**; new controls are marked as they are added |
| H | Requirements:<br>• help for the current screen in one action from every signed-in page<br>• help served for the workspace's release<br>• public version menu<br>• docs gate on promotion<br>• a design item for the proxy, a Playwright help journey<br>• a baseline | OpenV, OpenD projects | with C/D and E |

## Order

1. A and E3, then the site goes live from `docs/0.x` with B's content.
2. C and D behind `opend-help`, with E1, on nightly and staging.
3. `HelpLink`s across the UI, with authors writing the child topics.
4. The site's picker on `live` and public version `latest` (OpenD), so releases need no calls to it.
5. G, once stable carries `opend-help`.

## Risks

- **Gated images** need a docs session. The proxy holds one embed session
  per profile, or the manual keeps gated images out.
- **Profile count** is lines × plan families. Lines retire as stable moves
  on.
- **Public mode serves the public view:** content gated by plan stays
  hidden from every workspace until the embed secret is set.
- **The embed secret**, when used, signs in as any reader of the tenant. The tenant
  only hosts this manual; rotate the secret through the ops API.
