# Architecture

## Package Shape

| Area | Responsibility |
|---|---|
| `model.go` | Public model types, byte/map parse entrypoints, service selection, protocol detection, operation parsing, binding extraction, and operation lookup. |
| `helpers.go` | Smithy-specific helpers for trait access, documentation cleanup, URI splitting, static protocol fields, deterministic ordering, prelude shape handling, and small type conversions. |
| `doc.go` | Package-level metadata-only boundary documentation. |
| `*_test.go` | Focused parser tests and AWS model fixture assertions. |
| `testdata/` | Optional real AWS-published Smithy service models used for parser fidelity tests once extracted. |
| `tools/` | Optional nested reference tooling only when a future milestone needs it; keep dependencies isolated from the root module. |

This shape mirrors the current `../apitools/awssmithy` parser. The standalone
module will become the parser source of truth after the code is copied and
consumers migrate.

## Parse Flow

```text
Smithy JSON AST bytes or map[string]any
  -> structural root validation
  -> Smithy version and shape graph validation
  -> single service shape selection
  -> AWS protocol trait detection
  -> service identity and AWS service/signing metadata
  -> service operation references
  -> operation HTTP/protocol binding extraction
  -> native Model
```

The parser deliberately emits native Smithy metadata rather than an
OpenAPI-shaped document. Downstream packages that need OpenAPI-compatible views
must implement explicit adapters outside this module.

## Native Operation Model

Operations preserve protocol-aware request and response metadata:

- local Smithy operation name and absolute operation shape ID;
- input and output shape IDs;
- HTTP method, URI, normalized path, response code, and query literals;
- greedy path labels and protocol-distinct path keys;
- input bindings for labels, query, headers, prefix headers, query-params maps,
  documents, and payloads;
- output bindings for status code, headers, documents, and payloads;
- protocol static query/header/payload fields such as AWS Query `Action` and
  AWS JSON `X-Amz-Target`;
- request and response media types.

This is metadata for downstream serializers and generators. The parser does
not serialize requests, sign requests, or execute operations.

## Validation Strategy

Validation is structural and parser-oriented:

- malformed JSON is rejected;
- non-object roots are rejected by `ParseMap`;
- unsupported Smithy versions are rejected;
- missing or malformed `shapes` objects are rejected;
- documents must contain exactly one service shape;
- service shapes must use one supported AWS protocol trait;
- service operation references must resolve to operation shapes;
- operation input/output references must resolve when present.
- operation input/output targets must be structures unless they target
  `smithy.api#Unit`;
- malformed known service/resource/member fields are rejected instead of
  silently dropped;
- resource traversal rejects cycles and excessive nesting.

This is not a full semantic validator for every Smithy or AWS runtime behavior.
Runtime execution validation belongs downstream.

## Dependency Strategy

The root module should remain standard-library-only. Smithy reference tooling,
if needed, belongs in optional nested modules under `tools/` so parser
consumers do not inherit extra dependencies.

## Boundaries

- `apitools` may consume this package for catalog review, artifact
  classification, and temporary compatibility wrappers.
- `udon` may consume this package for UWS/runtime-plan lowering.
- `grand` should not consume this package directly; it receives already-lowered
  runtime metadata and explicit credentials from downstream callers.
- No package here may execute AWS operations, resolve credentials, sign
  requests, fetch tokens, cache secrets, or choose accounts/regions.
## Harness Layout

Private planning uses permanent `status-<LANE><NN>.md` task ledgers. `M` is
the default parser lane; another letter requires explicit independent
ownership and dependency review. The unattended runner reads the second table
column, and candidate directions remain unnumbered.
