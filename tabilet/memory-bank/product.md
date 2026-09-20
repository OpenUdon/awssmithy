# Product

`awssmithy` provides a small Go package for parsing AWS Smithy JSON AST service
models into native metadata.

## Users

- `apitools`, for catalog/import/review workflows that need to classify and
  inspect official AWS Smithy model artifacts.
- `udon`, for UWS generation and runtime-plan lowering from Smithy metadata.
- Other OpenUdon packages that need AWS Smithy metadata without pulling in
  OpenAPI tooling, provider catalog code, or runtime execution dependencies.

## Capabilities

- Parse Smithy JSON AST documents from bytes or decoded maps.
- Require a single AWS service shape using a supported AWS Smithy protocol.
- Preserve service identity, version, title, documentation summary, AWS service
  ID, endpoint prefix, and SigV4 signing name metadata.
- Preserve the Smithy shape graph with shape IDs, shape types, traits, and raw
  source objects for unsupported traits.
- Preserve operation metadata and deterministic operation lookup by local
  Smithy name or absolute shape ID.
- Preserve native operation binding metadata for `restJson1`, `restXml`,
  `awsQuery`, `ec2Query`, `awsJson1_0`, and `awsJson1_1`.
- Preserve Smithy HTTP traits, path/query literals, greedy path labels,
  prefix-header maps, query-params maps, payload bindings, response bindings,
  static query/header/payload fields, and request/response media types.
- Preserve enough AWS service/signing metadata for downstream runtime-plan
  lowering without choosing credentials, accounts, regions, or endpoints.

## Non-Goals

- Smithy-to-OpenAPI conversion.
- OpenAPI import, validation, catalog download, cache, or refresh behavior.
- UWS or runtime-plan generation.
- HTTP request execution.
- Credential resolution, token fetching, SigV4 signing, or secret caching.
- AWS account, region, endpoint, or production service target selection.

## Reference Model

The Smithy JSON AST specification is the primary format reference. Smithy 2.0
core semantics and AWS Smithy protocol/auth trait specifications define how
service, operation, HTTP, protocol, and auth traits should be interpreted.
AWS-published service models provide real behavior fixtures.

`github.com/aws/smithy-go` is useful reference material, but this package keeps
a dependency-light parser API and should not depend on it unless a future
milestone explicitly changes the dependency strategy.
