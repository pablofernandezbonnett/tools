# Tools Repository Agent Rules

These rules apply to the Tools checkout rooted at this file.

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
- Verify source-of-truth configuration, route contracts, and tool behavior before changing public CLI behavior or documented flows.

## Dependency Rules

- Prefer the standard library and existing repo dependencies before adding new packages.
- Check the relevant project manifest before introducing any dependency.
- Avoid heavyweight frameworks for early-stage tools unless they clearly reduce total complexity.

## Operational Rules

- New execution flows must include `INFO` logs for the happy path.
- New failure paths must include `WARN` or `ERROR` logs.
- Required configuration must fail fast instead of silently falling back.
- After implementation or tooling changes, use `./scripts/verify.sh` from the repository root unless the task excludes execution. For documentation-only changes, check affected references and documented commands.

## Documentation Rules

- Persistent documentation must remain in English.
- Root-level docs should describe repository-wide intent only.
- Tool-level docs should capture tool-specific architecture and decisions.

## Agent Routing

- For files inside a specific tool directory, read that tool's `AGENTS.md` before changing code.
- Keep this root file authoritative only for repository-wide docs, workflows, and cross-tool conventions.
- For cross-tool changes, consult every affected tool-level `AGENTS.md` plus the root docs.

## Root Sources of Truth

- Root `README.md`, `ARCHITECTURE.md`, and `AGENTS.md` for repository-wide direction.
- `scripts/verify.sh` for repository-wide verification.
- Each tool's own manifest, config samples, and docs for runtime-specific behavior.

## Preferred Skills

- Use `go-service-guardrails` for Go-based tools, CLI flows, config parsing, and verification work.
- Use tool-specific skills declared inside child projects when present.

## Preferred MCPs

- Use Context7 for Go, CLI, and dependency API verification.
- Use chrome-devtools only when validating a browser-facing demo or tool UI.

## Engineering Heuristics

- DRY: prefer one source of truth for stable logic, contracts, and constants. Extract shared behavior when repetition is real and the same fix would otherwise need to be repeated.
- YAGNI: do not add speculative features, extension points, flags, or abstractions for hypothetical future needs.
- KISS: choose the simplest implementation that is easy to explain, test, and change.
- Simple is not easy: invest in small focused functions and clear structure instead of the fastest large-function shortcut.
- Accept small local duplication temporarily when the right abstraction is not yet clear. Extract only when it improves readability and maintainability.

## NEVER Rules

- NEVER introduce shared cross-tool code speculatively.
- NEVER move tool-specific runtime contracts into the repository root docs.
- NEVER report verification as passed if it was skipped or did not complete.

## Incorrect vs Correct

- Incorrect: add a shared abstraction layer because two tools might one day need it.
- Correct: keep tools independent until at least two real implementations need the same code or workflow.

- Incorrect: put tool-specific runtime details in the repository root docs.
- Correct: keep root docs about repository conventions and push implementation contracts into each tool directory.

- Incorrect: change CLI behavior and assume the documented commands still work.
- Correct: use `./scripts/verify.sh` to check implementation changes. If execution is out of scope, inspect the affected commands and report what was checked.
