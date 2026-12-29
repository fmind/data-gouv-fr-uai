# data-gouv-fr-uai

**`github.com/fmind/data-gouv-fr-uai`** is the pilot **Universal Agentic Interface (UAI)** repository wrapping France's official open-data platform (`www.data.gouv.fr` Catalog API v1 + `tabular-api.data.gouv.fr` + confined resource downloads) once and projecting all six surfaces from one static binary:

- **Pure Go SDK**: Root package `datagouv` imports zero CLI, MCP, or HTTP server dependencies.
- **Agent-First CLI**: `data-gouv-fr datasets search`, `datasets get`, `tabular query`, `resources download`, `schema`, `utcp`, `manifest`, `skill`, `prompt`, `completion`.
- **MCP Server**: `data-gouv-fr mcp stdio` and `data-gouv-fr mcp http` (`2026-07-28` + `2025-11-25`, `stateless-json`, `streamable-sse`, opt-in `stateful`).
- **Dual HTTP API**: `data-gouv-fr api agent` (OpenAPI 3.1.0, RFC 9457, `/llms.txt`, `.well-known`) and opt-in `data-gouv-fr api native` (`/catalog/*`, `/tabular/*`).
- **Skills, Prompts & Plugins**: Embedded `skills/data-gouv-fr/`, `prompts/dataset-audit.md`, and deterministic `plugin.json`, `mcp.json`, `server.json`.

## Development

```bash
mise run install   # Download Go modules and install Lefthook hooks
mise run format    # Format Go, Markdown, JSON, YAML, and TOML files
mise run all       # Run static checks, -race tests, claims drift check, coverage, and build
mise run claims    # Regenerate living specs under claims/
```

## License

MIT (see [LICENSE](LICENSE)).
