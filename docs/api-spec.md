# OpenV API Specification (v1)

## Base URL

```
http://localhost:8080/api/v1
```

## Content-Type

All requests and responses use `application/json` unless noted (attachment
upload/download, connector bundle download, SSE streams).

## Times

Times are RFC 3339. A time sent with an offset as an evidence bundle's
`captured_at`, a work item's `due_date`, an interview invite's `expires_at`
or a share link's `expires_at` is stored as the instant it names and read
back in UTC: `2026-01-15T09:30:00+01:00` reads back `2026-01-15T08:30:00Z`,
though the create's own answer echoes it as sent, and a share link closes
at that instant. A workspace invitation's `expires_at`, which the server
sets, is stored the same way.

## Authentication

Every request is authenticated by the middleware in
`internal/api/authmiddleware.go` as one of four principals. Only these paths are
open (no credentials): `/health`, `/metrics` (carries its own optional
`OPENV_METRICS_TOKEN` bearer gate), `/api/v1/auth/*`, and `/api/v1/public/*`;
and the remote MCP endpoint's `/.well-known/oauth-*`, `/oauth/*` and `/mcp`,
which authenticate their own callers (section 5).

### 1. Human users — session cookie

`POST /api/v1/auth/register` or `POST /api/v1/auth/login` sets the
`openv_session` cookie (HttpOnly, SameSite=Lax; `Secure` when
`SECURE_COOKIES` is `true`, in any case, or `1`). The first user ever
registered becomes the platform admin. Optional **Google OIDC** sign-in is
enabled by setting `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` (redirect URI:
`${PUBLIC_URL}/api/v1/auth/google/callback`); `GET /api/v1/auth/config` tells
the login page whether the button should appear.
Generic **OIDC single sign-on** is enabled by `OPENV_OIDC_ISSUER` and
`OPENV_OIDC_CLIENT_ID` (`docs/env-vars.md`). With `OPENV_OIDC_ONLY=true` it
is the only way in: `GET /api/v1/auth/config` answers `oidc_only: true`
with `password_enabled` and `google_enabled` false, and register, login and
both Google routes answer `403 {"code":"sso_only"}`. Linking the provider to
an account made with a password (`/api/v1/auth/link`) stays open, and so do
the password reset routes, for someone who forgot the password that link
asks for: a reset only sets the password, signs nobody in, and password
sign-in still refuses. With OIDC configured the provider may also remove an
account (`POST /api/v1/auth/oidc/account-deletion`, below).

**Active workspace (`X-Org-ID`)** — every session request runs in the context
of one organization ("workspace"). The `X-Org-ID` header selects it; the
middleware validates membership and falls back to the session's stored active
org (`POST /orgs/{id}/activate`), then to the user's personal org (created
automatically at signup). An invalid header degrades to the fallback instead
of failing the request.

### 2. Agent runs — Bearer run token

Each queued agent run is issued a single-run token (stored hashed). The
worker passes it to the agent process, which calls back with
`Authorization: Bearer <run-token>`. A run authenticates as an
editor-equivalent principal **inside its own project only**: another
project's routes answer it as a project no row has (`404` `project not
found`, or the looked-up resource's own not-found), its own project's owner
routes `403` `agent runs act at most as a project editor`, and it creates no
project (`POST /projects`, `/projects/import` and `/templates/{id}/projects`
answer it `403` `agent runs cannot create projects`, REQ-42); `GET
/projects` lists it its own project alone (`[]` for a run with no project).
Runs with
`write_mode: proposal` have their writes diverted into the proposal queue
(HTTP 202 with a proposal receipt) instead of being applied, and launch no
run: every route that sets one going, or arms one, answers them `403`
`proposal-mode agent runs cannot launch agent runs` before any lookup
(`POST /agents/{slug}/runs`, `/test-runs/{id}/agent-run`, `/agent-runs/{id}/retry`,
`/automations/{id}/run-now`, a guided session's chat message, kickoff and
nudge, and `/projects/{id}/interviews` and `/interviews/{id}/invites`,
since an interview names the interviewer whose run each message its
invite's participant posts launches), and `/projects/{id}/draft-test-cases`
`403` `proposal-mode agent runs cannot draft test cases` (REQ-21, REQ-75).
A run another run's token launches records
the launching run as its `parent_run_id`, so the
launching run's `/agent-runs/{id}/tree` lists it to a reader who could open
it by itself: the tree leaves out a run below its root that its reader
could not open, such as the unscoped run a project's run launched, which
only the workspace's admins read, and every run below that one. Each claim hands
the worker a freshly minted token, and the token stops authenticating (`401`)
as soon as the run finishes, is finalised after review, or is released back to
the queue; a released run's next claim issues a new one. A run token never
reviews a proposal, its own run's or another's: approve and reject answer it
`403` (REQ-21). The runner reads a claimed run's repository connections with
the run's token (`GET /projects/{id}/repo-connections`, read only, its own
project's), whose answer carries the local paths of the member whose personal
runner key claimed the run, and none for a run a workspace key holds.

### 3. Workers — Bearer org-scoped worker key

Runners (`agentd`) authenticate with `Authorization: Bearer <worker-key>`.
Keys are org-scoped rows in `worker_keys` (stored hashed):

- **Workspace keys** — minted by org admins (Settings → Worker Keys).
- **Personal runner keys** — one per member (`worker_keys.user_id` set);
  minted via `/orgs/{id}/my-runner-key` or the Agent Connector pairing flow.
  A personal key claims the runs its owner launched and the ownerless ones
  (board, automation) its owner could see: any of the
  workspace's for a workspace admin, otherwise those in a project the owner
  holds a role in; an ownerless run with no project, which only workspace
  admins see, is left to them and to workspace keys. A run a key launches
  records no launcher, so it routes as ownerless too: one with no project
  that a member's own personal key launched is not taken by that member's
  runner unless the member is a workspace admin. The run lifecycle calls
  (start, logs, finish, release) answer a personal key `404` on any other
  run, except the one its runner claimed, which it reaches while the run is
  claimed or running, whoever can see it meanwhile: a run whose project is
  deleted has no project, and the runner of a member who is no workspace
  admin still reads its cancel and reports it cancelled.
- **Session keys** — a personal key bound to a transient runner lease
  (`worker_keys.session_id` set), minted when a member leases a pool node and
  revoked when the lease ends. It routes like any personal key; it is kept
  distinct so leasing a cloud runner never rotates the member's own connector
  key.

A worker principal passes project checks only for projects belonging to its
own org; another org's project answers it as one no row has (`404`). There a
workspace key passes every project check up to an editor's
(REQ-42's workspace-wide editor rights) and gets the project's `403` on an
owner's, as a project editor does, while a personal key (a session key among
them) is its holder acting, reads included: it passes only where its holder
would, as an admin of the workspace or with a project role that meets the
route's (REQ-16); otherwise it gets what its holder's session gets, `404`
`project not found` where the holder has no role (as for a project no row
has) and the project's `403` where the holder's role falls short, and the
project list (`GET /projects`) gives it the projects its holder's own
session lists. A worker key creates a project in its own workspace (`POST
/projects`, `/projects/import` and `/templates/{id}/projects`), past the same
read-only gate and project maximum as a person. A personal key's holder
becomes the project's owner, as when they create it signed in, and must
still be a member of the workspace: `403` `this runner key's holder is not a
member of the workspace` otherwise. A workspace key has no person behind it,
so its project gets no owner of its own: the workspace's admins hold an
owner's rights on it, as on every project of the workspace, and the key
keeps its editor's rights there.

### 3a. Runner pool nodes — Bearer `RUNNER_POOL_KEY`

Transient runner pool nodes present the deployment-wide `RUNNER_POOL_KEY`.
This principal has **no workspace and no user**: it may call the
`/api/v1/runner-pool/*` endpoints and nothing else. A node gains a workspace
identity only by being leased, and then authenticates as the lease's session
key like any other runner.

### 4. Legacy `WORKER_API_KEY`

A raw `WORKER_API_KEY` in the API server environment keeps old deployments
working: at startup it is registered as a workspace key for the bootstrap
org, named `env-bootstrap`, once a personal workspace exists to hold it, and
until then the middleware accepts the raw env value directly (resolving it
to the bootstrap org). Once a key row holds the value, the row decides:
revoked on the Runners tab (`DELETE /orgs/{id}/worker-keys/{keyId}`), the
value answers `401` `invalid token`, as any revoked key does, even while the
environment still holds it. A restart with the same value leaves the key
revoked, registers nothing and logs a warning; only a new value registers a
new key. The value is used exactly as set, like every credential the server
reads: spaces or a line break around it are not trimmed, and the server
names such a key in its boot log, never printing it.


### 5. Connected apps — the remote MCP endpoint and its OAuth

A member attaches an AI client (Claude, Cursor, any client that speaks MCP's
Streamable HTTP transport and its authorization profile) to one or more of
their workspaces by giving the client the endpoint `${PUBLIC_URL}/mcp`
(REQ-44). No runner, no binary and no key to copy: the client discovers the
authorization server from the endpoint's `401`, registers itself, sends the
member to approve it, and holds a token that acts as that member in those
workspaces, which the member can change later without connecting again.

- **Where it is.** `PUBLIC_URL` is the issuer and the endpoint's base. On
  a deployment where it names the frontend's origin, as the Railway guide
  sets it, the frontend's nginx proxies `/mcp`, `/oauth/` and
  `/.well-known/oauth-*` to the API, as it does `/api/`; the consent page
  is the app's `/connect`.
- **Discovery.** `POST /mcp` without a valid access token answers `401` with
  `WWW-Authenticate: Bearer realm="OpenV", resource_metadata="${PUBLIC_URL}/.well-known/oauth-protected-resource"`.
  That document names `${PUBLIC_URL}` as the authorization server, whose
  metadata is `/.well-known/oauth-authorization-server` (RFC 8414).
- **Registration.** `POST /oauth/register` (RFC 7591) registers a public
  client: no secret, whatever authentication method it asks for. One to
  five redirect URIs, each `https`, `http` on `localhost`, `127.0.0.1` or
  `::1`, or a private-use scheme (`cursor://…`), with no fragment.
- **Consent.** `GET /oauth/authorize` with `response_type=code`, PKCE
  (`code_challenge_method=S256`, required), `state` and an optional `scope`
  (`openv:read`, or `openv:read openv:write`, the default) checks the client
  and its redirect URI, answering `400` for either without redirecting (a
  loopback `http` redirect matches a registered one on any port, as RFC 8252
  §7.3 has it, since Claude Code listens on a new port each session), and
  sends the browser to the app's `/connect` page. There the signed-in
  member chooses the workspaces and read only or read and write; the page
  posts the decision to `POST /api/v1/oauth/consent`, which answers the
  address to send the browser back to, with a code (or `access_denied`),
  `state` and `iss`.
- **Tokens.** `POST /oauth/token` (form-encoded) spends a code, once, with
  its `code_verifier`, or a refresh token, for an access token (`ovat_…`,
  one hour) and a refresh token (`ovrt_…`, thirty days, replaced on every
  use). A `client_id` no client is registered under answers `401`
  `invalid_client`, so a client such as Claude registers again; a code or
  refresh token that is not valid answers `400` `invalid_grant`. The rate
  limit is spent per `client_id`. `POST /oauth/revoke` (RFC 7009) ends the
  pair a token belongs to. Every OAuth answer is `application/json`. Codes
  and tokens are stored as SHA-256 hashes only.
- **What the token can do.** Only `/mcp` accepts it: it is not a credential
  for the rest of the API. Each tool call is the tool's REST request sent
  through the server's own router as the member, never a platform admin,
  with every guard and plan gate applying as they do to the member's own
  requests; a project or workspace outside the grant's workspaces answers as
  one no row has. `list_projects` lists the projects of every workspace the
  grant reaches, each with a `workspace` naming its workspace. A workspace
  the member has left, or whose channel has not reached `remote-mcp`, is
  left out; a grant left with none answers `403`. A read-only grant is offered
  only the read-only tools, and its requests are refused anything but a
  `GET`.
- **The member's list.** `GET /api/v1/me/connected-apps` lists the member's
  live grants (app, workspaces, scope, when made and last used);
  `PUT /api/v1/me/connected-apps/{id}/workspaces` changes the workspaces one
  reaches, at once and without new tokens;
  `DELETE /api/v1/me/connected-apps/{id}` revokes one, ending its tokens at
  once. A connected app cannot call these, nor the consent.
- **Release channel.** The feature key `remote-mcp` gates the consent and
  `/mcp` for each of a grant's workspaces; `connected-app-workspaces` gates
  giving a grant more than one, checked on each. The metadata, registration
  and token endpoints act for no workspace and are not gated.

| Method | Path | Description | Auth |
|---|---|---|---|
| GET | `/.well-known/oauth-protected-resource` | Protected resource metadata (RFC 9728): `resource` (`${PUBLIC_URL}/mcp`), `authorization_servers`, `scopes_supported`, `bearer_methods_supported` | open |
| GET | `/.well-known/oauth-protected-resource/mcp` | The same document at the path-suffixed address RFC 9728 also allows | open |
| GET | `/.well-known/oauth-authorization-server` | Authorization server metadata (RFC 8414): the endpoints below, `code` with PKCE `S256`, `authorization_code` and `refresh_token`, public clients only | open |
| POST | `/oauth/register` | Dynamic client registration `{client_name, redirect_uris}` → `201` `{client_id, client_id_issued_at, client_name, redirect_uris, grant_types, response_types, token_endpoint_auth_method: "none"}`; `400 invalid_redirect_uri`; `429` past 30 a burst per address | open |
| GET | `/oauth/authorize` | Checks the request and `302`s to the app's `/connect` page; a wrong client or redirect URI, and anything else wrong, answers `400` with `error`, never a redirect, so an address anyone may register is not reachable through it unseen (RFC 9700 §4.11.2) | open |
| POST | `/oauth/token` | Form `grant_type=authorization_code` with `code`, `client_id`, `redirect_uri`, `code_verifier`; or `grant_type=refresh_token` with `refresh_token`, `client_id` → `{access_token, token_type: "Bearer", expires_in: 3600, refresh_token, scope}`; `400` `invalid_grant`, `invalid_request` or `unsupported_grant_type`; `401` `invalid_client` for a client no longer registered; `429` per client | open |
| POST | `/oauth/revoke` | Form `token`, `client_id`: ends that token's pair → `200`, whether or not it existed | open |
| GET | `/api/v1/oauth/consent` | `?client_id=&redirect_uri=` → `{client_id, client_name, redirect_host}` for the consent page; `400` for an unknown client or a redirect URI it did not register | user |
| POST | `/api/v1/oauth/consent` | `{client_id, redirect_uri, code_challenge, code_challenge_method, state, scope, org_ids, approve}` → `{redirect_to}`: the client's redirect URI with `code` (approved) or `error=access_denied`, and `state` and `iss`. `org_ids` are the workspaces chosen, 1 to 50 (`400` otherwise); `org_id`, one, is still read when `org_ids` is absent. Approving needs membership of each and `remote-mcp` on each, and `connected-app-workspaces` on each when there is more than one (`403` otherwise); a workspace over its plan may be chosen | user, org member |
| GET | `/api/v1/me/connected-apps` | The member's connected apps, newest first: `[{id, user_id, org_id, org_name, workspaces: [{org_id, org_name}], client_id, client_name, scope, created_at, last_used_at?}]`. `workspaces` is what the app reaches; `org_id` is the workspace it was first connected to | user |
| PUT | `/api/v1/me/connected-apps/{id}/workspaces` | `{org_ids}` → the grant, now reaching those workspaces (1 to 50; `400` for none: disconnecting is how to reach none). Each needs membership, `remote-mcp` on, and `connected-app-workspaces` on when there is more than one (`403` otherwise); another member's or an unknown id `404` | user, org member |
| DELETE | `/api/v1/me/connected-apps/{id}` | Revoke one → `204`; another member's or an unknown id `404` | user |
| POST | `/mcp` | One JSON-RPC message or a batch → `200` JSON (`202` for notifications only): `initialize` (revisions `2025-11-25`, `2025-06-18`, `2025-03-26`, `2024-11-05`), `ping`, `tools/list`, `tools/call`. Bearer access token; `401` with the challenge above; `403` when `remote-mcp` is off for the grant's workspace or its member has left it; `400` for an unsupported `MCP-Protocol-Version` on anything but `initialize` | access token |
| GET, DELETE | `/mcp` | `405`, `Allow: POST`: no server-initiated stream and no session | open |
## Authorization model

Enforced per-handler via `internal/api/authz.go`:

- **Platform admin** (`users.is_admin`) passes every check, in a project
  or workspace that exists: one no row has answers `404` `project not
  found` or `workspace not found`, as a project does to a worker key. The
  first registered user has it; a platform admin grants it to others from
  the Platform admin page (`PUT /api/v1/admin/users/{id}/admin`, REQ-155).
- **Org roles**: `admin` and `member` (`org_members.role`). Org admins of a
  project's org act as project owners.
- **Project roles**: `owner` > `editor` > `reviewer` > `viewer`. A member's
  effective role is the highest of their direct grant (`project_members`)
  and any people-team grant (`project_team_access` via `org_teams`). A
  `reviewer` (REQ-150) reads everything a viewer reads and may comment
  (`POST /chatter`), and is refused every write an editor makes; it is the
  role a reviewer share link grants (`docs/sharing.md`).
- **Agent runs** count as editor within their own project, except that they
  never approve or reject a proposal, and create no project, and a
  proposal-mode run launches no run; **workers** create no project either, and pass
  for any project in their org, a workspace key as an editor, a personal key
  only where its holder would, reads included; **run access** (viewing logs/streams) is
  granted to the launcher, then by the project ladder, then org admin for
  unscoped runs (any other member gets the run's `404`, below).
- **Automation writes**: project-pinned automations need project editor;
  workspace-wide ones need org admin.
- **Existence hiding** (I3, OpenV REQ-17): a resource the caller cannot
  reach at all answers exactly as one that does not exist, the same status
  and the same message. A project where the caller has no role (and is no
  admin of its workspace), a project where a personal runner key's holder has
  none, another org's project to a worker key, and another project to an agent
  run answer `404` `project not found`; a
  workspace the caller is no member of (a deleted one to its former members
  included) answers `404` `workspace not found`; a resource looked up by its
  own id (a baseline, a run, a work item...) whose project or
  workspace the caller cannot reach answers that resource's own not-found,
  as an id no row has does (`404` `baseline not found`, `agent run not
  found`...); what a body names in a project or
  workspace the caller cannot reach answers as what does not exist: a
  link's endpoint, a flow-down parent and an interview's
  persona the `400` of one no row has (`source artifact not found`, `target
  artifact not found`, `project not found`, `parent project not found`,
  `persona artifact not found`), and a people-team granted a project the
  `404` `team not found`, while one the caller does reach in another
  workspace or project is refused as such (`400`). A
  result's `test_case_id` outside its run's project answers `404`
  `artifact not found`, as one no row has, whether or not the caller
  reaches it, and before its type is read: a run verifies its own
  project's test cases. An artifact's update and restore, which look the
  artifact up before their guard, answer an artifact the caller cannot
  reach, as one no row has, `404` `artifact not found`. A worker key or
  run token, which
  has no session, gets the workspace guard's `401`, but one of another
  workspace, at a route that looks its resource up first (a people-team, a
  workspace-wide attribute definition), gets that resource's not-found. A caller who
  reaches the project or workspace but lacks the role a route needs gets
  `403`, except at a run with no project, which only its launcher and the
  workspace's admins may read: a member who is neither gets `404` `agent
  run not found` from `GET /agent-runs/{id}`, its `/tree`, `/logs` and
  `/stream`, and `POST` its `/cancel` and `/retry`, as an outsider does
  (#379 bug 172). An account's uploaded picture is read only by the account itself,
  a member of a workspace it is a member of and a platform admin; anyone
  else gets `404` `user has no uploaded picture`, as for an account with no
  picture or none at all (#379's decision 14). A public link's token is not
  hidden: whoever holds the link opens it.
- **Malformed ids**: an id that is not a UUID, in a path, a query or a body
  field that names something to look up, answers exactly as a well-formed id
  no row has: the same `404`, an empty list, or nothing changed; never a
  `500`. So does text that is not UTF-8 or holds a NUL (a path's or a
  query's `%FF` or `%00`, a body's `\u0000`). Where the lookup comes before
  the guard or the id sits in the query or the body, an id no row has
  answers `404` too: an artifact's update and restore and a result's
  `test_case_id` `artifact not found`, a download's or its options'
  `baseline_id` and a test run's `baseline_id` `baseline not found`. A
  body field stored as a reference without a lookup (a work item's
  person's or agent's `assignee_id`, a launch's `work_item_id`...) still
  passes the database's refusal through as a `400` (quirk Q19), and `POST
  /projects/{id}/draft-test-cases` refuses a `requirement_ids` entry that
  is not a UUID with its own `400` `requirement_ids must be valid artifact
  ids`, where a well-formed id no artifact has is launched with the rest,
  since nothing looks the ids up.

## Route inventory

Generated from the router registrations in `internal/api/*.go`
(`RegisterRoutes` and the `register*Routes` helpers) as of commit `2d6cd72`.
Auth column: `open` (no credentials) · `user` (any session) ·
`viewer`/`reviewer`/`editor`/`owner` (project role ladder; agent runs count as editor in
their own project, workers pass within their org, a workspace key up to
`editor`, a personal key only with its holder's role) · `org member`/`org admin`
(workspace role) · `worker` (worker key) · `run` (run token) ·
`token` (public one-time/invite token).

### Health

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/health` | Liveness check (`{"status":"ok"}`) | open |

### Auth & users

| Method | Path | Purpose | Auth |
|---|---|---|---|
| POST | `/api/v1/auth/register` | Create password account `{email, password, name, invite_token?}` (first user becomes admin) and log in; on a server with SMTP the account starts unverified and a verification link is emailed. `invite_token` is the token from an invite link (`/login?invite=<token>`): when it is valid **for the address being registered**, that one invitation is accepted and the membership it names is granted, **and the account's address is marked verified** — the token was mailed to that address and nowhere else, so a closed, verification-required deployment does not wall the invitee behind a second mail. Without it registration grants no membership — the invitation stays pending until its link is used. When a token was supplied the answer carries an `invitation` field saying what it did: `accepted`, `already_member`, `email_mismatch` (live link, different address), `invalid` (unknown, revoked, spent, expired — including revoked between the sign-up being allowed and the membership being claimed); the field is absent when no token was sent. The token is resolved **once** per sign-up, so a revoke can never produce an account that "passed" and then joined nothing in silence. `403 {"code":"registration_closed"}` when `OPENV_REGISTRATION=closed` and the request carries no `invite_token` issued to the address being registered (a pending invitation for the address is **not** a door: it would leak who has been invited, and let a stranger squat the address). `400 weak_password` for a password under 8 characters, as a password change and a reset answer it; an invalid or already registered address is a `400` with no code. Sign-in's refusal stays one generic `401` whatever the password, so it never tells which accounts exist | open |
| POST | `/api/v1/auth/login` | Password login `{email, password}`, sets the session cookie and answers the user; one generic `401` whatever is wrong, `429` when throttled | open |
| POST | `/api/v1/auth/logout` | End session, clear cookie; `204` | open |
| GET | `/api/v1/auth/me` | Current user profile | user |
| GET | `/api/v1/auth/config` | Which sign-in methods are enabled (`google_enabled`, `oidc_enabled` with `oidc_provider_name`, `password_enabled`), whether `oidc_only` (single sign-on is the only way in, `OPENV_OIDC_ONLY`), whether `email_verification_required`, whether `password_reset_email` can be offered (a mailer is configured), the `registration` policy, and `capabilities`: what the deployment offers, sorted (`hosted` on the hosted service, `billing` while a billing provider is configured; a self-hosted server lists neither), which the app reads to hide the hosted service's screens | open |
| GET | `/api/v1/auth/policy` | The registration policy alone, plus the server's password rule: `{"registration":"open"\|"closed","min_password_length":8}`. Clients state `min_password_length` in their password forms rather than a copy of it, so the form and the server can never disagree | open |
| POST | `/api/v1/auth/invitations/preview` | Preview an invite link `{token}` → `{email, org_name, role, expires_at}`; one `404` for every unusable link. The token travels in the body, never in the path: an invite link is a credential, and a URL is written into access logs, proxy logs, browser history and `Referer` headers. Throttled on its own bucket, not the sign-in one. Only an unusable link is `404`: a lookup that fails for any other reason answers `500`, because telling the invitee their link is invalid would send them off for a replacement that fails identically | open |
| POST | `/api/v1/auth/invitations/accept` | Join the signed-in account to the invitation's workspace `{token}` → `{org_id, org_name, role, already_member}`. Converts only when the **session's own email is the invited address**; otherwise `403 {"code":"invitation_email_mismatch"}`, whose body never names the invited address (the preview already shows it to whoever holds the link). `404` when the link is unusable. An account that is already a member keeps its role — `role` reports the role it holds, `already_member` is `true`, and the invitation is spent. A successful accept (`already_member` included) **marks the account's address verified**: the token was mailed to that address and nowhere else, and it is the session's own address, so this is the same proof `POST /auth/register` accepts from an `invite_token` | user (cookie only, JSON body) |
| POST | `/api/v1/auth/share/accept` | Take up a **reviewer share link** `{token}` → `{project_id, project_name, role}` for the signed-in account: it becomes a `reviewer` of the project, or keeps the stronger role it already holds (`role` reports what it holds afterwards). `400` for a public link (it needs no account), `404` for an unusable one, `429` on the share-link bucket. See `docs/sharing.md` | user (cookie only, JSON body) |
| PUT | `/api/v1/me/password` | Change password `{current_password, new_password}`; `204` on success and every OTHER session of the account is invalidated. `400 weak_password`, `403 password_incorrect`, `409 no_password` (SSO-only account) | user |
| POST | `/api/v1/me/avatar` | Upload the account's profile picture: multipart field `file`, PNG/JPEG/GIF/WebP whose bytes are the declared type (an image of another type is `400`), at most 2 MiB (`413` beyond). Replaces any previous picture; returns the user with `has_avatar:true` and an `avatar_url` on the API (`/api/v1/users/{id}/avatar?v=<upload time>`, relative to the API origin) that from then on outranks the identity provider's picture at sign-in | user |
| DELETE | `/api/v1/me/avatar` | Remove the uploaded picture; returns the user with `has_avatar:false` and an empty `avatar_url` (an identity provider's picture returns at the next sign-in) | user |
| GET | `/api/v1/users/{id}/avatar` | An account's uploaded picture (served as its stored type, `Content-Disposition: inline`, cached a day — the URL changes on every upload), to the account itself, a member of a workspace it is a member of, and a platform admin; `404` when none is uploaded, and the same `404` to anyone else, so the answer does not say whether the account exists or has a picture | user |
| POST | `/api/v1/auth/verify-email` | Confirm an emailed link `{token}`; returns the user (`400` invalid/expired, `409` address taken). Grants **no** workspace membership: the address it confirms is one the account asked the mail to be sent to, so it is not evidence that the account is the person an admin invited | open |
| POST | `/api/v1/auth/verify-email/resend` | Email a fresh link to the session's account (`202 {sent_to}`; `400` when the server does not require verification; `409` already verified; `429` throttled; `502` mail failed) | user (cookie only, JSON body) |
| POST | `/api/v1/auth/verify-email/change` | Email a fresh link to a corrected address `{email}` (`400` for a blank one); the account's address changes when that link is confirmed. Answers as the resend does, and `409` also for an address another account holds | user (cookie only, JSON body) |
| POST | `/api/v1/auth/password-reset` | Email a password reset link `{email}` (REQ-158), in every mode, single-sign-on-only included. Answers `202 {sent_to}` for **every** well-formed address, known or not, and does the lookup and the send after answering, so neither the status nor the timing says whether an account exists; an address with no account, or an SSO-only one, is simply sent nothing. `409 {"code":"reset_email_unavailable"}` on a deployment with no mailer (server configuration, not account state); `429` per client address and per address asked for. The link is valid for one hour and works once | open |
| POST | `/api/v1/auth/password-reset/confirm` | Spend a reset link `{token, new_password}`: sets the password and ends **every** session of the account, and marks the address verified when the link was emailed (it reached that inbox). `204`; `400 weak_password` (checked before the link is spent, so a weak password does not cost it), `400 reset_invalid` (unknown, spent or expired). No session is created: the person signs in with the new password | open |
| GET | `/api/v1/auth/google` | Start Google OIDC flow | open |
| GET | `/api/v1/auth/google/callback` | OIDC callback, creates/logs in user | open |
| GET | `/api/v1/auth/oidc/login` | Start the OIDC single sign-on flow (state, nonce and a PKCE S256 challenge). `?signup=1` adds `prompt=create`, asking the provider for its sign-up page; without it no `prompt` is sent. `404` when OIDC is not configured | open |
| GET | `/api/v1/auth/oidc/callback` | OIDC callback: verifies the ID token and a verified email, creates or signs in the user, and takes up invitations waiting for that address. A sign-on that does not complete redirects to the sign-in page on the configured frontend's origin (`FRONTEND_URL`'s, never one the request names) with `/login?error=<code>`: `sso_cancelled` (the provider answered `error=access_denied`), `sso_unverified` (no email, or `email_verified` not true), `sso_conflict` (the address belongs to an account with another sign-in method and no password to link with) or `sso_failed` (any other provider error, a bad or missing state, nonce or code verifier, a failed exchange or ID token check, an unreachable provider). `404` when OIDC is not configured and the sign-on throttle's `429` stay JSON | open |
| POST | `/api/v1/auth/oidc/account-deletion` | The identity provider removes an account (DMSid's account-deletion protocol, dms-id ADR 0002; server to server, no session). Body `application/x-www-form-urlencoded`, `deletion_token=<JWT>`. The token must verify against the issuer's JWKS (RS256), with `iss` the configured issuer, `aud` the configured client id, header `typ` `account-deletion+jwt`, `exp` not past by more than 60 seconds, an `email`, and an `events` member `https://id.desktopmachineshop.com/events/account-deletion` (or `<issuer>/events/account-deletion`); otherwise `400 {"status":"invalid"}`. The account is found by `email`, case-insensitively. `200 {"status":"deleted"}`: the account is anonymised (address `deleted-<id>@deleted.invalid`, name "Deleted user", no avatar, password or verification), its sessions, runner keys, connected apps, provider tokens, identities, push subscriptions, inbox and memberships end, invitations it sent or received while pending go, and every workspace it was the only member of is purged; what it wrote in shared workspaces stays. `200 {"status":"not_found"}` when no account has the address, which a repeat after `deleted` answers. `409 {"status":"blocked","reason":"…"}`, changing nothing, when the account is the only admin of a workspace with other members, a workspace it alone belongs to has a live subscription not set to cancel, or it is the only platform admin; `reason` is addressed to the person. `404` when OIDC is not configured; `429` per client address | open |
| GET | `/api/v1/auth/link` | The pending sign-in link of this browser: `{provider, email}`, where `provider` is `google` or `oidc`. A Google or OIDC callback whose verified email belongs to an account created with a password does not sign in: it sets the HttpOnly `openv_identity_link` cookie (10 minutes) and redirects to `/login?link=<provider>` on the app's origin, where the page reads this. An account with no password keeps the callback's `409`. `404` with no live link | open |
| POST | `/api/v1/auth/link` | Confirm the pending link with the account's password `{password}`: the provider joins the account's sign-in methods, so later sign-ins through it go straight in; the password keeps working, and the account keeps its name and picture. Answers the user and sets the session cookie, like `POST /auth/login`, and marks the address verified (the provider asserted it). `401` wrong password (the link stays live); `404` no live link (unknown, spent or expired); `429` throttled like a password sign-in | open |
| GET | `/api/v1/users` | List users (for member pickers) | user |
| GET | `/api/v1/projects/{id}/members` | List project members | viewer |
| POST | `/api/v1/projects/{id}/members` | Add an existing account `{email, role}` (`viewer`, `reviewer`, `editor` or `owner`) → `201` with no body; `400` for another role. Adding a member again sets the role, as `PUT` does. An address no account has: with `email-invites` on, a workspace admin (who also owns the project) invites it to the project's workspace with the project attached → `202` with `{invitation, link, emailed, reason?}` as `POST /orgs/{id}/invitations` answers, the invitation's `projects` listing what it opens; a pending invitation for the address keeps its workspace role and gains the project. `403` for an owner who is not a workspace admin, `400` for the `owner` role (invite, then promote), and the seat and rate limits of an invitation. With the key off, `404` (they must sign up first) | owner |
| PUT | `/api/v1/projects/{id}/members/{userId}` | Change member role `{role}` → `204`; `400` for a role not on the ladder | owner |
| DELETE | `/api/v1/projects/{id}/members/{userId}` | Remove member → `204` | owner |

### Organizations (workspaces)

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/orgs` | List the caller's orgs as `{orgs: [...], active_org}` (`?deleted=true` lists their soft-deleted ones) | user |
| POST | `/api/v1/orgs` | Create a company workspace `{name}` → `201` with the workspace; `400` for a name it refuses, `403` `limit_reached` at the account's shared-workspace maximum | user |
| GET | `/api/v1/orgs/{id}` | Workspace details | org member |
| PUT | `/api/v1/orgs/{id}` | Update `{name?, monthly_budget_usd?, release_channel?, upgrade_window?}`; a key left out is left as it was, and no other key is read (the workspace's limits are not writable here: `GET /orgs/{id}/limits` is the only route that serves them). A blank `name` changes nothing. `monthly_budget_usd` is a number or `null` for "no budget" (`400` for anything else or an amount the budget rules refuse, `403` `limit_reached` while the plan lacks the `workspace_budget` flag). `release_channel` is `nightly`, `stable`, or `""` for the plan's default (`400` on a plan that always runs nightly). `upgrade_window` is `{day 1-28, hour 0-23, timezone}` or `null` for "at the cut" (`400` for bad values or a plan that cannot choose). Every part is checked before any is written, so a request refused for one part changes nothing. The workspace answers with its effective `release_channel`, `release_channel_locked`, `stable_release` and the window as `upgrade_day`, `upgrade_hour` and `upgrade_timezone` | org admin |
| GET | `/api/v1/orgs/{id}/features` | The caller's feature gates in the workspace: `{channel, stable_release, preview, features: {key: bool}, next_stable_release?, next_stable_at?}`. `features` holds a key for every entry of the registry in `internal/domain/release/features.go`, which the frontend's generated `FEATURE_KEYS` lists: `flow-down`, `artifact-owners`, `share-links`, `assistant-project-edits` (the V&V Assistant's new-artifact, edit and move cards), `default-workspace` (choosing the workspace a sign-in lands in), `figure-titles` (renaming a figure), `password-reset`, `antigravity-cli`, `todo-list`, `figure-revert`, `attachment-formats`, `figure-citations`, `search-by-ref`, `note-tagging`, `project-review-round`, `review-queue-decisions`, `artifact-stepping`, `workspace-billing`, `workspace-automations`, `workspace-runs` and later keys, among them `manual-help` (the help panel reading the user manual built into the server) and `help-activity` (the help panel following the tab, section and button in use). Gates are resolved from the channel and the stable release the workspace has turned on, or the newest stable when the caller previews it (REQ-137, REQ-138) | org member |
| GET | `/api/v1/orgs/{id}/help/context` | The user manual's topic for `?key=` (a context key, such as `vv.runs`, which falls back to its parents and then to the app default) or, without one, `?path=` (the app path, which the manual's `help-contexts.yaml` maps to a key). Optional activity signals, tried before the page in this order once the caller's channel has `help-activity`: `?focus=` (the section or field in use), `?action=` (the button pressed last), `?pane=` (the tab or pane); each is a context key of at most 256 letters, digits, `.`, `-` and `_`, and any other value is ignored (OpenD's activity signals, its ADR 0018). Answers `{key, via, signal?, fragment?, topic_id, title, shortdesc, html, related: [{topic_id, title}], line}`. Served from the help bundles built into the server (`OPENV_HELP_DIR`, `scripts/manual/help-bundle.sh`) for the docs line of the release the caller sees (the stable release on the stable channel, the next one when previewing, else the running release), as the free plan reads it. `signal` names what answered: `focus`, `action`, `pane` or `view` (the page), absent when the app default did. `line` is the docs line answered, which is the nearest older line the server has when it has no bundle for the caller's. `html` is sanitized; links to other topics carry `data-help-topic`. 404 when the manual has no topic for it or the server has no help bundles, 502 when a bundle cannot be read | org member |
| GET | `/api/v1/orgs/{id}/help/topic` | One topic of the user manual by its page id, `?id=` (such as `topics/vv/test-runs`), as `/help/context` answers it without `key`, `via` and `fragment` | org member |
| GET | `/api/v1/orgs/{id}/help/search` | Searches the manual's topics for the workspace's docs line, `?q=` (1 to 200 characters): `{query, hits: [{topic_id, title, snippet}], line}`, best first, at most ten; every word must match in some form (`invite` finds `invitation`) | org member |
| PUT | `/api/v1/orgs/{id}/plan` | Move a workspace to another plan `{plan}` → the workspace (REQ-154). Plans: `single`, `business_lite`, `business`, `enterprise`, `self_host`, `open_source` (plus the legacy aliases `free`, `team`); `400` for any other name, `404` for an unknown workspace, and `409` with `code: "already_subscribed"` for a granted plan (`enterprise`, `open_source`) while the workspace holds a live subscription, which is cancelled first (REQ-168). A move from a plan that always runs nightly (`single`, `business_lite`, `self_host`, `open_source`, legacy `free`) onto one whose admins choose the channel (`business`, `enterprise`, legacy `team`) writes `nightly` as the channel override where none is set, as a checkout does, so the workspace keeps the features it uses (`release_channel: "nightly"`, unlocked); otherwise the override is kept and the effective channel follows the new plan's default where none is set. This is how the open-source tier is granted: `python3 scripts/openv/sync.py api PUT /api/v1/orgs/<id>/plan '{"plan":"open_source"}'` signed in as a platform admin (`OPENV_EMAIL`/`OPENV_PASSWORD`) | platform admin |
| PUT | `/api/v1/orgs/{id}/members/me/preview` | `{enabled}`: switch the caller's own account to the newest stable release early in this workspace; answers the caller's gates. `400` on a plan that always runs nightly; `404` `workspace not found` for an account with no membership of the workspace, as for one no row has, and `403` for a platform admin outside it, whom the guard lets by, since the preview is kept on the membership | org member |
| DELETE | `/api/v1/orgs/{id}` | Soft-delete a company workspace: hidden and locked immediately, restorable for 30 days, then hard-deleted with all its data by a daily purge, which then removes its stored files (every version of its figures, its evidence files and its logo) from the uploads directory; one that cannot be removed is logged. Personal workspaces are refused (`400`). Answers `{deleted_at, purge_after}`. | org admin |
| POST | `/api/v1/orgs/{id}/restore` | Restore a soft-deleted workspace within the grace period; returns the workspace as restored. `403` for a member who is not its admin, `404` `workspace not found` for an account that is no member, as for a workspace no row has, `400` for a workspace that is not deleted | org admin (of the deleted org) |
| POST | `/api/v1/orgs/{id}/activate` | Set the session's active workspace → `204`; `404` for a workspace that does not exist, `400` for a request with no session cookie | org member |
| GET | `/api/v1/orgs/{id}/members` | List workspace members | org member |
| POST | `/api/v1/orgs/{id}/members` | Add member by email `{email, role?}` (`role` is `admin` or `member`, default `member`; `400` for another role or a malformed address). `201` with the membership when the address has an account **whose owner has proved it** and joined; `409` when it is already a member (change a role with `PUT`); `202 {invitation, link, emailed, reason?}` when it has no account — or, where the deployment requires email verification, has one that has **not** verified that address — and was invited instead, so the membership waits for somebody to read the mailbox. `400` for a personal workspace, `403` `limit_reached` at the workspace's member maximum. `POST /orgs/{id}/invitations` answers the same outcomes with the same statuses and bodies | org admin |
| GET | `/api/v1/orgs/{id}/invitations` | Pending invitations to the workspace | org admin |
| POST | `/api/v1/orgs/{id}/invitations` | Bring an address `{email, role?}` (default `member`) into the workspace, taking the same branch **and the same statuses** as `POST /members`: `201` with the membership when the address already has an account that has verified it, `409` when it is already a member, `202 {invitation, link, emailed, reason?}` when it has no account (or an unverified one, where verification is required). `link` is the one-time `${FRONTEND_URL}/login?invite=<token>` and is never retrievable again. `emailed` is `true` when SMTP is configured and the send was **queued**: the mail goes out off the request path, so no admin waits on a relay, and a failure is logged rather than reported. Re-inviting an address replaces whatever unaccepted invitation it holds — keeping its `id`, so an id a client already holds stays valid — except, on a deployment that can send mail, within an hour of an **unchanged** one (same role, still valid) whose link was **actually delivered**, which is returned as-is with `emailed:false`, a `reason`, and no `link`, so a repeated click cannot mail the same person again. An invitation whose send failed, or never happened, has nothing in anybody's inbox and is minted and sent again (without SMTP the link in the response is the delivery, so a fresh one is always minted). Throttled per inviting account (`429`) | org admin |
| DELETE | `/api/v1/orgs/{id}/invitations/{invId}` | Revoke a pending invitation (its link stops working) | org admin |
| PUT | `/api/v1/orgs/{id}/members/{userId}` | Change org role `{role}` (`admin`, `member`) → `204`. `400` for any other role, for an account that is not a member, and for demoting the workspace's last admin | org admin |
| DELETE | `/api/v1/orgs/{id}/members/{userId}` | Remove member → `204` (self-removal = leave, allowed for members). `400` for the workspace's last admin and, as for a role change, for an account that is not a member, including the second of two removals of one member at once; nothing is removed and no event is published | org admin / self |
| GET | `/api/v1/orgs/{id}/teams` | List people-teams | org member |
| POST | `/api/v1/orgs/{id}/teams` | Create people-team `{name, description?}` → `201`; `400` for a name it refuses, `403` `limit_reached` while the plan lacks the `teams` flag | org admin |
| PUT | `/api/v1/org-teams/{id}` | Rename/edit team `{name?, description?}`; a key left out is left as it was | org admin |
| DELETE | `/api/v1/org-teams/{id}` | Delete team | org admin |
| POST | `/api/v1/org-teams/{id}/members/{userId}` | Add user to team; publishes `org.team_member_added` `{user_id, team_id, team_name}` unless they were in it already | org admin |
| DELETE | `/api/v1/org-teams/{id}/members/{userId}` | Remove user from team; publishes `org.team_member_removed` when they were in it | org admin |
| GET | `/api/v1/projects/{id}/team-access` | List team grants on a project | viewer |
| PUT | `/api/v1/projects/{id}/team-access` | Grant/update a team's project role `{org_team_id, role}` → `201` with no body: `400` for a team of another workspace or a role not on the ladder, `403` `limit_reached` while the plan lacks the `teams` flag, `404` `team not found` for one no row has or of a workspace the caller is no member of. Publishes `project.team_access_granted` `{team_id, team_name, role, member_ids}` unless the team held that role already | owner |
| DELETE | `/api/v1/projects/{id}/team-access/{teamId}` | Revoke a team grant → `204`; publishes `project.team_access_revoked` `{team_id, team_name, member_ids}` when the team held one | owner |
| GET | `/api/v1/orgs/{id}/quality-rules` | Workspace requirement quality rules (house style every project inherits) | org member |
| PUT | `/api/v1/orgs/{id}/quality-rules` | Set the house style; an empty body clears it back to the platform defaults | org admin |
| GET | `/api/v1/orgs/{id}/logo` | The workspace logo image (served as its stored type, `Content-Disposition: inline`); `404` when none is set | org member |
| POST | `/api/v1/orgs/{id}/logo` | Upload the workspace logo: multipart field `file`, PNG/JPEG/GIF/WebP whose bytes are the declared type (an image of another type is `400`), at most 2 MiB (`413` beyond). Replaces any previous logo; returns the org with `has_logo`. `404` for a workspace that does not exist, before anything is stored | org admin |
| DELETE | `/api/v1/orgs/{id}/logo` | Remove the workspace logo; returns the org with `has_logo:false` | org admin |

### Workers, runner keys, connector, hosted and transient runners

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/orgs/{id}/worker-keys` | List workspace worker keys | org admin |
| POST | `/api/v1/orgs/{id}/worker-keys` | Mint a workspace key `{name?}` (default `worker`) → `201 {key_record, key}`; `key` is the value, returned once | org admin |
| DELETE | `/api/v1/orgs/{id}/worker-keys/{keyId}` | Revoke a key → `204`; `404` `worker key not found` for a key the workspace does not hold, another workspace's key included | org admin |
| GET | `/api/v1/orgs/{id}/my-runner-key` | My personal runner key status: `{key_record, online}`, `key_record` `null` with none | org member |
| POST | `/api/v1/orgs/{id}/my-runner-key` | Mint/rotate my personal runner key → `201 {key_record, key}`; the previous key is revoked | org member |
| DELETE | `/api/v1/orgs/{id}/my-runner-key` | Revoke my personal runner key → `204`, also when there is none | org member |
| POST | `/api/v1/orgs/{id}/connector-pairing` | Mint a one-time connector pairing code (10-min TTL): `{code, expires_at, api_url, deep_link, start_link, open_link}` | org member |
| POST | `/api/v1/public/connector/pair` | Exchange a pairing code `{code}` for a personal runner key: `{worker_key, api_url, org_id, org_name, user_name}`; `400` without a code, `403` for a code that is unknown, spent or expired | token |
| GET/HEAD | `/api/v1/public/connector/download` | Download the Agent Connector bundle (`?os=windows\|linux\|darwin`, default `windows`; `400` `unknown os` for another, `404` when the deployment has no bundle for it) | open |
| GET | `/api/v1/orgs/{id}/hosted-runner` | Hosted runner status: `{record, enabled, container_state, online}` | org admin |
| POST | `/api/v1/orgs/{id}/hosted-runner` | Provision the workspace's hosted runner container; the body may carry `{provider_keys: {anthropic?, openai?, gemini?}}`, handed to the container as its provider API keys. `201` with the record; `400` when hosted runners are not enabled on the deployment, `403` `limit_reached` while the plan lacks `hosted_automation`, `409` when the workspace already has one | org admin |
| POST | `/api/v1/orgs/{id}/hosted-runner/start` | Start the container → the record; `404` `no hosted runner for this workspace` | org admin |
| POST | `/api/v1/orgs/{id}/hosted-runner/stop` | Stop the container → the record; `404` as for start | org admin |
| DELETE | `/api/v1/orgs/{id}/hosted-runner` | Delete (optionally `?purge=true` removes the volume) → `204`; `404` as for start | org admin |
| GET | `/api/v1/orgs/{id}/worker-status` | Live runner presence / queue depth | org member |
| GET | `/api/v1/orgs/{id}/runner-session` | My transient runner lease (with deadline and a `pool_load` band — `green` / `amber` / `red` / `unavailable`, never a count) | org member |
| POST | `/api/v1/orgs/{id}/runner-session` | Lease a cloud runner: `201` with a new lease; the lease the caller already holds is returned with `200` and the same payload, rather than a second node or a `409`; `503` when the pool is full; every runner-session route but `GET` answers `400` on a deployment with transient runners off | org member |
| POST | `/api/v1/orgs/{id}/runner-session/extend` | Reset my lease's clocks (capped at 8h from its start); `404` when I hold no lease | org member |
| DELETE | `/api/v1/orgs/{id}/runner-session` | End my lease now (the node is wiped) → `200` with the payload of a lease-less `GET` | org member |
| GET | `/api/v1/orgs/{id}/runner-pool` | Pool occupancy and the workspace's live leases | org admin |
| POST | `/api/v1/runner-pool/nodes` | Register a pool node `{pool, name, providers}` → `201` with the node | pool key |
| POST | `/api/v1/runner-pool/nodes/{id}/heartbeat` | Heartbeat; returns the node's lease (credential once) | pool key |
| POST | `/api/v1/runner-pool/nodes/{id}/release` | Report a lease wiped `{session_id}`; return to the idle pool → `204`. `404` `pool node is not registered` for a node the pool has no record of, as the heartbeat answers; the runner does not retry it, and registers again when its heartbeat gets that `404` | pool key |

### Projects, baselines, templates

| Method | Path | Purpose | Auth |
|---|---|---|---|
| POST | `/api/v1/projects` | Create project in active workspace `{name, description?, agent_auth?}` → `201` (creator becomes owner); `agent_auth` is `user-account` (the default) or `api-key`, and any other value answers `400` `agent_auth must be "user-account" or "api-key"`. An agent run's token is refused (`403`) before the body is read; a runner key creates the project in its workspace, owned by a personal key's holder and by no one for a workspace key (see *Authentication*); then `403` `plan_read_only` on a read-only workspace and `403` `limit_reached` at its project maximum | user |
| GET | `/api/v1/projects` | List projects the caller can access (a personal runner key: those its holder can); an agent run's token, its own project alone | user |
| GET | `/api/v1/projects/{id}` | Project details | viewer |
| PUT | `/api/v1/projects/{id}` | Update project: `name`, `description`, `agent_auth` (`400` `agent_auth must be "user-account" or "api-key"` for any other value), `parent_project_id` (the project this one refines, `docs/flow-down.md`; `""` detaches; `403` with the remedy on a workspace whose channel has not received `flow-down`, whenever the key is sent; `400` for a parent in another workspace, the project itself or one of its descendants, and `400` `parent project not found` for one no row has or the caller cannot reach) | editor |
| DELETE | `/api/v1/projects/{id}` | Delete project and, in one transaction, all that belongs to it alone: every version of its artifacts with their chatter, attachment records and links (those to and from other projects' artifacts too), work items, test runs, baselines, evidence, interviews, guided sessions, project attribute definitions, automations, proposals, share links, members and team grants. Its agent runs stay, with no project, for the workspace's usage; a queued one is cancelled and a claimed or running one asked to stop, as `POST /api/v1/agent-runs/{id}/cancel` does, one awaiting approval is cancelled (its proposals go with the project), and each one's run token is refused from then on. They stop naming what the delete removes (the card, guided or interview session and automation of the project); what they name outside it stays. Its activity-log events stay; its child projects are detached to the top level. Once the delete has committed, the stored files of its attachments (every version) and evidence are removed from the uploads directory; one that cannot be removed is logged and does not fail the delete | owner |
| GET | `/api/v1/projects/{id}/children` | The projects filed under this one | viewer |
| GET | `/api/v1/projects/{id}/cover` | The project's cover photo (served as its stored type, `Content-Disposition: inline`, cacheable for a day: the app adds the project's `cover_updated_at` to the URL); `404` when it has none | viewer |
| POST | `/api/v1/projects/{id}/cover` | Upload the project's cover photo: multipart field `file`, PNG/JPEG/GIF/WebP whose bytes are the declared type (an image of another type is `400`), at most 5 MiB (`413` beyond). Replaces any previous cover; returns the project with `cover_updated_at` | editor |
| DELETE | `/api/v1/projects/{id}/cover` | Remove the project's cover photo (none is not an error); returns the project without `cover_updated_at` | editor |
| POST | `/api/v1/projects/{id}/cover/generate` | Generate the project's cover photo from `{prompt}` (1 to 1,000 characters, else `400`) with the workspace's own OpenAI API key (`OPENAI_API_KEY` under its AI providers, model `OPENV_COVER_IMAGE_MODEL`) and set it in place of any cover; returns the project with `cover_updated_at`. `409` with what to do when the workspace has no key; `429` with `Retry-After` past 10 generations at once or 20 an hour per workspace; `502` with the provider's reason when it refuses or fails (a refused key is named, never quoted). Nothing is stored unless an image comes back. Can take up to a minute | editor |
| POST | `/api/v1/projects/{id}/cover/svg` | Set the project's cover from an SVG drawing `{svg}` (at most 256 KiB): the server renders it to a 1536x1024 PNG (a viewBox of another shape is scaled to cover and cropped) and stores that; the SVG itself is never stored or served. It draws rect, circle, ellipse, line, polyline, polygon and path (arcs included) in groups with transforms, filled and stroked with colours or linear and radial gradients, with opacity; text, images, filters, masks, clip paths, patterns and dashes are left out and nothing is fetched. `400` with the reason for a drawing it cannot parse or one with nothing it draws. No provider and no key: this is how an agent makes a cover. Returns the project with `cover_updated_at` | editor |
| GET | `/api/v1/projects/{id}/linked-artifacts` | The far end of every link crossing out of the project: `[{id, project_id, project_name, ref, type, title, status}]`, so a parent requirement a local one refines, or the child requirements refining a local one, can be named without rights on those projects | viewer |
| GET | `/api/v1/projects/{id}/parties` | The reference parties the project recognises as owners: `{parties: [{name, note, default}]}`, the workspace's own company first and marked `default` | viewer |
| PUT | `/api/v1/projects/{id}/parties` | Replace the project's own parties `{parties: [{name, note}]}`; the default is never stored; `400` for an empty or repeated name; `403` with the remedy while the workspace's channel has not received `artifact-owners`. Answers as `GET` does, the default party first | editor |
| GET | `/api/v1/projects/{id}/priority-detection` | Whether the artifact editor fills a requirement's MoSCoW priority from its normative keyword: `{enabled}`, `false` until a project turns it on | viewer |
| PUT | `/api/v1/projects/{id}/priority-detection` | Turn it on or off `{enabled}`; off removes the key from the project's settings; `403` with the remedy while the workspace's channel has not received `editor-pickers`. Answers as `GET` does | editor |
| GET | `/api/v1/projects/{id}/export` | Export project JSON | viewer |
| POST | `/api/v1/projects/import` | Import a project export (JSON or ReqIF): the request body is the document itself, and the answer is `201 {status, message, project_id}`; `400` for a document that does not parse. An agent run's token is refused (`403`); a runner key imports as it creates a project. Counts toward the workspace's project maximum (`403` `limit_reached`) and stays allowed on a read-only workspace (REQ-177) | user |
| GET | `/api/v1/projects/{id}/report` | Legacy: PDF (`?format=pdf`) or Word (`?format=docx`), the specification with the default content but without V&V status: the route reads no test evidence, so the status the download carries by default would be wrong here. The download routes are the supported path | viewer |
| GET | `/api/v1/projects/{id}/download/options` | What a download can be narrowed to: sections, types, owners (`{owner, count}`, most artifacts first), attachment categories, fields, template presets, defaults. The fields are the attribute keys the artifacts carry: a baseline that kept the attribute definitions (REQ-5) labels a defined key as its definition did and lists the defined keys before the discovered ones, while the live project and an older baseline word each key themselves; a definition no artifact carries is not a field. `plan` `{tasks, milestones}` is there when the live project has a task or a milestone, and never for a baseline | viewer |
| GET | `/api/v1/projects/{id}/download/{json,csv,excel,reqif,pdf,docx}` | One download in the chosen format; see the download parameters below. `plan=1` takes the project's plan and its tasks beside the document, as `plan/<file>` in an archive (`application/zip`), in the format `GET /api/v1/projects/{id}/plan/export` gives nearest the document's: `json`, `csv` and `excel` beside those, `pdf` beside `pdf` and `docx`, `msproject` beside `reqif`. It is ignored with a `baseline_id`, whose plan is not the one that stands | viewer `children=1` takes the projects under this one that the caller can read, every level down, each as its own download in the same format with the same parameters at `projects/<name>/` in the archive (and its own plan with `plan=1`); a baseline's download takes none. `download/options` answers `children`, their count. |
| POST | `/api/v1/projects/{id}/baselines` | Snapshot a baseline `{name?}` (the body may be left out; the name defaults to `Baseline <date> <time>`) → `201` with the baseline (see below for what the snapshot holds); publishes `baseline.captured` `{name}`. A baseline of a project that has a task or a milestone records its plan with it: every task's dates, duration, effort and cost, which the plan lists among its `baselines` and can be measured against, and `plan`, where the plan stood: `{progress, tasks, done, late, start, end, milestones}`, each milestone `{key, name, kind, date, progress, met}` | editor |
| GET | `/api/v1/projects/{id}/baselines` | List baselines, each with `plan` when it recorded the plan. `GET /api/v1/baselines/{id}/diff?against=` answers `plan_base` and `plan_target` in the same shape: what each side recorded, or the plan as it stands for `live`; a side with no plan is left out. With a plan on both sides it also answers `plan_tasks`, the tasks that differ: `[{id, title, change, before, after, start_shift_days, finish_shift_days}]`, where `change` is `added`, `removed`, `finished`, `reopened`, `moved` (its dates changed) or `progress`, `before` and `after` are the task on each side (`{id, start, end, duration_days, effort_days, cost, title, progress, done}`, `null` where it was not there) and the shifts are calendar days later, negative for earlier | viewer |
| GET | `/api/v1/baselines/{id}` | Baseline contents | viewer |
| DELETE | `/api/v1/baselines/{id}` | Delete baseline → `204`; publishes `baseline.deleted` `{name}`, the name it had, so the activity log records it (REQ-5). `403` for an editor or viewer, `404` `baseline not found` for one no row has | owner |
| GET | `/api/v1/projects/{id}/share-links` | The project's share links (`docs/sharing.md`), tokens never included | owner |
| POST | `/api/v1/projects/{id}/share-links` | Mint a share link `{role: "public"\|"reviewer", label, expires_at?}` → `201` with the link, its `token` and the `url` to hand out (`${FRONTEND_URL}/share/<token>`); the token is stored hashed and is in this answer and nowhere else. `expires_at` is the instant the link closes, whatever offset it is sent with (see Times); the list answers it in UTC. `400` for another role, and for an `expires_at` that falls outside years 1 to 9999 in UTC, such as `9999-12-31T23:00:00-05:00` (`expires_at must fall between years 1 and 9999 in UTC`), which the list could not answer. It is truncated to the microsecond, as stored, before that check, so a link closes no later than sent; `403 {"code":"feature_unavailable"}` on a stable-channel workspace whose release lacks `share-links` | owner |
| DELETE | `/api/v1/share-links/{id}` | Revoke a link: it opens nothing from then on (idempotent) | owner of its project |
| GET | `/api/v1/templates` | List templates (global + workspace) | user |
| POST | `/api/v1/templates` | Save a project as a template `{project_id, name, description?}` → `201`; `400` `project_id is required` | editor |
| POST | `/api/v1/templates/{id}/projects` | Create project from a built-in template or one of the caller's workspace `{name, description?}` → `201` with the project; `404` `template not found` for a UUID no template has and for another workspace's template. An agent run's token is refused (`403`); a runner key creates it as it creates a project; `403` `plan_read_only` on a read-only workspace and `403` `limit_reached` at its project maximum, as `POST /projects` | user |

**Baselines** carry `created_by` (the capturing account) and
`created_by_name` (its display name, resolved server-side so a client never
shows a bare id) on both the list and the create response. Both are absent
when nobody is attributable: a baseline captured before authorship was
recorded, one taken by an automation holding a workspace key, or one whose
author has since deleted their account — deleting an account nulls the column
rather than removing the baseline, because a project's history must outlive
the people in it.

`GET /api/v1/baselines/{id}` returns the snapshot itself — a whole project
export, which is close to a megabyte of JSON for a real project. The snapshot
is the JSON export (artifacts, links, the attachments' metadata, the product
profile, linked artifacts) with `attribute_definitions` beside it: the
workspace's and the project's definitions in effect when it was captured
(REQ-5), which the live JSON export leaves out. Attachment **files** stay out
of it; each attachment's record is kept — its name, type, size, figure
reference and the artifact it belongs to. A snapshot captured before
baselines kept definitions has no `attribute_definitions` and reads as it
always did: its ReqIF download types no attribute as an enumeration. The
open-source showcase publishes a baseline's snapshot without its
definitions, as a live public link carries none. It is served
gzipped to any client that offers it (see `docs/operations.md`), but a client
should still show progress while it loads rather than rendering an empty
project.

**Export/import caveats** (`internal/domain/exports/export.go`):

- The `?format=` on export accepts `json` (default), `csv`, `excel` and
  `reqif` (OMG ReqIF 1.x, read by DOORS/Polarion). Anything else is a 400.
- **Excel** (`internal/domain/exports/excel.go`) is an `.xlsx` workbook served
  as `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`: a
  `Project` cover sheet (name, description, export time, baseline when the
  snapshot came from one, artifact and link counts), one sheet per artifact
  type present named after the type ("Requirements", "Test Cases"), and a
  `Links` sheet of the traceability links by endpoint ref and title. An
  artifact sheet carries the CSV's columns with the stable `ref` and the
  derived `section` number in front. `section` is a heading's own number and,
  for every other row, the number of the heading it sits under — the same
  section the PDF nests it in — so a flat sheet still places an artifact in
  the document; a row with no heading above it leaves it empty. Refs, section
  numbers and timestamps are written as text so a spreadsheet cannot re-read
  them as numbers or dates. It is a download only — there is no Excel import.
- **ReqIF import** (`internal/domain/exports/reqif_import.go`): `POST
  /api/v1/projects/import` accepts a ReqIF document as well as JSON. ReqIF is
  selected by `?format=reqif`, an XML/ReqIF `Content-Type`, or sniffed from a
  `<REQ-IF` root; anything else is treated as JSON. A malformed ReqIF (or an
  enum attribute whose value is not among its datatype's declared values) is a
  **400**, and so is JSON that does not parse into an export (a syntax
  error, a file cut short, a value of the wrong type). Imported artifacts
  are remapped to fresh ids at version 1, with parent hierarchy, links,
  status, and attributes reconstructed. Bodies are carried as XHTML-typed
  values so hard line breaks survive the round trip.
- **Downloads** (`internal/domain/downloads`, `docs/reports.md`): every
  `/download/{format}` reads the same query. `baseline_id` picks a snapshot
  (`404` `baseline not found` for one no row has, a malformed id or another
  project's, as every route that takes a baseline answers it: the options,
  the report, the V&V reads and report, the quality report, the impact
  read, the AI map, a baseline's read, diff and delete, and the diff's
  `against`; `/export` takes none);
  `sections`, `types` (a comma-separated list of artifact types, or `all`),
  `owners` (a comma-separated list of owner names: only
  the artifacts whose `owner` attribute is one of them, plus the headings,
  so one party's share of a project can be handed over on its own — REQ-148),
  `headings=0`, `attachments` narrow it (REQ-56). A `template` (`standard`,
  `requirements-review`, `test-planning`, `vv`) sets the types when `types`
  is left out, in every format, and `types=all` keeps every type whatever
  the template keeps, as the wizard sends it once every type is ticked
  (REQ-131). The PDF and Word documents also take the template's content,
  and read `toc`, `traceability`,
  `figures`, `vv`, `results` (`0|1`) and `fields` (`all`, `none`, or a
  comma-separated list of attribute keys); an explicit parameter wins over
  the template. Each requirement's V&V status is in a document by default
  (REQ-6; `vv=0` leaves it out); the test results are not (`results=1`).
  The ReqIF download types an enum attribute as an enumeration by the
  attribute definitions in effect, from the same function the ReqIF export
  takes them from, so the two documents type alike; a baseline's is typed by
  the definitions it kept. As in the export, a value that is not in its
  enum attribute's list, such as one left behind when the list was edited,
  is left out of the file. A baseline's PDF and Word documents name its
  fields as its options do. Any attachment category turns the response into a zip
  holding the document and the files. The cover states whether the
  document is a named baseline (with its id and capture time) or the live
  project at the export time, and shows the workspace logo when one is set.
- Exports include **attachment metadata only**, not the file bytes.
  Consequently attachments are **dropped on import** (JSON and ReqIF alike) — a
  re-imported project has its artifacts, links, and product profile, but no
  attachment files.

### Artifacts, links, attachments, chatter

Every artifact carries two identifiers, and they answer different questions:

- **`ref`** (`REQ-12`) is the stable address. It is minted server-side on
  create from a per-project, per-prefix counter, is unique among a project's
  live artifacts, stays constant across versions, and is **never reissued** —
  deleting `REQ-12` does not free the number, because the counter only ever
  moves forward. This is what a review comment, a test result, or an exported
  report cites.
- **`doc_number`** (`1.2`) is the section number of a heading, derived from
  its position in the tree. Reordering the document changes it, which is why
  it is never a citation. It is computed, never stored, and served only when
  a list request passes `doc_numbers=1` — that flag makes the handler read the
  whole project, since a page or a type filter is only a slice of the tree and
  cannot be numbered on its own. Only headings get one.


| Method | Path | Purpose | Auth |
|---|---|---|---|
| POST | `/api/v1/artifacts` | Create artifact `{project_id, type, title, body?, parent_id?, sort_order?, attributes?, copied_from?}` → `201`; an `attributes` map is checked against the attribute definitions in effect for the project and type, with the required ones enforced (`400`). `copied_from` (the id of an artifact the caller can read) marks a duplicate or a paste: the new artifact carries none of the source's versions or links, and its feed opens with one system note, *Copied from REQ-12 (version 3)*; an unreadable or unknown source leaves the copy without the note | editor |
| GET | `/api/v1/artifacts` | List artifacts (`?project_id=&type=&owner=&doc_numbers=1&limit=&offset=`; `project_id` is required, `400` without it; `owner` matches the `owner` attribute exactly; `limit` defaults to 1000 and is capped at 1000, an out-of-range one is the default; the total comes back in the `X-Total-Count` header) | viewer |
| GET | `/api/v1/artifacts/{id}` | Get artifact (current version) | viewer |
| PUT | `/api/v1/artifacts/{id}` | Update (creates a new temporal version) with any of `type`, `title`, `body`, `parent_id`, `sort_order`, `attributes` (a key left out is kept; `attributes`, when sent, replaces the whole map; `parent_id: null` moves the artifact to the root) and the link edits `pendingLinkAdds` / `pendingLinkRemoves`; a change to an approved artifact's `type`, `title` or `body` makes the new version a `draft`; `404` `artifact not found` for an artifact no row has or the caller cannot reach | editor |
| DELETE | `/api/v1/artifacts/{id}` | Archive: soft-delete, every version retained → `204`; the app and the activity trail call it archiving, and `POST …/reinstate` undoes it | editor |
| GET | `/api/v1/artifacts/{id}/versions` | Version history, newest first. A deleted artifact's stays readable: the guard asks the project of its versions, so the project's viewers read it after the delete (REQ-4); an id no version has, or one in a project the caller cannot reach, answers `404` `project not found` | viewer |
| POST | `/api/v1/artifacts/{id}/reinstate` | Bring an archived artifact back → `200` with the artifact: its last version written again as the next one, live, with its ref, content, status and links; at the top level when its parent is archived too. Guarded by the project of its versions. Adds a history note and publishes `artifact.reinstated` `{artifact_type, title, version}`. `409` when the artifact is not archived, `404` `artifact not found` for an id no version has, `403` for a proposal-mode run | editor |
| POST | `/api/v1/artifacts/{id}/restore` | Restore an older version `{version}` as a new one → `200` with the artifact. The artifact keeps its ref, as every version does (a restore that brings back a type with another prefix draws a new one, as a retype does), and the restore publishes `artifact.restored` `{artifact_type, title, version, restored_version}`. `404` `artifact version not found` for a version the artifact never had; `404` `artifact not found` as for an update | editor |
| GET | `/api/v1/artifacts/{id}/links` | Links per artifact version: `?version=N` reads that version's links, a deleted artifact's among them, as its versions are read; without it, the live links | viewer |
| POST | `/api/v1/links` | Create traceability link `{from_id, to_id, type, attributes?}` → `201`; `400` `source artifact not found` / `target artifact not found` for an end no row has or the caller cannot reach, `400` for a `type` the link rules refuse between those artifact types (`docs/link-type-rules.md`), and `403` with the flow-down remedy for `refines` on a workspace whose channel has not received `flow-down`. A link may cross projects: the caller needs editor rights on both ends' projects, except for `refines` (the flow-down link, `docs/flow-down.md`), which needs editor rights on the source's project and viewer rights on the target's | editor |
| GET | `/api/v1/links` | List links (`?project_id=`, required: `400` without it): every link that touches the project, from either end, so a flow-down link written from a child project is seen by the parent too | viewer |
| GET | `/api/v1/links/{id}` | Get link | viewer |
| PUT | `/api/v1/links/{id}` | Update link `{type?, attributes?}`: a partial update, so a key left out keeps what the link holds and a key sent replaces it (`attributes: {}` clears them). A `type` that differs from the link's is checked against the link rules for its two ends, as `POST /links` checks it, and a broken rule answers `400` with the same message before anything is written; a `type` sent empty answers `400` `type must not be empty`. Publishes `link.updated` with the type the link has now | editor |
| PUT | `/api/v1/links/{id}/confirm` | Clear the suspect flag: an editor vouches that the trace still holds after an artifact at one end changed. Idempotent — confirming a link that is not suspect changes nothing. Refused `403` for a proposal-mode agent run rather than diverted to a proposal: this is a human sign-off, and routing it through a proposal would defeat the review the flag exists to trigger | editor |
| DELETE | `/api/v1/links/{id}` | Delete link → `204`. Both ends get a new version, so the caller needs what creating the link needs: editor rights on the source's project and on the target's, except that a `refines` link takes viewer rights on the target's project while the flow-down feature is on. No feature gate refuses a delete: with the feature off, a `refines` link wants editor rights on the target like any other. A target whose artifact has been deleted asks none. A proposal-mode agent run's delete becomes a proposal once those checks pass | editor |
| POST | `/api/v1/attachments/upload` | Upload a file to an artifact as a figure: multipart fields `artifact_id` (required), `file` and an optional `title` (up to 255 characters); `201` with the attachment. A figure takes its artifact to a new version, as a new figure version and a rename do (see Figures). An upload whose project is deleted while the file comes in waits for the delete and answers `404` "project not found", its file removed | editor |
| GET | `/api/v1/attachments/{id}` | Attachment metadata (`title` is the name a member gave the figure, empty when none; readers fall back to `original_filename`) | viewer |
| PUT | `/api/v1/attachments/{id}` | Rename a figure: `{title}` (trimmed, up to 255 characters, `""` clears it). A change is a new figure version over the same image and a new artifact version, recorded in the notes; an unchanged title writes nothing. `403` with the remedy while the workspace's channel has not received `figure-titles` (REQ-157), `400` for a longer title. Answers the attachment | editor |
| GET | `/api/v1/attachments/{id}/download` | Download the file (`?version=N` for a superseded one) | viewer |
| POST | `/api/v1/attachments/{id}/versions` | Replace a figure's file with a new version (multipart) | editor |
| POST | `/api/v1/attachments/{id}/versions/{version}/restore` | Bring an older version's file and title back as a NEW version; nothing is deleted. `201` with the attachment. 404 for a version the figure never had, 409 for the one already current | editor |
| GET | `/api/v1/attachments/{id}/versions` | A figure's version history, newest first; each entry carries the file, its `kind` and the `title` the figure had at that version, so a rename and a new file read alike | viewer |
| DELETE | `/api/v1/attachments/{id}` | Delete a figure with every version of it. Once the delete has committed, the stored file of every version is removed from the uploads directory; one that cannot be removed is logged and does not fail the delete, and a delete that fails removes no file | editor |
| GET | `/api/v1/artifacts/{artifactID}/attachments` | List an artifact's attachments | viewer |
| GET | `/api/v1/projects/{projectID}/attachments` | Every attachment in the project, in artifact order then figure number. Serves cross-artifact figure citations, which need the project's figures as one list | viewer |
| POST | `/api/v1/chatter` | Comment on an artifact `{artifact_id, message}` (a reviewer may: that is what the role is for); answers the entry | reviewer |
| GET | `/api/v1/chatter` | List an artifact's activity feed (`?artifact_id=`, required: `400` without it). Each entry carries `mentions` (the project members its @names resolve to) and `todo` (the work item raised from it, with its current status) — both composed at read time, neither stored | viewer |
| GET | `/api/v1/me/comment-reads` | `?artifact_ids=a,b` (at most 200: `400`) → `{comment_reads: [{artifact_id, read_at}]}`: when the caller last read each of those artifacts' comments in the active workspace. An artifact never read is left out (all its comments are unread); no ids answers `[]` | user |
| PUT | `/api/v1/me/comment-reads` | `{reads: [{artifact_id, read_at?}]}` → `{comment_reads}`, the reads stored. A missing or future `read_at` is now; an earlier one marks the comments after it unread. An id that is not a live artifact of the active workspace is skipped. `400` for no reads, more than 200, or an id that is not an id; `403` before the workspace has `comment-reads`. Works on a read-only plan | user |

### Figures

A file attached to an artifact is a **figure**, and carries a reference of
its own — `REQ-17-FIG-1` — built from the artifact's stable reference and a
per-artifact counter.

**What may be attached** is the catalogue in
`internal/domain/attachments/kind.go`: images (PNG, JPEG, GIF, WebP, SVG,
TIFF, BMP), PDF, and CAD (STEP, IGES, STL, 3MF, OBJ, PLY, glTF, DXF, DWG and
the common native part formats). Anything else is refused with `400`.

The **extension decides the recorded type**, not the uploaded
`Content-Type`: browsers send `application/octet-stream` for most CAD
formats. A declared image type is honoured for a file whose name says
nothing. Bytes are checked against the format's signature where it has one
(`%PDF-`, `ISO-10303-21`, `PK` …); formats with no dependable signature —
binary STL, native part files — pass on their extension, because nothing
rests on that check (see below).

Every attachment carries a **`kind`** in its JSON: `image`, `document`,
`model` or `other`, derived from the MIME type rather than stored, so a
client asks it instead of pattern-matching types of its own. `image/vnd.dxf`
and `image/vnd.dwg` are `model`: their registered types begin `image/` and
nothing can render them as pictures.

**Serving is an allowlist of one.** Only a raster image is served
`Content-Disposition: inline`. SVG, PDF, CAD and everything else is handed
over as a download under `Content-Security-Policy: sandbox; default-src
'none'; frame-ancestors 'none'`, and the API-wide `X-Frame-Options: DENY`
stands on every response. That is what makes storing a PDF or an opaque CAD
file safe without trusting its contents, and it is why the app previews those
formats by fetching the bytes with the member's session and rendering them on
its own origin rather than pointing a frame at the API.

**Only images reach a generated document.** A report embeds `kind: image`
attachments and nothing else; a download's attachment groups file non-images
under `documents`, `models` or `data` rather than `figures`.

- The number is minted once and **never reissued**: the counter only moves
  forward, so deleting a figure does not free its number, and two concurrent
  uploads cannot be handed the same one. A partial unique index on
  `figure_ref` backstops the counter.
- The stored name is the figure's (`REQ-17-FIG-1.png`, `REQ-17-FIG-2.step`),
  and a download is served under it, so saving one lands a file named for what
  the document calls it. The name the uploader's file had is kept as `original_filename`,
  and the on-disk path stays UUID-unique: the uploads directory is flat across
  projects, figure references are unique only within one, and each version
  needs a file of its own.
- An artifact with no stable reference yields no figure reference rather than a
  bare `FIG-1` that would collide once the artifact got one.

Adding a figure is an edit of the artifact that carries it: the upload takes
the artifact to a new version (REQ-4), through the same attribute-free update
as below, and writes the figure's note to its feed.

Uploading a **new version** keeps the figure's reference and supersedes its
file, and may change its format — a sketch replaced by the real drawing — so
each version carries its own `kind`. Because the artifact now shows something different, that upload also
takes the artifact to a new version and writes a note to its feed
("Figure REQ-17-FIG-1 updated from version 1 to 2 — …"). Superseded versions
stay retrievable through `?version=N`. The artifact's new version is an
attribute-free update: it does not demote an approved artifact or mark its
links suspect, because nothing the artifact *says* changed.

### Review queue

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/projects/{id}/review-queue` | Suspect links + `in_review` artifacts awaiting review | viewer |
| POST | `/api/v1/projects/{id}/review-round` | Start a review round: every in-scope draft moves to `in_review` | editor |

A **review round** is the bulk form of the single-artifact status change: it
walks the project's current artifacts and moves each one in `draft` to
`in_review`, leaving every other status exactly as it is. Each move publishes
the same `artifact.status_changed` event and writes the same feed note it
would have one at a time, so an artifact's own history explains how it entered
review; the round itself also publishes one
`project.review_round_started` event against the project.

The round carries no stored state, which is what makes running it each cycle
do the right thing: an `approved` artifact is left approved, because approval
was of that exact content, while one whose content was edited since approval
is already back in `draft` (see the status rules above) and so is picked up.
Running it twice with nothing in between writes nothing the second time.

```json
POST /api/v1/projects/{id}/review-round
{ "types": ["requirement", "test-case"] }
```

`types` is optional and must name artifact types from the catalog; an unknown
one is a 400 and nothing is written. The route is gated on `project-review-round`: a
workspace whose channel has not received it is answered `403` with the remedy. Omitted, the scope is **every type in the
catalog**, headings and descriptions included: a reviewer signs off the
document, and structure left out of every round would sit in draft for ever,
making a "reviewed" project one that still had unreviewed artifacts in it.
Proposal-mode agent runs are refused (403): the proposal vocabulary has no
status op, and a review-gated agent starting the review would defeat the gate.

The response reports what the run did — `moved` (the artifacts, in full) plus
`already_in_review`, `approved`, `superseded` and `out_of_scope` counts that
together account for every current artifact in the project, and `types`, the
scope actually used.

#### Deciding a review

The queue itself has no decision endpoint: approving and rejecting are the
ordinary status transitions, so a decision made from the queue and one made on
the artifact are the same write and land in the same history.

| Decision | Call |
|---|---|
| Approve | `PUT /api/v1/artifacts/{id}/status` with `{"status":"approved"}` |
| Send back | `POST /api/v1/chatter` with the reason, then `PUT …/status` with `{"status":"draft"}` |

`PUT /api/v1/artifacts/{id}/status` answers `400` for a status the catalog does not
have and `409` for a move the status rules refuse (`draft` → `in_review`;
`in_review` → `draft` or `approved`; `approved` → `superseded`); an agent run in
proposal mode is refused `403`.

A rejection is two calls, **in that order**. The reason is posted first: if
the note fails, nothing has been rejected and the reviewer can try again,
whereas the reverse order can leave an author with an artifact back in draft
and no word on what was wrong with it. The reason goes in as an ordinary note,
so `@name` mentions notify, `@@name` raises a to-do and `#REQ-12` cites,
exactly as they do from the notes panel.

### Notifications

Per-user, in-app (plus optional email — see `docs/operations.md`). SSE stream
pushes new items live.

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/notifications` | List the caller's notifications (`?view=inbox\|flagged\|cleared&unread=true&limit=&before=<cursor>`) as `{notifications, unread_count, next_cursor?}`: `limit` is a positive integer (`400` otherwise) and is capped, `next_cursor` (`<timestamp>\|<id>`) is present when a page came back full and is passed back as `before` (`400` for a malformed one) | user |
| POST | `/api/v1/notifications/read` | Mark specific notifications read `{ids}` (`400` `ids is required` for none) → `{updated, unread_count}` | user |
| POST | `/api/v1/notifications/read-all` | Mark all read → `{updated, unread_count}` | user |
| POST | `/api/v1/notifications/clear` | Archive the caller's inbox into the cleared view → `{cleared, unread_count}` | user |
| DELETE | `/api/v1/notifications/cleared` | Permanently delete what the caller has cleared (irreversible) → `{deleted, unread_count}` | user |
| PUT | `/api/v1/notifications/{id}/flag` | Flag or unflag one of the caller's notifications `{flagged}` (a boolean, required: `400` otherwise) → `{flagged}`; `404` `notification not found` | user |
| GET | `/api/v1/notifications/stream` | SSE stream of new notifications | user |
| GET | `/api/v1/me/notification-prefs` | Get the caller's email opt-out and push opt-in | user |
| PUT | `/api/v1/me/notification-prefs` | Update either preference (`email_notifications`, `push_notifications`); an absent field is left as it was; answers both | user |
| GET | `/api/v1/me/default-workspace` | The workspace the caller's sign-in lands in: `{org_id}`, `""` for the personal workspace (REQ-156) | user |
| PUT | `/api/v1/me/default-workspace` | Choose it: `{org_id}` names a workspace the caller belongs to (`404` otherwise, the same answer as an unknown one), `""` or the personal workspace's id means the personal workspace. A stable-channel workspace whose release predates the feature answers `403` with the remedy (`default-workspace` gate). The choice is re-checked against membership on every sign-in: a member who has left the workspace lands in their personal one | user |

#### Notification types

| Type | Fires on | Goes to |
|---|---|---|
| `run_failed` | An agent run finishes failed | Whoever launched it |
| `proposal_pending` | A proposal-mode agent write needs approval | Project editors and owners |
| `review_requested` | An artifact enters `in_review` | Project editors and owners |
| `interview_completed` | An interview participant finishes | Project editors and owners |
| `mention` | An `@name` in a comment | The mentioned project members |
| `budget_threshold` | Month-to-date spend crosses 80% or 100% | Workspace admins |
| `hosted_minutes` | The month's leased cloud runner minutes reach 80% or 100% of the plan's allowance | Workspace admins |
| `access_changed` | Your own workspace or project access changes | The affected member |
| `membership_changed` | Somebody joins, leaves, is invited, or changes role | Workspace admins |
| `release_published` | A server first boots on a new release (the top section of `RELEASE_NOTES.md`); `entity_ref.kind` is `release`, the title reads *OpenV version upgraded to 0.2.0* and the body carries the release's first bullets under their group headings. Or a stable release turns on for a workspace at its upgrade window, with the notes since the previous stable | Nightly: every account with a nightly-channel workspace, once per release (`release_announcements` claim). Stable: the workspace's members, once per workspace and release (`release_schedule` claim) |
| `release_scheduled` | A stable release is designated and will turn on for the workspace at its window, and again a day before it does | The workspace's admins |
| `release_support_window` | On a dedicated instance: a newer stable exists on the shared service and the 90-day support window is 30 or 7 days from closing, or has closed | Every workspace admin on that instance, once per warning however many workspaces they administer (`release_announcements` claim), stored under the first of them |

`access_changed` and `membership_changed` are two audiences for the same
events, and are separate types because the reasons differ: one answers "what
can I do now?", the other is workspace governance. Nobody is notified about
their own action, and somebody who leaves voluntarily is not told they left
— only the admins are. An invitation to an address with no account notifies
the admins only; the invitation email is that person's notification. Taking
an invitation up notifies the admins the same way whichever door it came
through — a sign-up carrying the link (`POST /auth/register` with
`invite_token`), the link taken up signed in (`POST /auth/invitations/accept`)
or a single sign-on — and never the person who joined, whose action it was.
Project membership changes reach the affected member but **not** workspace
admins: project roles change constantly and would drown the arrivals and
departures that matter.

Both email by default (with everything else in `DefaultEmailTypes`, overridable
with `OPENV_EMAIL_NOTIFICATION_TYPES`), because an access change is exactly the
thing somebody needs to know while they are not looking at the app.

#### Where a notification leads, and what it says

The bell, the email's link and the web push's `url` open the same page for
a notification, chosen by its `entity_ref.kind`:

| `entity_ref.kind` | Opens |
|---|---|
| `run`, `proposal` | `/projects/<project_id>/agent-runs?run=<run_id>` (no `?run=` without a run id) |
| `run` with no `project_id` | `/org/runs?run=<run_id>`, the workspace Runs page (`/projects` without a run id). The bell opens it once the workspace has the `workspace-runs` feature, and the projects list before; the page itself sends a member there before the feature is on |
| `interview` | `/projects/<project_id>/interviews` |
| `artifact` | `/projects/<project_id>/requirements` |
| `project_membership` | `/projects/<project_id>/settings?tab=members` |
| `membership` | `/org/settings?tab=members` |
| `org_usage` | `/org/settings?tab=usage` |
| `org_limits` | `/org/settings?tab=billing` |
| `release` | `/whats-new` |
| `support_window` | `/org/settings` |
| anything else | `/projects/<project_id>`, or `/projects` without a project |

The email's link is that path after `FRONTEND_URL`; the push's `url` is the
path alone. Bodies are plain text: a release's notes arrive with their
Markdown rendered as text, a review request quotes the artifact's title
exactly as written, and a support-window warning counts the days left
rounding up ("Upgrade OpenV within 2 days", "within 1 day", and "today"
with less than a day left). A push body longer than 200 characters is cut
after the last whole word or line that fits, with an ellipsis. An email's
subject outside ASCII is sent as RFC 2047 encoded words, and a line break
in any header value from data is sent as a space.

### Web push subscriptions

Per-device web push for the same high-signal types (REQ-109). Session cookie
only — run tokens and worker keys are refused — and every query is keyed on
the session's user id, so a member only ever sees or withdraws their own
devices. Off unless the server has a VAPID key pair (`docs/operations.md`).

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/me/push/config` | `{enabled, public_key}`; `enabled` is false when no VAPID keys are configured | user |
| GET | `/api/v1/me/push-subscriptions` | `{subscriptions: [...]}` — the caller's devices, never their encryption keys | user |
| POST | `/api/v1/me/push-subscriptions` | Register this device: `{endpoint, keys:{p256dh, auth}, user_agent?}` (`endpoint` and both keys are required: `400`) → 201; `503` on a server with no push store. Idempotent on `endpoint`: re-posting refreshes the keys | user |
| DELETE | `/api/v1/me/push-subscriptions` | Withdraw a device: `{endpoint}` → 204 (204 too when nothing was there) | user |

`endpoint` must be an `https` URL on port 443, with no credentials, whose
host is a known push service: `fcm.googleapis.com`, `*.push.apple.com`,
`*.notify.windows.com`, `push.services.mozilla.com`,
`updates.push.services.mozilla.com` or `*.push.services.mozilla.com`, plus any
host listed in `OPENV_PUSH_ENDPOINT_HOSTS` (comma-separated, exact or
leading-wildcard, for a self-hosted push service — see `docs/operations.md`).
Anything else, including an address literal, is **400**; no name is resolved.

The 201 body is the **persisted** row, so re-posting a device already on file
answers with the same `id` and `created_at` that `GET
/api/v1/me/push-subscriptions` lists.

A push service that answers 404 or 410 deletes the subscription server-side;
any other failure stamps `failed_at` and keeps the row, which a later
successful send clears.

### Search and saved searches

The workspace-wide artifact search, and a member's saved searches: the
named chip sets a page's search bar puts back (issue #722). A saved search
belongs to the caller, their active workspace and a `scope`, the key a page
stores them under (1 to 64 of `A-Z a-z 0-9 . _ : -`, such as
`requirements` or `global-search`). `value` is the bar's state, a JSON
object the frontend writes and reads back (at most 16 KB).

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/search` | `?q=&limit=&mode=keyword\|semantic\|hybrid` → `{mode_used, hits: [{artifact_id, project_id, project_name, type, title, snippet, ref?, score?}]}` across the projects the caller can read in the active workspace. With the `chip-search` feature, `project`, `type`, `status` and `owner` (each repeated or comma-separated) narrow the hits (an owner as a substring, without regard to case), a search of those alone needs no `q`, and `facets=1` adds each hit's `status` and `owner`; a faceted search runs the keyword path whatever `mode` asks | user |
| GET | `/api/v1/me/saved-searches` | `?scope=` (required: `400`) → `{saved_searches: [{id, user_id, org_id, scope, name, value, shared, created_at}]}`: the caller's own in the active workspace, then those other members shared, each by name | user |
| POST | `/api/v1/me/saved-searches` | `{scope, name, value, shared?}` → 201 with the stored row. Saving under a name the caller already used in the scope replaces its value and sharing, keeping its `id`. `400` for a bad scope, a blank or over-120-character name, a value that is not an object or no active workspace; `409` past 100 in a scope; `403` before the workspace has `chip-search` | user |
| DELETE | `/api/v1/me/saved-searches/{id}` | Delete one of the caller's own → 204; `404` for any other id, another member's shared one included | user |

### Meta

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/meta/artifact-types` | Artifact type catalog | user |
| GET | `/api/v1/meta/link-types` | Link type catalog (see `docs/link-type-rules.md`) | user |

### Release

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/release` | The release this server runs, from the `RELEASE_NOTES.md` it was built with: `{version, date, notes: [...], categories: [{name, notes}], markdown, releases: [...]}` — `version` is the top section's semantic version (`0.2.0`; a date for the releases from before OpenV had version numbers; empty when the notes name none yet), `notes` its bullets flat, `categories` the same bullets grouped (`New features`, `Maintenance updates`, `Bug fixes`), `markdown` that section as written, and `releases` every release newest first in the same shape (a stable release carries `stable_since`), plus `stable` — the newest stable release `{version, since, previous, notes, categories}` with the notes of every release since the previous stable merged, or `null` — and `deployment` (`shared` or `dedicated`). The notes file itself is never served: it also holds what has not shipped yet. `Cache-Control: no-store`: open tabs poll it to notice a newer release and offer a reload | user |
| GET | `/api/v1/public/release` | The release feed dedicated instances poll: `{version, stable, stable_since}`, cacheable for five minutes | open |

### Share links and the open-source showcase

Project share links (REQ-149) and the projects an open-source workspace
publishes (REQ-151); `docs/sharing.md` explains both. Every path here is
open: a share token is the credential, so the lookups are throttled per
address on the invite-preview bucket and the token is redacted from the
request log. Every unusable link — unknown, revoked, expired — gets the
same `404`.

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/public/share/{token}` | What the link shows: `{role, project: {id, name, description}, workspace, counts, snapshot?}`. A **public** link carries `snapshot`, the live project as a read-only export (artifacts, links; attachment metadata but no files), `Cache-Control: no-store`; a **reviewer** link carries the project's name only, since the holder signs in and uses the app | token |
| GET | `/api/v1/public/share/{token}/page` | The page a link unfurler reads: HTML whose Open Graph and Twitter-card tags name the project and point at the preview image, with a refresh into the app at `${FRONTEND_URL}/s/<token>` for a browser. The frontend's nginx serves `/share/<token>` from here | token |
| GET | `/api/v1/public/share/{token}/preview.png` | The 1200×630 preview card: project name, workspace, artifact counts, description; drawn on the API, cached 5 minutes | token |
| GET | `/api/v1/public/open-source/projects` | Every project of a workspace on the `open_source` plan that has a baseline: `[{project_id, name, description, workspace, baseline_id, baseline, snapshot_at, counts}]`, newest snapshot first, with the name and description the baseline recorded. A project with no baseline is not listed: what an open-source workspace publishes is its latest snapshot, never live work | open |
| GET | `/api/v1/public/open-source/projects/{id}` | That project's latest baseline in the share shape above, with `baseline` naming the snapshot and `project` carrying the name and description it recorded; the snapshot leaves out `linked_artifacts` (other projects' refs and titles). One `404` for a project that is private, unknown or unbaselined | open |
| GET | `/api/v1/public/open-source/projects/{id}/page` | Unfurl page for the project, as for a share link; the frontend serves `/open-source/p/<id>` from here and the app opens at `/open-source/<id>` | open |
| GET | `/api/v1/public/open-source/projects/{id}/preview.png` | Its preview card | open |

### Platform administration

The Platform admin page (account menu → Platform admin, REQ-155) for the
deployment's operators. Platform admins only: `401` signed out, `403` for
everybody else.

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/admin/workspaces` | Every live workspace with its plan, channel and `members` count, oldest first | platform admin |
| GET | `/api/v1/admin/users` | Every account: `[{id, name, email, auth_provider, is_admin, created_at}]`, admins first | platform admin |
| POST | `/api/v1/admin/users/{id}/password-reset` | Mint a password reset link for an account and answer it **once**: `{link, expires_at}`, valid 24 hours, works once (REQ-158). Nothing is emailed: the admin passes the link on however they talk to the person, which is the support path and the only path on a deployment with no mailer. Following it verifies nothing about the mailbox. `404` unknown account; `409 no_password` for an account that signs in through an identity provider. Logged with the admin's id | platform admin |
| PUT | `/api/v1/admin/users/{id}/admin` | Grant or remove platform-admin standing `{is_admin}` → the account. `400` when an admin tries to remove their own standing or the last admin's; `404` for an unknown account | platform admin |
| GET | `/api/v1/admin/metrics/users` | The user dashboard: `{generated_at, total_users, new_users_7d, new_users_30d, new_users_prev_30d, dau, wau, mau, stickiness, lost_users, newly_lost_30d, lost_after_days, signups, active, auth_providers, countries, unknown_country, cohorts}`. `signups` and `active` are 90 daily `{day, count}` points; `countries` is `[{country, users, active_30d}]` by each user's latest Cloudflare `CF-IPCountry`; `cohorts` is six monthly `{month, size, retained[]}` rows, `retained[k]` the share of that month's sign-ups active k months later. A user is lost after 30 days with no activity. `503` when the deployment has no metrics service | platform admin |
| GET | `/api/v1/admin/metrics/usage` | The usage view, counts only (no artifact text, title or reference): `{generated_at, weeks, pace_weeks, workspaces, users}`. `weeks` names 12 rolling seven-day windows by their last day, oldest first, the last ending today. Each workspace is `{id, projects, requirements, test_cases, other_artifacts, links, test_runs, test_results, comments, members, active_members_30d, changes, last_activity?, pace}`: live rows only (an archived artifact, a removed link and automatic chatter entries do not count), and `changes` one count per week of the domain events a user or agent made in it. Each person is `{id, workspaces: [{workspace_id, role}], changes, active_days, last_active?, pace}`: `changes` their own events per week, `active_days` the days they were signed in. `pace` is `{recent, previous, change, trend}`, the last `pace_weeks` weeks against the `pace_weeks` before; `trend` is `accelerating` (change ≥ +25%), `steady`, `slowing` (≤ −25%), `new` (none before), `dormant` (none lately) or `idle`. A person with no changes is paced on `active_days`. `403` until the admin's active workspace has `admin-usage`; `503` when the deployment has no metrics service | platform admin |
| GET | `/api/v1/admin/metrics/adoption` | The adoption view, counts and dates only (no artifact text, title or reference, no project name, and of an event's payload only `artifact_type`): `{generated_at, milestones, recent_days, people}`. `milestones` lists the first steps in funnel order: `signed_up`, `joined_project`, `first_requirement`, `first_hazard`, `first_test_case`, `first_link`, `first_test_result`, `first_baseline`, `invited_someone`, `returned` (signed in on a second day). Each person, newest sign-up first, is `{id, signed_up, projects, owned_projects, workspaces_active, created, links, test_results, baselines, comments, invitations, changes, via_runner_key, changes_recent, active_days, milestones}`: `created` maps an artifact type to how many the person created, `projects` counts the projects they belong to or changed something in, `changes` every event they made, signed in or through their personal runner key (`via_runner_key`), `changes_recent` those of the last `recent_days` days, and `milestones` maps each step reached to its day. An agent's change is not the person's who started it. `403` until the admin's active workspace has `admin-adoption`; `503` when the deployment has no metrics service | platform admin |
| GET | `/api/v1/admin/metrics/adoption/{id}` | One person's drill-down: their row of the adoption view plus `{recent_days, active_days_recent, actions, projects_detail}`. `actions` is one `{event_type, total, recent, via_runner_key, last}` per kind of change, most frequent first; `projects_detail` one `{number, workspace_id?, role?, created, changes, first_change?, last_change?}` per project, numbered from 1 in the order the person came to it, with no project id or name. `404` for an unknown account; `403` and `503` as above | platform admin |
| GET | `/api/v1/admin/metrics/visitors` | The visitor dashboard: `{generated_at, visitors_today, visitors_7d, visitors_30d, new_visitors_7d, new_visitors_30d, new_visitors_prev_30d, conversions_30d, conversion_rate_30d, conversions_prev_30d, conversion_rate_prev_30d, signups_30d, tracked_signups_30d, visitors, new_visitors, conversions, landing_pages, sources, countries}`. A visitor is one browser, named by the `openv_vid` cookie `POST /api/v1/public/visits` sets; `visitors*` count those that came while not signed in, `new_visitors*` those first seen in the window. A visitor converts when the account it is later linked to was made after its first visit; `conversion_rate_30d` is `conversions_30d / new_visitors_30d`, the `prev` fields the 30 days before. `tracked_signups_30d` of `signups_30d` were made from a counted browser. `visitors`, `new_visitors` and `conversions` (accounts by sign-up day) are 90 daily `{day, count}` points; `landing_pages`, `sources` (utm_source or referring host, `""` for direct) and `countries` (`""` unknown) are the top 10 `{name, visitors, conversions}` of the last 30 days' new visitors. `503` when the deployment has no metrics service | platform admin |
| POST | `/api/v1/public/visits` | The site visit beacon the app sends once per page load and again on sign-in: `{path, referrer, utm_source}` → `204`. Names the browser by the `openv_vid` cookie (a random UUID, HttpOnly, a year from the last visit), minting one when it has none or a malformed one. Not signed in, it counts the visitor for the day, keeping its first landing page as a template (`/share/:token`, never the token; the query dropped), its source and Cloudflare's country; signed in, it links the visitor to the account instead. A user agent that names a bot or script, `Sec-GPC: 1` or `DNT: 1` gets `204` with no cookie and nothing counted, as does an address over 60 beacons at once or 600 an hour; `400` for a body that is not JSON. No IP address is kept | open |

Plans are changed with `PUT /api/v1/orgs/{id}/plan` (above).

### Shared demo products (community pool)

The joke products the new-project wizard rolls for testing. This is the only
route group in OpenV that is deliberately cross-tenant: every workspace reads
and writes the same pool, so it grows as people share what their agents
invent. Consequently the gates are tighter than the role ladder alone:

- **Reading** needs a session, so the pool is never anonymous or crawlable.
- **Publishing and reporting** need a signed-in *person* — an agent run token
  or a worker key is refused. A product a member's agent invents is published
  automatically by their browser, under their session, so the pool grows on
  its own while every row stays attributable to an account and counts against
  that workspace's daily cap. Nothing reviews an entry before other tenants
  see it: reporting and admin deletion are what cover that.
- Entries are sanitized server-side to inert single-line text (no line
  breaks, backticks, angle brackets, links, or the `openv-suggestion`
  marker), capped per field, deduplicated by normalized name, rate-limited
  per workspace per day (`OPENV_SHARED_PRODUCT_DAILY_LIMIT`, default 20) and
  capped in total (`OPENV_SHARED_PRODUCT_POOL_LIMIT`, default 5000).
- Responses carry no author identity. `created_by_org` / `created_by_user`
  are stored for rate limiting and takedown only.
- Reports are per person: `ReportsToHide` (3) *distinct* reporters hide an
  entry pending review; one account clicking repeatedly changes nothing.
- Votes are per person too, and the same gate applies: a session user votes,
  an agent-run token or a runner key cannot. Voting is idempotent on both
  sides — hence `PUT` / `DELETE` rather than `POST`.

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/shared-products` | List the visible community pool | user |
| POST | `/api/v1/shared-products` | Share a product with every workspace `{category, name, description, vision, problem, target_users}` → `201` with the entry; `400` for a field that is empty, too long, holds a link or other text the sanitiser refuses, `409` for a name already in the pool, `429` past the workspace's daily cap or when the pool is full, `403` for an agent run or a runner key | org member (session only) |
| POST | `/api/v1/shared-products/{id}/report` | Flag an entry for review → `204` | user (session only) |
| PUT | `/api/v1/shared-products/{id}/vote` | Vote for an entry | user (session only) |
| DELETE | `/api/v1/shared-products/{id}/vote` | Withdraw your vote | user (session only) |
| DELETE | `/api/v1/shared-products/{id}` | Remove an entry outright → `204`; `403` for anyone else | platform admin |

`GET /api/v1/shared-products` takes `?limit=` (default 200, max 500) and
`?sort=`:

| `sort` | Order | Rows |
|---|---|---|
| `recent` (default) | newest first | every visible entry |
| `top` | most votes first, then newest | only entries with at least one vote |
| `top_week` | most votes in the last 7 days first, then newest | only entries voted for in that window |

Any other `sort` is `400`. Every row carries `votes` (all time), `votes_week`
(votes inside the rolling seven-day window, counted by the database against
its own clock) and `voted` — *your* vote, so a caller with no session user
(a workspace runner key) always reads `false`.

Both vote endpoints answer `200` with `{"votes": N, "votes_week": N,
"voted": true|false}`, and `404` for an id that is unknown *or* hidden: a
hidden entry is out of every list and cannot be voted for either.

### Product profile, V&V, test runs

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/projects/{id}/profile` | Product profile (vision, users, constraints) | viewer |
| PUT | `/api/v1/projects/{id}/profile` | Update product profile `{vision, problem_statement, target_users, constraints, success_metrics, settings}`: the whole profile, each key replaced by what is sent | editor |
| POST | `/api/v1/projects/{id}/test-runs` | Create test run `{name, description?, baseline_id?}` → `201` (`400` for a blank `name`). A `baseline_id` names one of the project's baselines: one no row has, a deleted one, a malformed id or another project's answers `404` `baseline not found`, after the project guard and the body's decode, and no run is created | editor |
| GET | `/api/v1/projects/{id}/test-runs` | List test runs. A run whose `baseline_id` names no baseline of its project, as when the baseline was deleted after the run named it (a baseline delete goes ahead, and the run keeps the id as history, REQ-13), carries `baseline_deleted: true`; the field is left out when the baseline exists or no baseline is named. It is read from the baselines on every read, as in every answer below that holds a run | viewer |
| GET | `/api/v1/test-runs/{id}` | Test run details, `baseline_deleted` as in the list | viewer |
| PUT | `/api/v1/test-runs/{id}` | Update test run: `{status}`, `completed` or `aborted`, from `in-progress` (`400` for another status, `409` for a run already closed); the answer marks `baseline_deleted` as the list does. No route changes a run's `baseline_id` | editor |
| DELETE | `/api/v1/test-runs/{id}` | Delete a test run that holds no result. `409` for one that holds results, which are kept (REQ-13): `a test run that holds results is kept: complete or abort it instead of deleting it` for a run in progress, and `a test run that holds results is kept: this one is already completed` (or `aborted`) for a closed one | editor |
| POST | `/api/v1/test-runs/{id}/results` | Record a test result `{test_case_id, status, notes?, evidence?}`, `status` being `pass`, `fail`, `blocked` or `not-run` (`400` otherwise, and `400` for a `test_case_id` that is no test case). Recording a case again adds a result with an id of its own rather than overwriting the earlier one, which stays in the run's history; the one recorded last is the case's current result wherever a result is read, its times always after those of the result it supersedes, an omitted `evidence` carries the current one's, and the current one's evidence citations move to it (REQ-13, REQ-121). `404` `artifact not found` for a `test_case_id` no artifact of the run's project has; `409` `this test run is completed; only in-progress runs accept new results` (or `aborted`) for a closed run, and `403` for an agent run recording a test case whose `execution_method` is `manual` or `physical` | editor |
| POST | `/api/v1/test-runs/{id}/agent-run` | `{agent_slug, test_case_ids?}`: launch an agent on the run's agent-executable cases → `201 {run, executing, skipped}`; `400` for a blank `agent_slug` or when no selected case is agent-executable, `404` `agent not found`. Refused `403` for a proposal-mode agent run, and `409` for a closed run, before the body is read, as a result there is: `this test run is completed; only in-progress runs accept new results` (or `aborted`) | editor |
| GET | `/api/v1/test-runs/{id}/results` | The run's current result per test case, the latest recorded first; `?history=true` lists every result recorded in the run, those later results superseded included, newest first | viewer |
| GET | `/api/v1/test-runs/{id}/citations` | Evidence cited across the run, keyed by test result id | viewer |
| GET | `/api/v1/projects/{id}/vv/coverage` | Verification coverage summary. A requirement refined by requirements of child projects carries them as `refinements` (each with its own rollup in its project), `flow_down` (the worst of them) and, when it has no evidence of its own, takes the flow-down as its `rollup` with `via_refinements` set (REQ-146) | viewer |
| GET | `/api/v1/projects/{id}/vv/matrix` | Traceability matrix | viewer |
| GET | `/api/v1/projects/{id}/vv/gaps` | Coverage gaps | viewer |
| GET | `/api/v1/projects/{id}/vv/report` | V&V report PDF: the coverage and gaps `vv/coverage` and `vv/gaps` answer, flow-down included (REQ-146), and the test runs | viewer |

### Target releases

A project's target releases are its ordered milestones ("MVP", "V1.0"). An
artifact targets a range of them through two attributes holding release ids:
`target_release`, the release it is introduced in, and the optional
`target_release_until`, the last release it is in; with no last release it is
in every later one. An artifact with neither inherits its nearest ancestor's
range. An artifact write naming a release the project does not have, a last
release before the first, or a last release with no first is a `400`; on an
update only a targeting that changes is checked. Writes are gated by the
`target-releases` feature (`403` on a stable-channel workspace without it).

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/projects/{id}/releases` | The project's releases in order: `[{id, project_id, name, description, target_date, status, position, released_at, created_at, updated_at}]`, `[]` for none. `target_date` is `YYYY-MM-DD` or `null`; `status` is `planned`, `in_progress` or `released` | viewer |
| POST | `/api/v1/projects/{id}/releases` | Add a release at the end of the order `{name, description?, target_date?, status?}` → `201`. `409` for a name the project already has (in any case), `400` for an empty name, a date not written `YYYY-MM-DD` or an unknown status. A status that becomes `released` stamps `released_at` | editor |
| PUT | `/api/v1/projects/{id}/releases/{releaseId}` | Change `{name?, description?, target_date?, status?}`; an omitted field is kept, an empty `target_date` clears it. `404` for a release of another project | editor |
| DELETE | `/api/v1/projects/{id}/releases/{releaseId}` | Delete a release no current artifact targets → `204`; `409` while one does | editor |
| PUT | `/api/v1/projects/{id}/release-order` | Set the order `{ids}`, naming every release of the project once (`400` otherwise) → the list | editor |
| GET | `/api/v1/projects/{id}/vv/releases` | Every release's `summary` (`total`, `introduced`, `approved`, `verified` (a rollup of `pass` or `verified-manually`), `ready` (both), `by_status`, `by_rollup`) and `unassigned`, `unassigned_ids`: the requirements no release targets. Rollups are `vv/coverage`'s, flow-down included | viewer |
| GET | `/api/v1/projects/{id}/vv/releases/{releaseId}` | One release's progress: `release`, `summary`, `entries` (each requirement in it with `ref`, `title`, `status`, `rollup`, `range` `{from, until?, inherited_from?}`, `introduced`, `test_case_ids`, `latest_results`) and `burn_up`, one `{date, scope, verified}` per day (sampled to at most about 120 points) from the release's creation, or its earliest requirement, to today or the day it was released | viewer |

### Workspace limits

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/orgs/{id}/limits` | Every limit the workspace is subject to, with usage where countable | member |

Any member may read it: what the workspace allows is not privileged, and
hiding it only produces a surprise at the moment somebody is refused. The
response carries the plan, whether the deployment is self-hosted (which
decides the remedy offered), and one entry per limit under `limits`:

```json
{
  "key": "max_members",
  "label": "Workspace members",
  "description": "How many people can be in this workspace. Pending invitations count towards it.",
  "unit": "count",
  "limit": 25,
  "unlimited": false,
  "used": 7
}
```

`unlimited` is stated rather than implied, so a client never has to know that
`0` is special. `used` is absent for limits whose usage cannot be counted.
`fixed` marks a ceiling nothing raises — no plan, no setting — so a client can
show it as a fact rather than as a warning that the workspace is full. A
**personal workspace** reports `max_members` as `{"limit": 1, "fixed": true}`
whatever its plan says: it is one person's by definition, and adding anybody to
it is refused by `POST /orgs/{id}/members` and `/invitations` with `400`, not
as a limit refusal.

**When a limit stops a call**, the answer is `403` with
`"code": "limit_reached"` and the arithmetic attached:

```json
{
  "error": "Workspace members: this workspace allows 5 and already has 5 (including invitations not yet accepted). Upgrade the workspace's plan to raise this limit, or ask a workspace admin to.",
  "code": "limit_reached",
  "limit": "max_members",
  "label": "Workspace members",
  "used": 5,
  "allowed": 5,
  "remedy": "Upgrade the workspace's plan to raise this limit, or ask a workspace admin to."
}
```

`error` is self-sufficient — a client that shows only that string still tells
the person what stopped them and what to do. `remedy` is the same sentence on
its own for clients that want to present it separately, and it differs by
deployment: a self-hosted instance names the setting to change rather than
offering a plan upgrade.

`403` rather than `402`: Payment Required would be wrong on a deployment with
no plan and nobody to pay, and one code has to serve both. Evidence uploads
are the exception, answering `413` because there the refusal is about the size
of the request.

Limits are enforced when creating a shared workspace, bringing somebody into
one (pending invitations count towards the seat total), and creating a
project. `docs/operations.md` covers how an operator sets them.


### Billing

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/public/plans` | The plans for sale with their confirmed amounts per currency | open |
| GET | `/api/v1/orgs/{id}/billing` | The workspace's billed plan, entitled plan and subscription snapshot | admin |
| POST | `/api/v1/orgs/{id}/billing/refresh` | Re-read the workspace's subscription from the provider now; `{"session_id"}` binds a just-completed checkout | admin, rate limited |
| POST | `/api/v1/orgs/{id}/billing/checkout` | `{"plan","interval","currency"}` → `{"url"}`, the provider's checkout page | admin, rate limited, channel gated |
| POST | `/api/v1/orgs/{id}/billing/change` | `{"plan","interval"}` → the state; moves the live subscription in place, prorated | admin, rate limited |
| POST | `/api/v1/orgs/{id}/billing/portal` | `{"url"}`, the provider's self-service portal (card, address, VAT number, invoices, cancel) | admin, rate limited |

Billing is an optional module (`docs/plans/billing-stripe.md`). With no
provider configured — every self-hosted deployment — the public catalogue
answers `{"billing_enabled": false, "plans": []}` and the workspace routes
answer `404` with `code: "billing_unavailable"`. The routes are registered
either way, so the surface is the same on every deployment.

The catalogue is served from the last reading the reconcile job confirmed
against the provider, never from a live call: an open endpoint cannot be
made to spend the provider's rate limit, and an outage never blanks the
pricing page. Amounts are in the currency's minor unit (pence, cents):

```json
{
  "billing_enabled": true,
  "as_of": "2026-09-21T22:00:00Z",
  "currencies": ["eur", "gbp", "usd"],
  "plans": [
    {"plan": "business", "per_seat": true,
     "intervals": {"month": {"amounts": {"gbp": 1200, "usd": 1500, "eur": 1400}, "tax_behavior": "exclusive"}}}
  ]
}
```

The workspace state carries `org_id`, `plan` (billed), `entitled_plan` (what the
limits resolve from — the free tier once a subscription lapses), `granted`
(a platform admin's plan, nothing to buy) and `billing` (status, interval,
seats, period end, cancel-at-period-end, grandfathered, synced-at), `self_hosted`
and `plans`, the public catalogue below. Provider
object ids never reach a client. A refresh reads from the provider and can
grant nothing it does not hold; a provider failure is `503` with
`code: "billing_upstream"` and `Retry-After`, the workspace left as it was.
A `session_id` the provider does not know is its answer, not a failure:
`404` *checkout not found*, with no `Retry-After`, the workspace left as it
was.
The limits response likewise carries `entitled_plan`, `plan_status` and
`grandfathered`, so a member can see there is a payment problem without
seeing anything about money. Each flag (`hosted_automation`, `teams`,
`workspace_budget`) is listed with `kind: "flag"` and `included`, and
`hosted_runner_minutes_month` with the month's leased minutes as `used`.

**Read-only over plan.** `read_only` is true, and `over_plan` names the
limits, while a workspace holds more than its plan allows (more members
than `max_members`, more projects than `max_projects`) — after a lapsed
subscription, say. Every mutating request scoped to that workspace or its
projects then answers `403` with `code: "plan_read_only"`, `over` and
`remedy`, except the sixteen writes registered `alwaysWritable`, which
answer as on a writable workspace: the writes that bring it back under
plan or out (removing a member or leaving, revoking an invitation,
deleting a project or the workspace), the billing endpoints, and import;
three revocations, which only take access away
(`DELETE /orgs/{id}/worker-keys/{keyId}`,
`DELETE /orgs/{id}/my-runner-key`, `DELETE /share-links/{id}`); three
writes that touch only the caller's own session or lease
(`POST /orgs/{id}/activate`, `PUT /orgs/{id}/members/me/preview`,
`DELETE /orgs/{id}/runner-session`); and `POST /agent-runs/{id}/cancel`,
for its launcher, the project's editors and, for a run in no project, the
workspace's admins alike. The remedy, like a
`limit_reached` one, suits the deployment: the Billing tab where billing
exists, and on a self-hosted deployment the `OPENV_LIMITS` settings to
raise, the `error` there naming the deployment's limit, not the plan's.
Reads, and export in every format, are never refused in any state. A flag
the plan does not include is refused with `403 limit_reached` naming the
flag, at: creating a hosted runner and a hosted worker's run claim
(`hosted_automation`; a claim by the member's own Agent Connector is never
gated), creating a people-team and granting a team on a project
(`teams`), and the workspace usage rollup and budget (`workspace_budget`).
A cloud-runner lease is cut to the month's remaining
`hosted_runner_minutes_month` and refused with `limit_reached` once none
is left.

A purchase is a redirect: `checkout` answers with a page of the provider's
and the browser returns to the Billing tab with `?checkout=done&session_id=`,
which the tab hands to `refresh`; the platform verifies the session belongs
to that workspace (`403 checkout_mismatch` otherwise), records the
subscription, and marks the buyer's one trial used. `checkout` answers `400
unknown_plan` for a plan, interval or currency not on sale, or a currency
other than the one the workspace's first purchase fixed; `409
already_subscribed` while a subscription is live (as a platform admin's plan
grant over it is), `409 granted_plan` where
a platform admin set the plan, `400` for `business` on a personal
workspace, and `503 billing_upstream` with `Retry-After` while the
platform has not yet confirmed the prices with the provider (the message
says so; the workspace is left as it was). Where two admins complete two checkouts, the second is cancelled
at bind and the tab says so. `change` keeps one subscription per workspace
(`409 no_subscription` without one): `business_lite` bills a quantity of
one, `business` the workspace's seats. `portal` needs a customer record
(`409 no_customer`). Checkout, change and portal are limited to a burst of 5 then 20 an hour per
workspace (`OPENV_BILLING_WRITE_BURST` / `_REFILL_PER_HOUR`), and refresh to its own
burst of 10 then 120 an hour (`OPENV_BILLING_REFRESH_BURST` / `_REFILL_PER_HOUR`);
beyond either it is `429` with `Retry-After`.
### Evidence bundles

A bundle is one physical or manual capture session — what was done, when, by
whom, under what conditions, and the files it produced. It belongs to the
project rather than to a run, because one session commonly answers several
test cases at once: a single 90-minute noise sweep across idle, half and full
load is the evidence for all three. Results **cite** a bundle; the same bundle
may be cited by any number of results, in this run and in later ones.

A bundle carries a citable reference (`EVD-1`), unique within the project and
never reissued, and may have no files at all — for an inspection or a
demonstration, a written account is the evidence.

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/projects/{id}/evidence-bundles` | List bundles, newest capture first | viewer |
| POST | `/api/v1/projects/{id}/evidence-bundles` | Record a capture session `{title, summary?, captured_at?, captured_by?, conditions?}` → `201` (`title` is required, and each field has a length bound: `400`) | editor |
| GET | `/api/v1/evidence-bundles/{id}` | One bundle with its files and the results citing it | viewer |
| PUT | `/api/v1/evidence-bundles/{id}` | Edit a bundle (the `ref` and project are fixed); the body is the whole record, `{title, summary, captured_at, captured_by, conditions}`, and every field is replaced by what is sent | editor |
| DELETE | `/api/v1/evidence-bundles/{id}` | Delete a bundle, its files and its citations → `204` | editor |
| POST | `/api/v1/evidence-bundles/{id}/files` | Upload one file (multipart, streamed) → `201` with the file; `400` for a body that is not multipart or holds no file | editor |
| GET | `/api/v1/evidence-files/{id}/download` | Download a file | viewer |
| DELETE | `/api/v1/evidence-files/{id}` | Delete one file | editor |
| GET | `/api/v1/test-results/{id}/citations` | The bundles a result rests on | viewer |
| POST | `/api/v1/test-results/{id}/citations` | Cite a bundle (`{"bundle_id", "note"}`; `400` `bundle_id is required`) → `201` | editor |
| DELETE | `/api/v1/test-results/{id}/citations/{bundleId}` | Drop a citation; the bundle is untouched | editor |

**Uploads** are a separate path from artifact figures, and the rules differ.
Any file type is accepted; the per-file cap is `OPENV_MAX_EVIDENCE_MB`
(default 200), distinct from the figure cap: the workspace plan's `max_upload_mb`
(128 MB on the free plan), which `OPENV_MAX_UPLOAD_MB` overrides. The
body is streamed to disk rather than buffered, and its SHA-256 is recorded at
upload.

**Downloads are never rendered.** Evidence may be any format, including ones
that carry script, so every file is served `application/octet-stream` with
`Content-Disposition: attachment`, `X-Content-Type-Options: nosniff` and a
`default-src 'none'` policy. The recorded digest is returned in
`X-Evidence-SHA256` so a downloader can check the bytes against the record.

**Storage** is capped per workspace by the `evidence_storage_mb` org limit
(single and the legacy `free` 2048, Business Lite 10240, Business and the legacy
`team` 20480, unlimited on enterprise and self-host), because uploads share one volume with the rest of
the deployment. An upload that would exceed it is refused with `413` and a
message naming the current usage. Citing a bundle twice from one result is
accepted quietly rather than refused — it is the state the caller asked for —
and answers `201` with the citation already stored: its `id`, `created_at`
and `note`, which the repeat leaves as they were.

`vv/gaps` returns one list of artifact IDs per bucket:

| Bucket | Contents |
|---|---|
| `requirements_without_method` | No `verification_method` attribute set |
| `requirements_without_test_case` | Method is `test` but no test case verifies it |
| `requirements_unverified` | Method is set to any method other than `test` (`demonstration`, `analysis`, `inspection` or any other value the project uses) and it is not yet marked verified — no test case can cover these, so they would otherwise be invisible here even though the coverage rollup already counts them as `uncovered` |
| `requirements_failing` | Latest result of a verifying test case is a fail |
| `orphan_test_cases` | Test cases that verify nothing |
| `needs_without_requirement` | User needs no requirement derives from |
| `hazards_unmitigated` | Hazards no design item mitigates |

`requirements_unverified` is derived from the same rollup `vv/coverage`
computes, so the two views cannot disagree about a requirement.

### Requirement quality

Advisory linting of requirement wording. `quality-rules` names the project's
normative convention (`shall` — ISO/IEC/IEEE 29148 — or `rfc2119`) and the
severity of each rule; a project inherits its workspace's rules until it sets
its own, and an empty PUT body clears the override. Reports carry the rule set
they were produced under, since the same sentence scores differently between
conventions.

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/projects/{id}/quality` | Lint every requirement/user need (`?baseline_id=` lints a snapshot). A citation is judged by the rule `/artifacts/{id}/quality` applies (REQ-164): one of any artifact the requirement is linked to, in either direction and in whichever project, counts as linked; the report names another project's artifact from the export's `linked_artifacts` | viewer |
| GET | `/api/v1/artifacts/{id}/quality` | Lint one artifact (400 for a type the linter does not judge) | viewer |
| GET | `/api/v1/projects/{id}/quality-rules` | Resolved rules + both levels' overrides + the editor catalog | viewer |
| PUT | `/api/v1/projects/{id}/quality-rules` | Set or clear the project's override | editor |

### Work items (kanban)

| Method | Path | Purpose | Auth |
|---|---|---|---|
| POST | `/api/v1/projects/{id}/work-items` | Create card `{title, description?, column?, assignee_type?, assignee_id?, artifact_ids?, due_date?, source_chatter_id?}` → `201`; `title` is required and `column` is one of the board's columns, `backlog` by default (`400` otherwise). `source_chatter_id` raises it from a note (that note must be in the same project, else 400). `assignee_type` is `user` (the default) or `agent`, else 400 `invalid assignee_type: must be user or agent` (`team`, a crew's, is refused since crews were removed) | editor |
| GET | `/api/v1/projects/{id}/work-items` | List board: the columns in the order the board flows in (`backlog`, `todo`, `in-progress`, `review`, `done`), then `sort_order`, then `created_at` | viewer |
| GET | `/api/v1/work-items/{id}` | Card + activity: `{item, activity}` | viewer |
| PUT | `/api/v1/work-items/{id}` | Edit card `{title, description, assignee_type, assignee_id, artifact_ids, due_date}`: `title` is required (`400`), `description` and `due_date` are replaced by what is sent (left out, they are cleared) and `artifact_ids` is kept when left out. `assignee_type` is checked as on create; an omitted `assignee_type` keeps the card's. An update replaces `assignee_id` (omitted, it clears it) | editor |
| DELETE | `/api/v1/work-items/{id}` | Delete card → `204` | editor |
| POST | `/api/v1/work-items/{id}/move` | Move card `{column, sort_order}` (agent columns can enqueue runs); `400` for a column the board does not have | editor |
| POST | `/api/v1/work-items/{id}/comments` | Comment on card `{content}` → `201` with the activity entry | viewer |

### To-dos

A to-do (issue #731) is one paragraph to tick off, kept apart from the board: no column, no discussion, no agent runs. It belongs to a project, or, with no project, to the person who wrote it alone (a personal to-do). `text` is required, at most 1000 characters and one paragraph (no blank line), else `400`. Creating one needs the `todos` feature on for the workspace (`403` otherwise); reading, editing and ticking one off do not. A personal to-do answers `404 to-do not found` to everyone but its writer.

| Method | Path | Description | Role |
|--------|------|-------------|------|
| GET | `/api/v1/projects/{id}/todos` | The project's to-dos: open ones first, soonest due first, then the done ones, most recently done first | viewer |
| POST | `/api/v1/projects/{id}/todos` | Add one `{text, assignee_id?, due_date?, source_chatter_id?, source_artifact_id?}` → `201`. `source_chatter_id` raises it from a note, which must be in this project (`400`), and sets `source_artifact_id` to the note's artifact; an `assignee_id` that is not a project member is `400` | editor |
| GET | `/api/v1/todos` | My to-dos in the request's workspace: the project to-dos assigned to me in projects I can read, and my personal ones, in the project list's order | signed-in member |
| POST | `/api/v1/todos` | Add a personal to-do `{text, due_date?}` → `201`, assigned to its writer | signed-in member |
| GET | `/api/v1/todos/{id}` | One to-do | viewer (personal: its writer) |
| PUT | `/api/v1/todos/{id}` | Edit `{text, assignee_id?, due_date?}`: each replaced by what is sent; a personal to-do stays its writer's | editor (personal: its writer) |
| POST | `/api/v1/todos/{id}/done` | Tick off or open again `{done}`; `done_at` is stamped, or cleared with `done_note` | editor (personal: its writer) |
| POST | `/api/v1/todos/{id}/promote` | Make a board task of it: a work item in `todo` carrying the text (title cut at 120 characters), assignee, due date and source artifact; the to-do is ticked off with `done_note: "promoted"` and `promoted_work_item_id`. Answers `{todo, work_item}`; `400` for a personal to-do, `409` for one already promoted | editor |
| DELETE | `/api/v1/todos/{id}` | Delete → `204` | editor (personal: its writer) |

### Plan (the Gantt)

A project's plan is the Gantt over its board (`internal/domain/plan`). Its tasks are the board's work items: the plan adds a start date, a parent task (a sub-task), relationships between tasks (finish to start, start to start, finish to finish) and the to-dos on a task, and the due date it shows is the work item's own. Its milestones are every target release of the project (a *release milestone*, whose name, date and status are the release's) and the custom ones a team adds. A milestone carries completion criteria `[{metric, target}]`: `target` is a percentage from 1 to 100 and `metric` one of `needs_addressed`, `requirements_approved`, `requirements_designed`, `requirements_tested`, `requirements_verified`, `tests_passing`, `hazards_mitigated`, `tasks_done`. A release milestone measures the requirement metrics over the requirements in its release, and starts with `requirements_approved` and `requirements_verified` at 100 until its own are set. Progress is computed: a task in Done is 100%, any other the share of its to-dos ticked off and its sub-tasks' progress; a milestone the mean of each criterion's way to its target. Writes need the `gantt-plan` feature on for the workspace (`403` otherwise); reads do not.

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/projects/{id}/plan` | The plan: its `working_days`, `holidays`, `critical_slack_days`, `scheduling_mode`, `project_start`, `project_finish`, `schedule_from`, `multiple_critical_paths`, `currency` and `budget`; its `resources`, each person or agent with work on the plan or a rate set (`type`, `id`, `name`, `daily_rate`, `capacity`, `tasks`, `work_days`, `cost`, `peak`, the most asked of them on any day as a percentage, and `overallocations`, the runs of working days `{start, end, units}` on which more than their capacity is asked); `people`, who a task can be assigned to (`type`, `id`, `name`: the project's members, then the workspace's agents); and `tasks` in outline order (`wbs`, `depth`, `parent_id`, own `start` and `end`, drawn `span_start` and `span_end`, `duration_days`, `effort_days`, `float_days` (how far the task can slip before the plan's last task ends later, or before its own deadline, its `no later than` constraint or the plan's finish date; negative when it is already past one, or when a relationship it drives is broken) `critical` (on the critical path and not done: the path starts at the tasks whose float is at most `critical_slack_days` and runs back from each task on it to the task that drives it most tightly, so a task on it may have float; never a task with sub-tasks, which has `critical_subtasks` when the path runs through them) `float_until` (the last day the task's end can slip to before it pushes a task it drives, or before the plan would end later when it drives none; null when it has no room), `elapsed`, `deadline` and `deadline_missed`, `mode` (the mode in force) and `mode_own`, `constraint_type`, `constraint_date` and `constraint_violated`, `early_start`, `early_finish`, `late_start`, `late_finish` and `free_float_days`, `assignments` (those set, or the board's assignee at 100%), `fixed_cost`, `cost` (its people's work at their daily rates, its fixed cost and its sub-tasks' costs), `effort_driven` and `overallocated`, `progress`, `done`, `late`, to-do and sub-task counts, `milestone` (the key of the milestone the task counts toward: its own, or with `milestone_inherited` the one of the nearest task above it that has one), `todos`, `relationships`, `drives` (the same shape, for the tasks this one drives), `depends_on`, `conflicts`), `milestones` in date order with each criterion's `target`, `actual`, `count`, `total` and `met` and the `tasks` that count toward it (the ids of the tasks assigned to it or under one that is, leaving out tasks with sub-tasks; a milestone with such tasks measures `milestone_tasks`, the share of them done, as a criterion with a target of 100 unless its own criteria name that metric), `dependencies`, the project-wide `metrics` with their `metric_catalogue`, `summary`, and the `start` and `end` the plan spans. Tracking: the plan's `status_date` (unset: today) and `status_day`, the day progress is measured at; `baselines` `[{id, name, created_at, tasks}]`, `active_baseline_id` as chosen and `baseline_id`, the one measured against (the chosen one, else the newest); and `earned_value` `{bac, pv, ev, ac, sv, cv, spi, cpi, eac}` over the tasks with a cost: the baseline's cost, the share of it planned by the status day, the share earned by progress, what was spent (`actual_cost`, else the earned share of the current cost), and the variances and indices from them. Each task carries `actual_start`, `actual_finish`, `percent_complete` (set by hand: it is then the task's `progress`), `actual_cost`, and, with a baseline, `baseline` `{start, end, duration_days, effort_days, cost}`, `start_variance_days` and `finish_variance_days` (working days later than the baseline, negative earlier), its own `earned_value`, and `behind_schedule` when less is done than the status day asks | viewer |
| GET | `/api/v1/projects/{id}/plan/export` | The plan as a file: `?format=pdf` (the default: the chart on landscape A4, then the milestones), `excel`, `csv`, `msproject` (Microsoft Project XML, MSPDI: the tasks with their outline, dates, durations, progress, constraints, deadlines and relationships, the milestones as zero-length tasks, and the people with their assignments) or `json`; another format is `400` | viewer |
| POST | `/api/v1/projects/{id}/plan/import` | Import a Microsoft Project XML file (MSPDI), sent as the request body, at most 10 MB and 2000 tasks: each task becomes a card on the board (in To Do, In Progress when partly complete, Done at 100%) with its dates, its place in the outline, its percentage complete, its date constraint and deadline; a zero-length task marked a milestone becomes a milestone; the relationships between the tasks follow, with their offsets, leaving out any the plan cannot hold. The file's resources and calendars are not read. `400` for a file that is not one or has no tasks. Answers `{tasks, milestones, relationships}`, `201` | editor |
| PUT | `/api/v1/work-items/{id}/schedule` | Place a task `{start_date?, due_date?, duration_days?, effort_days?, elapsed?, deadline?, mode?, constraint_type?, constraint_date?, assignments?, fixed_cost?, effort_driven?, actual_start?, actual_finish?, percent_complete?, actual_cost?, parent_id?, after_id?, milestone?, relationships?, depends_on?}`: a field left out stays as it is, an empty date or parent clears it, `due_date` writes the work item's due date. A task keeps its duration (whole working days, counting its first and last; the plan's `working_days` say which days count): `start_date` sent alone moves the due date with it, `due_date` sent alone moves the start, `duration_days` sent alone moves the due date (or the start of a task with only a due date), and both dates sent together set the duration to what they span. `effort_days` is the work in the task in person-days, a decimal; `0` clears either. `elapsed` makes the task's duration count calendar days, weekends and holidays included. `deadline` (`YYYY-MM-DD`, empty to clear) is the day the task should be finished by: it moves nothing, and the plan sets `deadline_missed` on a task that is not done and ends, or has run, past it. `mode` is the task's own scheduling mode, `manual` or `auto`, or empty for the plan's. `constraint_type` is `asap` (none), `alap` (as late as possible), `snet`/`snlt` (start no earlier/later than), `fnet`/`fnlt` (finish no earlier/later than) or `mso`/`mfo` (must start/finish on), with `constraint_date` for every type but the first two; `400` for an unknown mode or constraint, or one missing its date. After the write the plan's automatic tasks are placed: each goes to the latest of what the tasks that drive it ask, its `no earlier than` constraint and the plan's start (a `must` constraint decides alone; `alap`, and every unconstrained task of a plan scheduled from its finish, then goes as late as its free float allows). A start date sent for an automatic task with no constraint makes it `snet` that day. `assignments` replaces who the task is assigned to on the plan: `[{type, id, units?}]`, where `type` is `user` or `agent` and `units` is the percentage of their working time the task takes (`100` when left out, `1` to `1000`), at most 20; with none, the board's assignee does the task at 100%. `fixed_cost` is what the task costs beyond people's time. `effort_driven` lets the task's effort decide its duration: the effort divided by the people's units, rounded up to whole days, and the due date follows the start. `400` for an unusable assignment or a negative cost. `milestone` assigns the task to a milestone by its `key` on the plan (a milestone's id, or `release:<release id>`), and an empty string takes it off; a key that is not a milestone or release of the task's project is `400`. `400` for a negative duration or effort, and for a date, duration or effort sent for a task that has sub-tasks: such a task takes its dates from them, so its `start` and `end` are null and its span, duration and effort are theirs. `relationships` replaces the task's relationships to the tasks that drive it: `[{task_id, type, lag_days?, lag_unit?}]`, where `type` is `FS` (finish to start: the task starts after that one finishes), `SS` (start to start: it starts no earlier than that one starts) or `FF` (finish to finish: it finishes no earlier than that one finishes), and `FS` when left out. A task may have several, one per driving task. `depends_on` is the earlier form, a list of ids: a task it names keeps the type it has, and a new one is `FS`. `400` for a malformed date, a start after the due date, an unknown relationship type, a parent or relationship on another project's board, a task as its own parent or driver, and a loop of parents or relationships. Answers the task's row of the plan, whose `relationships` are `[{task_id, type, lag_days, lag_unit, conflict}]`. `actual_start` and `actual_finish` (`YYYY-MM-DD`, empty to clear; a finish before the start is `400`), `percent_complete` (`0` to `100` in place of the counted progress, `-1` to go back to it) and `actual_cost` (`0` or more, `-1` to clear) record what happened. `after_id` places the task straight after that sibling in the outline (empty: first among its siblings; a task that is not a sibling is `400`): siblings are listed by start date, then age, until one of them is placed, and in the order given from then on. A task given a new `parent_id` goes last among its new siblings unless `after_id` says where | editor `order` (an integer from 1) puts the task at that place among its siblings in the outline, a number past the last sibling meaning last; `after_id` wins when both are sent. Each task of the plan carries `order`, its place among its siblings: the outline lists siblings in the order they were put in, then those nobody placed in the order they were made, and never by date. |
| PUT | `/api/v1/work-items/{id}/relationships/{otherId}` | Make a relationship between two tasks of one project, from either end: `{type?, direction?, lag_days?, lag_unit?}`, where `direction` is `drives` (the route's task drives the other) or `driven_by` (the default) and `type` is `FS` (the default), `SS`, `FF` or `SF` (start to finish: the driven task finishes no earlier than the driving task starts), and `lag_days` is the relationship's offset: what the driven task keeps after what the type asks for (negative: before), `0` when left out, at most 3650 either way, in `lag_unit`: `d` working days (the default), `ed` elapsed (calendar) days or `%` of the driving task's duration in working days. Whatever relationship the two had, either way round, is replaced. `400` for an unknown type or direction, a task of another project, the task itself, and a relationship that would close a loop. Answers the route's task's row of the plan, whose `drives` lists the tasks it drives as `relationships` lists the ones that drive it | editor A task with sub-tasks cannot be linked: `400`. Link the sub-task concerned. |
| DELETE | `/api/v1/work-items/{id}/relationships/{otherId}` | Remove the relationship between the two tasks, whichever way round → `204` | editor |
| PUT | `/api/v1/work-items/{id}/external-links/{otherId}` | Make the route's task driven by a task of another project of the same workspace: `{type?, lag_days?, lag_unit?}`, as on a relationship. The caller edits the task's project and can read the other's (`404` otherwise). Whatever link the two had, either way round, is replaced. The driven task's plan reads the driving task's dates as they stand and never moves it; Recalculate, and automatic scheduling, place the driven task after it. Each plan lists the link under the task's `external_links` `[{task_id, project_id, project_name, title, start, end, done, type, lag_days, lag_unit, direction, conflict}]`, where `direction` is `driven_by` or `drives`. `400` for two tasks of one project or of different workspaces. Answers the task's row of the plan | editor Neither task may have sub-tasks: `400`. |
| DELETE | `/api/v1/work-items/{id}/external-links/{otherId}` | Remove the link between the two tasks, whichever way round → `204`; `404` when they have none | editor |
| GET | `/api/v1/plan/master` | The master plan of the active workspace: `{today, start, end, projects, links}`. `projects` are the projects the caller can read that have a task or a milestone, at most 60, each `{project_id, parent_project_id, name, start, end, summary, tasks, milestones}` (`parent_project_id` is the project it belongs under, `""` for none) with its tasks `{id, title, wbs, depth, summary, start, end, progress, done, late, critical, external}` (`external`: it waits on, or drives, a task of another project) down to `?levels=` (`1`, the top-level tasks, when left out; a number up to `20`, or `all`; anything else is `400`), where each level further adds the sub-tasks of the tasks above (`summary` marks a task that has sub-tasks, whether or not the level shows them), and its dated milestones `{key, name, date, progress, met, late}`; `links` are the links between tasks of two of those projects `{from_project_id, from_title, to_project_id, to_title, type, conflict}` | signed in |
| GET | `/api/v1/plan/mine` | The tasks the caller works on, across the plans of the active workspace's projects they can read: `{today, tasks}`, each task `{project_id, project_name, id, title, column, start, end, progress, done, late, critical}`. A task is the caller's when they are its assignee on the board or one of its resources; a task with sub-tasks is left to them. Empty for a workspace key, which has no tasks | signed in |
| GET | `/api/v1/orgs/{id}/plan-calendar` | The workspace's plan calendar: `{working_days, time_off}`. `working_days` are the ISO weekdays every plan of the workspace works (Monday to Friday until set); `time_off` the days its people and agents are away, `[{id, type, assignee_id, start, end, name}]` in date order | member |
| PUT | `/api/v1/orgs/{id}/plan-calendar` | Set the workspace's `working_days`, at least one of `1` (Monday) to `7` (Sunday). Every project's plan in the workspace then counts durations and float in those days. Answers the calendar | admin |
| POST | `/api/v1/orgs/{id}/plan-calendar/time-off` | Record time off `{type?, assignee_id, start, end, name?}`: `type` is `user` (the default) or `agent`, the dates `YYYY-MM-DD` and both counted, at most 366 days, the name at most 80 characters. On those days the person does no work on any project of the workspace. A task's duration counts days of its whole team's work: a day counts for the share of the task's people who are there, each weighed by their `units` on the task, so a day on which everyone is away counts for nothing and a day one of two equal people is away counts for half (a task whose duration is elapsed time counts every day). Each person's `work_days` and cost count the days they are there: recording or removing time off moves the end of each task that is not done so that it keeps its days of work, and the tasks those drive follow on automatic plans. A person asks nothing on a day they are away, and is listed with their `time_off` among the plan's `resources`. A member records their own; an admin anyone's (`403` otherwise). Answers the entry, `201` | member |
| DELETE | `/api/v1/orgs/{id}/plan-calendar/time-off/{timeOffId}` | Remove a time-off entry, and move the tasks it stretched back → `204`: a member their own, an admin anyone's; `404` for one the workspace does not have | member |
| POST | `/api/v1/projects/{id}/plan/recalculate` | Recalculate the plan `{only_later?}` (the body is optional): move each task that a constraint holds to a date to that date, and each task that another task drives to the dates its relationships, with their offsets, ask for (finish to start: the working day after the driving task ends; start to start: the day it starts; finish to finish: so that it ends the day the driving task ends; each plus the offset; the latest of them when several drive it). With `only_later`, relationships are minimums and no task is moved earlier than it sits. A task keeps its duration; a task nothing places and a task that is done do not move; a driven task with sub-tasks moves them by as many working days. Answers `{moved}`, the number of tasks whose dates changed | editor |
| POST | `/api/v1/projects/{id}/plan/level` | Level the plan: while a person or an agent is asked for more than their capacity on some day, delay one of the tasks that load them that day, the one with the most float, until after the first of the others ends; the tasks it drives follow. No task is moved earlier, and none that is done. Answers `{moved}` | editor |
| POST | `/api/v1/projects/{id}/plan/baselines` | Save a baseline `{name?}` (the body is optional; the name is `Baseline <today>` when left out): every task's dates, duration, effort and cost as they stand. It is a baseline of the project: the same call as `POST /api/v1/projects/{id}/baselines`, so it snapshots the definition too, is listed there and publishes `baseline.captured`. The cap of 11 holds only for baselines saved before this, from the plan alone. Answers `{id, name, created_at, tasks}`, `201` | editor |
| DELETE | `/api/v1/projects/{id}/plan/baselines/{baselineId}` | Delete a baseline saved from the plan alone → `204`; `404` for one the project does not have; `400` for one that belongs to a project baseline (`project: true` in the plan's `baselines`), which goes when that baseline is deleted | editor |
| POST | `/api/v1/projects/{id}/plan/reschedule-remaining` | Move each task that should have started before the status day and has not (no progress, no `actual_start`, not done) to that day, keeping its duration, then the tasks those drive after them. Answers `{moved}` | editor |
| PUT | `/api/v1/projects/{id}/plan/resources/{assigneeId}` | Set what a day of a person's (`type` `user`) or an agent's (`agent`) time costs and the percentage of a working day they can give the project: `{type, daily_rate, capacity?}`, capacity `100` when left out, `1` to `1000`. `400` for another type, a negative rate or an id that is not one. Answers the resource as stored | editor A planned resource (`type` `planned`) is a placeholder for someone to be chosen later: `{type: "planned", planned_name, daily_rate?, capacity?}` creates or changes it under an id the caller chooses (a UUID), and it is then assigned to tasks like anyone else. `{type: "planned", remove: true}` drops it and takes it off every task; `{type: "planned", staff_with: {type, id}}` gives its tasks to a user or an agent, adding to the share of a task they are already on, and drops it. |
| PUT | `/api/v1/projects/{id}/plan/settings` | Change the plan's calendar and critical threshold, whichever the body names: `working_days`, ISO weekday numbers from `1` (Monday) to `7` (Sunday), at least one: these are the workspace's, shared by every project in it, so only a workspace admin may send them (`403` otherwise) and the change reaches every plan of the workspace; `holidays`, `[{date, name?}]`, days off whatever the weekday, which replace the ones the plan had (at most 366, each name at most 80 characters); `critical_slack_days`, `0` to `365`, the float at or below which a task is critical; `scheduling_mode`, `manual` (the default) or `auto`; `project_start` and `project_finish` (`YYYY-MM-DD`, empty to clear); `schedule_from`, `start` or `finish`; `multiple_critical_paths`; `currency`, at most three letters; `budget`, `0` to clear it; `status_date` (`YYYY-MM-DD`, empty for today), the day progress is reported as of; `active_baseline_id`, the baseline to measure against (empty for the newest; one the project does not have is `404`). A change places the plan's automatic tasks. A task's `duration_days` and `float_days` count working days only, unless the task is `elapsed`. `400` for an unusable value. Answers every setting as stored | editor `effort_driven_default` (a boolean) says whether a task with no schedule of its own yet lets its effort and the resources on it decide its duration. |
| POST | `/api/v1/work-items/{id}/todos` | Raise a to-do on a task `{text, due_date?}` → `201`, where `due_date` (`YYYY-MM-DD`) is its deadline, the one date a to-do has: a project to-do, listed with the others, that counts toward the task's progress | editor |
| GET | `/api/v1/work-items/{id}/todos` | The to-dos on a task, open ones first: what the board's card lists | viewer |
| POST | `/api/v1/projects/{id}/plan/milestones` | Add a custom milestone `{name, description?, target_date?, criteria?}` → `201` | editor |
| PUT | `/api/v1/projects/{id}/plan/milestones/{milestoneId}` | Change a milestone: each field sent replaces what is there, an empty `target_date` clears it. A release milestone takes `criteria` only (`400` for its name, description or date: edit the release) | editor `date_mode` is `fixed` (the default: the `target_date` given) or `plan` (the day the last task it waits for finishes; a release's milestone cannot take it); `waits_for` replaces the ids of the tasks it waits for, at most 50 tasks of the project with no sub-tasks. On the plan each milestone carries `date_mode`, `fixed_date`, `waits_for` and `conflict` (its date is fixed and a task it waits for finishes after it). |
| DELETE | `/api/v1/projects/{id}/plan/milestones/{milestoneId}` | Delete → `204`. Deleting a release milestone's stored criteria puts the defaults back; the release stays | editor |
| PUT | `/api/v1/projects/{id}/plan/release-milestones/{releaseId}` | Set a release milestone's criteria `{criteria}`, storing the milestone the first time | editor `{waits_for: [taskId…]}` sent without `criteria` sets only the tasks the release's milestone waits for, storing it with the default criteria the first time. |

### Guided sessions (requirements wizard + V&V Assistant chat)

The assistant's transcript is stored on a guided session, and one conversation
serves the whole project: the wizard writes into it, and so does the notes
panel beside any artifact. The message and kickoff endpoints therefore accept
an optional `artifact_id` — the artifact the reader has open — which is added
to that turn's prompt as fenced, untrusted content. The wizard sends none.

| Method | Path | Purpose | Auth |
|---|---|---|---|
| POST | `/api/v1/guided-sessions` | Start a wizard session `{project_id}` → `201` | editor |
| GET | `/api/v1/guided-sessions` | List sessions (`?project_id=`, required) | viewer |
| GET | `/api/v1/guided-sessions/{id}` | Session state | viewer |
| PUT | `/api/v1/guided-sessions/{id}/step` | Save a step's answers `{step, answers}` → the session; the answers are merged key by key into the session's, `step` becomes its current step, `400` `step must be between 1 and 8` for a step outside the wizard's eight, and `400` once the session is no longer in progress | editor |
| POST | `/api/v1/guided-sessions/{id}/drafts` | Materialize draft artifacts `{drafts: [{type, title, body, parent_id?, sort_order?, attributes?, links?: [{type, to_id}]}]}` → `{artifact_ids}`. Each draft's links are checked as an artifact update's `pendingLinkAdds` are: a link to an id no artifact has, to another workspace's artifact, of a type the link rules refuse for the draft's type, or into another project the caller cannot edit is skipped, and the draft is still made. Refused `403` for a proposal-mode agent run, like the commit | editor |
| POST | `/api/v1/guided-sessions/{id}/commit` | Commit session: each of its drafts is approved through the review states (`draft` → `in_review` → `approved`, a version and a `status-change` note per step), and the session closes. Each approval publishes the `artifact.status_changed` event a status change does, with the committing user as actor and the session id as `guided_session`; the step into review publishes none, so editors are not asked to review it. Refused `403` for a proposal-mode agent run, like a status change | editor |
| POST | `/api/v1/guided-sessions/{id}/abandon` | Abandon session | editor |
| GET | `/api/v1/guided-sessions/{id}/messages` | Assistant chat history | viewer |
| POST | `/api/v1/guided-sessions/{id}/messages` | Send a chat message `{content, step, state, artifact_id?}` (`400` for blank `content`) → `{message, runner_online}`; launches an assistant turn. Refused `403` for a proposal-mode agent run, as are kickoff and nudge | editor |
| POST | `/api/v1/guided-sessions/{id}/chat/kickoff` | First assistant greeting `{step, state, artifact_id?}` → `{status, runner_online}`, `status` being `launched`, `pending` (a turn is in flight), `skipped` (the transcript is not empty) or `unavailable` | editor |
| POST | `/api/v1/guided-sessions/{id}/chat/nudge` | Context nudge after step change | editor |
| GET | `/api/v1/guided-sessions/{id}/chat/stream` | SSE stream of assistant replies | viewer |

Each of the three launching answers carries `runner_starting: true` beside
`runner_online: false` when no runner was online and the caller now holds a
cloud runner lease that is coming up: queuing a turn with nothing to take it
leases one for the member where the deployment has a pool and the workspace
minutes left (`docs/agents.md`, "Starting a transient runner from the chat").
The key is absent otherwise.

`chat/nudge` takes `{step, state, event}` and answers `{status, runner_online}`.
`status` is `launched` (a turn was enqueued), `pending` (a turn is already in
flight, so this nudge was **parked** on the session — the newest parked nudge
wins, and the finishing turn launches exactly one more from it) or
`unavailable` (no turn is coming). Both `launched` and `pending` mean a reply
will arrive on the stream. If the in-flight turn finishes while the nudge is
being parked, the request takes it back and launches it itself, answering
`launched`: a nudge is never left waiting for a turn that has already gone
looking for one. Committing or abandoning a session discards any nudge still
parked on it.

The chat streams (`chat/stream` and the public interview stream) carry two
event types: `message`, one complete transcript message, and
`assistant_partial`, `{run_id, text}` — the answer **so far** while the agent
writes it, always the whole text rather than a delta, sent at most once per
500 ms per run. A client renders it as an in-progress bubble and replaces it
when the next `message` arrives.

### Interviews

| Method | Path | Purpose | Auth |
|---|---|---|---|
| POST | `/api/v1/projects/{id}/interviews` | Create interview `{name, brief, agent_slug?, guided_session_id?, persona_artifact_id?}` → `201` (`agent_slug` defaults to `requirements-interviewer`); an optional `persona_artifact_id` is checked as `PUT /interviews/{id}/persona` checks it. Refused `403` for a proposal-mode agent run, since each participant message launches the interviewer's run | editor |
| GET | `/api/v1/projects/{id}/interviews` | List interviews | viewer |
| POST | `/api/v1/interviews/{id}/close` | Close interview | editor |
| PUT | `/api/v1/interviews/{id}/persona` | Link/unlink a persona artifact (`persona_artifact_id`: `400` for an artifact of another project or one that is no persona, `400` `persona artifact not found` for one no row has or in a project the caller cannot reach) | editor |
| POST | `/api/v1/interviews/{id}/invites` | Mint an invite link `{invitee_label, expires_at?, email?}` → `201 {invite, token, path}`, the token returned once. With `email` (`email-invites`), the link is also mailed to that bare address, the invite is labelled with it when `invitee_label` is empty, and the answer adds `emailed` (false when the server has no mailer); `400` for an address it cannot send to, `403` while the key is off, `429` past the per-account invitation budget. Refused `403` for a proposal-mode agent run, as is the interview | editor |
| GET | `/api/v1/interviews/{id}/invites` | List invites | viewer |
| POST | `/api/v1/interview-invites/{id}/revoke` | Revoke invite | editor |
| GET | `/api/v1/interviews/{id}/sessions` | List participant sessions | viewer |
| GET | `/api/v1/interview-sessions/{id}/transcript` | Transcript | viewer |
| GET | `/api/v1/public/interviews/{token}` | Public interview intro | token |
| POST | `/api/v1/public/interviews/{token}/messages` | Participant sends a message; `409` once the interview has ended (no active session, the latest completed), and no session is started | token |
| GET | `/api/v1/public/interviews/{token}/stream` | SSE stream of interviewer replies; `409` once the interview has ended, as for a message | token |
| POST | `/api/v1/public/interviews/{token}/finish` | Participant ends the session | token |

### Agents (definitions)

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/agents` | List workspace agents | user |
| POST | `/api/v1/agents` | Create agent (writes the markdown file) from a definition `{slug, name, provider, allowed_tools, description?, model?, effort?, write_mode?, repo_access?, max_turns?, timeout_seconds?, config?, locked?, reports_to?, group_name?, sort_order?, system_prompt?}` → `201`. `reports_to` (the slug of the agent it reports to, an agent of the same workspace), `group_name` (at most 120 characters) and `sort_order` place it in the hierarchy the Agents page shows; an agent answers them with `parent_agent_id` (that agent's id, or null). A `reports_to` no agent of the workspace has, or one that would make an agent report to itself through others, is a `400`. `slug` (lowercase letters, digits and hyphens), `name`, `provider` and `allowed_tools` are required (`400`); `write_mode` is `proposal` (the default) or `direct`; `409` for a slug the workspace already has; `403` with the remedy for a provider the workspace's channel has not received (`antigravity-cli`) | org admin |
| POST | `/api/v1/agents/sync` | Re-sync agent files → registry | org admin |
| GET | `/api/v1/agent-stats` | Every agent's numbers over the last 7 days in a project `?project_id=` (required, `400` without): `{days, since, agents: [{agent_id, open, done, cost_usd, pending_proposals}]}`: of its runs created in the window, those still open (queued, claimed, running, awaiting approval) and those that succeeded, their cost, and the pending proposals of its runs whenever made; an agent with none is left out. A project the caller cannot read is `404` `project not found` | viewer |
| PUT | `/api/v1/agent-arrangement` | Arrange the hierarchy `{agents: [{slug, reports_to, group_name, sort_order}]}` → the workspace's agents, each placement written to the agent's file. The whole arrangement is checked first: `404` `agent not found` for a slug the workspace has no agent of, `400` for a parent it does not have or a cycle; `403` with the feature gate's message before a stable-channel workspace has `agent-hierarchy` | org admin |
| GET | `/api/v1/agents/{slug}` | Agent details | user |
| PUT | `/api/v1/agents/{slug}` | Update agent with a definition as above (`400` when the body's `slug` is not the URL's; `403` as for create) | org admin |
| DELETE | `/api/v1/agents/{slug}` | Delete agent → `204`; `404` for a slug no agent of the workspace has, a deleted one's among them | org admin |
| GET | `/api/v1/agents/{slug}/raw` | Raw markdown (frontmatter + prompt) | user |
| PUT | `/api/v1/agents/{slug}/raw` | Save raw markdown `{content}` → the agent | org admin |
| POST | `/api/v1/agents/{slug}/runs` | Launch a run of this agent `{project_id?, prompt, work_item_id?, conversation?}` → `201` with the run. With a `work_item_id` the run is that card's and moves it through the board's columns. Without one a run in a project gets a tracking card on its board, unless `conversation` is `true`: a chat with the agent, as the app's own screens send, of which the board makes no card (`404` `agent not found`; `402` when the workspace's budget is spent and `OPENV_BUDGET_ENFORCE` is on): in the body's `project_id`, or, with none, in the agent's workspace, where a person must be a member (a worker key or run token of that workspace launches there), past the workspace's read-only gate either way. Refused `403` for a proposal-mode agent run | editor (project-scoped) / org member |
| POST | `/api/v1/projects/{id}/draft-test-cases` | `{requirement_ids}` (artifact ids, at least one: `400`): launch the seeded test-case author on them, in proposal mode → `201` with the run; `404` when the workspace has no such agent, `409` when its write mode has been set to `direct` (the drafts must wait for approval, and a run takes the agent's mode), `402` as for an agent launch. Refused `403` for a proposal-mode agent run, like a status change: a launch is no write a proposal can carry | editor |

**`allowed_tools` is required.** `POST /api/v1/agents` and
`PUT /api/v1/agents/{slug}` answer **400** when the definition carries no tool
allowlist — absent, `[]`, or only blank entries — with:

```json
{"error":"agent definition requires allowed_tools: every agent must name the tools its vendor CLI may use (e.g. mcp__openv__*), because a CLI started with no allowlist runs with all of them"}
```

`PUT /api/v1/agents/{slug}/raw` refuses the same content the same way, since
the frontmatter goes through the same validation. An empty list is not "no
tools": a vendor CLI started without an allowlist runs with every tool it has,
so the platform will not store an agent that has none, and the runner fails
such a run before launching anything (`docs/agents.md`, *Tools an agent may
use*). Definitions already on disk from before this rule are backfilled to
`mcp__openv__*` when they sync, not rejected.

**One tool per entry.** The same three endpoints answer **400** when an entry
of `allowed_tools` holds a comma, since Claude Code receives the list joined
with commas and would read such an entry as several tools:

```json
{"error":"allowed_tools entry \"Read, Grep\" holds a comma: name one tool per entry (\"Read\" and \"Grep\", not \"Read, Grep\"), because the vendor CLI reads a comma as the start of another tool"}
```

A definition already stored with such an entry still loads when it syncs, and
the platform judges whether it reaches outside the workspace by each part.

Otherwise a **non-empty** allowlist is never a reason to refuse, whichever
provider the agent names. Claude Code takes it verbatim (`--allowedTools`);
gemini-cli has it translated into the settings that CLI documents for
restricting tools (`tools.core`, and the openv server's `includeTools`);
codex-cli, which has no allowlist mechanism at all, is confined by its sandbox
instead. In every case the OpenV MCP server is additionally handed
`OPENV_MCP_TOOLS` and serves only the `mcp__openv__*` tools the definition
names, so the allowlist is enforced for OpenV's own tools regardless of what
the vendor CLI can express.

### Agent runs

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/agent-runs` | List runs, newest first (`?project_id=&agent_id=&status=&parent_id=&limit=&project=none`; project-scoped: viewer, the project's runs whatever workspace the caller acts in; workspace-wide: org admin, members see their own). `project=none` keeps the workspace-wide listing's runs that have no project (a whole-workspace automation's, one launched outside any project, one its project's delete left behind), for the workspace Runs page: an org admin gets them all, a member the ones they launched, as `GET /agent-runs/{id}` lets each read them. `400` for any other `project` value, or `project=none` beside `project_id` | user |
| POST | `/api/v1/agent-runs/claim` | Worker claims the next eligible queued run `{worker_id, providers, hosted, min_priority}` (a personal key: its owner's, and the ownerless ones its owner could see), never one whose cancel was requested. `204` when there is none, and when the run claimed was asked to stop before its token was issued (a project's delete, say): it is handed back, which ends it cancelled | worker |
| GET | `/api/v1/agent-runs/{id}` | Run details | launcher / viewer |
| GET | `/api/v1/agent-runs/{id}/tree` | Run + child-run tree, less each run below the root the caller could not open by itself and the runs below it | launcher / viewer |
| GET | `/api/v1/agent-runs/{id}/logs` | Run log entries: the worker's, then any note the server keeps on the finished run (`kind` `marker`, below) | launcher / viewer |
| POST | `/api/v1/agent-runs/{id}/logs` | Worker appends log entries (returns cancel flag) | worker |
| GET | `/api/v1/agent-runs/{id}/stream` | SSE live log stream | launcher / viewer |

The logs body is `{"entries": [...], "partial_text": "..."}`; a bare array of
entries is still accepted (older runners). `partial_text` is the assistant
answer written so far — the whole text, not a delta, capped at 64 KB — and an
empty string means "unchanged". It is stored on the run as `partial_text`,
returned with the run, cleared whenever the run stops being live — at finish
(`final_text` takes over), when the stale-run reaper ends it, and when a
worker releases it back to the queue — and broadcast as `partial` on the run's
own stream and as `assistant_partial` on any session the run belongs to.
| POST | `/api/v1/agent-runs/{id}/cancel` | Request cancellation → the run. A queued run is cancelled at once; a claimed or running run is asked to stop (`cancel_requested`), and its worker stops it and reports it cancelled. The run's status when the cancel is written decides, not when it was read: a run its worker hands back to the queue meanwhile is cancelled. A finished run, or one awaiting approval, is answered as it is | launcher / editor |
| POST | `/api/v1/agent-runs/{id}/retry` | Re-enqueue a failed, cancelled or timed-out run as a new one (`retried_from_run_id`); `409` otherwise. Refused `403` for a proposal-mode agent run, `401` for any other run token | launcher / editor |
| POST | `/api/v1/agent-runs/{id}/start` | Worker marks run running → `204`; `409` for a run that is not claimed | worker |
| POST | `/api/v1/agent-runs/{id}/finish` | Worker reports completion `{status, exit_code?, final_text, error, error_class?, tokens_in, tokens_out, cost_usd?}`, `status` being `succeeded`, `failed`, `cancelled` or `timed_out`, of a claimed or running run; `409` for a run no worker holds (queued: never claimed, or released back) or one already finished | worker |
| POST | `/api/v1/agent-runs/{id}/release` | `{worker_id}`: the worker holding a claimed or running run hands it back to the queue (a worker shutting down); the run's token is revoked with it. A run whose cancel was requested is not queued again: it ends `cancelled`. `204` also when nothing was released | worker |

A run that finishes with proposals pending review waits in
`awaiting_approval` until its last proposal is reviewed, then succeeds, or
fails when an approved proposal could not be applied: its `error` is then
`one or more approved proposals failed to apply` and its `error_class`
`agent_error`, which is never retried automatically; a member may still
retry it (REQ-79, REQ-84). Deleting its project cancels it instead, its
proposals gone with the project. A run whose cancel was requested is never
retried automatically either, however it ends, even when the cancel came
as its worker was reporting it finished: a finish keeps the cancel.

A claimed or running run whose worker has sent nothing (logs, heartbeat)
for two minutes is ended by the stale-run reaper: failed, with `error`
`worker lost (heartbeat timeout)` and `error_class` `worker_error`, which
is retried automatically while the run has attempts left (an
automation or session run excepted). A run whose cancel was requested ends
`cancelled` instead, with no error, as its worker reporting it cancelled
would have ended it; its launcher gets no "Agent run failed" notification
for it.

An agent run is a single run: when it finishes, nothing else is started.
Crews, whose runs once handed work on to other agents and to people, were
removed (issue 732); a run that was a crew's keeps its history and reads as
a plain run. A note is an entry the server appends at the end of a finished
run's log, `kind` `marker`, whose payload carries `marker`, `message`, the
sentence the run panel shows, and its detail; the crew runs of older
releases carry them (`handoff_refused`, `successors_skipped`).

The crew routes (`/api/v1/crews*`, `/api/v1/crew-nodes/*`,
`/api/v1/crew-edges/*`, `/api/v1/crew-templates`, and their deprecated
`/api/v1/teams*`, `/api/v1/team-nodes/*` and `/api/v1/team-edges/*`
aliases) and the delegation routes (`/api/v1/agent-runs/delegate` and
`/api/v1/agent-runs/delegate/{id}`) are gone, and answer `404`. People-teams
(`/api/v1/orgs/{id}/teams`, `/api/v1/org-teams/*`) are unrelated and stay.

### Automations & proposals

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/automations` | List automations (`?project_id=` narrows to a project's) | user |
| POST | `/api/v1/automations` | Create `{name, kind, agent_id, project_id?, prompt_template, enabled?, cron_expr?, catch_up?, event_type?, event_filter?, cooldown_seconds?, max_runs_per_hour?}` → `201`; `kind` is `manual`, `scheduled` (a cron schedule: `cron_expr`) or `triggered` (an event: `event_type`, `event_filter`); `400` for any other. `created_by` is the caller, whatever the body says. `project_id` pins it to a project of the workspace (`400` "project does not belong to this workspace" otherwise); absent, null or `""`, it covers the whole workspace. A triggered automation fires only on events of its own workspace, and of its own project when pinned to one; a workspace-wide one's run takes the event's project. The agent must be the workspace's (`400` "agent not found"), and is required (`400` "agent_id is required"); a `team_id`, a crew's, is ignored since crews were removed. Cron expressions are read in UTC | editor (project-pinned) / org admin |
| GET | `/api/v1/automations/{id}` | Details | org member |
| PUT | `/api/v1/automations/{id}` | Update (the same keys, all optional); null fields are left as they are. `project_id` moves it: to a project, or with `""` to the whole workspace, which takes the write rights of where it goes too and the `workspace-automations` feature (`403` with the feature gate's message before a stable-channel workspace has it). The agent is checked as on create when the scope or the agent changes, and an automation left with no agent (one whose crew had none when crews were removed) is saved only once it has one | editor / org admin (and of the scope it moves to) |
| DELETE | `/api/v1/automations/{id}` | Delete → `204` | editor / org admin |
| POST | `/api/v1/automations/{id}/run-now` | Launch immediately → `201` with the run. Refused `403` for a proposal-mode agent run, `401` for any other run token | editor / org admin |
| GET | `/api/v1/proposals` | List agent proposals, newest first, at most 500: `?project_id=` (viewer), or without it the active workspace's (org admin; anyone else `400` `project_id is required`); `status`, `run_id` narrow either | viewer (project) / org admin |
| POST | `/api/v1/proposals/{id}/approve` | Apply a proposed write (the body may carry `{note}`) → the proposal; a run token is refused (`403`) | editor |
| POST | `/api/v1/proposals/{id}/reject` | Reject it (the body may carry `{note}`) → the proposal; a run token is refused (`403`) | editor |

### Repo connections & provider settings

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/projects/{id}/repo-connections` | List connected repositories, each with the caller's local path (a run token: its claimant's) | viewer |
| POST | `/api/v1/projects/{id}/repo-connections` | Connect a repository `{name, remote_url, default_branch}` → `201` | owner |
| PUT | `/api/v1/repo-connections/{id}` | Update connection `{name?, remote_url?, default_branch?}` | owner |
| DELETE | `/api/v1/repo-connections/{id}` | Remove connection | owner |
| PUT | `/api/v1/repo-connections/{id}/my-path` | Set my machine's checkout path `{local_path}` → the connection | viewer |
| GET | `/api/v1/provider-settings` | Provider status + model catalog per provider | user |
| PUT | `/api/v1/provider-settings` | Update provider config `{provider, auth_mode, api_key_env, default_model, enabled}`; answers the stored row, whose `id` an update keeps; `400` for a setting it refuses, `403` with the remedy for a provider the workspace's channel has not received (`antigravity-cli`) | org admin |
| POST | `/api/v1/provider-settings/detect` | Worker reports detected CLIs/logins/models, `{provider: {...}}` for each of its adapters. Every provider the server knows is recorded, whatever else the report names; one it does not know answers `400` naming it (the first by name), the known ones recorded all the same; `204` when every one was recorded | worker |
| GET | `/api/v1/provider-api-keys` | The workspace's pasted provider API keys, `{enabled, keys: [{key_env, last4, updated_by, updated_at}], self_hosted}`; never a key's value. `enabled` is `false` when the server has no `OPENV_SECRETS_KEY` and so cannot store one. `self_hosted` is `OPENV_SELF_HOSTED`: the app names the key variables on a self-hosted deployment only | org admin |
| PUT | `/api/v1/provider-api-keys/{env}` | Store a pasted key `{key}` for one provider key variable (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY`, `GOOGLE_API_KEY`), sealed with AES-256-GCM, replacing any earlier one; answers it as `GET` lists it. `400` for another variable or a blank key, or one with spaces or line breaks; `503` when the server has no `OPENV_SECRETS_KEY`; `403` with the remedy before the workspace's channel has received `workspace-api-keys`. A run of a project on API-key auth is claimed with the key (`auth.api_key`), so the runner needs nothing on its host | org admin |
| DELETE | `/api/v1/provider-api-keys/{env}` | Remove the pasted key for one variable; `204`, `404` when none is stored. Runs fall back to the runner host's variable | org admin |
| POST | `/api/v1/provider-logins` | Start a CLI sign-in relay (workspace: org admin; user-targeted: org member). `{"provider":"claude-code","target":"user","purpose":"token"}` asks the member's cloud runner to mint them a saved subscription token instead: `403` with the remedy before the workspace's channel has `cloud-runner-token`, `503` when the server stores no tokens | user |
| POST | `/api/v1/provider-logins/claim` | Worker claims a pending sign-in. An optional body `{"token_logins": true}` says the runner can mint a token; only such a runner is handed a token request, and an older runner's empty body reads as false | worker |
| POST | `/api/v1/provider-logins/{id}/token` | The requester's own runner (their personal or lease key) hands in the token a token request minted `{token, expires_in?}` (`expires_in`: the lifetime the CLI printed, in seconds; absent or out of range, a year): sealed as the member's saved token and the request completed → the request without the token. `409` for another runner, an ordinary sign-in or a finished request; `400` for a value that is not a token | worker |
| GET | `/api/v1/provider-logins/{id}` | Sign-in status (redacted) | user |
| POST | `/api/v1/provider-logins/{id}/code` | Submit the pasted authorization code (workspace: org admin; user-targeted: its requester or an org admin) | user |
| POST | `/api/v1/provider-logins/{id}/cancel` | Cancel sign-in (workspace: org admin; user-targeted: its requester or an org admin) | user |
| POST | `/api/v1/provider-logins/{id}/progress` | Worker reports flow progress; a completed or cancelled sign-in is answered as it is, unchanged | worker |
| GET | `/api/v1/provider-logins/{id}/full` | Full login record (incl. code) for the executing worker | worker |
| GET | `/api/v1/me/provider-tokens/{provider}` | The caller's stored subscription token (`claude-code` only): `{provider, available, connected, last4, created_at, expires_at, expired}`; never the token. `available` is false on a server with no `OPENV_SECRETS_KEY` | user |
| PUT | `/api/v1/me/provider-tokens/{provider}` | Save the token `claude setup-token` printed `{token}`, replacing any earlier one; answers the status. `400` for a value that is not such a token, `403` with the remedy when the active workspace's channel has not received it, `503` when the server stores no tokens | user |
| DELETE | `/api/v1/me/provider-tokens/{provider}` | Forget the caller's token → `204` | user |

### Events

| Method | Path | Purpose | Auth |
|---|---|---|---|
| GET | `/api/v1/events` | Domain event feed (`?project_id=&event_type=&before=&limit=`; `project_id` viewer, the project's events whatever workspace the caller acts in; without it, the active workspace's: every event for an org admin, the events of the projects they hold a role in for anyone else). `limit` defaults to 100 and is capped at 500 (out of range, it is 100); `before` is an event id from the previous page (`400` when it is no id), and a full page carries the next one in the `X-Next-Cursor` header | user |

Each event carries its stored audit fields (`actor` — `user:<id>`,
`agent:<run id>`, `worker:<org>[:user:<id>]` or `system` — plus `entity_id`)
and, alongside them, the names those IDs stand for, resolved server-side for
the events the caller may see: `actor_kind`, `actor_id`, `actor_name`, and
`entity_kind` / `entity_name` (the artifact title, work item title, baseline
name, agent name, ...). A name is omitted when the row behind the ID is gone,
so clients must fall back to the raw IDs.

## Throttling

Sign-in (`POST /auth/login`), registration (`POST /auth/register`) and the
Google and OIDC start and callback routes are throttled per client address,
and sign-in additionally per account on failed attempts; the public interview
routes are throttled per invite and per address. A throttled request is
answered `429` with a JSON `error` and a `Retry-After` header in seconds.
Verification resend and change-of-address are throttled per account
(`OPENV_VERIFY_RESEND_BURST` 3, `OPENV_VERIFY_RESEND_REFILL_PER_HOUR` 6).
Asking for a password reset email (`POST /auth/password-reset`) is throttled
per client address on the sign-in bucket and per address asked for
(`OPENV_PASSWORD_RESET_BURST` 3, `OPENV_PASSWORD_RESET_REFILL_PER_HOUR` 6),
whether or not that address has an account, so the bucket cannot be read
for existence either; confirming a link draws on the sign-in bucket per
client address only, since the token itself is unguessable.
Previewing an invite link (`POST /auth/invitations/preview`) has its own
generous per-address bucket (`OPENV_INVITE_PREVIEW_BURST` 60,
`OPENV_INVITE_PREVIEW_REFILL_PER_HOUR` 240) and deliberately does **not**
draw on the sign-in one: the token is unguessable, so the limit only bounds
lookups, and opening an invite link must never cost somebody the sign-in
budget for the account they were invited to use.
Creating an invitation (`POST /orgs/{id}/invitations` and `POST
/orgs/{id}/members` for an address with no account) mails an address the
sender chose, so it is bounded per **inviting account**
(`OPENV_INVITE_BURST` 20, `OPENV_INVITE_REFILL_PER_HOUR` 60): one admin — or
one stolen admin session — cannot point the deployment's SMTP credentials at
a list, and cannot spend a colleague's budget either. Re-posting an
unchanged invitation within the hour of its link being **delivered** does not
mail anything at all (see the endpoint), so an impatient admin costs the
invitee nothing; an invitation whose send failed is re-sent instead, since
nothing reached the invitee to be spared.

Each bucket's `…_BURST` is a whole number above 0 and its
`…_REFILL_PER_HOUR` a positive, finite number (`2.5` and `1e3` included),
spaces round either ignored. Any other value keeps that bucket's default,
and the server logs one warning at boot naming the variable: `Inf`, which
used to refill a bucket at once and so switched its throttling off, now
keeps the default refill. The client address a bucket keys on follows
`OPENV_TRUSTED_PROXY_HOPS`, a whole number above 0, or the one hop
`OPENV_TRUST_PROXY` declares when it is `true` in any case or `1` (see
[operations.md](operations.md)).

While a server requires email verification (`email_verification_required` in
`GET /auth/config`), a session whose account has `email_verified: false` is
answered `403 {"error":"email not verified","code":"email_unverified"}` on
every route outside `/api/v1/auth/*`; `code` is the stable field a client
branches on. Bearer credentials are never gated. A wrong `current_password` on
`PUT /me/password` spends the account's sign-in budget, so guessing it is
throttled the same way guessing at the login form is.

## Sessions

A session ends at whichever deadline comes first: `OPENV_SESSION_MAX_AGE`
(absolute, from sign-in; default and ceiling 720h) or `OPENV_SESSION_IDLE`
(since its last request; default and ceiling 168h). Both are checked on every
authenticated request, so shortening either applies to sessions that already
exist, and a background sweep deletes the rows. An expired session is
answered like any other invalid one (`401`). A successful `PUT /me/password`
invalidates every other session of the account immediately; the caller's own
survives. A password reset (`POST /auth/password-reset/confirm`) invalidates
**every** session, including any the resetting browser held. See [operations.md](operations.md) for the variables.
JSON request bodies are capped at 32 MB. An attachment upload is capped by
the workspace's `max_upload_mb` limit instead (free 128 MB, Business Lite
512 MB, Business 1 GB), answered with `413` and the workspace's own number
when exceeded. An upload whose bytes do not match the declared image type is
refused with `400`, and an SVG attachment is always served as a download.

## Error responses

Errors are plain-text (`http.Error`) or `{"error": "..."}` JSON depending on
handler, with conventional status codes: `400` validation, `401` missing/bad
credentials, `403` insufficient role, `404` not found (also for a resource
the caller cannot reach at all, and for an id that is not a UUID: see the
authorization model), `202` proposal-mode write diverted for review, `500`
server error.
