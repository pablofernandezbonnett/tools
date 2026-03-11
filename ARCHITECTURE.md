# Tools Repository Architecture

## Goal

Provide a single repository root for small developer tools that can share consistent documentation and working conventions while remaining loosely coupled.

## Repository Shape

Each tool should live in its own directory under the repository root:

- `dev-edge/`
- future tools in sibling directories as needed

## Architectural Principles

- Favor isolation between tools.
- Keep each tool independently runnable and documented.
- Share conventions before sharing code.
- Only create reusable packages when repetition becomes real and stable.

## Current Tooling

### Dev Edge

Purpose:

- provide a local development gateway that reduces same-origin friction in browser-based workflows

Direction:

- start with a simple CLI-first reverse proxy MVP
- keep room for a later richer daemon or dashboard model

## Shared Concerns

Potential repository-level standards may later cover:

- release/versioning conventions
- naming conventions
- common logging expectations
- shared development scripts

These should only be added when there is more than one tool using them.
