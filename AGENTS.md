# AGENTS.md

`github.com/fmind/data-gouv-fr-uai` is the pilot UAI repository wrapping France's `data.gouv.fr` Catalog API v1, Tabular API, and confined resource downloads across Go SDK, CLI, MCP, dual HTTP, Skills, Prompts, and Agent Plugins.

## Principles

- **Pure SDK isolation**: Keep the root `datagouv` package free of `uai/cli`, `uai/mcp`, and `uai/httpapi`. Wire `uai.App` in `internal/app/` and binary surfaces in `cmd/data-gouv-fr/`.
- **Strict origin isolation**: Pin `DATA_GOUV_API_KEY` exclusively to `www.data.gouv.fr`. Never send credentials to `tabular-api.data.gouv.fr` or download hosts.
- **Zero manifest or claims drift**: Regenerate `claims/` via `mise run claims` and keep checked-in `plugin.json`, `mcp.json`, and `server.json` byte-identical to `uai/manifest` output.

## Commands

- **Install**: `mise run install`
- **Format**: `mise run format`
- **Offline gate**: `mise run all`
- **Regenerate claims**: `mise run claims`
- **GoReleaser check**: `goreleaser check`

## Layout

- **Pure SDK & embeds**: `client.go`, `embeds.go`
- **App wiring & binary**: `internal/app/app.go`, `cmd/data-gouv-fr/main.go`
- **Agent bundles & manifests**: `skills/data-gouv-fr/`, `prompts/dataset-audit.md`, `plugin.json`, `mcp.json`, `server.json`
- **Specs & tooling**: `claim_pilot_test.go`, [claims/](claims/README.md), `.goreleaser.yaml`, `mise.toml`, `SECURITY.md`
