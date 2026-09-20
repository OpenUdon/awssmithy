# Status M03 - Parser Hardening Review Fixes

| Item | State | Notes |
|---|---|---|
| Resource traversal hardening | `[+]` | Resource traversal rejects cycles and excessive nesting while preserving deterministic operation collection. |
| Malformed known-field checks | `[+]` | Known service, resource, member, input, and output fields reject malformed shapes rather than silently dropping metadata. |
| Blob response media fidelity | `[+]` | Response media type detection recognizes blob `httpPayload` members on output structures. |
| M04 cleanup and coverage follow-through | `[+]` | Removed unused helpers, replaced OpenAPI-shaped prelude helpers, added `ServerURL` tests, and passed verification. |
