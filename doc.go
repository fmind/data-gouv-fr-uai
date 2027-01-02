// Package datagouv provides a pure Go SDK for France's open-data platform
// (www.data.gouv.fr Catalog API v1, tabular-api.data.gouv.fr, and confined
// resource downloads), plus embedded Agent Skill and Prompt assets projected
// via Universal Agent Interface (github.com/fmind/uai).
//
// Core SDK callers import only this root package and pull only
// github.com/fmind/uai's two direct runtime dependencies, with zero CLI, MCP,
// or HTTP server packages.
//
// # Quick Start
//
//	client, err := datagouv.NewClient(datagouv.Options{})
//	if err != nil {
//		return err
//	}
//	page, err := client.SearchDatasets(ctx, datagouv.SearchDatasetsInput{
//		Query:    "dvf",
//		PageSize: 5,
//	})
//
// Construct a client with [NewClient], then call [Client.SearchDatasets],
// [Client.GetDataset], [Client.ListResources], [Client.ProfileTabular],
// [Client.QueryTabular], or [Client.DownloadResource].
// [Version] is the single source of truth for the SDK User-Agent, CLI version,
// and plugin manifests. Use [SkillFS] and [PromptFS] to embed or project the
// canonical skill under skills/data-gouv-fr/ and prompt templates under prompts/.
package datagouv
