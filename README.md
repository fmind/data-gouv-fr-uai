# data-gouv-fr-uai

[![CI](https://github.com/fmind/data-gouv-fr-uai/actions/workflows/ci.yml/badge.svg)](https://github.com/fmind/data-gouv-fr-uai/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/fmind/data-gouv-fr-uai.svg)](https://pkg.go.dev/github.com/fmind/data-gouv-fr-uai) [![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go)](https://go.dev/) [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**`github.com/fmind/data-gouv-fr-uai`** is a **Universal Agent Interface ([UAI](https://github.com/fmind/uai))** repository wrapping France's official open-data platform (`www.data.gouv.fr` Catalog API v1 + `tabular-api.data.gouv.fr` + confined resource downloads) once and projecting every surface from one static binary:

- **Pure Go SDK**: Root package `datagouv` imports only `github.com/fmind/uai` (2 direct runtime dependencies) with zero CLI, MCP, or HTTP server dependencies.
- **Agent-First CLI**: `data-gouv-fr datasets search`, `datasets get`, `tabular query`, `resources download`, `schema`, `manifest`, `skill`, `prompt`, `completion`.
- **Stateless MCP Server**: `data-gouv-fr mcp stdio` and `data-gouv-fr mcp http` (`2026-07-28` + `2025-11-25`, `stateless-json` and `streamable-sse`).
- **Curated HTTP API**: `data-gouv-fr api agent` (OpenAPI 3.1.0, RFC 9457, `/llms.txt`, `.well-known/api-catalog`, co-mounted `/mcp`).
- **Skills, Prompts & Plugins**: Embedded `skills/data-gouv-fr/`, `prompts/dataset-audit.md`, and deterministic `plugin.json` and `mcp.json`.

## Install

Install the static binary with completions on macOS or Linux via [Homebrew](https://github.com/fmind/homebrew-tap):

```bash
brew install fmind/tap/data-gouv-fr
```

Install on Windows (x64 or ARM64) via [Scoop](https://github.com/fmind/scoop-bucket):

```powershell
scoop bucket add fmind https://github.com/fmind/scoop-bucket
scoop install fmind/data-gouv-fr
```

Or run directly with Go 1.27:

```bash
go run github.com/fmind/data-gouv-fr-uai/cmd/data-gouv-fr@latest --version
```

## Quickstart

```bash
# Search French open datasets with field projection:
data-gouv-fr datasets search --q dvf --fields id,title,organization --page-size 5

# Inspect dataset metadata and resources:
data-gouv-fr datasets get --id 5c4ae55a634f4117716d5656 --fields id,title,resource_count

# Start local MCP server over stdio or HTTP:
data-gouv-fr mcp stdio
data-gouv-fr api agent --listen 127.0.0.1:8080 --mount-mcp
```

## Development

```bash
mise run install   # Download Go modules and install Lefthook hooks
mise run format    # Format Go, Markdown, JSON, YAML, and TOML files
mise run all       # Run static checks, -race tests, claims drift check, coverage, and build
mise run claims    # Regenerate living specs under claims/
```

## AI Agents

- **Skill and plugin**: Run `data-gouv-fr skill show`, install via `gh skill install fmind/data-gouv-fr-uai data-gouv-fr`, or load [plugin.json](plugin.json) ([mcp.json](mcp.json)).
- **Machine surfaces**: Use `data-gouv-fr schema` for JSON Schema 2020-12, `data-gouv-fr mcp stdio` for MCP, or `data-gouv-fr api agent` for OpenAPI 3.1.0 and `/llms.txt`.
- **SDK and specs**: Read `go doc github.com/fmind/data-gouv-fr-uai` ([pkg.go.dev](https://pkg.go.dev/github.com/fmind/data-gouv-fr-uai)), [claims/README.md](claims/README.md) (`claims/json/`), and contributor [AGENTS.md](AGENTS.md).

## Security

Report vulnerabilities via the [security policy](https://github.com/fmind/data-gouv-fr-uai/security/policy).

## License

MIT (see [LICENSE](LICENSE)).
