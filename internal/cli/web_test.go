// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"strings"
	"testing"

	"github.com/fenandosr/mksrv/internal/model"
)

func TestWebFragment(t *testing.T) {
	t.Parallel()
	w := model.TenantWebEndpoint{Hostname: "files.mcps-epcm.org", Target: "mcps-nextcloud.prod.mksrv:80"}

	if got := webFragmentPath("mcps", w.Hostname); got != "/var/lib/mksrv/caddy.d/25-web-mcps-files-mcps-epcm-org.caddy" {
		t.Fatalf("fragment path = %q", got)
	}
	frag := webFragment(w, 4180)
	for _, want := range []string{
		"files.mcps-epcm.org {",
		"\tlog\n", // confirmed live (2026-11-09): without this, Caddy writes no access log at all for the site
		"reverse_proxy mcps-nextcloud.prod.mksrv:80 {",
		"header_up Host {host}",
		"header_up X-Forwarded-Proto {scheme}",
		"flush_interval -1",
	} {
		if !strings.Contains(frag, want) {
			t.Fatalf("fragment missing %q:\n%s", want, frag)
		}
	}
	if strings.Contains(frag, "forward_auth") || strings.Contains(frag, "oauth2") {
		t.Fatalf("non-SSO fragment should not gate:\n%s", frag)
	}
}

func TestWebFragmentSSO(t *testing.T) {
	t.Parallel()
	w := model.TenantWebEndpoint{Hostname: "jupyter.mcps-epcm.org", Target: "mcps-hpc-01.prod.mksrv:8000", SSO: true}
	frag := webFragment(w, 4182)
	for _, want := range []string{
		"jupyter.mcps-epcm.org {",
		"handle /oauth2/* {",
		"reverse_proxy 127.0.0.1:4182",
		"forward_auth 127.0.0.1:4182 {",
		"uri /oauth2/auth\n",
		"copy_headers X-Auth-Request-User X-Auth-Request-Email X-Auth-Request-Groups",
		"@err status 401 403",
		"redir * /oauth2/start?rd={scheme}://{host}{uri}",
		"reverse_proxy mcps-hpc-01.prod.mksrv:8000 {",
		"flush_interval -1",
	} {
		if !strings.Contains(frag, want) {
			t.Fatalf("SSO fragment missing %q:\n%s", want, frag)
		}
	}

	// sso_groups -> per-hostname allowed_groups query param.
	gated := webFragment(model.TenantWebEndpoint{Hostname: "git.mcps-epcm.org", Target: "n:3000", SSO: true, SSOGroups: []string{"dev", "admin"}}, 4182)
	if !strings.Contains(gated, "uri /oauth2/auth?allowed_groups=dev,admin") {
		t.Fatalf("gated fragment missing allowed_groups:\n%s", gated)
	}

	// No sso_bypass_paths set -> no extra handle blocks, unchanged from before
	// this field existed.
	if strings.Contains(frag, "handle /api") {
		t.Fatalf("fragment without sso_bypass_paths should have no bypass handle:\n%s", frag)
	}
}

// TestWebFragmentSSOBypassPaths guards sso_bypass_paths: oauth2-proxy only
// understands its own browser session cookie, not an app's own
// token-authenticated API — confirmed live, an external client presenting a
// valid Vikunja API token still got bounced to /oauth2/start because the
// gate ran before the request ever reached the app. Each bypass path must
// get its own ungated handle block, and it must come BEFORE the catch-all
// gated handle{} in the rendered Caddyfile — Caddy's handle blocks are
// mutually exclusive per request and match in source order, so a bypass
// block placed after the catch-all would never be reached.
func TestWebFragmentSSOBypassPaths(t *testing.T) {
	t.Parallel()
	w := model.TenantWebEndpoint{
		Hostname:       "tasks.bit-a-bit.org",
		Target:         "100.64.0.14:3456",
		SSO:            true,
		SSOBypassPaths: []string{"/api/*"},
	}
	frag := webFragment(w, 4180)
	if !strings.Contains(frag, "handle /api/* {\n\t\treverse_proxy 100.64.0.14:3456") {
		t.Fatalf("fragment missing an ungated handle for the bypass path:\n%s", frag)
	}
	bypassIdx := strings.Index(frag, "handle /api/*")
	gatedIdx := strings.Index(frag, "handle {\n")
	if bypassIdx < 0 || gatedIdx < 0 || bypassIdx > gatedIdx {
		t.Fatalf("bypass handle must come before the catch-all gated handle:\n%s", frag)
	}
	// The bypass path itself must never go through forward_auth.
	bypassBlock := frag[bypassIdx:gatedIdx]
	if strings.Contains(bypassBlock, "forward_auth") {
		t.Fatalf("bypass path block must not be gated:\n%s", bypassBlock)
	}
}

// TestWebFragmentNoLogPaths guards no_log_paths: a hostname carrying a
// per-recipient secret in the URL (a personal survey link) must never write
// that path to the edge's access log — log_skip has to be emitted before the
// reverse_proxy, unconditionally of SSO.
func TestWebFragmentNoLogPaths(t *testing.T) {
	t.Parallel()
	w := model.TenantWebEndpoint{
		Hostname:   "tiic-pruebas.mcps-epcm.org",
		Target:     "100.64.0.12:8080",
		NoLogPaths: []string{"/p/*"},
	}
	frag := webFragment(w, 4180)
	if !strings.Contains(frag, "@no_log path /p/*\n\tlog_skip @no_log") {
		t.Fatalf("fragment missing log_skip matcher:\n%s", frag)
	}
	if strings.Index(frag, "log_skip") > strings.Index(frag, "reverse_proxy") {
		t.Fatalf("log_skip must precede reverse_proxy:\n%s", frag)
	}
	// log_skip only has something to skip once a bare `log` has actually
	// turned access logging on for this hostname — confirmed live
	// (2026-11-09) that a hostname with no `log` directive at all produces
	// no access log entries, making log_skip alone look like it "worked"
	// for the wrong reason.
	if !strings.Contains(frag, "\tlog\n") {
		t.Fatalf("fragment with no_log_paths must still enable logging via a bare log directive:\n%s", frag)
	}

	// No no_log_paths set -> still gets the bare `log` (logging stays on by
	// default), just no log_skip matcher.
	plain := webFragment(model.TenantWebEndpoint{Hostname: "files.mcps-epcm.org", Target: "n:80"}, 4180)
	if strings.Contains(plain, "log_skip") {
		t.Fatalf("fragment without no_log_paths should have no log_skip:\n%s", plain)
	}
	if !strings.Contains(plain, "\tlog\n") {
		t.Fatalf("fragment without no_log_paths should still enable logging:\n%s", plain)
	}

	// Combines with an SSO gate: log_skip still applies regardless of which
	// handle (gated or oauth2 callback) ends up serving the request.
	gated := webFragment(model.TenantWebEndpoint{
		Hostname:   "tasks.bit-a-bit.org",
		Target:     "100.64.0.14:3456",
		SSO:        true,
		NoLogPaths: []string{"/p/*"},
	}, 4180)
	if !strings.Contains(gated, "@no_log path /p/*\n\tlog_skip @no_log") {
		t.Fatalf("SSO fragment missing log_skip matcher:\n%s", gated)
	}
	if strings.Index(gated, "log_skip") > strings.Index(gated, "handle /oauth2/*") {
		t.Fatalf("log_skip must precede the SSO handle blocks:\n%s", gated)
	}
}

// TestWebFragmentDenyHSTSBodySize guards deny_paths/hsts_max_age/max_body_size:
// an app that serves an admin panel, an OpenAPI schema, or raw media on the
// same host:port as a public hostname needs those paths blocked at the edge,
// never reaching the origin — same ordering guarantee as no_log_paths.
func TestWebFragmentDenyHSTSBodySize(t *testing.T) {
	t.Parallel()
	w := model.TenantWebEndpoint{
		Hostname:    "portal.huellagenica.com",
		Target:      "100.64.0.11:8000",
		DenyPaths:   []string{"/admin/*", "/api/schema/*", "/media/*"},
		HSTSMaxAge:  300,
		MaxBodySize: "10MB",
	}
	frag := webFragment(w, 4180)
	if !strings.Contains(frag, "@denied path /admin/* /api/schema/* /media/*\n\trespond @denied 404") {
		t.Fatalf("fragment missing deny_paths matcher:\n%s", frag)
	}
	if strings.Index(frag, "respond @denied") > strings.Index(frag, "reverse_proxy") {
		t.Fatalf("deny response must precede reverse_proxy:\n%s", frag)
	}
	if !strings.Contains(frag, `header Strict-Transport-Security "max-age=300"`) {
		t.Fatalf("fragment missing HSTS header:\n%s", frag)
	}
	if !strings.Contains(frag, "request_body {\n\t\tmax_size 10MB\n\t}") {
		t.Fatalf("fragment missing request_body max_size:\n%s", frag)
	}

	// None set -> no trace of any of the three.
	plain := webFragment(model.TenantWebEndpoint{Hostname: "files.mcps-epcm.org", Target: "n:80"}, 4180)
	for _, absent := range []string{"respond @denied", "Strict-Transport-Security", "request_body"} {
		if strings.Contains(plain, absent) {
			t.Fatalf("fragment without deny/hsts/body-size should not contain %q:\n%s", absent, plain)
		}
	}

	// Combines with an SSO gate: the deny matcher still short-circuits before
	// either handle block, same guarantee as log_skip.
	gated := webFragment(model.TenantWebEndpoint{
		Hostname:  "tasks.bit-a-bit.org",
		Target:    "100.64.0.14:3456",
		SSO:       true,
		DenyPaths: []string{"/admin/*"},
	}, 4180)
	if !strings.Contains(gated, "@denied path /admin/*\n\trespond @denied 404") {
		t.Fatalf("SSO fragment missing deny_paths matcher:\n%s", gated)
	}
	if strings.Index(gated, "respond @denied") > strings.Index(gated, "handle /oauth2/*") {
		t.Fatalf("deny response must precede the SSO handle blocks:\n%s", gated)
	}
}

func TestWebSSOPort(t *testing.T) {
	t.Parallel()
	ids := []string{"acme", "bitabit", "mcps"}
	if got := webSSOPort(ids, "acme"); got != 4180 {
		t.Fatalf("acme port = %d", got)
	}
	if got := webSSOPort(ids, "mcps"); got != 4182 {
		t.Fatalf("mcps port = %d", got)
	}
	if got := webSSOPort(ids, "unknown"); got != 4180 {
		t.Fatalf("unknown port = %d, want base", got)
	}
}

func TestWebSSOContainer(t *testing.T) {
	t.Parallel()
	tn := model.Tenant{
		ID:         "mcps",
		BaseDomain: "mcps-epcm.org",
		Web: []model.TenantWebEndpoint{
			{Hostname: "git.mcps-epcm.org", Target: "n:3000", SSO: true, SSOGroups: []string{"dev", "admin"}},
			{Hostname: "jupyter.mcps-epcm.org", Target: "n:8000", SSO: true},
		},
	}
	unit := webSSOContainer(tn, "mcps", "auth.cloud-it.click", "mcps", 4182)
	for _, want := range []string{
		"ContainerName=mksrv-websso-mcps",
		"Image=quay.io/oauth2-proxy/oauth2-proxy:",
		"OAUTH2_PROXY_HTTP_ADDRESS=127.0.0.1:4182",
		"OAUTH2_PROXY_OIDC_ISSUER_URL=https://auth.cloud-it.click/realms/mcps",
		"OAUTH2_PROXY_CLIENT_ID=mcps-websso",
		"OAUTH2_PROXY_REDIRECT_URL=https://git.mcps-epcm.org/oauth2/callback", // sorted-first hostname
		"OAUTH2_PROXY_COOKIE_DOMAINS=.mcps-epcm.org",
		// EnsureClient sets pkce.code.challenge.method=S256 on every Keycloak
		// client it creates -- oauth2-proxy has to actually send PKCE too, or
		// Keycloak rejects the auth request ("Missing parameter:
		// code_challenge_method"). Confirmed live.
		"OAUTH2_PROXY_CODE_CHALLENGE_METHOD=S256",
		"Secret=mksrv-websso-mcps-oidc,type=env,target=OAUTH2_PROXY_CLIENT_SECRET",
		"Secret=mksrv-websso-mcps-cookie,type=env,target=OAUTH2_PROXY_COOKIE_SECRET",
		// After=mksrv-keycloak.service only waits for the unit to start, not
		// for Keycloak's HTTP endpoint to actually answer -- oauth2-proxy's
		// OIDC discovery at startup doesn't retry internally, so without an
		// unlimited restart budget it can exhaust systemd's default 5-in-10s
		// limit and land in 'failed' before a still-booting Keycloak is
		// ready (confirmed live, twice).
		"StartLimitIntervalSec=0",
		"RestartSec=5s",
	} {
		if !strings.Contains(unit, want) {
			t.Fatalf("websso unit missing %q:\n%s", want, unit)
		}
	}
	// Groups are enforced per hostname in the fragment, not tenant-wide here.
	if strings.Contains(unit, "ALLOWED_GROUPS") {
		t.Fatalf("group enforcement belongs in the fragment, not the container:\n%s", unit)
	}
}

func TestWebOriginPorts(t *testing.T) {
	t.Parallel()
	got := webOriginPorts([]model.TenantWebEndpoint{
		{Target: "a.prod.mksrv:8000"},
		{Target: "b.prod.mksrv:80"},
		{Target: "c.prod.mksrv:80"}, // dup port
		{Target: "bad"},             // no port — skipped
	})
	if strings.Join(got, ",") != "80,8000" {
		t.Fatalf("ports = %v, want [80 8000]", got)
	}
}
