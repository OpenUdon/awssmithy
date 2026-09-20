# Milestones

This file owns the roadmap, active milestone, permanent status-file index,
dependencies, candidate directions, scope, and acceptance criteria. Per-task
state lives in one `status-<LANE><NN>.md` file per milestone.

## Status ID Pattern

Use one uppercase domain letter and a zero-padded number from `01` through
`99`. `M` is the default lane for this focused parser and retains M01-M04
history. Never reuse an ID, remove cancelled history, or create aggregate
`status.md`.

Register another lane only for an independent domain. A lane classifies
ownership rather than execution order; parallel work requires non-overlapping
files, resolved prerequisites, and named downstream impacts.

## Current Dashboard

Active milestones: none. Latest completed milestone: M05 - Parallel-Lane
Harness Migration.

`awssmithy` is the standalone metadata-only parser module for AWS Smithy JSON
AST service models. The active private harness is installed under
`../tofu/awssmithy` and symlinked into the local `../awssmithy` checkout so
planning state can be tracked outside the public repository.

## Status Files

| Milestone | Status File | State |
|---|---|---|
| M01 - Standalone Parser Bootstrap | [status-M01.md](status-M01.md) | Complete |
| M02 - Consumer Migration | [status-M02.md](status-M02.md) | Complete |
| M03 - Parser Hardening Review Fixes | [status-M03.md](status-M03.md) | Complete |
| M04 - Cleanup And Coverage | [status-M04.md](status-M04.md) | Complete |
| M05 - Parallel-Lane Harness Migration | [status-M05.md](status-M05.md) | Complete |

## M1 - Standalone Parser Bootstrap

**Goal.** Extract the existing AWS Smithy JSON parser from `apitools` into a
small standalone module with a clear engineering harness.

**Scope.**

- Create module `github.com/OpenUdon/awssmithy`.
- Move the native parser and fixture tests from `apitools/awssmithy`.
- Keep the package standard-library-only.
- Add lightweight README, AGENTS, and memory-bank files.
- Verify focused tests, vet, and diff checks.

**Acceptance.** The standalone module builds and tests independently,
documents its metadata-only boundary, and is ready for `apitools`/`udon` import
migration.

## M2 - Consumer Migration

**Goal.** Move sibling consumers from
`github.com/OpenUdon/apitools/awssmithy` to `github.com/OpenUdon/awssmithy`.

**Scope.**

- Update `apitools` to consume the standalone parser.
- Update `udon` to consume the standalone parser.
- Decide whether `apitools/awssmithy` remains as a temporary wrapper or is
  removed immediately.
- Run consumer verification.

**Acceptance.** `apitools` and `udon` no longer depend on the parser copy
inside `apitools`, and the standalone module is the source of truth.

## Candidate Directions

| Direction | Why Deferred | Promotion Trigger |
|---|---|---|
| Upstream Smithy comparison tooling | Another reference dependency and generated behavior add maintenance cost without a current parser discrepancy. | A reproducible fidelity question cannot be resolved from the specification and focused fixtures. |
| More AWS-published service fixtures | The current corpus covers approved behavior and additional models increase repository size. | A named parser change or consumer gap requires a bounded representative service set. |

## M3 - Parser Hardening Review Fixes

**Goal.** Fix review findings from the initial standalone parser review.

**Scope.**

- Reject cyclic or excessively deep resource traversal.
- Reject malformed known service/resource/member fields instead of silently
  dropping them.
- Preserve blob response payload media types for output structure members.
- Keep exported APIs compatible and keep the root module standard-library-only.

**Acceptance.** Focused tests cover the review fixes, real AWS fixtures still
parse, and test/vet/diff checks pass.

## M4 - Cleanup and Coverage

**Goal.** Remove dead helper code left over from the M1 apitools copy and add
focused coverage for untested exported behaviour.

**Scope.**

- Remove five unused private helpers (`enumValues`, `summaryFromDocumentation`,
  `sanitizeIdentifier`, `cloneMap`, `stringSlice`) from `helpers.go`.
- Replace `primitiveSchema`/`preludeSchema` (which returned OpenAPI-shaped data)
  with a `smithyPreludeShapes` set and an `isPreludeShape(id string) bool` helper.
- Add focused tests for `Model.ServerURL()` covering all fallback paths and the
  nil receiver.
- Keep exported API fully compatible.

**Acceptance.** Dead code removed, `helpers.go` free of OpenAPI-framed
internals, `ServerURL` has coverage, and `GOWORK=off go test ./...`,
`GOWORK=off go vet ./...`, and `git diff --check` pass.

## M05 - Parallel-Lane Harness Migration

**Goal.** Replace aggregate tracking with permanent lane-aware milestone
ledgers without changing Smithy parser behavior.

**Acceptance.** Every historical milestone has a canonical parseable status
file, candidates remain unnumbered, verification passes, and the unattended
runner finds no actionable row.
