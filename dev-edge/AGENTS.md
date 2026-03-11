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
