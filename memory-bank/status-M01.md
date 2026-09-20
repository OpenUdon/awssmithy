# Status M01 - Standalone Parser Bootstrap

| Item | State | Notes |
|---|---|---|
| Module initialized | `[+]` | `go.mod` declares `github.com/OpenUdon/awssmithy`; the root module remains standard-library-only. |
| Parser copied from apitools | `[+]` | Copied the native parser, helpers, package docs, tests, and AWS Smithy catalog fixtures from `../apitools`. |
| Lightweight harness added | `[+]` | Added README, AGENTS, memory-bank files, and private harness symlinks focused on parser ownership and metadata-only boundaries. |
| Verification completed | `[+]` | `GOWORK=off go test ./...`, `GOWORK=off go vet ./...`, `git diff --check`, and the tofu diff check passed during bootstrap. |
