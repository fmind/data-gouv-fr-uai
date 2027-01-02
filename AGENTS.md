# AGENTS.md

`data-gouv-fr-uai` wraps France's open-data portal once in Go and projects a Go SDK, agent-first CLI, MCP server, HTTP API, skill, prompts, and plugin manifests.

It serves as the reference adapter for Universal Agent Interface (`github.com/fmind/uai`), leaving shared transport hardening and framework claims to that core repository.

## Principles

- **Keep the SDK pure**: Keep the root Go package free of CLI, MCP, and HTTP server dependencies so library callers stay lean.
- **Isolate upstream origins**: Pin optional Catalog credentials strictly to the Catalog API and never forward them to Tabular or download hosts.
- **Confine downloads locally**: Keep file downloads local-only and confined to the target directory so remote servers never write to disk.
- **Validate at the boundary**: Fail closed on malformed inputs, unsafe paths, and unexpected upstream payloads across SDK and projected surfaces.
- **Single version and manifest truth**: Track one package version and regenerate plugin and MCP manifests instead of hand-editing them.
- **Keep tests offline and portable**: Verify every surface deterministically against local doubles across Linux, macOS, and Windows.
- **One owner for docs**: Keep [README.md](README.md) for humans, [SECURITY.md](SECURITY.md) for trust boundaries, `mise.toml` for tasks, and live `schema` output for operation contracts.

## Commands

- **Install & format**: `mise run install` (modules and Git hooks) and `mise run format` (Go, docs, and configs).
- **Offline CI gate**: `mise run all` (runs `check`, `test`, and `build`). List tasks via `mise tasks`.
- **Focused test**: `go test -race -count=1 ./...`
- **Regenerate manifests**: `mise run manifests` (refreshes `plugin.json` and `mcp.json`).
- **Online audit**: `mise run secure` (runs vulnerability, link, and workflow audits).
- **Pre-release**: Bump `Version` in `client.go`, run `mise run manifests` and `mise run all`, then push a signed `vX.Y.Z` tag.

## Layout

- **Root package (`.`)**: Pure Go `datagouv` SDK (`client.go`, `datasets.go`, `tabular.go`, `resources.go`), package docs (`doc.go`), and embedded assets (`embeds.go`).
- **`internal/app/` & `cmd/data-gouv-fr/`**: Per-group UAI operation wiring, CLI entrypoint, and cross-surface conformance tests.
- **`skills/` & `prompts/`**: Canonical Agent Skill (`skills/data-gouv-fr/SKILL.md`) and reusable prompt templates.
- **Generated manifests**: Deterministic `plugin.json` and `mcp.json` (never hand-edit).
- **Docs & tooling**: [README.md](README.md), [SECURITY.md](SECURITY.md), `mise.toml`, `.goreleaser.yaml`, `lefthook.yml`, `.github/workflows/`.

## Gotchas

- **Displayed resource cap**: Dataset responses cap listed resources at 10, while `resources list` and `resources download` read the full upstream payload.

## Upstream API

- **Catalog API v1 OpenAPI (Swagger)**: `https://www.data.gouv.fr/api/1/swagger.json` ([API reference](https://doc.data.gouv.fr/api/reference/))
- **Tabular API docs & per-resource Swagger**: [Tabular API docs](https://tabular-api.data.gouv.fr/api/doc) and `https://tabular-api.data.gouv.fr/api/resources/{resource_id}/swagger/`
