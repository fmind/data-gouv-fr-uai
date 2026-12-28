// Package app wires the pure Go datagouv SDK onto a uai.App with embedded
// skills, prompts, and declared multi-origin proxy metadata.
package app

import (
	"context"
	"net/http"
	"time"

	"github.com/fmind/uai"

	datagouv "github.com/fmind/data-gouv-fr-uai"
)

// Options customizes the wired UAI App (used by cmd/data-gouv-fr and tests).
type Options struct {
	Version     string
	DownloadDir string
	ClientOpts  datagouv.Options
}

// New constructs and validates the data-gouv-fr uai.App projecting Catalog,
// Tabular, and confined resource downloads across all six UAI surfaces.
func New(opts Options) (*uai.App, error) {
	ver := opts.Version
	if ver == "" {
		ver = "0.0.0-dev"
	}
	dlDir := opts.DownloadDir
	if dlDir == "" {
		dlDir = "."
	}
	clientOpts := opts.ClientOpts
	client, err := datagouv.NewClient(clientOpts)
	if err != nil {
		return nil, err
	}

	catBase := clientOpts.CatalogBaseURL
	if catBase == "" {
		catBase = datagouv.CatalogBaseURL
	}
	tabBase := clientOpts.TabularBaseURL
	if tabBase == "" {
		tabBase = datagouv.TabularBaseURL
	}

	a := uai.NewApp("data-gouv-fr", ver, "Universal Agentic Interface for France's data.gouv.fr open-data platform")
	a.Title = "data.gouv.fr UAI"
	a.Homepage = "https://github.com/fmind/data-gouv-fr-uai"
	a.Repository = "https://github.com/fmind/data-gouv-fr-uai"
	a.License = "MIT"
	a.AuthorName = "Médéric Hurier (Fmind)"
	a.AuthorEmail = "github@fmind.dev"
	a.Keywords = []string{"data-gouv-fr", "opendata", "france", "uai", "mcp", "cli"}
	a.SkillFS = datagouv.SkillFS
	a.PromptsFS = datagouv.PromptsFS
	a.Origins = []uai.Origin{
		{
			Name:        "catalog",
			BaseURL:     catBase,
			MountPrefix: "/catalog",
			SecretName:  datagouv.SecretAPIKeyName,
			AuthHeader:  "X-API-KEY",
		},
		{
			Name:        "tabular",
			BaseURL:     tabBase,
			MountPrefix: "/tabular",
		},
	}

	if err := registerOperations(a, client, dlDir); err != nil {
		return nil, err
	}
	if err := a.Validate(); err != nil {
		return nil, err
	}
	return a, nil
}

func registerOperations(a *uai.App, client *datagouv.Client, dlDir string) error {
	if err := uai.Handle(a, uai.OpSpec[datagouv.SearchDatasetsInput, uai.Page[datagouv.Dataset]]{
		ID:             "datasets.search",
		Summary:        "Search open datasets on data.gouv.fr",
		Description:    "Query the official data.gouv.fr Catalog API v1 with bounded pagination and optional field projection.",
		CLIPath:        []string{"datasets", "search"},
		HTTPMethod:     http.MethodGet,
		HTTPPath:       "/v1/datasets",
		Annotations:    uai.ReadOnlyAnnotations(),
		Auth:           uai.AuthSpec{Mode: uai.AuthOptional, Secrets: []string{datagouv.SecretAPIKeyName}},
		SupportsFields: true,
		KeepRequired:   []string{"id"},
		CursorParam:    "page",
		Examples: []uai.Example{{
			Name:  "dvf-search",
			Input: map[string]any{"q": "dvf", "page_size": 5},
		}},
	}, func(ctx context.Context, in datagouv.SearchDatasetsInput) (uai.Page[datagouv.Dataset], error) {
		uai.SetResponseMeta(ctx, uai.ResponseMeta{CacheMaxAge: 5 * time.Minute})
		return client.SearchDatasets(ctx, in)
	}); err != nil {
		return err
	}

	if err := uai.Handle(a, uai.OpSpec[datagouv.GetDatasetInput, datagouv.Dataset]{
		ID:             "datasets.get",
		Summary:        "Get dataset metadata and resources by ID or slug",
		CLIPath:        []string{"datasets", "get"},
		HTTPMethod:     http.MethodGet,
		HTTPPath:       "/v1/datasets/{id}",
		Annotations:    uai.ReadOnlyAnnotations(),
		Auth:           uai.AuthSpec{Mode: uai.AuthOptional, Secrets: []string{datagouv.SecretAPIKeyName}},
		SupportsFields: true,
		KeepRequired:   []string{"id"},
	}, func(ctx context.Context, in datagouv.GetDatasetInput) (datagouv.Dataset, error) {
		uai.SetResponseMeta(ctx, uai.ResponseMeta{CacheMaxAge: 5 * time.Minute})
		return client.GetDataset(ctx, in)
	}); err != nil {
		return err
	}

	if err := uai.Handle(a, uai.OpSpec[datagouv.QueryTabularInput, datagouv.TabularResult]{
		ID:          "tabular.query",
		Summary:     "Query rows from a data.gouv.fr Tabular API resource",
		Description: "Fetch paginated structured rows from tabular-api.data.gouv.fr without forwarding Catalog API credentials.",
		CLIPath:     []string{"tabular", "query"},
		HTTPMethod:  http.MethodGet,
		HTTPPath:    "/v1/tabular/{resource_id}",
		Annotations: uai.ReadOnlyAnnotations(),
		Examples: []uai.Example{{
			Name:  "filter-departement",
			Input: map[string]any{"resource_id": "851d342f-9c96-41c1-924a-11a7a7aae8a6", "filters": map[string]string{"code_geo": "01"}, "page_size": 5},
		}},
	}, func(ctx context.Context, in datagouv.QueryTabularInput) (datagouv.TabularResult, error) {
		uai.SetResponseMeta(ctx, uai.ResponseMeta{CacheMaxAge: 5 * time.Minute})
		return client.QueryTabular(ctx, in)
	}); err != nil {
		return err
	}

	return uai.Handle(a, uai.OpSpec[datagouv.DownloadResourceInput, uai.DownloadReceipt]{
		ID:          "resources.download",
		Summary:     "Download a dataset resource file safely via os.Root and emit a JSON receipt",
		CLIPath:     []string{"resources", "download"},
		HTTPMethod:  http.MethodPost,
		HTTPPath:    "/v1/resources/download",
		Annotations: uai.MutatingAnnotations(false, true),
		Auth:        uai.AuthSpec{Mode: uai.AuthOptional, Secrets: []string{datagouv.SecretAPIKeyName}},
		DryRun: func(_ context.Context, in datagouv.DownloadResourceInput) (uai.DryRunResult, error) {
			return uai.DryRunResult{
				DryRun: true,
				PlannedActions: []uai.DryRunAction{{
					Action:  "DOWNLOAD",
					Target:  in.Output,
					Summary: "Download dataset " + in.DatasetID + " resource " + in.ResourceID + " via os.Root",
				}},
			}, nil
		},
	}, func(ctx context.Context, in datagouv.DownloadResourceInput) (uai.DownloadReceipt, error) {
		return client.DownloadResource(ctx, dlDir, in)
	})
}
