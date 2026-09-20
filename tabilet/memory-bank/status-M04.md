# Status M04 - Cleanup And Coverage

| Item | State | Notes |
|---|---|---|
| Dead helper removal | `[+]` | Removed `enumValues`, `summaryFromDocumentation`, `sanitizeIdentifier`, `cloneMap`, and `stringSlice` from `helpers.go`. |
| Prelude shape refactor | `[+]` | Replaced `primitiveSchema` and `preludeSchema` with `smithyPreludeShapes` and `isPreludeShape`. |
| ServerURL test coverage | `[+]` | Added `TestModelServerURL` for all fallback paths and the nil receiver. |
| Verification completed | `[+]` | `GOWORK=off go test ./...`, `GOWORK=off go vet ./...`, and `git diff --check` passed. |
