# Dev Edge

Dev Edge is a CLI-first local development gateway intended to make frontend and backend services look like a single origin during development.

## Status

Usable local prototype. The project now includes the gateway core, HTTPS support, HTTP-to-HTTPS redirect, a one-command demo runner, and local TLS helper commands.

## Initial Problem Statement

Local development often breaks down because the browser sees different origins for:

- frontend apps running on `localhost`
- API services on different ports or hosts
- auth services with cookies and redirect flows
- WebSocket endpoints

The result is repeated friction around CORS, cookies, local HTTPS, and environment-specific URL rewrites.

## Why Not Just Configure CORS?

CORS settings can reduce friction for cross-origin `fetch` requests, but they do not make local development behave like a single-origin application.

In practice, teams still run into problems around:

- secure and same-site cookie behavior
- auth redirects and callback URLs
- local HTTPS and mixed-content rules
- frontend code branching on environment-specific base URLs
- differences between local development and production-style ingress behavior

Dev Edge exists to narrow that gap by giving the browser one local entrypoint while routing traffic to the appropriate upstream services behind the scenes.

## MVP Direction

The first version should stay intentionally small:

- CLI-first workflow
- terminal-friendly status output
- path-based reverse proxy rules
- local same-origin entrypoint for browser traffic
- clear logs for normal and error flows

## Current Stack

- Go 1.26
- Go standard library only
- JSON config for the first iteration to avoid unnecessary dependencies

## Current Features

- config file loading with validation
- path-prefix route matching
- reverse proxy forwarding with optional prefix stripping
- optional HTTPS listener with explicit certificate files
- optional HTTP to HTTPS redirect listener
- `INFO` and `WARN`/`ERROR` runtime logs
- graceful shutdown on `Ctrl+C`
- end-to-end demo with a web upstream and an API upstream
- cookie-based auth demo through `/auth/*`

## Project Layout

- `cmd/dev-edge`: main gateway CLI
- `cmd/dev-edge-cert`: local self-signed certificate generator for demos
- `cmd/dev-edge-doctor`: config and local TLS inspection helper
- `cmd/dev-edge-demo`: one-command demo runner with startup checks and consolidated logs
- `cmd/demo-web`: demo frontend upstream
- `cmd/demo-api`: demo API upstream
- `cmd/demo-auth`: demo auth upstream with cookie-based session
- `internal/config`: config model and validation
- `internal/gateway`: reverse proxy runtime and redirect logic

## Common Commands

```bash
go test ./...
```

```bash
go run ./cmd/dev-edge -config ./dev-edge.example.json
```

```bash
go run ./cmd/dev-edge-cert -out-dir ./certs
```

```bash
go run ./cmd/dev-edge-doctor -config ./dev-edge.https.example.json
```

```bash
go run ./cmd/dev-edge-demo -config ./dev-edge.example.json
```

## Quick Start

Run the full same-origin demo in one terminal:

```bash
go run ./cmd/dev-edge-demo -config ./dev-edge.example.json
```

Then open `http://localhost:8080`.

What happens:

- the runner builds temporary binaries for the demo services
- the runner starts `demo-web`, `demo-api`, `demo-auth`, and `dev-edge`
- the runner waits until each service is reachable before announcing readiness
- the terminal shows a boxed summary with the useful URLs and then streams logs with service prefixes
- the browser loads `/` from `dev-edge`
- `dev-edge` proxies `/` to `demo-web` on port `3000`
- the page fetches `/api/message?via=dev-edge`
- `dev-edge` proxies `/api/*` to `demo-api` on port `3001`
- the page can also `POST /auth/login`, `GET /auth/me`, and `POST /auth/logout`
- `dev-edge` proxies `/auth/*` to `demo-auth` on port `3002`
- `demo-auth` sets an HTTP-only session cookie and the browser stores it for `localhost:8080`
- the browser sees a single origin, so there is no CORS preflight or cross-origin cookie problem in this flow

If you want to inspect each component manually instead, you can still run:

```bash
go run ./cmd/demo-web
```

```bash
go run ./cmd/demo-api
```

```bash
go run ./cmd/demo-auth
```

```bash
go run ./cmd/dev-edge -config ./dev-edge.example.json
```

Example config:

```json
{
  "listen": ":8080",
  "routes": [
    {
      "path_prefix": "/api",
      "target": "http://localhost:3001",
      "strip_prefix": true
    },
    {
      "path_prefix": "/auth",
      "target": "http://localhost:3002",
      "strip_prefix": true
    },
    {
      "path_prefix": "/",
      "target": "http://localhost:3000",
      "strip_prefix": false
    }
  ]
}
```

## HTTPS Demo

Generate a local self-signed certificate:

```bash
go run ./cmd/dev-edge-cert -out-dir ./certs
```

Inspect the TLS setup:

```bash
go run ./cmd/dev-edge-doctor -config ./dev-edge.https.example.json
```

Run the same demo with HTTPS and HTTP redirect:

```bash
go run ./cmd/dev-edge-demo -config ./dev-edge.https.example.json
```

Then:

- open `http://localhost:8080` and it will redirect to `https://localhost:8443`
- or open `https://localhost:8443` directly

Notes:

- the browser will warn until you explicitly trust the self-signed certificate locally
- `demo-auth` marks the session cookie as `Secure` when the gateway is serving HTTPS
- you can verify the certificate with `curl --cacert ./certs/localhost-cert.pem https://localhost:8443/`
- the sample HTTPS config uses `tls.redirect_http_listen` so plain HTTP automatically upgrades to HTTPS during local development
- `dev-edge-demo` is the easiest way to get the full stack running with clear startup feedback in one terminal

## Troubleshooting TLS

Inspect the HTTPS config and certificate:

```bash
go run ./cmd/dev-edge-doctor -config ./dev-edge.https.example.json
```

What it checks:

- config can be loaded and validated
- TLS files exist and form a valid key pair
- certificate validity window includes the current time
- certificate covers loopback hosts such as `localhost` or `127.0.0.1`
- the config includes an HTTP redirect listener when you expect one

Typical recovery flow:

```bash
rm -rf ./certs
```

```bash
go run ./cmd/dev-edge-cert -out-dir ./certs
```

```bash
go run ./cmd/dev-edge-doctor -config ./dev-edge.https.example.json
```

## Non-Goals For The First Iteration

- full service mesh features
- cloud deployment concerns
- advanced multi-user orchestration
- provider-specific platform abstractions

## Related Documents

- See [ARCHITECTURE.md](./ARCHITECTURE.md) for the initial system shape.
- See [USAGE.md](./USAGE.md) for guidance on using Dev Edge with real development services.
- See [AGENTS.md](./AGENTS.md) for project-specific working rules.
