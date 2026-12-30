# Gateway security
Status: implemented for review. RC 1.2, one PR.
## US1 — protect routes
Operators select reusable security policies by ID or API default. Enforce trusted proxy and header boundaries, IP and country rules, API keys, signed replay prevention, introspection, external authorization and WAF decisions. Apply response headers, audit decisions and suppress sensitive telemetry. A denial runs zero actions including recovery and writes no idempotency entry.
## US2 — secure connections
Operators can require strict JWT checks, client certificates and constrained httpRequest destinations. Invalid settings stop startup. Preserve legacy settings on omission.
## US3 — validate payloads
Resolve reusable inline schemas across files. After rate limiting, before idempotency reject invalid JSON with 400 and field errors. No change without schemaId.
## Acceptance
Test positive, negative and legacy requests. Document each contract, examples and operational boundaries in both languages. Response schema validation is future work.

## PR 123 review
Preserve the exact outbound network boundaries and all public contracts while separating network registry data and simplifying validation and decision logic.
