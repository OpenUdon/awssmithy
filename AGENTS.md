# AGENTS.md

## Purpose

`awssmithy` is the OpenUdon-owned native parser for AWS Smithy JSON AST
service models. It turns official AWS Smithy JSON service model documents into
dependency-light Go metadata that downstream packages can use for
protocol-aware planning.

Module path:

```text
github.com/OpenUdon/awssmithy
```

This package treats Smithy model documents as untrusted metadata. It may
describe service shape, AWS protocol traits, auth/signing traits, operations,
HTTP bindings, member bindings, static protocol fields, and shape graphs, but
it must not execute AWS API operations, resolve credentials, sign requests,
fetch tokens, or choose AWS accounts or regions.

## Start Here

Before substantial changes, read these in order:

1. [tabilet/memory-bank/product.md](tabilet/memory-bank/product.md)
2. [tabilet/memory-bank/architecture.md](tabilet/memory-bank/architecture.md)
3. [tabilet/memory-bank/tech-stack.md](tabilet/memory-bank/tech-stack.md)
4. [tabilet/memory-bank/milestone.md](tabilet/memory-bank/milestone.md)
5. The relevant permanent status file, such as
   [tabilet/memory-bank/status-M01.md](tabilet/memory-bank/status-M01.md)

Keep the memory bank short and module-specific. Do not copy catalog, CLI,
OpenAPI import, runtime-plan, or AWS execution concerns from `../apitools`,
`../udon`, or `../grand`.

This project exposes [tabilet/GOAL.md](tabilet/GOAL.md), one optional protocol for goal requests
that span multiple status files. Follow it only when a request names it.

A `tabilet/GOAL.md` run is a deliberate exception to the row-level commit rule below.
For that run, `COMMIT_POLICY: none` — the protocol default — means no commits,
while `COMMIT_POLICY: task` keeps the usual one-commit-per-row cadence.
Precedence is the request, then `tabilet/GOAL.md`, then this file; only commits are
delegated, and only during the run.

## Source Of Truth

Read references in this order when parser behavior is ambiguous:

1. Smithy JSON AST format: `https://smithy.io/2.0/spec/json-ast.html`
2. Smithy 2.0 core semantics.
3. AWS Smithy protocol and auth trait specifications.
4. Real behavior fixtures from AWS-published service models.
5. `github.com/aws/smithy-go` as reference material only.

`github.com/aws/smithy-go` is not a parser dependency for this module unless a
future milestone explicitly reviews and documents that change.

## Boundary

- `../awssmithy` owns native AWS Smithy JSON AST parsing, structural
  validation, service and shape metadata, operation lookup, AWS protocol
  classification, native operation binding metadata, HTTP traits, greedy path
  labels, prefix-header and query-params map bindings, static protocol fields,
  and service/signing metadata.
- `../apitools` owns OpenAPI tooling, provider catalog metadata, cache/refresh
  review, and protocol classification that may reference AWS Smithy documents.
- `../udon` owns UWS generation and runtime-plan lowering from Smithy metadata.
- `../grand` owns HTTP execution and request signing when called with explicit
  runtime metadata.
- `../oas` owns OpenAPI/Swagger models and validation.

Rule of thumb: if a change parses or normalizes a Smithy JSON AST service
model, it belongs here. If it executes an operation, signs a request, chooses
credentials/accounts/regions, or turns Smithy into UWS/runtime plans, it
belongs downstream.

## Essential Commands

```bash
GOWORK=off go test ./...
GOWORK=off go vet ./...
git diff --check
```

`GOWORK=off` keeps this standalone module verifiable even when the parent
workspace has a `go.work` file that does not list `../awssmithy`.

When changing exported APIs, run dependent checks in sibling consumers when
available:

```bash
(cd ../apitools && go test ./...)
(cd ../udon && go test ./...)
```

## Hard Rules

- Treat all Smithy JSON AST documents as untrusted input.
- Keep the package dependency-light; standard library only unless a dependency
  is intentionally reviewed and documented.
- Do not add Smithy-to-OpenAPI conversion.
- Do not execute AWS APIs.
- Do not resolve credentials, fetch tokens, sign requests, or cache secrets.
- Do not choose AWS accounts, regions, endpoint overrides, or production
  service targets.
- Preserve exported API compatibility unless the breaking change is
  intentional and documented.
- Run required verification before claiming a change is done.

## Work Cadence

- Update memory-bank files in the same change as implementation work they
  describe.
- Keep milestones small. This module should stay focused on parser
  correctness, model fidelity, protocol metadata, and downstream
  compatibility.
- Keep one permanent, zero-padded `status-<LANE><NN>.md` file for every
  milestone indexed by `milestone.md`. Never reuse an ID or create aggregate
  `status.md`.
- Keep candidates unnumbered until fresh scope and dependency review promotes
  them.
- Write `Item | State | Notes` ledgers with a backticked marker in the second
  column: `` `[ ]` ``, `` `[+]` ``, `` `[~]` ``, `` `[!]` ``, or `` `[X]` ``.
- Treat each row as a commit unit. Register another lane only for independent
  ownership and record prerequisites and downstream impact before parallel
  work.
- Add evolution snapshots only when the public contract, package boundary, or
  parser strategy materially changes.
