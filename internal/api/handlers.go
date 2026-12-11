package api

import (
	"net/http"
	"strings"

	"github.com/openv/requirements-platform/ext"
	"github.com/openv/requirements-platform/internal/domain/artifacts"
	"github.com/openv/requirements-platform/internal/domain/attachments"
	"github.com/openv/requirements-platform/internal/domain/attributes"
	"github.com/openv/requirements-platform/internal/domain/baselines"
	"github.com/openv/requirements-platform/internal/domain/chatter"
	"github.com/openv/requirements-platform/internal/domain/commentreads"
	"github.com/openv/requirements-platform/internal/domain/connectedapps"
	"github.com/openv/requirements-platform/internal/domain/downloads"
	"github.com/openv/requirements-platform/internal/domain/embeddings"
	"github.com/openv/requirements-platform/internal/domain/exports"
	"github.com/openv/requirements-platform/internal/domain/help"
	"github.com/openv/requirements-platform/internal/domain/links"
	"github.com/openv/requirements-platform/internal/domain/projects"
	"github.com/openv/requirements-platform/internal/domain/release"
	"github.com/openv/requirements-platform/internal/domain/reports"
	"github.com/openv/requirements-platform/internal/domain/settings"
	"github.com/openv/requirements-platform/internal/domain/sharedproducts"
	"github.com/openv/requirements-platform/internal/domain/sharelinks"
	"github.com/openv/requirements-platform/internal/domain/targetreleases"
	"github.com/openv/requirements-platform/internal/domain/templates"
	"github.com/openv/requirements-platform/internal/domain/todos"

	"github.com/openv/requirements-platform/internal/domain/agentruns"
	"github.com/openv/requirements-platform/internal/domain/agents"
	"github.com/openv/requirements-platform/internal/domain/automations"
	"github.com/openv/requirements-platform/internal/domain/events"
	"github.com/openv/requirements-platform/internal/domain/evidence"
	"github.com/openv/requirements-platform/internal/domain/guided"
	"github.com/openv/requirements-platform/internal/domain/hostedworkers"
	"github.com/openv/requirements-platform/internal/domain/interviews"
	"github.com/openv/requirements-platform/internal/domain/invitations"
	"github.com/openv/requirements-platform/internal/domain/members"
	"github.com/openv/requirements-platform/internal/domain/notifications"
	"github.com/openv/requirements-platform/internal/domain/orgs"
	"github.com/openv/requirements-platform/internal/domain/plan"
	"github.com/openv/requirements-platform/internal/domain/products"
	"github.com/openv/requirements-platform/internal/domain/proposals"
	"github.com/openv/requirements-platform/internal/domain/providers"
	"github.com/openv/requirements-platform/internal/domain/providers/usertokens"
	"github.com/openv/requirements-platform/internal/domain/pushsubs"
	"github.com/openv/requirements-platform/internal/domain/repoconns"
	"github.com/openv/requirements-platform/internal/domain/runnersessions"
	"github.com/openv/requirements-platform/internal/domain/savedsearches"
	"github.com/openv/requirements-platform/internal/domain/usermetrics"
	"github.com/openv/requirements-platform/internal/domain/users"
	"github.com/openv/requirements-platform/internal/domain/vv"
	"github.com/openv/requirements-platform/internal/domain/workerkeys"
	"github.com/openv/requirements-platform/internal/domain/workitems"
	"github.com/openv/requirements-platform/internal/hosting"
	"github.com/openv/requirements-platform/internal/notify"
)

// HandlerDeps carries every service the API layer depends on.
type HandlerDeps struct {
	ArtifactService artifacts.Service
	LinkService     links.Service
	ProjectService  projects.Service
	// ProjectCoverService is the projects' cover photos (project_cover_handlers.go).
	ProjectCoverService projects.CoverService
	AttachmentService   attachments.Service
	ExportService       exports.Service
	DownloadService     downloads.Service
	BaselineService     baselines.Service
	ReportService       reports.Service
	TemplateService     templates.Service
	ChatterService      chatter.Service
	AttributeService    attributes.Service
	// TargetReleaseService is a project's target releases (vv_release_handlers.go).
	TargetReleaseService targetreleases.Service
	SharedProductService sharedproducts.Service
	EmbeddingService     *embeddings.Service
	UploadsDir           string

	UserService users.Service
	// AccountDeleter removes an account at the single sign-on provider's
	// request (oidc_account_deletion.go); nil answers that endpoint 404.
	AccountDeleter  users.AccountDeleter
	MemberService   members.Service
	ProductService  products.Service
	VVService       vv.Service
	EvidenceService evidence.Service
	SettingsService settings.Service
	ReleaseService  release.Service
	// HelpService serves the user manual's topics from the help bundles
	// built into the image; nil when there are none (OPENV_HELP_DIR).
	HelpService *help.Service
	// DeploymentKind is "shared" (default) or "dedicated" (REQ-139).
	DeploymentKind string
	// BuildSHA is the git commit this binary was built from, empty where
	// nothing told it (a local `go run`, the compose stack). /health reports
	// it so a deployment can be matched to a commit — which is what lets the
	// staging smoke gate prove it tested the commit it thinks it did
	// (REQ-141).
	BuildSHA        string
	WorkItemService workitems.Service
	TodoService     todos.Service
	// PlanService is a project's plan, the Gantt over the board (plan_handlers.go).
	PlanService      plan.Service
	GuidedService    guided.Service
	InterviewService interviews.Service
	// ShareLinkService mints and resolves project share links (REQ-149).
	ShareLinkService sharelinks.Service
	// FrontendURL is the origin the app is served from, for absolute links
	// in social previews and share pages.
	FrontendURL        string
	AgentService       agents.Service
	RunService         agentruns.Service
	AutomationService  automations.Service
	ProposalService    proposals.Service
	RepoConnService    repoconns.Service
	ProviderService    providers.Service
	ProviderKeyService providers.KeyService
	OfferedProviders   map[string]bool
	LoginService       providers.LoginService
	// ProviderTokenService holds members' own provider sign-in tokens.
	ProviderTokenService usertokens.Service
	OrgService           orgs.Service
	OrgTeamService       orgs.TeamService
	WorkerKeyService     workerkeys.Service
	HostedWorkerService  hostedworkers.Service
	// RunnerSessionService drives transient runners; nil on deployments
	// with no runner pool configured.
	RunnerSessionService runnersessions.Service
	NotificationService  notifications.Service
	// PushSubService stores per-device web push subscriptions (REQ-109).
	// nil leaves the endpoints answering "not available".
	PushSubService pushsubs.Service
	// SavedSearchService stores members' saved searches (issue #722).
	// nil answers an empty list and refuses to save.
	SavedSearchService savedsearches.Service
	// CommentReadService stores when members last read each artifact's
	// comments. nil answers no read state and refuses to store any.
	CommentReadService commentreads.Service
	// UserMetricsService records daily user activity and answers the
	// platform admin's user dashboard. nil records nothing.
	UserMetricsService usermetrics.Service
	// VisitorMetrics records the public site's visitors, links them to the
	// accounts they make and answers the platform admin's visitor
	// dashboard. nil records nothing.
	VisitorMetrics usermetrics.VisitorService
	// UsageMetrics answers the platform admin's usage view: counts per
	// workspace and person, and their pace. nil answers 503.
	UsageMetrics usermetrics.UsageService
	// AdoptionMetrics answers the platform admin's adoption view: the
	// sign-up funnel and each person's counts by type, action and project.
	AdoptionMetrics usermetrics.AdoptionService
	// ConnectedApps holds the AI clients members attach to a workspace over
	// the remote MCP endpoint, their consents and their tokens (REQ-44). nil
	// turns the endpoint and its OAuth off: they answer 404.
	ConnectedApps connectedapps.Service
	// VAPID is the web push key pair; the zero value disables push and is
	// what /api/v1/me/push/config reports as enabled=false.
	VAPID       notify.VAPIDConfig
	Provisioner hosting.Provisioner
	// OrgSeeder provisions default agents for a new workspace.
	OrgSeeder func(orgID string) error
	// PublicAPIURL is the externally-reachable API base (connector config).
	PublicAPIURL string
	// ConnectorDistDir holds downloadable Agent Connector bundles.
	ConnectorDistDir string
	Bus              events.Bus
	EventRepo        events.Repository
	SSEHub           *SSEHub
	GoogleOAuth      *GoogleOAuthConfig
	OIDC             *OIDCConfig
	SecureCookies    bool
	// Mailer sends the sign-up verification email; nil or disabled means the
	// feature is inert. EmailLinkBase is the frontend origin the emailed link
	// points at; EmailVerification is the deployment's policy (stage notify
	// reads it, internal/config's EmailVerification).
	Mailer            notify.Mailer
	EmailLinkBase     string
	EmailVerification users.EmailVerificationPolicy
	// InvitationService backs workspace invitations; nil leaves the
	// endpoints answering 404 and registration unable to see an invitation.
	InvitationService invitations.Service
	// Modules plug in parts of the product that live outside this package
	// (ext): their routes, their guards and what they watch. Billing is one
	// on the hosted service.
	Modules []ext.Module
	// MinutesAlerts tells workspace admins when leased cloud-runner minutes
	// near or reach the month's allowance; nil means no alerts.
	MinutesAlerts *notify.MinutesMonitor
	// Registration is the deployment's sign-up policy (RegistrationOpen or
	// RegistrationClosed, which stage notify reads from OPENV_REGISTRATION);
	// empty means open.
	Registration string
	// SessionPolicy must be the policy the user service was given, so the
	// session cookie and the server agree on when a session ends (REQ-99).
	// The zero value means the defaults.
	SessionPolicy users.SessionPolicy
	// CrossSiteCookies marks deployments where the frontend and API are served
	// from different sites (e.g. two *.up.railway.app domains): auth cookies are
	// issued with SameSite=None, and Secure is forced on since browsers reject
	// SameSite=None cookies without it. They also carry the Partitioned
	// attribute (CHIPS), the only form of third-party cookie current
	// browsers still accept. Safari still refuses them, so prefer serving the
	// API on the frontend's origin (docs/railway.md) and leave this off.
	CrossSiteCookies bool
	// RateLimits are the token buckets' settings (ratelimit.go), which stage
	// handlers reads last, where NewHandler read them before refactor step
	// X10b; a zero field is that bucket's default.
	RateLimits RateLimits
}

// Handler holds references to domain services
type Handler struct {
	// HandlerDeps holds every dependency NewHandler was given, embedded so
	// that a dependency is declared once, as a HandlerDeps field. The
	// fields below are what NewHandler derives from it; a handler reads
	// those, not the HandlerDeps fields they come from.
	HandlerDeps

	frontendURL string
	// moduleRouteList is what the modules declared, asked once.
	moduleRouteList []moduleRoute
	secureCookies   bool
	cookieSameSite  http.SameSite

	// Rate limiters for the public (invite-token) interview endpoints; see
	// ratelimit.go for defaults and environment overrides.
	interviewMsgLimiter    *rateLimiter // per-invite participant messages
	interviewIPLimiter     *rateLimiter // per-IP intro GETs
	interviewStreamLimiter *rateLimiter // per-IP SSE stream connects (more generous: reconnects are routine)

	// Throttles for the credential endpoints (see ratelimit.go): every
	// sign-in attempt per client address, failed sign-ins per account,
	// registrations per address, and SSO starts/callbacks per address.
	authIPLimiter      *rateLimiter
	authAccountLimiter *rateLimiter
	registerIPLimiter  *rateLimiter
	ssoIPLimiter       *rateLimiter
	// verifyResendLimiter bounds verification mails per account (resend and
	// change of address share it).
	verifyResendLimiter *rateLimiter
	// passwordResetLimiter bounds reset mails per address (REQ-158), so
	// the sign-in page cannot be used to flood one inbox.
	passwordResetLimiter *rateLimiter
	// invitePreviewLimiter bounds invite-link previews per address. Separate
	// from authIPLimiter on purpose: opening an invite link must never spend
	// somebody's sign-in budget (see ratelimit.go).
	invitePreviewLimiter *rateLimiter
	// inviteLimiter bounds invitations per INVITING ACCOUNT: creating one
	// mails an address the sender chose, so the endpoint is a mail relay
	// (see ratelimit.go).
	inviteLimiter *rateLimiter
	// visitLimiter bounds site-visit beacons per address, so a script
	// cannot fill the visitor tables; a browser sends one per page load.
	visitLimiter *rateLimiter
	// oauthLimiter bounds client registrations and token requests per
	// address: a client registers once and refreshes once an hour, so the
	// bucket only stops a script from filling the clients table or guessing.
	oauthLimiter *rateLimiter
	// coverGenLimiter bounds cover photo generations per workspace: each
	// one is paid for with the workspace's own provider key, and an agent
	// in a loop must not run up its bill (project_handlers_cover.go).
	coverGenLimiter *rateLimiter
	// mcpRouter is the router the remote MCP endpoint sends each tool's API
	// request through, as the member (mcp_handlers.go); see SetMCPRouter.
	mcpRouter http.Handler
}

// NewHandler creates a new API handler
func NewHandler(deps HandlerDeps) *Handler {
	cookieSameSite := http.SameSiteLaxMode
	secureCookies := deps.SecureCookies
	if deps.CrossSiteCookies {
		cookieSameSite = http.SameSiteNoneMode
		secureCookies = true
	}
	h := &Handler{
		frontendURL:            strings.TrimRight(deps.FrontendURL, "/"),
		secureCookies:          secureCookies,
		cookieSameSite:         cookieSameSite,
		interviewMsgLimiter:    newRateLimiterOr(deps.RateLimits.InterviewMsg, defaultInterviewMsgBurst, defaultInterviewMsgRefill),
		interviewIPLimiter:     newRateLimiterOr(deps.RateLimits.InterviewIP, defaultInterviewIPBurst, defaultInterviewIPRefill),
		interviewStreamLimiter: newRateLimiterOr(deps.RateLimits.InterviewStream, defaultInterviewStreamBurst, defaultInterviewStreamRefill),
		authIPLimiter:          newRateLimiterOr(deps.RateLimits.AuthIP, defaultAuthIPBurst, defaultAuthIPRefill),
		authAccountLimiter:     newRateLimiterOr(deps.RateLimits.AuthAccount, defaultAuthAccountBurst, defaultAuthAccountRefill),
		registerIPLimiter:      newRateLimiterOr(deps.RateLimits.RegisterIP, defaultRegisterIPBurst, defaultRegisterIPRefill),
		ssoIPLimiter:           newRateLimiterOr(deps.RateLimits.SSOIP, defaultSSOIPBurst, defaultSSOIPRefill),
		verifyResendLimiter:    newRateLimiterOr(deps.RateLimits.VerifyResend, defaultVerifyResendBurst, defaultVerifyResendRefill),
		passwordResetLimiter:   newRateLimiterOr(deps.RateLimits.PasswordReset, defaultPasswordResetBurst, defaultPasswordResetRefill),
		invitePreviewLimiter:   newRateLimiterOr(deps.RateLimits.InvitePreview, defaultInvitePreviewBurst, defaultInvitePreviewRefill),
		inviteLimiter:          newRateLimiterOr(deps.RateLimits.Invite, defaultInviteBurst, defaultInviteRefill),
		visitLimiter:           newRateLimiter(defaultVisitBurst, defaultVisitRefill),
		oauthLimiter:           newRateLimiter(defaultOAuthBurst, defaultOAuthRefill),
		coverGenLimiter:        newRateLimiter(defaultCoverGenBurst, defaultCoverGenRefill),
	}
	h.HandlerDeps = deps
	for _, m := range h.Modules {
		if aware, ok := m.(ext.HostAware); ok {
			aware.SetHost(moduleHost{h})
		}
	}
	readRequestSettingsAtBoot()
	return h
}
