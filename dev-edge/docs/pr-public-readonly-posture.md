# PR Title

`docs(dev-edge): align public read-only posture and onboarding`

## PR Type

- [ ] Feature
- [ ] Bug fix
- [ ] Refactor
- [x] Docs
- [x] Test
- [x] Chore
- [ ] Breaking change

## Summary

Align the repository and `dev-edge` public-facing docs with the actual intent of the project, and tighten the local-only runtime posture around explicit loopback listeners.

## Problem / Context

The repository docs and repository metadata were still sending mixed signals:

- parts of the repo read like an open project with a contribution flow
- the security text implied a more formal process than the current posture justifies
- `dev-edge` explained the mechanics well, but not the personal motivation for why the tool exists
- the verification path was narrower than the onboarding docs implied
- some screenshots in the README added little explanatory value
- sample configs and demo listeners still relied on wildcard binds or inconsistent host choices even though the tool is intended to stay loopback-only

## Changes Made

- simplified the repository posture so it clearly reads as public read-only reference code
- removed contributor-facing repository artifacts that did not match the current intent
- reduced `SECURITY.md` to a minimal public note instead of a formal policy
- added a clearer motivation section for `dev-edge`
- switched sample configs, demo services, and in-process demo supervision to explicit `127.0.0.1` listener addresses
- tightened config validation so wildcard and non-loopback listener addresses are rejected
- aligned runtime URL generation and demo summaries with the configured listener host
- made the repository verification path cover tests, builds, and CLI smoke checks
- made gateway/runtime tests less dependent on real local listeners
- trimmed the README screenshot section down to the images that best explain the tool
- updated CI to run repository verification on pushes to `main`

## Files Changed (and Why)

- `README.md`: clarifies the repository purpose and public posture
- `SECURITY.md`: reduces the security note to match the read-only reference posture
- `.github/PULL_REQUEST_TEMPLATE.md`: removed because it suggested an active contribution workflow
- `.github/workflows/dev-edge-ci.yml`: runs repository verification on pushes to `main`
- `scripts/verify.sh`: expands verification to builds and safe CLI smoke checks
- `dev-edge/README.md`: improves motivation, scope explanation, and screenshot usefulness
- `dev-edge/USAGE.md`: clarifies HTTPS expectations and local-only certificate generation
- `dev-edge/dev-edge.example.json`: uses explicit loopback listener and upstream addresses
- `dev-edge/dev-edge.https.example.json`: uses explicit loopback HTTPS and redirect listeners
- `dev-edge/cmd/demo-web/main.go`: binds the demo web server to `127.0.0.1:3000`
- `dev-edge/cmd/demo-api/main.go`: binds the demo API server to `127.0.0.1:3001`
- `dev-edge/cmd/demo-auth/main.go`: binds the demo auth server to `127.0.0.1:3002`
- `dev-edge/cmd/dev-edge-demo/main.go`: reuses explicit listener hosts for health URLs and summaries
- `dev-edge/internal/config/config.go`: rejects wildcard and non-loopback listener addresses
- `dev-edge/internal/config/config_test.go`: adds coverage for explicit loopback validation behavior
- `dev-edge/internal/runtime/runtime.go`: probes the gateway using the configured loopback host
- `dev-edge/internal/supervisor/demo_stack.go`: runs the in-process demo stack on explicit loopback listeners
- `dev-edge/docs/images/console-overview.svg`: updates the illustrative console image so it matches the documented `127.0.0.1` posture
- `dev-edge/internal/gateway/app_test.go`: removes reliance on live upstream listeners in proxy tests
- `dev-edge/internal/runtime/runtime_test.go`: removes reliance on `httptest.NewServer` for probe tests

## How to Test

1. Run `./scripts/verify.sh` from the repository root.
2. Read the root `README.md` and confirm it presents the repo as personal read-only reference code.
3. Read `dev-edge/README.md` and confirm the motivation and local-only scope are clear before the command reference.
4. Confirm the screenshot section keeps the homepage and console overview only.

## Validation Evidence

- `./scripts/verify.sh`

## Risks / Trade-offs

- Removing contribution-facing metadata makes the repository intent clearer, but also makes ad-hoc external contribution slightly less discoverable.
- The screenshot section is leaner now, so readers see fewer demo variations in exchange for a clearer README.

## Backward Compatibility

- [x] No breaking changes
- [ ] Breaking changes (described below)

## Deployment / Rollout Notes

No runtime rollout is required. This change affects repository posture, docs, and verification only.

## Checklist

- [x] Scope is focused and aligned with the issue
- [x] Code follows project conventions
- [x] Tests added/updated where needed
- [x] Documentation updated where needed
- [x] Local verification completed
