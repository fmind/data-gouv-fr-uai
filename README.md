<p align="center">
  <img
    src=".github/assets/banner.svg"
    alt="data-gouv-fr-uai: France's open-data portal for Go, CLI, and AI agents"
    width="760"
  >
</p>

# data-gouv-fr-uai

[![CI](https://github.com/fmind/data-gouv-fr-uai/actions/workflows/ci.yml/badge.svg)](https://github.com/fmind/data-gouv-fr-uai/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/fmind/data-gouv-fr-uai.svg)](https://pkg.go.dev/github.com/fmind/data-gouv-fr-uai) [![Release](https://img.shields.io/github/v/release/fmind/data-gouv-fr-uai?color=174EA6)](https://github.com/fmind/data-gouv-fr-uai/releases) [![Go](https://img.shields.io/badge/Go-1.27-174EA6?logo=go)](https://go.dev/) [![License: MIT](https://img.shields.io/badge/License-MIT-174EA6.svg)](LICENSE)

Query France's open-data portal ([data.gouv.fr](https://www.data.gouv.fr)) from Go, your terminal, or any AI agent.

Search Catalog v1 and query tabular rows directly without scraping or downloading full files.

Built with [UAI](https://github.com/fmind/uai), it ships SDK, CLI, MCP, HTTP, skill, and prompts in one binary.

```mermaid
flowchart LR
  accTitle: data-gouv-fr-uai architecture
  accDescr: Three data.gouv.fr upstream origins feed the pure Go SDK, which projects CLI, MCP, HTTP API, and embedded skill surfaces.
  Catalog["Catalog API v1"] --> SDK["Go SDK (datagouv)"]
  Tabular["Tabular API"] --> SDK
  Files["Resource Hosts"] --> SDK

  SDK --> CLI["Agent-First CLI"]
  SDK --> MCP["Stateless MCP"]
  SDK --> HTTP["Curated HTTP API"]
  SDK --> Assets["Skill and Prompts"]
```

## Features

- **Catalog and Tabular**: Search datasets, list resources, and filter CSV or Parquet rows.
- **Pure Go SDK**: Lightweight `datagouv` package with zero CLI, MCP, or HTTP server dependencies.
- **Agent-first CLI**: Compact JSON output, `--fields` masks, `--jsonl --all-pages`, and live `schema`.
- **Stateless MCP and HTTP**: Run `mcp stdio`, `mcp http`, or OpenAPI 3.1 via `api agent`.
- **Skills and plugins**: Embedded Agent Skill, `dataset-audit` prompt, `plugin.json`, and `mcp.json`.

## Install

Install with completions on macOS or Linux via [Homebrew](https://github.com/fmind/homebrew-tap):

```bash
brew install fmind/tap/data-gouv-fr
```

Install on Windows via [Scoop](https://github.com/fmind/scoop-bucket):

```powershell
scoop bucket add fmind https://github.com/fmind/scoop-bucket
scoop install fmind/data-gouv-fr
```

Run directly with Go 1.27 or add the Go SDK to your module:

```bash
go run github.com/fmind/data-gouv-fr-uai/cmd/data-gouv-fr@latest --version
go get github.com/fmind/data-gouv-fr-uai
```

## Usage

### CLI

```bash
# Search datasets with filters and inspect metadata
data-gouv-fr datasets search --q dvf --file-format csv --sort -last_update --fields id,title,organization --page-size 5
data-gouv-fr datasets get --id 5c4ae55a634f4117716d5656 --fields id,title,resource_count

# List all CSV resources beyond the 10-resource summary cap
data-gouv-fr resources list --dataset-id 5c4ae55a634f4117716d5656 --file-format csv --page-size 10

# Profile columns, then query indexed CSV or Parquet rows without downloading the full file
data-gouv-fr tabular profile --resource-id 851d342f-9c96-41c1-924a-11a7a7aae8a6
data-gouv-fr tabular query --resource-id 851d342f-9c96-41c1-924a-11a7a7aae8a6 --filters code_geo=01 --page-size 5

# Preview and download a resource inside the current working directory
data-gouv-fr resources download --dataset-id 5c4ae55a634f4117716d5656 --resource-id <resource-id> --output data/dvf.csv --dry-run
```

Use `data-gouv-fr --help` for flags, `schema` for contracts, and [SKILL.md](skills/data-gouv-fr/SKILL.md) for workflows.

### MCP and HTTP

```bash
data-gouv-fr mcp stdio                                       # Local MCP server for desktop hosts and IDEs
data-gouv-fr mcp http --listen 127.0.0.1:8080                # Stateless Streamable HTTP MCP server
data-gouv-fr api agent --listen 127.0.0.1:8080 --mount-mcp   # OpenAPI 3.1, /llms.txt, RFC 9457, and /mcp
```

Anonymous access works by default, and optional `DATA_GOUV_API_KEY` stays pinned to Catalog.

Remote servers hide local downloads (see [SECURITY.md](SECURITY.md) for trust boundaries).

### Go SDK

Inspect the package quickstart, client options, and methods offline with `go doc`:

```bash
go doc github.com/fmind/data-gouv-fr-uai
```

Or browse the hosted [Go Reference](https://pkg.go.dev/github.com/fmind/data-gouv-fr-uai).

## Development

| Task                 | Purpose                                             |
| :------------------- | :-------------------------------------------------- |
| `mise run install`   | Download Go modules and install Git hooks           |
| `mise run format`    | Format Go sources, docs, and config files           |
| `mise run all`       | Run static checks, `-race` tests, and build         |
| `mise run manifests` | Regenerate `plugin.json` and `mcp.json`             |
| `mise run secure`    | Run online vulnerability, link, and workflow audits |

Run `mise tasks` for the full list.

## AI Agents

- **Skill and prompts**: Run `data-gouv-fr skill show` and `data-gouv-fr prompt list`.
- **JSON Schemas**: Run `data-gouv-fr schema` or `schema datasets.search` for live contracts.
- **MCP server**: Load [plugin.json](plugin.json) ([mcp.json](mcp.json)) to launch `data-gouv-fr mcp stdio`.
- **HTTP API**: Run `data-gouv-fr api agent --mount-mcp` for OpenAPI 3.1, `/llms.txt`, and `/mcp`.
- **Go SDK and rules**: Run `go doc github.com/fmind/data-gouv-fr-uai` and read [AGENTS.md](AGENTS.md).

## Security

Report vulnerabilities via the [security policy](https://github.com/fmind/data-gouv-fr-uai/security/policy) (see [SECURITY.md](SECURITY.md) for trust boundaries).

## License

[MIT](LICENSE) © Médéric Hurier (Fmind)
