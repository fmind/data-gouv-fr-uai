# data.gouv.fr API & UAI Surface Reference

## Upstream Origins

| Origin  | Base URL                               | Auth                                       | Proxy Prefix |
| :------ | :------------------------------------- | :----------------------------------------- | :----------- |
| Catalog | `https://www.data.gouv.fr/api/1`       | Optional `X-API-KEY` (`DATA_GOUV_API_KEY`) | `/catalog`   |
| Tabular | `https://tabular-api.data.gouv.fr/api` | None (never receives Catalog API key)      | `/tabular`   |

## Operations

- `datasets.search` (`datasets search`, `GET /v1/datasets`): Full-text dataset search with `--fields` and bounded `Page[Dataset]`.
- `datasets.get` (`datasets get`, `GET /v1/datasets/{id}`): Dataset metadata with up to 10 normalized resources and truncation indicator.
- `tabular.query` (`tabular query`, `GET /v1/tabular/{resource_id}`): Paginated structured rows from `tabular-api.data.gouv.fr`.
- `resources.download` (`resources download`, `POST /v1/resources/download`): Confined `os.Root` (`0600`) download emitting `{path, bytes, sha256, content_type}`.

## Surfaces

- **CLI**: `data-gouv-fr datasets search --q dvf --fields id,title`
- **MCP**: `data-gouv-fr mcp stdio` or `data-gouv-fr mcp http --mode stateless-json`
- **HTTP Agent API**: `data-gouv-fr api agent --listen 127.0.0.1:8080`
- **HTTP Native Proxy (opt-in)**: `data-gouv-fr api native --listen 127.0.0.1:8081`
