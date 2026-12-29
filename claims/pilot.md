# data.gouv.fr UAI Six-Surface Pilot

End-to-end black-box verification of all six UAI surfaces on github.com/fmind/data-gouv-fr-uai using uaitest.

| Total | Implemented | Todo | Skipped | Broken |
| ----: | ----------: | ---: | ------: | -----: |
|     5 |           5 |    0 |       0 |      0 |

## Overview

| Status        | ID                                                                                                                                                                    | Title                                                                                                                            | Source                                          |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------- |
| [implemented] | [PILOT-BUNDLES-AND-MANIFESTS](#pilot-bundles-and-manifests-embedded-skill-prompt-catalog-bfyaml-loop-asset-and-generated-pluginjsonmcpjsonserverjson-have-zero-drift) | Embedded skill, prompt catalog, bf.yaml loop asset, and generated plugin.json/mcp.json/server.json have zero drift               | [`claim_pilot_test.go`](../claim_pilot_test.go) |
| [implemented] | [PILOT-CLI-SURFACE](#pilot-cli-surface-compiled-binary-and-runner-expose-json-cli---fields-kv-filters-schema-manifest-check-dry-run-downloads-and-semantic-exits)     | Compiled binary and runner expose JSON CLI, --fields, k=v filters, schema, manifest check, dry-run downloads, and semantic exits | [`claim_pilot_test.go`](../claim_pilot_test.go) |
| [implemented] | [PILOT-DUAL-HTTP](#pilot-dual-http-dual-http-serves-openapi-310-api-agent-discovery-and-isolates-catalog-and-tabular-in-api-native-proxy)                             | Dual HTTP serves OpenAPI 3.1.0 api-agent discovery and isolates /catalog and /tabular in api-native proxy                        | [`claim_pilot_test.go`](../claim_pilot_test.go) |
| [implemented] | [PILOT-MCP-SURFACE](#pilot-mcp-surface-live-mcp-client-negotiates-2026-07-28-and-2025-11-25-across-stateless-json-and-streamable-sse-modes)                           | Live MCP client negotiates 2026-07-28 and 2025-11-25 across stateless-json and streamable-sse modes                              | [`claim_pilot_test.go`](../claim_pilot_test.go) |
| [implemented] | [PILOT-PURE-SDK](#pilot-pure-sdk-pure-go-sdk-isolates-catalog-credentials-from-tabular-confines-downloads-to-0600-osroot-and-compiles-zero-transport-bloat)           | Pure Go SDK isolates Catalog credentials from Tabular, confines downloads to 0600 os.Root, and compiles zero transport bloat     | [`claim_pilot_test.go`](../claim_pilot_test.go) |

## PILOT-BUNDLES-AND-MANIFESTS: Embedded skill, prompt catalog, bf.yaml loop asset, and generated plugin.json/mcp.json/server.json have zero drift

Validates skills/data-gouv-fr/ (including assets/bf-loop.yaml), prompts/dataset-audit.md dry-render, built-in CLI manifest check, and uaitest.VerifyManifests.

Records:

- `manifests_zero_drift`: `["plugin.json","mcp.json","server.json"]`

Status: [implemented] | Source: [`claim_pilot_test.go`](../claim_pilot_test.go) | Tags: `prompts` `security` `skills`

## PILOT-CLI-SURFACE: Compiled binary and runner expose JSON CLI, --fields, k=v filters, schema, manifest check, dry-run downloads, and semantic exits

Verifies root domain verbs, compact projected JSON, repeatable k=v filters, schema introspection, dry-run download preview, built-in manifest check, skill/prompt checks, and compiled binary execution.

Steps:

- [x] Execute domain commands, uaitest.VerifyCLI, --fields projection, k=v --filters, dry-run download, and semantic exit 5
- [x] Compile cmd/data-gouv-fr binary and verify schema, skill check, prompt render, and bash completion

Records:

- `compiled_binary_verified`: `true`

Status: [implemented] | Source: [`claim_pilot_test.go`](../claim_pilot_test.go) | Tags: `cli`

## PILOT-DUAL-HTTP: Dual HTTP serves OpenAPI 3.1.0 api-agent discovery and isolates /catalog and /tabular in api-native proxy

Uses uaitest.VerifyAgentHTTP and uaitest.VerifyNativeProxy to verify discovery, headers, typed endpoints, per-origin credential isolation, and traversal blocks.

Steps:

- [x] Verify api-agent discovery stack and typed endpoints via uaitest
- [x] Verify api-native isolates /catalog X-API-KEY from /tabular and rejects traversal and mutations

Records:

- `dual_http_verified`: `true`

Status: [implemented] | Source: [`claim_pilot_test.go`](../claim_pilot_test.go) | Tags: `http` `proxy` `security`

## PILOT-MCP-SURFACE: Live MCP client negotiates 2026-07-28 and 2025-11-25 across stateless-json and streamable-sse modes

Uses uaitest.VerifyMCPMatrix to verify live sdkmcp.Client tool calls, skill:// resources, and dataset-audit prompts under short WriteTimeout.

Records:

- `mcp_matrix_verified`: `["stateless-json@2026-07-28","stateless-json@2025-11-25","streamable-sse@2026-07-28","streamable-sse@2025-11-25"]`

Status: [implemented] | Source: [`claim_pilot_test.go`](../claim_pilot_test.go) | Tags: `mcp`

## PILOT-PURE-SDK: Pure Go SDK isolates Catalog credentials from Tabular, confines downloads to 0600 os.Root, and compiles zero transport bloat

Verifies SearchDatasets, GetDataset, QueryTabular (zero X-API-KEY leakage), DownloadResource (0600 + SHA-256 receipt), and uaitest.VerifyPureSDKIsolation.

Steps:

- [x] Query Catalog and Tabular verifying X-API-KEY stays strictly on Catalog
- [x] Download resource into confined os.Root with 0600 mode and verify pure SDK dependency isolation

Records:

- `pure_sdk_isolated`: `true`

Status: [implemented] | Source: [`claim_pilot_test.go`](../claim_pilot_test.go) | Tags: `sdk` `security`
