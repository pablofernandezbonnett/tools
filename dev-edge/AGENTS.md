# Dev Edge Agent Rules

These rules apply to work inside this project.

## Scope

Dev Edge is a local-only developer tool. Design decisions should optimize for clarity, reliability, and low setup cost in development environments.

## Product Direction

- Prioritize the simple MVP first: a CLI-first local reverse proxy for same-origin development.
- Keep the first release focused on reducing CORS, cookie, HTTPS, and WebSocket friction.
- Treat a richer daemon/UI architecture as a later evolution, not a default implementation target.

## Architecture Rules

- Keep the proxy core separate from any terminal UI concerns.
- Use a human-readable configuration format.
- Prefer explicit routing and rewrite behavior over hidden conventions.
- Preserve backward compatibility for config keys once they are introduced.
- Avoid provider-specific assumptions in the core routing model.
- Prefer direct standard-library code and small focused functions over clever abstractions.
- Add new moving parts only when they remove real duplication or unblock a concrete use case.

## Operational Rules

- Every new flow must log happy-path events at `INFO` level.
- Every new failure path must log at `WARN` or `ERROR` level.
- Fail fast when required local configuration is missing or invalid.

## Dependency Rules

- Prefer the standard library unless an external dependency clearly reduces complexity.
- Before adding a new dependency, check the project manifest for an existing equivalent.
- Do not add a UI framework for the first terminal experience unless the standard output model is clearly insufficient.

## Documentation Rules

- Persistent project documentation must stay in English.
- Keep architecture and setup docs aligned with the actual implementation state.

## Source of Truth

- `README.md`, `ARCHITECTURE.md`, and `USAGE.md` for product scope, runtime shape, and operator flows.
- `dev-edge.example.json` and `dev-edge.https.example.json` for supported config shape.
- `internal/config/*` for config parsing and validation rules.
- `internal/gateway/*` for routing and HTTP/TLS behavior.
- `cmd/dev-edge*` and the demo commands for CLI flows and local UX.

## Verification

- From `dev-edge/`, run `go test ./...` for module tests.
- From the repository root, use `./scripts/verify.sh` for the full check. It runs module tests, builds the CLI commands, and checks CLI and TLS helpers. Tests can open temporary loopback sockets, and the TLS check generates certificates in a temporary directory.

## Preferred Skills

- Use `go-service-guardrails` for Go HTTP, config, logging, and CLI changes.

## Preferred MCPs

- Use Context7 for Go standard library or ecosystem API verification when behavior is unclear.
- Use chrome-devtools when validating browser-facing same-origin, cookie, or HTTPS flows through the local gateway.

## Engineering Heuristics

- DRY: prefer one source of truth for stable logic, contracts, and constants. Extract shared behavior when repetition is real and the same fix would otherwise need to be repeated.
- YAGNI: do not add speculative features, extension points, flags, or abstractions for hypothetical future needs.
- KISS: choose the simplest implementation that is easy to explain, test, and change.
- Simple is not easy: invest in small focused functions and clear structure instead of the fastest large-function shortcut.
- Accept small local duplication temporarily when the right abstraction is not yet clear. Extract only when it improves readability and maintainability.

## NEVER Rules

- NEVER bind gateway or HTTP redirect listeners outside explicit loopback addresses.
- NEVER hide routing, TLS, or rewrite behavior behind magic defaults.
- NEVER silently fall back when required local config is missing or invalid.
- NEVER add a bigger UI or proxy abstraction before the simple CLI path is exhausted.

## Incorrect vs Correct

- Incorrect: hide routing, prefix stripping, or TLS behavior behind implicit conventions.
- Correct: keep routing and local HTTPS behavior explicit in config and docs.

- Incorrect: add a terminal UI framework or third-party proxy dependency before the standard library path is exhausted.
- Correct: prefer small direct Go code until a dependency clearly reduces total complexity.

- Incorrect: silently fall back when required local config is missing.
- Correct: fail fast with clear logs when a config file, cert, route target, or required setting is invalid.
