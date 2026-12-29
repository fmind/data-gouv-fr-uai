---
name: data-gouv-fr
description: Search French open datasets on data.gouv.fr, inspect resources, query Tabular API rows, and download files safely via CLI, MCP, or HTTP.
---

# data.gouv.fr Agent Skill

Use `data-gouv-fr` to search datasets on France's official open-data portal (`www.data.gouv.fr`), inspect resource lists, query structured rows on `tabular-api.data.gouv.fr`, and download resource files safely with JSON receipts.

## Recommended Workflow

1. **Discover datasets with compact field masks**: `data-gouv-fr datasets search --q "dvf" --fields id,title,organization,last_modified --page-size 10`
2. **Inspect one dataset and its resources**: `data-gouv-fr datasets get --id <dataset-id> --fields id,title,resources,resource_count`
3. **Query tabular rows directly without downloading huge CSVs**: `data-gouv-fr tabular query --resource-id <resource-id> --page 1 --page-size 20`
4. **Download a resource file safely (0600, os.Root confined)**: `data-gouv-fr resources download --dataset-id <dataset-id> --resource-id <resource-id> --output data/export.csv`

## Credentials & Security

- Catalog endpoints work anonymously. Set `DATA_GOUV_API_KEY` (env or `0600` XDG secret file) only when higher Catalog quotas are needed.
- Never pass secrets on CLI flags. `DATA_GOUV_API_KEY` is strictly pinned to `www.data.gouv.fr` and never sent to `tabular-api.data.gouv.fr`.
- Inspect schemas live via `data-gouv-fr schema` or `data-gouv-fr schema datasets.search`.

## References

- [API & Surface Reference](references/api.md)
- [Brain Framework Loop Template](assets/bf-loop.yaml)
