# Tools

This repository is a public monorepo of small developer tools I build to solve specific annoyances in my own local workflow.

I keep it public because the code, docs, and tradeoffs may still be useful as reference material for other developers, even though the tools are built for my own use first.

## Public Repository Posture

This repository is published primarily as read-only reference code.

- the tools here are personal utilities built to solve my own development pain points
- there is no hosted service, production deployment target, or public roadmap behind this repository
- the default public path is: inspect the code, fork it if it helps, adapt it if needed
- direct contributions to this repository require maintainer-granted access first
- commercial use is not allowed under the default license split

## Repository Principles

- solve a real local development pain point
- keep each tool small, focused, and CLI-first by default
- share conventions before sharing code
- prefer simple onboarding and explicit documentation
- grow toward richer workflows only when the simpler version proves useful

## Stack

- Repository model: multi-tool monorepo
- Primary implementation stack today: Go
- Current verification entry point: `./scripts/verify.sh` for tests, builds, and safe CLI smoke checks

## Getting Started

Clone the repository and work from the tool directory you want to evaluate:

```bash
git clone https://github.com/pablofernandezbonnett/tools.git
cd tools/dev-edge
```

Run the repository verification entry point from the repository root:

```bash
cd ..
./scripts/verify.sh
```

That verification path intentionally avoids starting long-running listeners or demo ports so it is safe for CI and quick local checks.

Then follow the tool-specific README for the actual runtime flow.

## Why A Single Repository

This repository exists to collect tools that are related in spirit, not necessarily in implementation.

The point is not to build a platform. The point is to keep a growing set of genuinely useful personal tools in one place without forcing them into a shared abstraction too early.

That means:

- each tool should keep its own docs, architecture notes, and code
- cross-tool abstractions should stay rare until they are genuinely needed
- the repository root should describe shared intent and working conventions
- adding a new tool should not require reshaping the existing ones

## Current Tools

### `dev-edge`

A local development gateway I use when a browser app, API, and auth flow are split across multiple local ports and I want one same-origin entrypoint instead of more CORS, cookie, and HTTPS exceptions.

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
- See [CONTRIBUTING.md](./CONTRIBUTING.md) for the read-only contribution policy.
- See [SECURITY.md](./SECURITY.md) for the minimal public security note.
- See [LICENSE](./LICENSE) for the documentation/code licensing split.
