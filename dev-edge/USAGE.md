# Using Dev Edge In Real Projects

Dev Edge sits in front of your existing development services and gives the browser one local origin to talk to.

It does not replace your frontend dev server, API server, or auth service. It routes requests to them.

This guide is for local development environments only. It does not describe production deployment or shared hosted environments.

Dev Edge expects explicit loopback listeners for its own entrypoints. Wildcard or non-loopback binds are rejected so a local gateway is not accidentally exposed outside the host.

## Mental Model

Without Dev Edge, a browser may see:

- `http://localhost:5173` for the frontend
- `http://localhost:4000` for the API
- `http://localhost:4001` for auth

That usually leads to CORS rules, cookie issues, local HTTPS mismatches, and redirect friction.

With Dev Edge, the browser sees one origin:

- `http://localhost:8080`

For the most explicit local-only bind, prefer `http://127.0.0.1:8080` in the gateway config and browser entrypoint.

Dev Edge then forwards requests by path:

- `/` to the frontend dev server
- `/api/*` to the API
- `/auth/*` to the auth service

From the browser's perspective, everything is same-origin.

## Typical Real Usage

1. Start your existing services with their normal commands.
2. Create a Dev Edge config that maps browser paths to those services.
3. Start Dev Edge with that config.
4. Open the browser on the Dev Edge URL instead of the frontend server URL.
5. Use relative URLs from the frontend such as `/api/users` and `/auth/me`.

## Choose The Right Command

Use `dev-edge` when you already run your own frontend, API, and auth processes and only need the gateway:

```bash
go run ./cmd/dev-edge -config /path/to/dev-edge.project.json
```

Use `dev-edge-console` when you want the same gateway plus a live terminal view of routes, probes, TLS state, and recent logs:

```bash
go run ./cmd/dev-edge-console -config /path/to/dev-edge.project.json
```

Use `dev-edge-console -demo` when you want the TUI to manage the bundled sample services as well:

```bash
go run ./cmd/dev-edge-console -config ./dev-edge.example.json -demo
```

Use `dev-edge-demo` when you want the bundled sample stack in one terminal without the TUI:

```bash
go run ./cmd/dev-edge-demo -config ./dev-edge.example.json
```

Use `dev-edge-cert` and `dev-edge-doctor` when you need local HTTPS:

```bash
go run ./cmd/dev-edge-cert -out-dir ./certs
```

```bash
go run ./cmd/dev-edge-doctor -config /path/to/dev-edge.https.json
```

## Example: Frontend + API + Auth

Assume your project already runs:

- frontend on `http://localhost:5173`
- API on `http://localhost:4000`
- auth on `http://localhost:4001`

Example config:

```json
{
  "listen": "127.0.0.1:8080",
  "routes": [
    {
      "path_prefix": "/api",
      "target": "http://127.0.0.1:4000",
      "strip_prefix": true
    },
    {
      "path_prefix": "/auth",
      "target": "http://127.0.0.1:4001",
      "strip_prefix": true
    },
    {
      "path_prefix": "/",
      "target": "http://127.0.0.1:5173",
      "strip_prefix": false
    }
  ]
}
```

Start the gateway:

```bash
go run ./cmd/dev-edge -config /path/to/dev-edge.project.json
```

Optional: inspect the same config in the terminal console:

```bash
go run ./cmd/dev-edge-console -config /path/to/dev-edge.project.json
```

The console can manage the bundled demo services for the sample config:

```bash
go run ./cmd/dev-edge-console -config ./dev-edge.example.json -demo
```

The console shows:

- managed service lifecycle state for this TUI session
- managed process state in a dedicated `Processes` panel
- gateway entrypoint status
- upstream route reachability and response codes
- TLS summary and doctor warnings
- recent console logs

Useful console flags:

- `-demo` starts the bundled sample services inside the console session
- `-refresh-interval 2s` changes how often probes refresh

Console controls:

- `s` starts the managed services in the current console session
- `x` stops them gracefully
- `R` restarts them
- `r` refreshes route probes immediately
- `h` or `?` opens the in-app help modal
- `tab` switches focus between `Processes`, `Routes`, and `Output`
- `q` exits the console and stops the managed services first

Mode notes:

- without `-demo`, the console manages only the gateway
- with `-demo`, it also starts the bundled `demo-web`, `demo-api`, and `demo-auth` services that match the sample configs
- for real project usage, your own frontend and backend processes still need to be started outside Dev Edge
- `Managed` means the console-owned processes are alive; it does not guarantee each upstream target is healthy
- `Upstream Probes` can show `UP` with `404` when the target responds but the probed path is not a dedicated health endpoint

Then open:

```text
http://127.0.0.1:8080
```

Frontend code should use relative paths:

```js
fetch("/api/users");
fetch("/auth/me", { credentials: "same-origin" });
```

Avoid pointing the browser directly at `http://localhost:5173` once you want the same-origin flow. Enter through Dev Edge instead.

## Example: Local Frontend + Remote API

Dev Edge can also route to remote upstreams when that is useful in development.

```json
{
  "listen": "127.0.0.1:8080",
  "routes": [
    {
      "path_prefix": "/api",
      "target": "https://dev-api.example.internal",
      "strip_prefix": false
    },
    {
      "path_prefix": "/",
      "target": "http://127.0.0.1:5173",
      "strip_prefix": false
    }
  ]
}
```

This is useful when the frontend is local but you need a shared development API behind one browser origin.

## HTTPS Workflow

Use HTTPS when your real flow depends on secure cookies or you want a development entrypoint that is closer to production.

Run these commands from the `dev-edge` directory in your clone. Generate
certificate files in a `certs` subdirectory next to your project config.

```bash
go run ./cmd/dev-edge-cert -out-dir /path/to/project/certs
```

The repository does not ship a reusable certificate and private key pair. Generate your own local files before using the HTTPS sample config.

Save this example as `/path/to/project/dev-edge.https.json`.

```json
{
  "listen": "127.0.0.1:8443",
  "tls": {
    "enabled": true,
    "cert_file": "./certs/localhost-cert.pem",
    "key_file": "./certs/localhost-key.pem",
    "redirect_http_listen": "127.0.0.1:8080"
  },
  "routes": [
    {
      "path_prefix": "/api",
      "target": "http://127.0.0.1:4000",
      "strip_prefix": true
    },
    {
      "path_prefix": "/auth",
      "target": "http://127.0.0.1:4001",
      "strip_prefix": true
    },
    {
      "path_prefix": "/",
      "target": "http://127.0.0.1:5173",
      "strip_prefix": false
    }
  ]
}
```

Inspect the setup before starting:

```bash
go run ./cmd/dev-edge-doctor -config /path/to/project/dev-edge.https.json
```

Start the gateway once your upstreams are running.

```bash
go run ./cmd/dev-edge -config /path/to/project/dev-edge.https.json
```

Then open either:

- `http://127.0.0.1:8080` and let it redirect
- `https://127.0.0.1:8443` directly

You still need to trust the self-signed certificate locally if you want the browser warning to disappear.

## Configuration Notes

- Dev Edge listener addresses must use an explicit loopback host such as `127.0.0.1:8080`, `localhost:8080`, or `[::1]:8080`.
- Both listeners require a fixed port from 1 to 65535.
- Wildcard binds such as `:8080` and non-loopback binds such as `0.0.0.0:8080` are rejected.
- A configuration file contains exactly one JSON object.
- Route matching is path-prefix based.
- Longer prefixes win over shorter ones.
- `strip_prefix` controls whether `/api/users` becomes `/users` upstream or remains `/api/users`.
- A root route such as `/` usually fronts the frontend dev server.
- TLS certificate paths can be relative to the config file location.
- Route probes report upstream reachability. A `404` probe result can still mean the upstream is up if the probed path is not a dedicated health endpoint.

## Security Expectations

- Loopback binding prevents the gateway from listening on LAN interfaces by default, but it does not isolate traffic from other local processes.
- A self-signed local certificate only protects the browser-facing HTTPS flow on your machine after you choose to trust it locally.
- If a route target points to a remote service, Dev Edge will forward matching browser traffic there exactly because that is its job.
- The demo auth service is intentionally minimal and should not be reused as a security model.

## Good Fits

- local frontend plus local API
- local frontend plus local auth with cookies
- local frontend plus remote development API
- same-origin browser testing without changing each service
- local HTTPS smoke testing

## Current Limitations

- routing is path-based, not hostname-based
- there is no automatic local certificate trust installation
- response rewriting is intentionally minimal
- redirects and cookies that depend on upstream host-specific domains may still need upstream changes
- WebSocket support should be validated with your actual stack before relying on it for a core workflow

## Adoption Checklist

- keep each upstream service running on its own normal port
- define one stable browser entrypoint in Dev Edge
- route API and auth traffic behind explicit prefixes
- update frontend calls to use relative URLs
- open the browser on the Dev Edge URL, not the frontend server URL
- switch to HTTPS when secure-cookie behavior matters

## Related Commands

```bash
go run ./cmd/dev-edge -config /path/to/dev-edge.project.json
```

```bash
go run ./cmd/dev-edge-console -config /path/to/dev-edge.project.json
```

```bash
go run ./cmd/dev-edge-console -config ./dev-edge.example.json -demo
```

```bash
go run ./cmd/dev-edge-doctor -config /path/to/dev-edge.https.json
```

```bash
go run ./cmd/dev-edge-cert -out-dir ./certs
```

```bash
go run ./cmd/dev-edge-demo -config ./dev-edge.example.json
```

```bash
go run ./cmd/dev-edge-console -config /path/to/dev-edge.project.json -refresh-interval 2s
```

```bash
go run ./cmd/dev-edge-demo -config ./dev-edge.example.json -ready-timeout 30s
```

```bash
go run ./cmd/dev-edge-cert -out-dir ./certs -hosts localhost,127.0.0.1,devbox.local -valid-for 720h
```
