# Tenant web endpoints (`web:`)

A tenant that runs a web app on a private or mesh-only node — Nextcloud, a
portal, a JupyterHub — can have the mksrv edge terminate TLS for a hostname in
its **own apex** and reverse-proxy to that node over the mesh (ADR 0028). This
is *Model A*: opt-in per hostname, unlike `dns:` which only writes a record.

```yaml
# tenants/<id>.yaml
dns_override:
  provider: route53
  zone_id: Z0…            # the tenant's own hosted zone
web:
  - hostname: files.mcps-epcm.org
    target: mcps-nextcloud.prod.mksrv:80
```

| field | |
|---|---|
| `hostname` | an FQDN **inside `base_domain`**. |
| `target` | `host:port` — a MagicDNS name of a tenant mesh node (`mcps-nextcloud.prod.mksrv:80`) or a private IP the edge routes to over the mesh. |
| `provider` | `edge` (default and only value today). |
| `cdn` | `false` (default). `true` is reserved for CloudFront + WAF and is not implemented yet — it fails validation. |
| `sso` | `false` (default). `true` gates the hostname behind a Keycloak session at the edge (ADR 0030) — see below. |
| `sso_groups` | optional list of realm groups (`admin`/`dev`/`apps`/`vpn`); only members of one of them pass the gate. Requires `sso: true`. |
| `sso_bypass_paths` | optional list of Caddy path patterns (e.g. `/api/*`) exempted from the gate entirely — for the origin's own token-authenticated API. Requires `sso: true`. |
| `no_log_paths` | optional list of Caddy path patterns (e.g. `/p/*`) excluded from the edge's access log entirely (`log_skip`) — for a URL that carries a per-recipient secret (a personal survey link, a signed download) where even the path itself must never be written anywhere. Independent of `sso`; applies either way. |
| `deny_paths` | optional list (up to 8) of Caddy path patterns the edge answers with 404, without reaching the origin. Applies with or without `sso` — see below. |
| `hsts_max_age` | optional seconds; adds `Strict-Transport-Security: max-age=N` on this hostname. Unset or `0`: no header. |
| `max_body_size` | optional request body limit, a whole number plus `KB`, `MB` or `GB` (e.g. `10MB`). Unset: no limit set by the edge. |

## What `mksrv` does

`mksrv tenant apply <id>`:

1. writes an edge Caddy vhost fragment
   (`/var/lib/mksrv/caddy.d/25-web-<id>-<slug>.caddy`) — the edge gets the
   certificate over HTTP-01 (its `:80` is public);
2. opens the Headscale ACL rule `fleet@ → <id>@:<origin ports>` so the edge can
   reach the tenant's node on the ports its `web:` targets name;
3. reloads Caddy. A `web:` entry that was removed has its fragment deleted.

`mksrv apply --infra-only`:

4. writes an **A record `hostname → the edge's Elastic IP`** into the tenant's
   Route53 zone (`allow_overwrite = false`). If the tenant already has a manual
   record for that name, delete it first or the apply fails.

Run `apply --infra-only` before `tenant apply` so the record exists when Caddy
attempts HTTP-01 (it retries with backoff either way).

## Prerequisites

- The tenant's app node is on the mesh (`mksrv tenant mesh <id> --hostname …`)
  and named in `target` by its MagicDNS name, **or** `target` is a private IP
  the edge can reach over an advertised `mesh_routes` CIDR.
- The tenant zone is on Route53 (`dns_override`).

## Trade-offs

- The edge is now in that hostname's data path — edge down = the site down.
  ADR 0027 already made the edge a harder single point of failure; this
  compounds it for `web:` hostnames.
- Edge → origin adds one mesh (WireGuard) hop. Fine for file storage or a
  portal; a latency-critical app would feel it.

## `sso: true` — a Keycloak gate at the edge

```yaml
web:
  - hostname: jupyter.mcps-epcm.org
    target: mcps-hpc-01.prod.mksrv:8000
    sso: true
    sso_groups: [dev, admin]      # optional
```

The hostname is public, but the edge refuses to proxy until the client has a
valid Keycloak session for the tenant realm. `mksrv tenant apply`:

- creates a confidential client `<id>-websso` in the realm (callbacks for every
  `sso` hostname, `groups` claim);
- runs one **oauth2-proxy** container on the edge per SSO tenant, on a loopback
  port, covering every `sso` hostname in the apex (shared `.<base_domain>`
  cookie);
- the Caddy fragment `forward_auth`s to it: an unauthenticated request is bounced
  to `/oauth2/start`, an authenticated one is proxied with `X-Auth-Request-User`
  / `-Email` / `-Groups`.

The origin can trust those headers for true SSO (JupyterHub
`RemoteUserAuthenticator`, Grafana `auth.proxy`, Gitea `REVERSE_PROXY`) or ignore
them and just benefit from being unreachable without a realm session.

Dropping the last `sso` entry tears the container down. `sso` + `cdn` is rejected.

### `sso_bypass_paths` — letting an app's own API through

```yaml
web:
  - hostname: tasks.bit-a-bit.org
    target: omics-bitabit.prod.mksrv:3456
    sso: true
    sso_bypass_paths: ["/api/*"]
```

oauth2-proxy only understands its own browser session cookie — an app's own
token-authenticated API (a mobile client, a personal-access-token integration)
never gets a chance to check its own credential, because the gate bounces the
request to `/oauth2/start` first. Confirmed live: an unofficial iOS client for
Vikunja presented a valid Vikunja API token and still got redirected to
Keycloak. `sso_bypass_paths` routes matching paths straight to the origin,
skipping `forward_auth` entirely — the origin's own API auth still applies, so
this only removes the *additional* Keycloak-session requirement in front of
it. Scope it as narrowly as the app's real API surface (`/api/*`, not `/*`).

## `no_log_paths` — keeping a secret out of the access log

```yaml
web:
  - hostname: tiic-pruebas.mcps-epcm.org
    target: 100.64.0.12:8080
    no_log_paths: ["/p/*"]
```

Caddy's `log_skip` is evaluated before it decides which `handle` block serves
the request, so one matcher covers the hostname whether or not it also has
`sso: true` — a request to a `no_log_paths` pattern is proxied and served
exactly as any other, it's just never written to the edge's JSON access log.
There's no partial/redacted form: the request either is logged in full or not
at all. A tenant that needs the path to stay out of *every* log the platform
could ever produce should also avoid `sso: true` plus a shared oauth2-proxy
for that hostname — unrelated concern, but worth checking at the same time.

## `deny_paths`, `hsts_max_age`, `max_body_size` — guarding a public hostname

```yaml
web:
  - hostname: portal.example.org
    target: 100.64.0.20:8000
    deny_paths: ["/admin/*", "/api/schema/*", "/media/*"]
    hsts_max_age: 300
    max_body_size: "10MB"
```

- `deny_paths` is for what the app serves on the same `host:port` but must not be
  reachable through this hostname. It guards **only this hostname**: another
  `web:` entry with the same `target` still serves those paths.
- Patterns are Caddy path matchers: `/admin/*` does not match `/admin` itself.
  List both if the bare path must be denied too.
- `deny_paths` is not rate limiting; the edge has none.
- Start `hsts_max_age` low and raise it once HTTPS is confirmed good: browsers
  remember the policy for that long.

## VPN-only web services

For a service **only VPN users** should reach, the options are:

- **`web: sso: true`** (above) — the hostname is public but gated on identity.
  This is the recommended path; it works for every user regardless of VPN client.
- **`forwards:`** — a Cloud-IT VPN forward opens `127.0.0.1:<port>` locally.
  Works, but a hostname-pinned app (JupyterHub, Gitea with a fixed `ROOT_URL`)
  breaks when served from `127.0.0.1`.
- **`dns:` A → the node's tailnet IP (`100.64.x.y`)** — only works for users
  running **real Tailscale** joined to the tenant's Headscale user, *not* the
  Cloud-IT VPN app, which is forward-only and cannot route to a `100.64/10`
  address or an advertised `mesh_routes` subnet.
