package app

import (
	"context"
	"errors"
	"time"

	"github.com/fmind/uai"

	datagouv "github.com/fmind/data-gouv-fr-uai"
)

func registerResources(a *uai.App, client *datagouv.Client, dlDir string) error {
	g := a.Group("resources", "List and safely download dataset resource files").
		WithHTTPPrefix("/v1/resources").
		WithAuth(uai.AuthSpec{Mode: uai.AuthOptional, Secrets: []string{datagouv.SecretAPIKeyName}}).
		WithResponseMeta(uai.ResponseMeta{CacheMaxAge: 5 * time.Minute})

	return errors.Join(
		uai.HandleRead(g, uai.OpSpec[datagouv.ListResourcesInput, uai.Page[datagouv.Resource]]{
			ID:             "list",
			Summary:        "List dataset resources with pagination and optional format filtering",
			Description:    "Return a bounded page of resources for a dataset ID or slug beyond the 10-resource cap on datasets get.",
			HTTPPath:       "/{dataset_id}",
			SupportsFields: true,
			KeepRequired:   []string{"id"},
			CursorParam:    "page",
			Examples: []uai.Example{{
				Name:  "list-csv-resources",
				Input: map[string]any{"dataset_id": "5c4ae55a634f4117716d5656", "file_format": "csv", "page_size": 20}, //allow:dynamic-map UAI example input payload
			}},
		}, client.ListResources),
		uai.HandleWrite(g, uai.OpSpec[datagouv.DownloadResourceInput, uai.DownloadReceipt]{
			ID:          "download",
			Summary:     "Download a dataset resource file safely via os.Root and emit a JSON receipt",
			Annotations: uai.Mutating().AsIdempotent(),
			LocalOnly:   true,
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
		}),
	)
}
