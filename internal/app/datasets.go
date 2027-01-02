package app

import (
	"errors"
	"time"

	"github.com/fmind/uai"

	datagouv "github.com/fmind/data-gouv-fr-uai"
)

func registerDatasets(a *uai.App, client *datagouv.Client) error {
	g := a.Group("datasets", "Search and inspect data.gouv.fr datasets").
		WithHTTPPrefix("/v1/datasets").
		WithAuth(uai.AuthSpec{Mode: uai.AuthOptional, Secrets: []string{datagouv.SecretAPIKeyName}}).
		WithResponseMeta(uai.ResponseMeta{CacheMaxAge: 5 * time.Minute})

	return errors.Join(
		uai.HandleRead(g, uai.OpSpec[datagouv.SearchDatasetsInput, uai.Page[datagouv.Dataset]]{
			ID:             "search",
			Summary:        "Search open datasets on data.gouv.fr",
			Description:    "Query the official data.gouv.fr Catalog API v1 with optional organization, tag, file format, sort, pagination, and field projection.",
			HTTPPath:       "/",
			SupportsFields: true,
			KeepRequired:   []string{"id"},
			CursorParam:    "page",
			Examples: []uai.Example{{
				Name:  "dvf-search",
				Input: map[string]any{"q": "dvf", "file_format": "csv", "sort": "-last_update", "page_size": 5}, //allow:dynamic-map UAI example input payload
			}},
		}, client.SearchDatasets),
		uai.HandleRead(g, uai.OpSpec[datagouv.GetDatasetInput, datagouv.Dataset]{
			ID:             "get",
			Summary:        "Get dataset metadata and resources by ID or slug",
			HTTPPath:       "/{id}",
			SupportsFields: true,
			KeepRequired:   []string{"id"},
		}, client.GetDataset),
	)
}
