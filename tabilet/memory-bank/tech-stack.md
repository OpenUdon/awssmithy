# Tech Stack

## Runtime

- Go 1.25.5.
- Standard library only.

## Verification

| Command | Purpose |
|---|---|
| `GOWORK=off go test ./...` | Run parser and fixture tests independent of any parent workspace. |
| `GOWORK=off go vet ./...` | Run static checks independent of any parent workspace. |
| `git diff --check` | Catch whitespace and patch formatting issues. |
| `(cd ../apitools && go test ./...)` | Check catalog/tooling consumers after exported API changes. |
| `(cd ../udon && go test ./...)` | Check runtime-plan and compatibility adapter consumers after exported API changes. |

`GOWORK=off` keeps this standalone module verifiable even when a parent
workspace exists and does not list `../awssmithy`.

## External References

- Smithy JSON AST specification: `https://smithy.io/2.0/spec/json-ast.html`.
- Smithy 2.0 core specification.
- AWS Smithy protocol and auth trait specifications.
- AWS-published service model documents.
- `github.com/aws/smithy-go` as reference material only, not a root parser
  dependency.

## CI And Tooling

- Public repo guidance belongs in README after the standalone module is
  initialized.
- Private planning and milestone state lives in `tabilet/memory-bank/` through the
  `../tofu/awssmithy` symlinked harness.
- Keep generated, downloaded, or cached provider model files out of the public
  repository unless they are deliberate fixtures.
## Harness Runner

```bash
../skills/harness/tackle-memory-bank-api-loop --model lane-audit .
```
