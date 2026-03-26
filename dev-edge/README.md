# Dev Edge

Dev Edge is a CLI-first local development gateway intended to make frontend and backend services look like a single origin during development.

## Status

Usable local prototype. The project now includes the gateway core, HTTPS support, HTTP-to-HTTPS redirect, a one-command demo runner, local TLS helper commands, and a lightweight terminal console for route health, managed processes, and config inspection.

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
- lightweight terminal dashboard for route health and TLS state
- path-based reverse proxy rules
- local same-origin entrypoint for browser traffic
- clear logs for normal and error flows

## Current Stack

- Go 1.26
- Go standard library for the gateway core
- `tview` and `tcell` for the optional terminal console
- JSON config for the first iteration to avoid unnecessary dependencies

## Current Features

- config file loading with validation
- path-prefix route matching
- reverse proxy forwarding with optional prefix stripping
- optional HTTPS listener with explicit certificate files
- optional HTTP to HTTPS redirect listener
- `INFO` and `WARN`/`ERROR` runtime logs
- terminal console with managed processes, route probes, TLS summary, and recent logs
- terminal process panel for managed services inside the console session
- graceful shutdown on `Ctrl+C`
- end-to-end demo with a web upstream and an API upstream
- cookie-based auth demo through `/auth/*`

## Project Layout

- `cmd/dev-edge`: main gateway CLI
- `cmd/dev-edge-console`: terminal dashboard for route health, TLS state, and recent runtime logs
- `cmd/dev-edge-cert`: local self-signed certificate generator for demos
- `cmd/dev-edge-doctor`: config and local TLS inspection helper
- `cmd/dev-edge-demo`: one-command demo runner with startup checks and consolidated logs
- `cmd/demo-web`: demo frontend upstream
- `cmd/demo-api`: demo API upstream
- `cmd/demo-auth`: demo auth upstream with cookie-based session
- `internal/config`: config model and validation
- `internal/gateway`: reverse proxy runtime and redirect logic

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
- `dev-edge` proxies `/api/*` to `demo-api` on port `3001`
- `dev-edge` proxies `/auth/*` to `demo-auth` on port `3002`
- the browser sees a single origin, so there is no CORS preflight or cross-origin cookie problem in this flow

## Console Quick Start

Inspect the config and route probes without managing upstreams:

```bash
go run ./cmd/dev-edge-console -config ./dev-edge.example.json
```

Manage the bundled demo stack from inside the console:

```bash
go run ./cmd/dev-edge-console -config ./dev-edge.example.json -demo
```

Console shortcuts:

- `s`: start the managed set
- `x`: stop the managed set
- `R`: restart the managed set
- `r`: refresh immediately
- `h` or `?`: open the in-app help modal
- `tab`: switch focus between `Processes`, `Routes`, and `Output`
- `q`: quit and stop the managed services first

Console modes:

- without `-demo`, the console manages only `dev-edge`
- with `-demo`, the console manages `demo-web`, `demo-api`, `demo-auth`, and `dev-edge`

Console state semantics:

- `Managed` reports the lifecycle of the services controlled by the console
- `Processes` shows each managed service separately
- `Upstream Probes` checks whether each configured route target is reachable
- `Gateway Request` performs a real request through the gateway entrypoint
- a route probe can be `UP` with `404`; that means the upstream is reachable even if the probed path is not a dedicated health endpoint

## Command Reference

Use the command that matches the job:

- `dev-edge`: run only the gateway process
- `dev-edge-console`: inspect the config, routes, and managed process state in a TUI
- `dev-edge-demo`: start the bundled sample stack in one terminal
- `dev-edge-cert`: generate a local self-signed certificate
- `dev-edge-doctor`: validate config and inspect local TLS files

Verification:

```bash
go test ./...
```

```bash
../scripts/verify.sh
```

Gateway only:

```bash
go run ./cmd/dev-edge -config ./dev-edge.example.json
```

Flags:

- `-config`: path to the JSON config file

Console, gateway only:

```bash
go run ./cmd/dev-edge-console -config ./dev-edge.example.json
```

Console, managed demo stack:

```bash
go run ./cmd/dev-edge-console -config ./dev-edge.example.json -demo
```

Console flags:

- `-config`: path to the JSON config file
- `-demo`: manage `demo-web`, `demo-api`, `demo-auth`, and `dev-edge` together
- `-refresh-interval`: refresh cadence for route probes and summary state, for example `2s`

One-command demo runner:

```bash
go run ./cmd/dev-edge-demo -config ./dev-edge.example.json
```

Demo runner flags:

- `-config`: path to the demo config file
- `-ready-timeout`: maximum time to wait for each service to become reachable

TLS certificate generation:

```bash
go run ./cmd/dev-edge-cert -out-dir ./certs
```

Certificate flags:

- `-out-dir`: directory where the generated certificate and key are written
- `-hosts`: comma-separated hostnames and IPs to include in the certificate
- `-valid-for`: certificate validity duration, for example `720h`

TLS inspection:

```bash
go run ./cmd/dev-edge-doctor -config ./dev-edge.https.example.json
```

Doctor flags:

- `-config`: path to the JSON config file

Manual demo upstreams and gateway:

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
- `dev-edge-console` is useful in a second terminal when you want a compact view of route health and TLS details

## Demo URLs

Root page through the gateway:

- `http://127.0.0.1:8080/`

API response through the gateway:

- `http://127.0.0.1:8080/api/message?via=docs`

Auth session check through the gateway:

- `http://127.0.0.1:8080/auth/me`

## Screenshots

The browser screenshots below are real captures from the bundled demo. The console image is an illustrative layout because terminal fonts, themes, and sizes vary by machine.

Illustrative console layout:

![Dev Edge console overview](./docs/images/console-overview.svg)

Demo homepage through the gateway:

![Dev Edge demo homepage](./docs/images/demo-home.png)

API response through the gateway:

![Dev Edge API response](./docs/images/demo-api-response.png)

Auth response through the gateway:

![Dev Edge auth response](./docs/images/demo-auth-response.png)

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
