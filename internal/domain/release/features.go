package release

import "sort"

// Feature gating by channel (REQ-137).
//
// The shared service runs one build. A new feature ships in a release and
// is declared here with that release's version; a workspace on the nightly
// channel sees it at once, and a workspace on the stable channel sees it
// once the stable release it has turned on is that release or a later one.
// Maintenance updates and bug fixes are never gated: only what is filed
// under New features waits for a stable release.
//
// A feature stays in the registry until every stable release that could
// lack it has left the support window, then its gate is removed and the
// code path becomes unconditional.

// Feature is one gated change.
type Feature struct {
	// Key names the feature to code and clients ("crew-graph-v2").
	Key string
	// ShippedIn is the version of the release that first carried it.
	ShippedIn string
	// Summary is one line for the features endpoint and the What's new page.
	Summary string
}

// Registry lists every gated feature. Keep it sorted by ShippedIn so the
// oldest gates are the easiest to find and retire.
var Registry = []Feature{
	{Key: FeatureFlowDown, ShippedIn: "0.3.0", Summary: "Parent projects, requirements that refine a parent project's, and verification rolled up from child projects"},
	{Key: FeatureOwners, ShippedIn: "0.3.0", Summary: "Artifact owners, reference parties and owner-filtered downloads"},
	{Key: FeatureShareLinks, ShippedIn: "0.4.0", Summary: "Share links: a public read-only view of a project, or reviewer access, from one link; the reviewer role"},
	{Key: FeatureAssistantEdits, ShippedIn: "0.5.0", Summary: "The V&V Assistant adds any kind of artifact, edits one and moves one from the notes panel"},
	{Key: FeatureDefaultWorkspace, ShippedIn: "0.6.0", Summary: "A member chooses the workspace OpenV opens in when they sign in"},
	{Key: FeatureFigureTitles, ShippedIn: "0.6.0", Summary: "Figures carry a title of their own: rename one and the change is a tracked figure version"},
	// Password reset happens before there is a session, so there is no
	// workspace whose channel could gate it: the key is registered so the
	// features endpoint and What's new list it, and the flow itself is
	// unconditional.
	{Key: FeaturePasswordReset, ShippedIn: "0.6.0", Summary: "Forgot your password? An emailed reset link from the sign-in page, or one a platform admin makes for you"},
	{Key: FeatureAntigravity, ShippedIn: "0.7.0", Summary: "Antigravity CLI as an agent provider: Google's successor to the Gemini CLI, run from a workspace Gemini API key"},
	{Key: FeatureTodoList, ShippedIn: "0.8.0", Summary: "To-dos: raise one from a note that names someone, and see who owes what on a page of its own under Plan"},
	{Key: FeatureFigureRevert, ShippedIn: "0.8.0", Summary: "Restore an older version of a figure from its history, recorded as a new version so nothing is lost"},
	{Key: FeatureAttachmentFormats, ShippedIn: "0.9.0", Summary: "Attach PDFs and CAD files to an artifact, with a PDF reader and a 3D preview for STL"},
	{Key: FeatureFigureCitations, ShippedIn: "0.9.0", Summary: "Cite a figure on any artifact in the project with \"##\""},
	{Key: FeatureSearchByRef, ShippedIn: "0.10.0", Summary: "Search finds an artifact by its ref: type REQ-30 and get REQ-30, and every result shows the ref beside its title"},
	{Key: FeatureNoteTagging, ShippedIn: "0.11.0", Summary: "Tag people and references inside a note: @name, @@name to raise a to-do, and # / ## to cite a figure or an artifact"},
	{Key: FeatureProjectReviewRound, ShippedIn: "0.12.0", Summary: "Send a whole project for review in one action, and run it again later to pick up only what changed"},
	{Key: FeatureReviewDecisions, ShippedIn: "0.13.0", Summary: "Approve or send back from the review queue itself, one row at a time or a whole selection, with the reason posted as a note"},
	{Key: FeatureArtifactStepping, ShippedIn: "0.14.0", Summary: "Step from one artifact to the next in document order: the ‹ / › controls and the position, J and K on a keyboard, and a sideways swipe on a phone"},
	{Key: FeatureWorkspaceBilling, ShippedIn: "0.15.0", Summary: "Subscribe a workspace to Business Lite or Business from workspace settings, monthly or yearly; payment, VAT and invoices handled by Stripe"},
	{Key: FeatureWorkspaceAutomations, ShippedIn: "0.16.0", Summary: "Workspace admins make an automation for the whole workspace from any project's Automations page: it runs on events in every project and on workspace membership events"},
	{Key: FeatureWorkspaceRuns, ShippedIn: "0.17.0", Summary: "Workspace runs, from the workspace menu: the agent runs that belong to no project, with the run beside the list, where a notification about such a run now opens it"},
	{Key: FeatureWorkspaceAPIKeys, ShippedIn: "0.18.0", Summary: "Paste a provider API key into workspace settings, and projects on API-key auth use it on every runner, with nothing to set on the runner's machine"},
	{Key: FeatureRemoteMCP, ShippedIn: "0.19.0", Summary: "Connect an AI client such as Claude or Cursor to a workspace by its address alone: you sign in and approve it, with no runner and no key to copy, and revoke it from your settings"},
	{Key: FeatureAutoCloudRunner, ShippedIn: "0.20.0", Summary: "Send a chat message with no runner online and OpenV starts a cloud runner for you, where your plan has cloud runner minutes"},
	{Key: FeatureSubscriptionToken, ShippedIn: "0.20.0", Summary: "Keep Claude signed in: save a long-lived Claude subscription token once, and your own and leased runners start chats already signed in"},
	{Key: FeatureCloudRunnerToken, ShippedIn: "0.21.0", Summary: "Get your saved Claude token from your cloud runner: sign in once in the browser, and the runner mints the token and saves it for you"},
	{Key: FeatureConnectedAppWorkspaces, ShippedIn: "0.22.0", Summary: "Give one connected AI app, such as Claude, more than one workspace, and change which ones from Connected apps without connecting it again"},
	// Like password reset, linking happens before there is a session, so no
	// workspace's channel can gate it: the key is registered for the
	// features endpoint and What's new, and the flow is unconditional.
	{Key: FeatureLinkedSignIn, ShippedIn: "0.23.0", Summary: "Sign in with Google to an account you made with a password: confirm the password once, and either way signs you in after that"},
	{Key: FeatureManualHelp, ShippedIn: "0.24.0", Summary: "The help panel shows the user manual's own page for the screen you are on, written for the release your workspace is on, with links between pages and a search of the manual"},
	{Key: FeatureHelpActivity, ShippedIn: "0.25.0", Summary: "The help panel follows what you are working on: the tab you are in, the section you are working in and the button you pressed last open the manual's page for them"},
	{Key: FeatureTargetReleases, ShippedIn: "0.26.0", Summary: "Target releases: plan requirements for MVP, V1.0 and later releases, and follow each release's review, verification and burn-up on its own page"},
	{Key: FeatureCompactLayout, ShippedIn: "0.26.0", Summary: "A more compact project layout: a narrow icon rail and one top bar on a computer, tabs along the bottom on a phone, and ? or F1 for help on any page"},
	{Key: FeatureRedesignPages, ShippedIn: "0.27.0", Summary: "Four new project pages: Home with what needs you, Design with the design items as a tree, Tests with the runs and test cases, and Baselines with a timeline and a word-by-word comparison"},
	{Key: FeatureRequirementsTree, ShippedIn: "0.28.0", Summary: "The requirements Table folds under its headings, and a new Tree view draws the project as connected boxes coloured by type or status"},
	{Key: FeatureFloatingAssistant, ShippedIn: "0.28.0", Summary: "The V&V Assistant floats over every project page and the workspace Home, keeps one conversation as you move around, and starts drafting tests for the V&V dashboard's gaps; an artifact's history and comments sit in its own pane"},
	{Key: FeatureChipSearch, ShippedIn: "0.28.0", Summary: "One search bar with a chip for each filter: filter, group and save searches on the requirements list, and filter the top-bar search by project, type, status and owner"},
	{Key: FeatureAgentHierarchy, ShippedIn: "0.28.0", Summary: "The Agents page shows your agents as a hierarchy of cards: a lead at the top, groups of specialists beneath it, and each card's runs, cost and proposals to approve over the last 7 days; Edit arranges who reports to whom"},
	{Key: FeatureImpactPicker, ShippedIn: "0.28.0", Summary: "Impact analysis picks the requirement from a searchable table of the document, re-centres on any artifact in the tree, and shows the result as a table too"},
	{Key: FeatureTodos, ShippedIn: "0.28.0", Summary: "To-dos of their own: one paragraph to tick off, kept off the board, in a project list and in My to-dos, with a promote to board task when one grows"},
	{Key: FeatureEditorPickers, ShippedIn: "0.29.0", Summary: "Searchable dropdowns in the artifact editor that list every option, a Priority field on requirements that can follow the shall, should or may in their text, and Releases shown on every requirement"},
	{Key: FeatureCommentReads, ShippedIn: "0.30.0", Summary: "Mark a comment read or unread: Needs you lists only the comments you have not read, opening them marks them read, and Mark unread keeps one there for later"},
	{Key: FeatureAssistantFullScope, ShippedIn: "0.31.0", Summary: "The V&V Assistant offers a card for every change you can make to a project: releases and what each artifact targets, links, review status, deleting, comments, to-dos, board tasks, baselines, a review round and test results"},
	{Key: FeatureFlatAgentTeam, ShippedIn: "0.31.0", Summary: "A flatter team of agents: the V&V Assistant you chat with, a Requirements Auditor, a Test Auditor, a Link Auditor and the interviewer; the agents they replace are archived with their history kept"},
	{Key: FeatureAdminUsage, ShippedIn: "0.31.0", Summary: "Platform admins see how much each workspace and person uses OpenV, and whether that use is speeding up or slowing down, with workspaces grouped by plan and people filtered by plan or workspace"},
	{Key: FeatureArtifactReinstate, ShippedIn: "0.31.0", Summary: "Removing an artifact archives it, as it always kept its history: open it from Activity and Reinstate brings it back as it was"},
	{Key: FeatureGanttPlan, ShippedIn: "0.32.0", Summary: "A Gantt plan under Plan: the board's tasks on a timeline with sub-tasks, dependencies and progress from their to-dos, milestones with completion criteria read from the project's artifacts, each release as a milestone, and the plan exported as PDF, Excel, CSV or JSON"},
	{Key: FeatureUIRefresh, ShippedIn: "0.33.0", Summary: "One navigation on every screen: Home, Plan, Define, Verify and Agents in the same order down the rail on a computer and along the bottom bar on a phone, the pages of the group you are in listed in a row under the top bar, and each page named once"},
	{Key: FeaturePlanSizing, ShippedIn: "0.34.0", Summary: "Size a plan before it is staffed: planned resources stand in for people to be chosen later, with a rate and a capacity, and are handed to a person or an agent when one is chosen; and a plan's defaults say how new tasks are scheduled and whether their effort decides their duration"},
	{Key: FeatureMilestoneLinks, ShippedIn: "0.34.0", Summary: "Milestones that wait for tasks: link tasks to a milestone from its panel or by dragging a link onto its diamond, and date it by the plan, on the day the last of them finishes, or keep its date fixed"},
	{Key: FeatureWorkspacePlan, ShippedIn: "0.35.0", Summary: "A Plan page for the whole workspace: every project's plan on one chart, a line for each project with its top-level tasks and milestones on a shared time scale"},
	{Key: FeatureJoinedBaselines, ShippedIn: "0.35.0", Summary: "One baseline for the project: a baseline records the plan with the artifacts, and comparing two shows how far the project got, its dates and its milestones, beside what changed in its definition"},
	// A runner key has no session, so no channel gates what it does
	// (featureEnabled): the key is registered so the features endpoint and
	// What's new list it, and the create itself is unconditional.
	{Key: FeatureKeyProjects, ShippedIn: "0.36.0", Summary: "Create a project with a runner key: scripts, and AI clients connected through the openv MCP server's new create_project tool, make projects and file them under a parent"},
	{Key: FeatureProjectCovers, ShippedIn: "0.37.0", Summary: "Give a project a cover photo from its Overview, and see each project's photo on its card in All projects"},
	{Key: FeatureEmailInvites, ShippedIn: "0.38.0", Summary: "Email an interview invite straight to the person you want to hear from, and add someone with no account to a project: OpenV emails them an invitation that opens the project once they join"},
	{Key: FeatureGoogleAIStudio, ShippedIn: "0.38.0", Summary: "Google AI Studio as an agent provider: paste a Gemini API key from AI Studio into workspace settings and agents run on it in every project, with no Google sign-in"},
	{Key: FeatureAdminAdoption, ShippedIn: "0.39.0", Summary: "Platform admins see how new people take OpenV up: a sign-up funnel of first steps, and for each person what they created by type, in how many projects and through which channel, in counts only"},
}

// Feature keys the code gates on.
const (
	FeatureFlowDown       = "flow-down"
	FeatureOwners         = "artifact-owners"
	FeatureShareLinks     = "share-links"
	FeatureAssistantEdits = "assistant-project-edits"
	// FeatureDefaultWorkspace is the per-member choice of the workspace a
	// sign-in lands in, instead of always the personal one.
	FeatureDefaultWorkspace = "default-workspace"
	FeatureFigureTitles     = "figure-titles"
	FeaturePasswordReset    = "password-reset"
	// FeatureAntigravity is the antigravity-cli agent provider. Google moved
	// the consumer Gemini tiers onto this CLI on 18 June 2026.
	FeatureAntigravity = "antigravity-cli"
	// FeatureTodoList is the To-dos page and the to-do a note raises for
	// the person it names.
	FeatureTodoList = "todo-list"
	// FeatureFigureRevert is restoring an older version of a figure.
	FeatureFigureRevert = "figure-revert"
	// FeatureAttachmentFormats gates what may be ATTACHED, never what may be
	// read: a workspace that has not received it yet must still be able to
	// open a PDF a colleague on the nightly channel attached, or the gate
	// would turn a released feature into missing files.
	FeatureAttachmentFormats = "attachment-formats"
	// FeatureFigureCitations gates the "##" menu, and likewise only the
	// writing of one. A "##" citation already in a description resolves for
	// everybody, because a gate that broke existing prose would be worse than
	// no gate at all.
	FeatureFigureCitations = "figure-citations"
	// FeatureSearchByRef gates searching by a stable ref: matching refs,
	// ranking an exact one first, and showing each result's ref. A workspace
	// that has not received it searches titles and bodies as before, so the
	// gate narrows what search finds rather than hiding anything a colleague
	// has written.
	FeatureSearchByRef = "search-by-ref"
	// FeatureNoteTagging gates the tagging menus in the notes composer and
	// the "@@" to-do shortcut. Reading is never gated: a note already written
	// with "@@dana" or "##REQ-12" renders its tags for everybody, because a
	// gate that broke prose people had already written would be worse than no
	// gate at all.
	FeatureNoteTagging = "note-tagging"
	// FeatureWorkspaceBilling gates STARTING a subscription: the plan picker
	// on the Billing tab and the checkout route. It never gates the tab for
	// a workspace that already holds a subscription, nor the sync path —
	// a stable-channel subscriber must keep being synced whatever its
	// channel says.
	FeatureWorkspaceBilling = "workspace-billing"
	// FeatureProjectReviewRound is the project-wide review round: the Start
	// review action on the review queue and the endpoint behind it. It gates
	// only STARTING a round — the statuses a round leaves behind are ordinary
	// review states every workspace already reads and acts on, so a gate on
	// anything more would hide a colleague's work rather than a feature.
	FeatureProjectReviewRound = "project-review-round"
	// FeatureReviewDecisions is deciding a review from the queue: the figure
	// previews and description on each row, the inline Approve / Send back,
	// the selection and the bulk actions. It gates the QUEUE's controls only.
	// The writes behind them are the ordinary status change and the ordinary
	// note, which every workspace already has, so a decision a colleague on
	// nightly made is readable everywhere.
	FeatureReviewDecisions = "review-queue-decisions"
	// FeatureArtifactStepping is stepping through the document from the artifact
	// being read: the ‹ / › controls and the position beside them, J and K, and
	// the sideways swipe on a phone. There is no endpoint behind it — a step
	// selects an artifact the workspace could already open, and writes the same
	// ?artifact= the tree does — so the gate covers the CONTROLS only, and a
	// link shared from a nightly workspace opens everywhere.
	FeatureArtifactStepping = "artifact-stepping"
	// FeatureWorkspaceAutomations is choosing an automation's scope on the
	// Automations page: this project or the whole workspace, for workspace
	// admins. It gates CHOOSING only — the form's scope control, and moving
	// an existing automation to another scope through the update endpoint,
	// which is new with it. Creating a whole-workspace automation through the
	// API, which workspace admins could already do, is never gated, and every
	// member sees the whole-workspace automations listed on a project's page,
	// as the API already lists them to every member: a gate on reading would
	// hide what an admin on another channel, or a preview, has made.
	FeatureWorkspaceAutomations = "workspace-automations"
	// FeatureChipSearch is the chip search bar (issue #722): the requirements
	// list's filters, grouping and saved searches as chips in one bar, and
	// the top-bar search's project, type, status and owner chips. It gates
	// the BARS, SAVING a search (POST /me/saved-searches) and the facet
	// parameters of GET /search. Listing and deleting saved searches are not
	// gated, so a member can always see and remove what they saved, and a
	// search without facets answers exactly as before.
	FeatureChipSearch = "chip-search"
	// FeatureWorkspaceRuns is the workspace Runs page (/org/runs): the runs
	// with no project (a whole-workspace automation's, an invented
	// product's, and those a project's delete left behind) beside the run
	// detail. It gates the PAGE and the ways in: the route, which without
	// it sends a member to the projects list as any unknown address did,
	// the workspace menu's entry, and the bell's and the invent message's
	// links to such a run. The listing behind it, GET /agent-runs with
	// project=none, is not gated: it narrows a listing every member already
	// had to runs they could already open. Nor is the link an email or a
	// web push carries for such a run: it opens the page, which before the
	// feature is on sends the member on to the projects list, where the
	// link went before.
	FeatureWorkspaceRuns = "workspace-runs"
	// FeatureWorkspaceAPIKeys is pasting a provider API key into workspace
	// settings. It gates STORING one only: the key field on the AI providers
	// tab and the PUT behind it. Removing a key, listing them, and handing a
	// stored key to a runner are not gated, so a key pasted while the
	// workspace was on nightly keeps working, and can still be taken back,
	// after it moves to stable.
	FeatureWorkspaceAPIKeys = "workspace-api-keys"
	// FeatureRemoteMCP is the remote MCP endpoint and its OAuth (REQ-44): a
	// member attaches an AI client to a workspace from the client itself,
	// approves it on a consent page, and sees and revokes it under Connected
	// apps. It gates the consent (a workspace whose channel has not reached
	// it cannot be chosen), the endpoint's answers for a grant's workspace,
	// and the settings card. The OAuth metadata, registration and token
	// endpoints are not gated: they act for no workspace, and a client
	// cannot get a token without a consent the gate allowed.
	FeatureRemoteMCP = "remote-mcp"
	// FeatureSubscriptionToken is a member's stored Claude subscription
	// token (`claude setup-token`). It gates SAVING one (the settings card
	// and PUT /me/provider-tokens) and handing it to a runner in a claim,
	// on the run's workspace's channel. Reading the status and forgetting a
	// token are never gated, so a member can always remove what they saved.
	FeatureSubscriptionToken = "claude-subscription-token"
	// FeatureAutoCloudRunner is leasing a cloud runner for a member when a
	// chat turn of theirs is queued with no runner online to take it. It
	// gates only the automatic lease; starting one by hand is unchanged.
	FeatureAutoCloudRunner = "auto-cloud-runner"
	// FeatureCloudRunnerToken is having the member's cloud runner mint their
	// saved subscription token (`claude setup-token` relayed to the
	// browser) instead of pasting one. It gates STARTING such a request and
	// the runner handing its token in; a token already saved works as any
	// saved token does.
	FeatureCloudRunnerToken = "cloud-runner-token"
	// FeatureConnectedAppWorkspaces is one connected app reaching more than
	// one workspace (REQ-44): choosing several on the consent page, and
	// changing a connected app's workspaces under Connected apps. It gates
	// every workspace a grant is given beyond one, checked on each; a grant
	// of one workspace, and the endpoint's answers for any grant, are
	// gated only by FeatureRemoteMCP.
	FeatureConnectedAppWorkspaces = "connected-app-workspaces"
	// FeatureLinkedSignIn is adding Google or the deployment's OIDC provider
	// to a password account's sign-in methods, confirmed with the password
	// (users/identity_link.go). Unconditional; see its registry entry.
	FeatureLinkedSignIn = "linked-sign-in"
	// FeatureManualHelp is the help panel reading the user manual from the
	// docs site (docs/plans/opend-help.md): GET /orgs/{id}/help/* and the
	// panel's DocsHelp. It gates both, per member, on top of the deployment's
	// help-docs capability; without it the panel keeps its shipped summary.
	FeatureManualHelp = "manual-help"
	// FeatureHelpActivity is the help panel sending OpenD's activity
	// signals (OpenD ADR 0018) with the page: the focused section, the last
	// button pressed and the tab, from data-help-key and data-help-pane in
	// the app's markup. It gates the panel's tracking and the signals
	// GET /orgs/{id}/help/context forwards; without it help is per page.
	FeatureHelpActivity = "help-activity"
	// FeatureTargetReleases gates a project's target releases: the
	// Releases page, the release range on an artifact, and their writes.
	FeatureTargetReleases = "target-releases"
	// FeatureCompactLayout is the project shell's compact layout: the icon
	// rail with its group flyouts and the top bar on a wide screen, the tab
	// bar along the bottom of a phone, and ? / F1 opening the help panel.
	// Frontend only; without it the project keeps its sidebar.
	FeatureCompactLayout = "compact-layout"
	// FeatureRedesignPages gates the project pages of the redesign: Home,
	// Design, Tests and Baselines. Each reads what the API already serves.
	FeatureRedesignPages = "redesign-pages"
	// FeatureRequirementsTree gates the requirements page's two views: the
	// Table with the document's hierarchy folding under its headings and a
	// fold-all / unfold-all button, and the Tree diagram. Without it the
	// page keeps Table, Tree and Layers. Frontend only.
	FeatureRequirementsTree = "requirements-tree"
	// FeatureFloatingAssistant is the V&V Assistant as a floating chat on
	// every project page and the workspace Home, one conversation across
	// pages, with the V&V dashboard's gaps starting a turn in it; and the
	// requirements page's History as a section of the artifact's pane, which
	// retires the Notes side panel. Frontend only; without it the page keeps
	// its Notes panel with the History and V&V Assistant tabs.
	FeatureFloatingAssistant = "floating-assistant"
	// FeatureAgentHierarchy gates the Agents page's hierarchy of cards and
	// its Edit mode (PUT /agent-arrangement). Without it the page keeps its
	// list; the agents' reports_to, group and sort order are kept either way.
	FeatureAgentHierarchy = "agent-hierarchy"
	// FeatureImpactPicker is the Impact Analysis page's picker pane and
	// result table (issue #730): the requirements as the document's folding
	// table, Ref and Title, under a chip search bar, in place of the
	// dropdown; the result as a table beside the tree; and re-centring the
	// impact on an artifact in it. Without it the page keeps the dropdown
	// and the tree. Frontend only: the impact endpoint is unchanged.
	FeatureImpactPicker = "impact-picker"
	// FeatureTodos is the to-do as an entity of its own (issue #731): the
	// project's to-do list, My to-dos, a note raising a to-do rather than a
	// board card, and promoting a to-do to a board task. It gates CREATING
	// one (both create endpoints and the controls); reading, ticking and
	// editing a to-do are never gated, so one raised on nightly stays
	// workable everywhere. Without it a note raises a work item as before.
	FeatureTodos = "todos"
	// FeatureEditorPickers gates the artifact editor's dropdowns
	// (components/ui/Picker.tsx in the frontend), its built-in Priority field
	// on requirements and the Releases field's empty state, and the project
	// setting that lets Priority follow the requirement's normative keyword
	// (settings.PriorityDetectionKey). Without it the editor keeps the
	// browser's own selects. The stored priority attribute is never gated.
	FeatureEditorPickers = "editor-pickers"
	// FeatureCommentReads is comment read state on the Home pages: Needs you
	// lists only the comments a member has not read, opening an artifact's
	// comments marks them read, and Mark read, Mark all read and Mark unread
	// set it by hand. It gates WRITING read state (PUT /me/comment-reads)
	// and the controls; reading it is never gated. Without it Needs you lists
	// the latest comments as before.
	FeatureCommentReads = "comment-reads"
	// FeatureAssistantFullScope is the V&V Assistant's cards for the rest of
	// a project's API: creating and changing a target release, setting the
	// releases artifacts target, adding, confirming and removing links,
	// moving an artifact through review, deleting one, commenting, raising a
	// to-do or a board task, capturing a baseline, starting a review round
	// and recording a test run. Each is still a card the member applies, so
	// the assistant writes nothing itself. It gates the prompt's shapes and
	// the cards' Apply; without it the assistant has artifact, edit and move
	// cards as before.
	FeatureAssistantFullScope = "assistant-full-scope"
	// FeatureFlatAgentTeam is the flat seeded team (internal/seeds): the V&V
	// Assistant as the general agent, with a Requirements Auditor, a Test
	// Auditor, a Link Auditor and the interviewer under it. It gates which
	// team a workspace is seeded with at boot and at creation, and so the
	// archiving of the earlier team's untouched agents. Archiving and
	// unarchiving an agent by hand is not gated: it is a field of the agent.
	FeatureFlatAgentTeam = "flat-agent-team"
	// FeatureArtifactReinstate is bringing an archived artifact back (POST
	// /artifacts/{id}/reinstate and its button on the archived artifact's
	// page). It gates REINSTATING only: reading an archived artifact's
	// history, and calling a delete archiving, are not gated.
	FeatureArtifactReinstate = "artifact-reinstate"
	// FeatureAdminUsage is the platform admin's usage view (GET
	// /api/v1/admin/metrics/usage): counts per workspace and person, their
	// weekly changes and pace, workspaces grouped by plan and type, and the
	// people list filtered by plan or workspace. It is gated on the
	// admin's active workspace.
	FeatureAdminUsage = "admin-usage"
	// FeatureGanttPlan is the project plan (internal/domain/plan): the Plan
	// page with its Gantt, a task's schedule, sub-tasks, dependencies and
	// to-dos, milestones and their criteria, and the plan's export. It gates
	// the page and every write; reading a plan is not gated, and neither is
	// the board, whose tasks the plan draws.
	FeatureGanttPlan = "gantt-plan"
	// FeatureUIRefresh is the refreshed project shell: the menu's groups in
	// the order Plan, Define, Verify, Agents with Overview and Summary under
	// Plan, a row of the current group's pages under the top bar, the phone's
	// bottom bar as Home and those groups, and a page's name shown once.
	// Frontend only, and only on top of the compact layout.
	FeatureUIRefresh = "ui-refresh"
	// FeaturePlanSizing is the plan's planned resources (placeholders for
	// people to be chosen later, in the Resources dialog and a task's
	// resources) and its Defaults dialog (the scheduling mode, and whether a
	// new task's effort decides its duration). The plan's API accepts both
	// either way; the key gates the interface.
	FeaturePlanSizing = "plan-sizing"
	// FeatureMilestoneLinks is the tasks a milestone waits for and its date
	// by the plan: the Waits for section of a milestone's panel, links
	// dropped on its diamond, and the lines drawn to it. The plan's API
	// accepts both either way; the key gates the interface.
	FeatureMilestoneLinks = "milestone-links"
	// FeatureWorkspacePlan is the workspace's Plan page (/org/plan), the
	// chart of every project's plan, and its entry in the workspace's
	// menu. Frontend only: it reads the master plan the Gantt already has.
	FeatureWorkspacePlan = "workspace-plan"
	// FeatureJoinedBaselines is the plan on the Baselines page: where the
	// project's plan stood on each side of a comparison. The server records
	// the plan with every baseline either way; the key gates the page.
	FeatureJoinedBaselines = "joined-baselines"
	// FeatureKeyProjects is a project created with a runner key (POST
	// /projects, a template's project, an import) and the MCP server's
	// create_project tool. Nothing reads the key: a runner key acts for a
	// workspace whose members may be on either channel, so the creates are
	// unconditional.
	FeatureKeyProjects = "key-projects"
	// FeatureProjectCovers is a project's cover photo: the Change cover
	// control and the photo on the Overview, and the photo on each card in
	// All projects. The server stores and serves covers either way; the key
	// gates the interface.
	FeatureProjectCovers = "project-covers"
	// FeatureEmailInvites is invitations OpenV emails from a project: an
	// interview invite sent to an address (the email field of POST
	// /interviews/{id}/invites), and a project member added by an address
	// with no account, which becomes a workspace invitation that grants the
	// project on acceptance (POST /projects/{id}/members answering 202).
	// Both are gated on the project's workspace; with the key off an
	// interview invite is a link to copy and an unknown address is refused,
	// as before.
	FeatureEmailInvites = "email-invites"
	// FeatureGoogleAIStudio is the google-api agent provider, offered as
	// Google AI Studio: agents run on the workspace's AI Studio (Gemini API)
	// key whatever the project's agent auth. Like antigravity-cli it gates
	// choosing the provider, never a run.
	FeatureGoogleAIStudio = "google-ai-studio"
	// FeatureAdminAdoption is the platform admin's adoption view (GET
	// /api/v1/admin/metrics/adoption and .../adoption/{id}): the sign-up
	// funnel of first steps and each person's counts by artifact type,
	// action, project and channel. Gated on the admin's active workspace.
	FeatureAdminAdoption = "admin-adoption"
)

// Enabled reports whether a feature is on for a workspace on the given
// channel whose turned-on stable release is stableRelease ("" when the
// workspace has no stable release yet).
func Enabled(f Feature, channel, stableRelease string) bool {
	if channel != "stable" {
		return true
	}
	if stableRelease == "" {
		return false
	}
	return AtOrBefore(f.ShippedIn, stableRelease)
}

// FeaturesFor resolves every registered feature for a workspace: its
// channel and the stable release it has turned on. A version the notes do
// not know as a stable release leaves every gate closed on the stable
// channel, so a mistyped or withdrawn release never opens anything.
func FeaturesFor(svc Service, channel, stableVersion string) map[string]bool {
	stable := stableVersion
	if svc != nil && stableVersion != "" && svc.Stable(stableVersion) == nil {
		stable = ""
	}
	out := make(map[string]bool, len(Registry))
	for _, f := range Registry {
		out[f.Key] = Enabled(f, channel, stable)
	}
	return out
}

// Keys lists the registered feature keys, sorted.
func Keys() []string {
	keys := make([]string, 0, len(Registry))
	for _, f := range Registry {
		keys = append(keys, f.Key)
	}
	sort.Strings(keys)
	return keys
}
