# Tools Repository Agent Rules

These rules apply to work inside `/Users/pmfb/Documents/coding/tools`.

## Scope

This repository hosts multiple developer tools. Each tool should remain small, focused, and independently understandable.

## Structure Rules

- Keep shared repository guidance at the repository root.
- Keep tool-specific rules and architecture notes inside each tool directory.
- Do not introduce cross-tool abstractions unless at least two tools genuinely need them.

## Product Rules

- Prefer tools that solve a concrete local development pain point.
- Start with the smallest usable version before investing in generalized platforms.
- Preserve a CLI-first workflow by default unless a stronger interface is clearly justified.

## Dependency Rules

- Prefer the standard library and existing repo dependencies before adding new packages.
- Check the relevant project manifest before introducing any dependency.
- Avoid heavyweight frameworks for early-stage tools unless they clearly reduce total complexity.

## Operational Rules

- New execution flows must include `INFO` logs for the happy path.
- New failure paths must include `WARN` or `ERROR` logs.
- Required configuration must fail fast instead of silently falling back.

## Documentation Rules

- Persistent documentation must remain in English.
- Root-level docs should describe repository-wide intent only.
- Tool-level docs should capture tool-specific architecture and decisions.
