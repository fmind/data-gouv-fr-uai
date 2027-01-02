package app

import (
	"context"
	"errors"

	"github.com/fmind/uai"

	datagouv "github.com/fmind/data-gouv-fr-uai"
)

func registerResources(a *uai.App, client *datagouv.Client, dlDir string) error {
	g := a.Group("resources", "Download dataset resource files safely").
		WithAuth(uai.AuthSpec{Mode: uai.AuthOptional, Secrets: []string{datagouv.SecretAPIKeyName}})

	return errors.Join(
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
