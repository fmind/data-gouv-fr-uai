---
name: data-gouv-fr
description: Search French open datasets on data.gouv.fr, inspect resources, query Tabular API rows, and download files safely via CLI, MCP, or HTTP.
---

# data.gouv.fr Agent Skill

Use `data-gouv-fr` to search datasets on France's official open-data portal (`www.data.gouv.fr`), inspect resource metadata, query structured CSV/Parquet rows on `tabular-api.data.gouv.fr`, and download resource files safely on local CLI or `mcp stdio`.

## Recommended Workflow

1. **Discover schemas live**: Run `data-gouv-fr schema` (or `data-gouv-fr schema --group datasets` / `data-gouv-fr schema <op-id>`) for exact flags, filters, and output contracts.
2. **Search datasets with compact field masks**: `data-gouv-fr datasets search --q "dvf" --fields id,title,organization,last_modified --page-size 10`
3. **Inspect one dataset and its resources**: `data-gouv-fr datasets get --id <dataset-id> --fields id,title,resources,resource_count`
4. **Query tabular rows directly without downloading large CSVs**: `data-gouv-fr tabular query --resource-id <resource-id> --fields commune,valeur --page-size 20` (supports `--jsonl --all-pages`)
5. **Download a resource file locally (0600, os.Root confined)**: `data-gouv-fr resources download --dataset-id <dataset-id> --resource-id <resource-id> --output data/export.csv`

## Domain Quirks & Security

- **Truncated resource lists**: `datasets get` displays at most 10 normalized resources (`resources_truncated: true` when more exist), while `resources download` still resolves any resource ID from the full upstream dataset payload.
- **Tabular availability**: Only CSV and Parquet resources indexed by data.gouv.fr's Tabular API return rows on `tabular query`; other formats return `not_found` (exit `5`) and require `resources download`.
- **Origin-pinned credentials**: Catalog endpoints work anonymously. Set `DATA_GOUV_API_KEY` (env or `0600` XDG secret file, never CLI flags) only when higher Catalog quotas are needed; it stays strictly pinned to `www.data.gouv.fr` and is never sent to `tabular-api.data.gouv.fr` or download hosts.
- **Local-only downloads**: `resources download` writes to local disk via `os.Root` and is intentionally excluded from remote `api agent` and `mcp http` servers.
