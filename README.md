# Tools

This repository is a monorepo for small developer tools that solve concrete local development problems.

The goal is to keep practical tools organized in one place instead of spreading them across multiple isolated repositories, while still keeping each tool independently understandable and runnable.

## Repository Principles

- solve a real local development pain point
- keep each tool small, focused, and CLI-first by default
- share conventions before sharing code
- prefer simple onboarding and explicit documentation
- grow toward richer workflows only when the simpler version proves useful

## Stack

- Repository model: multi-tool monorepo
- Primary implementation stack today: Go
- Current verification entry point: `./scripts/verify.sh`

## Why A Single Repository

This repository exists to collect tools that are related in spirit, not necessarily in implementation.

That means:

- each tool should keep its own docs, architecture notes, and code
- cross-tool abstractions should stay rare until they are genuinely needed
- the repository root should describe shared intent and working conventions
- adding a new tool should not require reshaping the existing ones

## Current Tools

### `dev-edge`

A local development gateway that gives browser-based applications a same-origin entrypoint while routing traffic to frontend, API, and auth upstreams.

- overview: [dev-edge/README.md](./dev-edge/README.md)
- real-project usage: [dev-edge/USAGE.md](./dev-edge/USAGE.md)
- architecture: [dev-edge/ARCHITECTURE.md](./dev-edge/ARCHITECTURE.md)

## Status

Early-stage monorepo. The first tool is already usable, and future tools can be added as sibling directories when they solve a practical problem well enough to justify inclusion.

## Current Structure

- `dev-edge/`: self-contained Go module for the local gateway, helper commands, and demo services
- root docs: repository-level intent, structure, and working rules

## Related Documents

- See [ARCHITECTURE.md](./ARCHITECTURE.md) for repository-level structure.
- See [AGENTS.md](./AGENTS.md) for repository working rules.
