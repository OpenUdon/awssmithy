# Status M02 - Consumer Migration

| Item | State | Notes |
|---|---|---|
| apitools import migration | `[+]` | `../apitools/awssmithy` now delegates to `github.com/OpenUdon/awssmithy` through a deprecated compatibility wrapper. |
| udon import migration | `[+]` | `../udon` Smithy generator and compatibility adapter import `github.com/OpenUdon/awssmithy` directly. |
| compatibility wrapper decision | `[+]` | Keep `apitools/awssmithy` temporarily as a deprecated wrapper to preserve existing external imports while the standalone module becomes source of truth. |
| consumer verification | `[+]` | Standalone, apitools, and udon test, vet, and diff checks passed. |
