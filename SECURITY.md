# Security Policy

## Trust Boundaries

- **Catalog vs Tabular origin isolation**: Optional `DATA_GOUV_API_KEY` is pinned exclusively to `www.data.gouv.fr` and never forwarded to `tabular-api.data.gouv.fr` or download origins.
- **Confined downloads**: Resource downloads write strictly inside an explicit `os.Root` directory with `0600` permissions, rejecting traversal and intra-root symlinks.
- **Hardened UAI transports**: All CLI, MCP, `api-agent`, and opt-in `api-native` invariants are inherited from `github.com/fmind/uai`.

## Reporting a Vulnerability

Please report security issues privately via GitHub Security Advisories or email `github@fmind.dev`.
