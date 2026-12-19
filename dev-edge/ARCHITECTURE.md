# Dev Edge Architecture

## Goal

Provide a local development gateway that gives browser-based applications a stable same-origin entrypoint while routing requests to one or more local or remote upstream services.

## Architectural Direction

### Option A: Simple MVP

Build a single local process with:

- a CLI entrypoint
- a config loader
- an HTTP reverse proxy
- optional HTTPS local listener
- small support commands for certificate generation and diagnostics
- an optional terminal dashboard for route health and runtime inspection
- a separate demo runner command for local orchestration and feedback
- terminal-friendly runtime output

This is the intended first implementation.

Current implementation choice:

- Go 1.27
- standard library first for the gateway core
- `tview` and `tcell` for the terminal console layer
- JSON configuration for the initial bootstrap
- explicit TLS certificate files for the first HTTPS iteration

### Option B: Scalable Evolution

Evolve later toward:

- long-running background process
- project profiles
- richer terminal dashboard or local UI
- stronger certificate and environment management
- reusable shared engine for multiple repos

## Proposed MVP Components

### 1. CLI Layer

Responsibilities:

- start the local gateway
- select a config file
- validate startup configuration
- present human-readable runtime status

### 2. Config Layer

Responsibilities:

- define the local origin
- map paths or hostnames to upstream targets
- hold rewrite and header behavior
- keep the configuration explicit and versionable

Current shape:

- `listen`
- `tls.enabled`
- `tls.cert_file`
- `tls.key_file`
- `tls.redirect_http_listen`
- `routes[].path_prefix`
- `routes[].target`
- `routes[].strip_prefix`

### 3. Proxy Core

Responsibilities:

- forward HTTP requests to upstream services
- support path-based routing
- rewrite relevant headers when required
- support WebSocket pass-through

Current implementation notes:

- route matching is deterministic by sorting longest prefixes first
- the proxy uses `httputil.ReverseProxy` with the modern `Rewrite` API
- prefix stripping is explicit per route
- a root catch-all route can front a local web app while more specific prefixes route API traffic elsewhere
- cookie-based auth can be demonstrated by placing an auth upstream behind `/auth` and keeping the browser on the gateway origin
- HTTPS is opt-in and currently expects explicit cert and key paths instead of automatic local trust management
- HTTP to HTTPS upgrade is opt-in and uses a separate explicit listener instead of silently replacing the plain HTTP flow
- if either listener fails, the gateway closes both before reporting the error so it can be started again
- tests cover recovery from listener startup failures and a WebSocket handshake and frame exchange through the proxy

### 4. Observability

Responsibilities:

- log successful startup and routing activity at `INFO`
- log proxy and configuration failures at `WARN` or `ERROR`
- keep logs readable enough for terminal-first use

### 5. Terminal Console

Responsibilities:

- render the current config as a route table
- show upstream probe state and latency without changing proxy behavior
- surface TLS summary and doctor-style warnings in one place
- optionally supervise the gateway process or the bundled demo stack during a console session
- keep UI state separate from the proxy core and config model

Current implementation notes:

- the console lives in its own package and consumes typed runtime snapshots instead of scraping terminal output
- gateway-only mode manages `dev-edge` and observes external upstreams
- demo mode manages `demo-web`, `demo-api`, `demo-auth`, and `dev-edge` together
- route probes and gateway entrypoint checks are reported separately so process state is not confused with upstream health

### 6. Demo Runner

Responsibilities:

- build and start the bundled demo services
- check readiness of each local process before declaring success
- present a concise startup summary with useful URLs
- keep orchestration outside the proxy core

## Early Non-Goals

- traffic persistence
- distributed coordination
- remote control plane
- production ingress replacement

## Open Questions

- whether JSON should remain the only config format or gain a second human-friendly option later
- how much cookie/header rewriting should be automatic versus explicit
- whether the console should stay limited to gateway and demo supervision or later grow into a generic project process manager
