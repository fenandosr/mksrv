// SPDX-License-Identifier: Apache-2.0

// Package model defines the public workspace and stack data contracts.
package model

import (
	"encoding/json"
	"strings"
)

// Deployment is the decoded deployment.yaml document.
type Deployment struct {
	Version   int              `json:"version"`
	Engine    string           `json:"engine"`
	Env       string           `json:"env"`
	Timezone  string           `json:"timezone,omitempty"`
	MgmtCIDR  string           `json:"mgmt_cidr"`
	AWS       AWSConfig        `json:"aws"`
	Backend   BackendConfig    `json:"backend"`
	DNS       DNSConfig        `json:"dns"`
	Identity  IdentityConfig   `json:"identity"`
	Mail      *MailConfig      `json:"mail,omitempty"`
	Hosts     map[string]Host  `json:"hosts"`
	Retention *RetentionConfig `json:"retention,omitempty"`
	Telemetry TelemetryConfig  `json:"telemetry,omitempty"`
}

// RetentionConfig sets how long metrics/logs are kept and the assumed daily
// growth used to size their volumes.
type RetentionConfig struct {
	MetricsDays     int     `json:"metrics_days,omitempty"`
	LogsDays        int     `json:"logs_days,omitempty"`
	MetricsGBPerDay float64 `json:"metrics_gb_per_day,omitempty"`
	LogsGBPerDay    float64 `json:"logs_gb_per_day,omitempty"`
}

// Resolved returns a copy with defaults applied. Safe to call on a nil receiver.
func (r *RetentionConfig) Resolved() RetentionConfig {
	out := RetentionConfig{MetricsDays: 15, LogsDays: 14, MetricsGBPerDay: 0.3, LogsGBPerDay: 2}
	if r == nil {
		return out
	}
	if r.MetricsDays > 0 {
		out.MetricsDays = r.MetricsDays
	}
	if r.LogsDays > 0 {
		out.LogsDays = r.LogsDays
	}
	if r.MetricsGBPerDay > 0 {
		out.MetricsGBPerDay = r.MetricsGBPerDay
	}
	if r.LogsGBPerDay > 0 {
		out.LogsGBPerDay = r.LogsGBPerDay
	}
	return out
}

// LogsHours is LogsDays in hours, for the Loki config template.
func (r RetentionConfig) LogsHours() int { return r.LogsDays * 24 }

type AWSConfig struct {
	Region  string `json:"region"`
	Profile string `json:"profile,omitempty"`
}

type BackendConfig struct {
	Type          string `json:"type"`
	Bucket        string `json:"bucket"`
	Key           string `json:"key,omitempty"`
	DynamoDBTable string `json:"dynamodb_table"`
	Region        string `json:"region,omitempty"`
}

type DNSConfig struct {
	Provider   string            `json:"provider"`
	RootDomain string            `json:"root_domain"`
	Route53    *Route53Config    `json:"route53,omitempty"`
	Cloudflare *CloudflareConfig `json:"cloudflare,omitempty"`
	RFC2136    *RFC2136Config    `json:"rfc2136,omitempty"`
}

type Route53Config struct {
	ZoneID   string `json:"zone_id,omitempty"`
	ZoneName string `json:"zone_name,omitempty"`
}

type CloudflareConfig struct {
	ZoneID      string `json:"zone_id"`
	APITokenRef string `json:"api_token_ref"`
}

type RFC2136Config struct {
	Server string `json:"server"`
	KeyRef string `json:"key_ref"`
}

type IdentityConfig struct {
	KeycloakDomain  string `json:"keycloak_domain"`
	HeadscaleDomain string `json:"headscale_domain"`
	ACMEEmail       string `json:"acme_email"`
}

type MailConfig struct {
	Inbound bool `json:"inbound,omitempty"`
	// OutboundSMTP provisions an SES sending identity for the operator root
	// domain plus a scoped SMTP credential, and configures every tenant
	// realm's Keycloak SMTP settings from it (password reset / email
	// verification). Never touches a tenant's own domain (M25).
	OutboundSMTP bool `json:"outbound_smtp,omitempty"`
	// RelayOutbound relays the shared mail stack's (ADR 0032) outbound mail
	// through SES instead of direct-to-recipient-MX delivery, reusing the
	// same operator SES SMTP credential OutboundSMTP provisions (requires
	// it to also be true). AWS throttles/blocks outbound port 25 on EC2 by
	// default (an account-level anti-spam measure, lifted only via an AWS
	// Support request) — confirmed live: a hosted tenant could receive mail
	// fine but every outbound delivery attempt timed out silently. Relaying
	// through SES (port 587, unaffected) also means the shared mailserver's
	// own IP reputation is never at stake — SES absorbs bounce/complaint
	// handling and a compromised mailbox can't poison delivery for every
	// other hosted tenant.
	RelayOutbound bool `json:"relay_outbound,omitempty"`
}

type Host struct {
	Provider          string          `json:"provider"`
	InstanceType      string          `json:"instance_type,omitempty"`
	RootGB            int             `json:"root_gb,omitempty"`
	DataGB            int             `json:"data_gb,omitempty"`
	Address           string          `json:"address,omitempty"`
	SSHUser           string          `json:"ssh_user,omitempty"`
	SSHPort           int             `json:"ssh_port,omitempty"`
	AdvertiseExitNode bool            `json:"advertise_exitnode,omitempty"`
	Stacks            []string        `json:"stacks"`
	ExtraPorts        []HostExtraPort `json:"extra_ports,omitempty"`
}

// HostExtraPort is an ad-hoc public ingress rule for a host, for services
// mksrv's stack catalog doesn't itself provision (e.g. a legacy service being
// migrated onto the edge). See ADR-less follow-up to ADR 0027/0032.
type HostExtraPort struct {
	Port        int    `json:"port"`
	Protocol    string `json:"protocol"`
	Description string `json:"description,omitempty"`
}

type TelemetryConfig struct {
	Enabled bool `json:"enabled"`
}

// Tenant is a tenants/<id>.yaml document.
type Tenant struct {
	Version     int                 `json:"version"`
	ID          string              `json:"id"`
	DisplayName string              `json:"display_name"`
	BaseDomain  string              `json:"base_domain"`
	DNSOverride *DNSOverride        `json:"dns_override,omitempty"`
	Keycloak    TenantKeycloak      `json:"keycloak,omitempty"`
	Mail        *TenantMail         `json:"mail,omitempty"`
	Database    *TenantDatabase     `json:"database,omitempty"`
	Stacks      []string            `json:"stacks"`
	Forwards    []TenantForward     `json:"forwards,omitempty"`
	DNS         []TenantDNSRecord   `json:"dns,omitempty"`
	MeshRoutes  []string            `json:"mesh_routes,omitempty"`
	Web         []TenantWebEndpoint `json:"web,omitempty"`
	Storage     *TenantStorage      `json:"storage,omitempty"`
	DeviceLimit int                 `json:"device_limit,omitempty"`
	Branding    Branding            `json:"branding,omitempty"`
	// LocalHosts is infrastructure the tenant owns and runs directly — a
	// third host category alongside cloud-provisioned and SSH-reachable
	// `existing` hosts (ADR 0034). mksrv renders and manages its stacks but
	// never provisions or SSHes to it: `mksrv deploy <name>` executes
	// in-process on whatever machine the CLI runs on, guarded against
	// running on the wrong machine.
	LocalHosts map[string]TenantLocalHost `json:"local_hosts,omitempty"`
}

// TenantLocalHost is one machine the tenant owns and runs mksrv-managed
// stacks on directly (ADR 0034) — no SSH, no cloud provisioning, no
// bootstrap. Keyed by a name that must equal the machine's own hostname
// (the safety guard `mksrv deploy`/`mksrv mesh` check against) and be
// globally unique across every tenant's local_hosts.
type TenantLocalHost struct {
	Description string                 `json:"description,omitempty"`
	Stacks      []string               `json:"stacks"`
	Meshnode    *LocalMeshnodeParams   `json:"meshnode,omitempty"`
	Gitea       *LocalGiteaParams      `json:"gitea,omitempty"`
	Codeserver  *LocalCodeserverParams `json:"codeserver,omitempty"`
	Vikunja     *LocalVikunjaParams    `json:"vikunja,omitempty"`
}

// LocalMeshnodeParams configures the `meshnode` stack's instances (ADR 0034)
// — one Tailscale node per declared instance, joined via `mksrv mesh`.
type LocalMeshnodeParams struct {
	Instances []MeshnodeInstance `json:"instances"`
}

// MeshnodeInstance is one named mesh node; its Name is both the
// `instance_key` value and the Quadlet unit suffix (mesh-<name>.service).
type MeshnodeInstance struct {
	Name string `json:"name"`
}

// LocalGiteaParams configures the `gitea` stack — Mesh names the
// meshnode instance it shares a network namespace with
// (Network=container:mesh-<mesh>).
type LocalGiteaParams struct {
	Mesh string `json:"mesh"`
}

// LocalCodeserverParams configures the `codeserver` stack — same Mesh
// convention as LocalGiteaParams.
type LocalCodeserverParams struct {
	Mesh string `json:"mesh"`
}

// LocalVikunjaParams configures the `vikunja` stack — same Mesh convention
// as LocalGiteaParams.
type LocalVikunjaParams struct {
	Mesh string `json:"mesh"`
}

// TenantWebEndpoint is a public HTTPS hostname in the tenant's own apex that the
// edge terminates TLS for and reverse-proxies to a tenant node over the mesh
// (ADR 0028). Provider "edge" (the default) uses the edge Caddy; "cdn" fronts it
// with CloudFront + WAF.
// TenantWebEndpoint fields below are intentionally NOT `omitempty` (beyond the
// two required ones). `var.tenants` in Terraform is `map(any)`: HCL unifies
// every element of a map(any)/list(any) into one common type, which requires
// identical key sets across every web/forward entry of every tenant — a
// present-but-empty key unifies fine, a missing key does not
// ("all map elements must have the same type"). Materialize() relies on this.
type TenantWebEndpoint struct {
	Hostname string `json:"hostname"` // FQDN under base_domain
	Target   string `json:"target"`   // host:port — a MagicDNS name or private IP the edge routes to
	Provider string `json:"provider"` // "edge" (default)
	CDN      bool   `json:"cdn"`
	// SSO gates the hostname behind a Keycloak session at the edge (ADR 0030):
	// an oauth2-proxy for the tenant realm sits in front, and the origin sees
	// X-Auth-Request-User / -Email / -Groups.
	SSO bool `json:"sso"`
	// SSOGroups, when set, restricts the gate to members of these realm groups.
	SSOGroups []string `json:"sso_groups"`
	// SSOBypassPaths exempts matching Caddy path patterns (e.g. "/api/*") from
	// the oauth2-proxy gate — for an app's own token-authenticated API, which
	// enforces its own auth per-request and doesn't understand oauth2-proxy's
	// browser session cookie. Without this, an external client presenting a
	// valid app-issued API token still gets bounced to the Keycloak login
	// redirect before ever reaching the app. Confirmed live: an unofficial iOS
	// client for a tenant's self-hosted app couldn't authenticate with its own
	// API token — oauth2-proxy intercepted the request first (a plain 302 to
	// /oauth2/start, never forwarded). Safe to bypass: the origin app's own API
	// still requires its own valid credential: bypassing this gate widens
	// *unauthenticated* reach only to whatever that API itself already exposes
	// without a token.
	SSOBypassPaths []string `json:"sso_bypass_paths"`
	// NoLogPaths exempts matching Caddy path patterns from the edge's access
	// log entirely (`log_skip`) — for a hostname whose URL embeds a
	// per-recipient secret (a personal survey link, a signed one-time
	// download), where even the request path must never be written anywhere,
	// not just its body. Unrelated to auth: the request is still proxied and
	// served normally, only never logged. Evaluated before Caddy's handle
	// dispatch, so it applies the same whether or not the hostname also has
	// `sso: true`.
	NoLogPaths []string `json:"no_log_paths"`
	// DenyPaths makes the edge answer 404 for matching Caddy path patterns
	// without ever reaching the origin — for a path an app's own backend
	// serves on the same host:port as this hostname but that must never be
	// internet-reachable (an admin panel, an OpenAPI schema, raw media
	// files). 404 rather than 403: it doesn't confirm the path exists.
	// Evaluated before the reverse_proxy/oauth2-proxy dispatch, same
	// ordering principle as NoLogPaths.
	DenyPaths []string `json:"deny_paths"`
	// HSTSMaxAge, when non-zero, adds Strict-Transport-Security: max-age=N
	// to every response on this hostname. Zero omits the header entirely
	// (today's default) rather than sending max-age=0, which would actively
	// tell browsers to forget any HSTS policy already cached for it.
	HSTSMaxAge int `json:"hsts_max_age"`
	// MaxBodySize caps request body size at the edge (Caddy's native
	// request_body max_size, no plugin) — e.g. "10MB". Empty omits the
	// directive (today's default, unbounded).
	MaxBodySize string `json:"max_body_size"`
}

// WebSSO reports whether any web endpoint gates on Keycloak (ADR 0030).
func (t Tenant) WebSSO() bool {
	for _, w := range t.Web {
		if w.SSO {
			return true
		}
	}
	return false
}

// TenantDatabase is the optional `database:` block: per-tenant knobs for the
// `database` stack (ADR 0029).
type TenantDatabase struct {
	// PostgREST — deploy the auto-generated REST API for this tenant. Nil or
	// true means deploy; false means no container, no public *.rest FQDN.
	// ADR 0039: also accepts an object (see PostgRESTConfig).
	PostgREST *PostgRESTConfig `json:"postgrest,omitempty"`
	// Roles are tenant-declared NOLOGIN privilege buckets (ADR 0039 §3), keyed
	// by role name. Each may carry a `when` group list used by the generated
	// pre-request function (§2).
	Roles map[string]DBRole `json:"roles,omitempty"`
	// RBAC tunes the generated pre-request mapping (ADR 0039 §2).
	RBAC *DBRBAC `json:"rbac,omitempty"`
	// RolePrefix names the tenant's role namespace: every declared role must
	// start with "<prefix>_". Default: the tenant id (ADR 0039 §3).
	RolePrefix string `json:"role_prefix,omitempty"`
	// ServiceRoles are LOGIN roles (e.g. a worker needing LISTEN/NOTIFY over a
	// direct connection); passwords are generated and kept in SSM.
	ServiceRoles map[string]DBServiceRole `json:"service_roles,omitempty"`
	// DefaultPrivileges: "mksrv" (default, ADR 0026/0029 behaviour: mksrv_app
	// gets SELECT on the tenant schema) or "none" (deny-by-default; the app's
	// migrations grant everything).
	DefaultPrivileges string `json:"default_privileges,omitempty"`
	// Schema is the tenant's application schema (and, when PostgREST runs, the
	// only schema it exposes). Default "app".
	Schema string `json:"schema,omitempty"`
	// Schemas are extra, NOT exposed schemas created in db_<id> and owned by
	// mksrv_owner (the migration identity cannot CREATE SCHEMA itself): for
	// example `private` or `legacy`. They get no USAGE for mksrv_app / anon / web;
	// the app's migrations grant what its roles need. Schemas PostgREST exposes
	// belong in postgrest.schemas instead.
	Schemas []string `json:"schemas,omitempty"`
	// Extensions are CREATE EXTENSION IF NOT EXISTS'd in db_<id>. Allow-listed
	// in semantic validation.
	Extensions []string `json:"extensions,omitempty"`
	// ConnectionLimit caps concurrent connections for <id>_login. 0 = unlimited.
	ConnectionLimit int `json:"connection_limit,omitempty"`
	// PublicSchemaCreate grants CREATE on db_<id>'s own `public` schema to
	// mksrv_owner (the shared bucket role every <id>_login session runs as —
	// see tenantDatabaseSQL). ADR 0026 deliberately leaves `public` closed by
	// default: a well-behaved app respects search_path and only ever needs
	// CREATE on the tenant's own Schema (above). Some apps don't — confirmed
	// live with Vikunja, whose migration engine (xorm) hardcodes
	// "public"."migration" regardless of search_path — and fail their first
	// migration with "permission denied for schema public" until this is on.
	// Safe to enable per-tenant: db_<id> is that tenant's own database, never
	// shared with another tenant's db_<other>, so this never crosses the
	// isolation boundary between tenants — only within this one's own DB.
	PublicSchemaCreate bool `json:"public_schema_create,omitempty"`
}

// PostgRESTConfig is `database.postgrest`: a boolean (the ADR 0029 form) or an
// object (ADR 0039 §1). Every field is optional; unset means today's behaviour.
type PostgRESTConfig struct {
	Enabled *bool `json:"enabled,omitempty"`
	// Schemas are exposed via PGRST_DB_SCHEMAS; the first is the default
	// profile. Default: [database.schema].
	Schemas []string `json:"schemas,omitempty"`
	// PreRequestHook is a `schema.function` PERFORMed after SET LOCAL ROLE.
	PreRequestHook string `json:"pre_request_hook,omitempty"`
	// JWTAudience -> PGRST_JWT_AUD.
	JWTAudience string `json:"jwt_audience,omitempty"`
	// CORSOrigins -> PGRST_SERVER_CORS_ALLOWED_ORIGINS.
	CORSOrigins []string `json:"cors_origins,omitempty"`
	// MaxRows -> PGRST_DB_MAX_ROWS.
	MaxRows int `json:"max_rows,omitempty"`
	// OpenAPIMode -> PGRST_OPENAPI_MODE (follow-privileges | ignore-privileges |
	// disabled). Unset keeps PostgREST's default, which serves the schema and
	// the server version to anonymous callers; clinical tenants set `disabled`.
	OpenAPIMode string `json:"openapi_mode,omitempty"`
	// AppSettings are non-secret key/value pairs published as
	// PGRST_APP_SETTINGS_<KEY> and readable in SQL as
	// current_setting('app.settings.<key>', true). `oidc_issuer` defaults to the
	// tenant realm's issuer; declaring it here overrides that default.
	AppSettings map[string]string `json:"app_settings,omitempty"`
	// PublishAuthenticator mirrors the PostgREST authenticator's credential
	// (<id>_auth) to kv/tenants/<id>/database-<id>_auth. Opt-in and off by
	// default: that role is LOGIN NOINHERIT and the only one granted membership
	// in every NOLOGIN role of the tenant (admin included), so whoever holds it
	// can SET ROLE to any of them. Only for a tenant service that must act as
	// PostgREST does (connect, then SET ROLE per request).
	PublishAuthenticator bool `json:"publish_authenticator,omitempty"`
}

// PublishesAuthenticator reports whether the tenant opted in to publishing its
// PostgREST authenticator credential to OpenBao. Requires PostgREST enabled:
// without it the <id>_auth role does not exist.
func (t Tenant) PublishesAuthenticator() bool {
	return t.PostgRESTEnabled() && t.PostgRESTSettings().PublishAuthenticator
}

// UnmarshalJSON accepts `true`/`false` or an object.
func (p *PostgRESTConfig) UnmarshalJSON(b []byte) error {
	var enabled bool
	if err := json.Unmarshal(b, &enabled); err == nil {
		*p = PostgRESTConfig{Enabled: &enabled}
		return nil
	}
	type plain PostgRESTConfig
	var v plain
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*p = PostgRESTConfig(v)
	return nil
}

// DBRole is one tenant-declared role (ADR 0039 §3).
type DBRole struct {
	MemberOf []string `json:"member_of,omitempty"`
	// When lists Keycloak groups that must ALL be present for the generated
	// pre-request to select this role (ADR 0039 §2).
	When []string `json:"when,omitempty"`
}

// DBServiceRole is a tenant-declared LOGIN role.
type DBServiceRole struct {
	MemberOf        []string `json:"member_of,omitempty"`
	ConnectionLimit int      `json:"connection_limit,omitempty"`
}

// DBRolePrefix returns the tenant's role namespace prefix (default: the id).
func (t Tenant) DBRolePrefix() string {
	if t.Database != nil && t.Database.RolePrefix != "" {
		return t.Database.RolePrefix
	}
	return t.ID
}

// DBServiceRoles returns the tenant's declared LOGIN roles.
func (t Tenant) DBServiceRoles() map[string]DBServiceRole {
	if t.Database == nil {
		return nil
	}
	return t.Database.ServiceRoles
}

// DBRBAC tunes the generated pre-request function.
type DBRBAC struct {
	// Unmapped: "deny" (default once any role declares `when`) or "anon".
	Unmapped string `json:"unmapped,omitempty"`
}

// PostgRESTSchemas returns the schemas PostgREST exposes (default: DBSchema).
func (t Tenant) PostgRESTSchemas() []string {
	if t.Database != nil && t.Database.PostgREST != nil && len(t.Database.PostgREST.Schemas) > 0 {
		return t.Database.PostgREST.Schemas
	}
	return []string{t.DBSchema()}
}

// PostgRESTSettings returns the object-form settings (zero value otherwise).
func (t Tenant) PostgRESTSettings() PostgRESTConfig {
	if t.Database != nil && t.Database.PostgREST != nil {
		return *t.Database.PostgREST
	}
	return PostgRESTConfig{}
}

// DBSchema returns the tenant's application schema — "app" unless overridden.
func (t Tenant) DBSchema() string {
	if t.Database != nil && t.Database.Schema != "" {
		return t.Database.Schema
	}
	return "app"
}

// PostgRESTEnabled reports whether PostgREST is deployed for this tenant. It is
// opt-in: `database.postgrest: true` or an object (unless `enabled: false`).
// Tenants without it get no container, no <id>_auth role and no DNS record.
func (t Tenant) PostgRESTEnabled() bool {
	d := t.Database
	return d != nil && d.PostgREST != nil && (d.PostgREST.Enabled == nil || *d.PostgREST.Enabled)
}

// DBExtensions returns the Postgres extensions to install in db_<id>.
func (t Tenant) DBExtensions() []string {
	if t.Database == nil {
		return nil
	}
	return t.Database.Extensions
}

// DBConnectionLimit returns the <id>_login connection cap (0 = unlimited).
func (t Tenant) DBConnectionLimit() int {
	if t.Database == nil {
		return 0
	}
	return t.Database.ConnectionLimit
}

// TenantForward is one Cloud-IT VPN forward a tenant exposes to its members. It
// is translated to configd.Forward and appended to the broker roster.
//
// Fields below the required four are intentionally NOT `omitempty` — see the
// comment on TenantWebEndpoint: `var.tenants` is Terraform's `map(any)`, which
// requires every forward (and every web endpoint) across every tenant to carry
// the same key set, or `terraform plan` fails with "all map elements must have
// the same type".
type TenantForward struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Type     string `json:"type"`   // http | tcp | ssh
	Target   string `json:"target"` // host:port, a MagicDNS name of a tenant mesh node
	Open     string `json:"open"`   // browser | none | ssh-terminal | copy
	Path     string `json:"path"`
	SSHAlias string `json:"ssh_alias"`
	// SSHUser is the login name Cloud-IT VPN writes as `User` in the member's ssh
	// config block for this forward (ssh forwards only; optional).
	SSHUser string `json:"ssh_user"`
	// SSHHostKeys pins the server's public host keys ("<type> <base64>") in the
	// signed clientconfig; the client then trusts only these (ssh forwards only).
	SSHHostKeys []string `json:"ssh_host_keys"`
	// ListenPort pins the local loopback port Cloud-IT VPN listens on for this
	// forward (portStrategy "fixed"). Zero keeps today's default: the app
	// picks a free port itself (portStrategy "auto") — needed whenever a
	// member hardcodes the port in their own ~/.ssh/config Host block instead
	// of relying on the app to rewrite it on every reconnect.
	ListenPort int `json:"listen_port"`
}

// TenantStorage declares the tenant's object storage and the OpenBao AppRoles
// that read its credentials (ADR 0041). Not to be confused with a stack
// descriptor's `storage:` (dedicated EBS volumes, ADR 0014).
type TenantStorage struct {
	// S3 is one AWS S3 bucket in the deployment's account and region, plus the
	// dedicated IAM user (and its access key) that reads and writes it.
	S3 *TenantS3Bucket `json:"s3,omitempty"`
	// AppRoles are extra, narrow OpenBao AppRoles (`svc-<id>-<name>`) for a
	// tenant-owned service that must read some of the tenant's KV secrets
	// (the S3 credential, typically) without the broader `-dev` policy.
	AppRoles []TenantAppRole `json:"approles,omitempty"`
}

// TenantS3Bucket is the declarative shape of a tenant's S3 bucket. Everything
// not listed is fixed: Block Public Access on, BucketOwnerEnforced, SSE-S3, no
// versioning, a deny-without-TLS bucket policy, and a lifecycle with only the
// abort-incomplete-multipart rule (never transitions or expirations).
type TenantS3Bucket struct {
	Bucket string `json:"bucket"`
	// CORSOrigins are the browser origins allowed to PUT/GET/HEAD directly
	// against the bucket (presigned multipart uploads). Empty = no CORS.
	CORSOrigins []string `json:"cors_origins,omitempty"`
	// AbortMultipartDays is the DaysAfterInitiation of the multipart-abort
	// lifecycle rule. Zero means the default (3).
	AbortMultipartDays int `json:"abort_multipart_days,omitempty"`
}

// DefaultAbortMultipartDays is TenantS3Bucket.AbortMultipartDays when unset.
const DefaultAbortMultipartDays = 3

func (b TenantS3Bucket) AbortDays() int {
	if b.AbortMultipartDays > 0 {
		return b.AbortMultipartDays
	}
	return DefaultAbortMultipartDays
}

// TenantAppRole is one extra AppRole, `svc-<tenant>-<name>`, read-only over
// the listed paths of the tenant's own KV subtree and bound to CIDRs.
type TenantAppRole struct {
	Name string `json:"name"`
	// CIDRs bind both the SecretID and the tokens it mints (required: a worker
	// outside the tailnet node it was issued for cannot use a leaked SecretID).
	CIDRs []string `json:"cidrs"`
	// KVRead lists secret names (a trailing `*` allowed) under
	// kv/tenants/<id>/ the role may read. Names are [a-z0-9_-] (underscore
	// because a database service role's secret is `database-<role>`, e.g.
	// `database-hgstg_airflow`). Empty means ["storage-*"]; an explicit list
	// replaces that default, so include "storage-*" to keep it.
	KVRead []string `json:"kv_read,omitempty"`
	// SecretIDTTLDays is the default lifetime of a SecretID minted for this
	// role. Zero means the default (90).
	SecretIDTTLDays int `json:"secret_id_ttl_days,omitempty"`
}

// DefaultAppRoleSecretIDTTLDays aligns SecretID rotation with the 90-day
// rotation of the S3 access key.
const DefaultAppRoleSecretIDTTLDays = 90

func (r TenantAppRole) KVReadPaths() []string {
	if len(r.KVRead) > 0 {
		return r.KVRead
	}
	return []string{"storage-*"}
}

func (r TenantAppRole) SecretIDTTL() int {
	if r.SecretIDTTLDays > 0 {
		return r.SecretIDTTLDays
	}
	return DefaultAppRoleSecretIDTTLDays
}

// AppRoleName is the OpenBao role (and policy) name for this tenant's role.
// svc-<id>-<name>, so it shares the `svc-` prefix with the Transit-only tier.
func (r TenantAppRole) AppRoleName(tenantID string) string {
	return "svc-" + tenantID + "-" + r.Name
}

// TenantDNSRecord is one record mksrv writes into the tenant's own hosted zone
// (dns_override.zone_id), never the operator zone.
type TenantDNSRecord struct {
	Name  string `json:"name"` // label/subdomain under base_domain, or "@" for the apex
	Type  string `json:"type"` // A | AAAA | CNAME
	Value string `json:"value"`
	TTL   int    `json:"ttl,omitempty"`
}

// TenantMail declares the mail identities and policy for a tenant (ADR 0032).
// A tenant with this block gets mailboxes on the fleet's shared mail server:
// MX/SPF/DMARC are computed and written from this block directly; DKIM is
// generated on the mail server and published once known.
type TenantMail struct {
	Domains  []string `json:"domains,omitempty"`
	Inbound  bool     `json:"inbound,omitempty"`
	DMARCRUA string   `json:"dmarc_rua,omitempty"`
	// Hosted opts this tenant into the shared `mail` stack (ADR 0032): only
	// once true does `mksrv apply --infra-only` write MX/SPF/DMARC and
	// `mksrv tenant apply` provision mailboxes/DKIM. `domains`/`dmarc_rua`
	// alone (hosted unset) is just documentation — e.g. a tenant recording
	// its SPF/DMARC intent ahead of actually migrating. `mail` is a shared,
	// non-per_tenant stack, so unlike `database` this can't be expressed by
	// listing "mail" in the tenant's own `stacks:` (schema rejects that).
	Hosted bool `json:"hosted,omitempty"`
	// SPFIncludes are extra `include:` mechanisms folded into the computed
	// SPF record, before `mx` — for senders other than the shared mail
	// server that are already authorized to send as this domain (e.g.
	// `amazonses.com`, for a pre-existing SES sending identity).
	SPFIncludes []string `json:"spf_includes,omitempty"`
	// DMARCPolicy is the computed record's `p=` tag. Default "quarantine".
	DMARCPolicy string `json:"dmarc_policy,omitempty"`
	// DMARCStrict adds `adkim=s; aspf=s` (strict DKIM/SPF alignment).
	DMARCStrict bool `json:"dmarc_strict,omitempty"`
	// BrandedHostname opts this tenant out of ADR 0032's shared client
	// hostname (mail.<root_domain>, the default: every hosted tenant points
	// its mail client at the same server hostname, like any multi-domain
	// mail provider). When true, mksrv additionally publishes
	// mail.<domain> (one of Domains) in the tenant's own zone, pointing at
	// the same shared server, and folds it into the shared mail server's
	// TLS cert as an extra SAN — so this tenant's users can configure
	// mail.<their-own-domain> in Outlook/Thunderbird/etc. instead of the
	// operator's hostname. Opt-in: per-tenant, since it grows the shared
	// cert's SAN list and adds a DNS record per opted-in tenant.
	BrandedHostname bool `json:"branded_hostname,omitempty"`
	// MTASTS publishes an MTA-STS policy (RFC 8461) for this tenant's
	// domain: a DNS A record for mta-sts.<domain> pointing at the edge, and
	// the edge's Caddy serving https://mta-sts.<domain>/.well-known/mta-sts.txt
	// declaring `mx: <the shared mail server's hostname>`. Sending MTAs that
	// support MTA-STS then refuse to deliver over a downgraded/unencrypted
	// connection or to an MX outside this list. Always published in `testing`
	// mode, never `enforce` — mksrv has no way to know a prior policy's mode
	// (a tenant migrating in may have had one already, on infrastructure
	// mksrv never saw) or to monitor delivery before flipping to enforce
	// would actually start refusing mail; start conservative, upgrade later
	// once confirmed via TLS-RPT/logs (not implemented yet).
	MTASTS bool `json:"mta_sts,omitempty"`
	// Mailboxes are add/remove-only; mksrv generates each password.
	Mailboxes []TenantMailbox `json:"mailboxes,omitempty"`
	// Aliases make an address deliver into one or more of this tenant's own
	// mailboxes, without an inbox of its own (ADR 0032 addendum). mksrv owns
	// the shared server's postfix-virtual.cf.
	Aliases []TenantMailAlias `json:"aliases,omitempty"`
}

// TenantMailAlias is one alias: mail sent to Address is delivered to every
// address in To. Both must be addresses of the tenant: Address on one of its
// mail.domains, each To one of its own mailboxes (external forwarding is
// deliberately not supported yet).
type TenantMailAlias struct {
	Address string   `json:"address"`
	To      []string `json:"to"`
}

// TenantMailbox is one mailbox `mksrv tenant apply` provisions on the shared
// mail server. Address must be under one of the tenant's Mail.Domains.
type TenantMailbox struct {
	Address string `json:"address"`
	Name    string `json:"name,omitempty"`
}

// MailLocalPart returns the part of the mailbox address before '@', used to
// build SSM/OpenBao paths and postfix-accounts.cf entries.
func (m TenantMailbox) MailLocalPart() string {
	if i := strings.IndexByte(m.Address, '@'); i > 0 {
		return m.Address[:i]
	}
	return m.Address
}

type DNSOverride struct {
	Provider string `json:"provider"`
	ZoneID   string `json:"zone_id,omitempty"`
	Server   string `json:"server,omitempty"`
	// CreateZone makes mksrv create (and own) the Route 53 hosted zone for the
	// tenant's base_domain, instead of requiring a pre-existing zone_id
	// (ADR 0043). Mutually exclusive with ZoneID; route53 only.
	CreateZone bool `json:"create_zone,omitempty"`
}

// HasZone reports whether mksrv has a Route 53 zone to write into for this
// override: a declared zone_id, or one it creates itself. The zone id of a
// created zone is only known after the infra apply (infra.Outputs.TenantZones).
func (d *DNSOverride) HasZone() bool {
	return d != nil && d.Provider == "route53" && (strings.TrimSpace(d.ZoneID) != "" || d.CreateZone)
}

// BaseTenantGroups is the per-tenant RBAC group set every realm gets (ADR 0016).
// admin manages the team and owns the tenant boundary; dev builds inside it;
// apps is app SSO; vpn is a standalone mesh-device capability.
var BaseTenantGroups = []string{"admin", "dev", "apps", "vpn"}

type TenantKeycloak struct {
	Realm string `json:"realm,omitempty"`
	// Groups are additional realm groups, additive to BaseTenantGroups (ADR 0039 §5).
	Groups []string `json:"groups,omitempty"`
	// Settings is an allow-listed subset of realm settings.
	Settings *KeycloakSettings `json:"settings,omitempty"`
	// Clients are tenant-declared OIDC clients, reconciled to desired state.
	Clients []KeycloakClient `json:"clients,omitempty"`
	// AllowLocalhost permits http://localhost redirect URIs on declared clients.
	// Only for a non-production tenant (ADR 0039 §5).
	AllowLocalhost bool `json:"allow_localhost,omitempty"`
}

// KeycloakSettings is the allow-list of realm settings a tenant may declare.
type KeycloakSettings struct {
	AccessTokenLifespan  int   `json:"access_token_lifespan,omitempty"` // seconds
	RefreshTokenRotation *bool `json:"refresh_token_rotation,omitempty"`
	SSOSessionIdle       int   `json:"sso_session_idle,omitempty"` // seconds
}

// KeycloakClient is one tenant-declared OIDC client (ADR 0039 §5).
type KeycloakClient struct {
	ID                     string   `json:"id"`
	Public                 bool     `json:"public"`
	RedirectURIs           []string `json:"redirect_uris"`
	PostLogoutRedirectURIs []string `json:"post_logout_redirect_uris,omitempty"`
	PKCE                   string   `json:"pkce,omitempty"`
	DirectGrants           bool     `json:"direct_grants,omitempty"`
	Audience               []string `json:"audience,omitempty"`
	Claims                 struct {
		Groups        bool `json:"groups,omitempty"`
		PostgRESTRole bool `json:"postgrest_role,omitempty"`
	} `json:"claims,omitempty"`
}

// KeycloakGroups returns the tenant's full realm group set: base groups plus
// declared ones, de-duplicated, base first.
func (t Tenant) KeycloakGroups() []string {
	out := append([]string(nil), BaseTenantGroups...)
	for _, g := range t.Keycloak.Groups {
		dup := false
		for _, e := range out {
			if e == g {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, g)
		}
	}
	return out
}

type Branding struct {
	Primary     string `json:"primary,omitempty"`
	Secondary   string `json:"secondary,omitempty"`
	LogoDataURI string `json:"logo_data_uri,omitempty"`
}

// UsersFile is a declarative tenant user list.
type UsersFile struct {
	Version int    `json:"version"`
	Tenant  string `json:"tenant"`
	Users   []User `json:"users"`
}

type User struct {
	Email   string   `json:"email"`
	Name    string   `json:"name,omitempty"`
	Groups  []string `json:"groups,omitempty"`
	Enabled *bool    `json:"enabled,omitempty"`
}

// Stack describes a stack catalog entry.
type Stack struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Targets     []string `json:"targets"`
	Kind        string   `json:"kind,omitempty"` // "service" (default) or "cluster"
	PerTenant   bool     `json:"per_tenant"`
	// MultiInstance marks a stack that runs several named instances on the
	// same local host (e.g. `meshnode`, one Tailscale node per tenant
	// use-case) instead of a single shared or per-tenant deployment.
	// InstanceKey names the field (within whichever tenant local_hosts
	// sub-block configures this stack) that carries each instance's unique
	// key — documentation/schema metadata; deployLocalHost (internal/cli)
	// still special-cases "meshnode" rather than dispatching on this
	// generically, since it's the only multi-instance stack today.
	MultiInstance bool   `json:"multi_instance,omitempty"`
	InstanceKey   string `json:"instance_key,omitempty"`
	// LocalHostsOnly marks a stack whose templates read Context.LocalHost
	// (ADR 0034) — it must never be assigned to a deployment.yaml host
	// (where LocalHost is always nil), only reached via a tenant's
	// local_hosts. Checked in semanticChecks alongside the existing
	// target/cloud-or-local check.
	LocalHostsOnly bool           `json:"local_hosts_only,omitempty"`
	DependsOn      []string       `json:"depends_on,omitempty"`
	Apps           []StackApp     `json:"apps"`
	Networks       []string       `json:"networks,omitempty"`
	Secrets        []string       `json:"secrets,omitempty"`
	TailnetPorts   []int          `json:"tailnet_ports,omitempty"`
	Resources      StackResources `json:"resources,omitempty"`
	Storage        []StackVolume  `json:"storage,omitempty"`
	// Priority is how much the stack's own data (what it keeps on the host's shared data volume)
	// matters, for volume snapshots (ADR 0046): critical, standard (the default) or low. A host's
	// data volume takes the highest priority among its stacks.
	Priority  string          `json:"priority,omitempty"`
	Templates []StackTemplate `json:"templates,omitempty"`
	Hooks     StackHooks      `json:"hooks,omitempty"`
	Health    []StackHealth   `json:"health,omitempty"`
}

// StackVolume is a dedicated EBS volume a stack wants, mounted on the host at
// /var/lib/mksrv/vol/<name> (referenced from templates via {{ .Volume "<name>" }}).
type StackVolume struct {
	Name       string `json:"name"`
	GB         int    `json:"gb"`
	IOPS       int    `json:"iops,omitempty"`       // gp3 provisioned; 0 = baseline 3000
	Throughput int    `json:"throughput,omitempty"` // gp3 MB/s; 0 = baseline 125
	GrowsWith  string `json:"grows_with,omitempty"` // data | metrics | logs — retention-driven sizing
	From       string `json:"from,omitempty"`       // legacy named podman volume, for `mksrv host migrate-volume`
	Unit       string `json:"unit,omitempty"`       // systemd unit to stop while migrating
	// Priority of the data on this volume for snapshots (ADR 0046): critical, standard (default) or low.
	Priority string `json:"priority,omitempty"`
}

type StackApp struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

type StackResources struct {
	MinRAMMB int `json:"min_ram_mb,omitempty"`
	DiskGB   int `json:"disk_gb,omitempty"`
}

type StackTemplate struct {
	Src   string `json:"src"`
	Dst   string `json:"dst"`
	Scope string `json:"scope"`
}

type StackHooks struct {
	PostDeploy []StackHook `json:"post_deploy,omitempty"`
}

type StackHook struct {
	Run   string `json:"run"`
	Scope string `json:"scope"`
}

type StackHealth struct {
	App  string `json:"app"`
	Type string `json:"type"`
	Path string `json:"path,omitempty"`
	Port int    `json:"port,omitempty"`
}

// Lock is the workspace mksrv.lock contract.
type Lock struct {
	Engine    string `json:"engine"`
	AppliedAt string `json:"applied_at,omitempty"`
	// PostgRESTPorts pins each tenant's PostgREST host port (ADR 0039 §6) so
	// adding a tenant never moves another tenant's live container.
	PostgRESTPorts map[string]int `json:"postgrest_ports,omitempty"`
	// FilesNextcloudPorts / FilesSambaPorts pin each `files` tenant's Nextcloud
	// and Samba host ports (ADR 0040) for the same reason.
	FilesNextcloudPorts map[string]int `json:"files_nextcloud_ports,omitempty"`
	FilesSambaPorts     map[string]int `json:"files_samba_ports,omitempty"`
}

// Snapshot priorities (ADR 0046). The order is the order of importance.
const (
	PriorityCritical = "critical"
	PriorityStandard = "standard"
	PriorityLow      = "low"
)

// Priorities lists the valid priorities, most important first.
var Priorities = []string{PriorityCritical, PriorityStandard, PriorityLow}

// EffectivePriority is p, or standard when it is empty.
func EffectivePriority(p string) string {
	if p == "" {
		return PriorityStandard
	}
	return p
}

// MaxPriority returns the more important of two priorities (empty counts as standard).
func MaxPriority(a, b string) string {
	rank := func(p string) int {
		for i, v := range Priorities {
			if v == EffectivePriority(p) {
				return i
			}
		}
		return len(Priorities) // unknown: least important
	}
	if rank(b) < rank(a) {
		return EffectivePriority(b)
	}
	return EffectivePriority(a)
}
