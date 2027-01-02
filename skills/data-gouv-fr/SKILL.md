---
name: data-gouv-fr
description: "Search French open datasets on data.gouv.fr, inspect resources, query tabular rows, and download files locally."
license: MIT
---

# data.gouv.fr

Query France's official open-data portal through deterministic JSON commands instead of scraping web pages or downloading large files upfront.

Use the CLI or MCP stdio when you need local downloads, and query the Tabular API first whenever a slice of rows is enough.

## Workflow

### 1. Discover schemas and search datasets

- Check live operations and flags with `data-gouv-fr schema` before guessing parameters.
- Search datasets with `--fields`, optional `--organization`, `--tag`, `--file-format`, and `--sort`, and a small `--page-size`.

```bash
data-gouv-fr schema
data-gouv-fr schema --group datasets
data-gouv-fr datasets search --q "dvf" --file-format csv --sort -last_update --fields id,title,organization,organization_id,last_modified --page-size 10
```

### 2. Inspect a dataset, profile columns, and query rows

- Fetch one dataset by ID or slug to check its freshness and available resources.
- Inspect columns and row count with `tabular profile` before querying rows with `tabular query`.

```bash
data-gouv-fr datasets get --id <dataset-id> --fields id,title,resources,resource_count
data-gouv-fr tabular profile --resource-id <resource-id>
data-gouv-fr tabular query --resource-id <resource-id> --filters code_commune__exact=75056 --filters date_publication__sort=desc --fields commune,valeur --page-size 20
```

### 3. Download a resource file locally

- Preview the target path with `--dry-run` before writing a file to disk.
- Download full or non-tabular resources to a relative path inside the working directory.

```bash
data-gouv-fr resources download --dataset-id <dataset-id> --resource-id <resource-id> --output data/export.csv --dry-run
data-gouv-fr resources download --dataset-id <dataset-id> --resource-id <resource-id> --output data/export.csv
```

## Gotchas

- **Truncated resource lists**: Dataset responses cap listed resources at 10, so use `data-gouv-fr resources list --dataset-id <dataset-id>` to browse or filter the full list.
- **Tabular API coverage**: Only indexed CSV and Parquet resources support `tabular profile` and `tabular query`, while other formats return exit `5` and require a local download.
- **Optional Catalog API key**: Anonymous access works by default, and optional `DATA_GOUV_API_KEY` stays pinned to the Catalog API (set via env or XDG secret file, never flags).
- **Local-only downloads**: Remote HTTP and remote MCP servers hide `resources download` so they never write to server disk.

## Documentation

- [data-gouv-fr-uai repository](https://github.com/fmind/data-gouv-fr-uai)
- [data.gouv.fr portal](https://www.data.gouv.fr)
