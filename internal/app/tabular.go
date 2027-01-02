package app

import (
	"errors"
	"time"

	"github.com/fmind/uai"

	datagouv "github.com/fmind/data-gouv-fr-uai"
)

func registerTabular(a *uai.App, client *datagouv.Client) error {
	g := a.Group("tabular", "Query structured tabular resource rows").
		WithHTTPPrefix("/v1/tabular").
		WithResponseMeta(uai.ResponseMeta{CacheMaxAge: 5 * time.Minute})

	return errors.Join(
		uai.HandleRead(g, uai.OpSpec[datagouv.ProfileTabularInput, datagouv.TabularProfile]{
			ID:             "profile",
			Summary:        "Inspect columns, inferred types, and row count of a Tabular API resource",
			Description:    "Fetch the detected column schema and row count from tabular-api.data.gouv.fr before querying rows, without forwarding Catalog API credentials.",
			HTTPPath:       "/{resource_id}/profile",
			SupportsFields: true,
			KeepRequired:   []string{"resource_id"},
			Examples: []uai.Example{{
				Name:  "profile-resource",
				Input: map[string]any{"resource_id": "851d342f-9c96-41c1-924a-11a7a7aae8a6"}, //allow:dynamic-map UAI example input payload
			}},
		}, client.ProfileTabular),
		uai.HandleRead(g, uai.OpSpec[datagouv.QueryTabularInput, uai.Page[map[string]any]]{
			ID:             "query",
			Summary:        "Query rows from a data.gouv.fr Tabular API resource",
			Description:    "Fetch paginated structured rows from tabular-api.data.gouv.fr without forwarding Catalog API credentials.",
			HTTPPath:       "/{resource_id}",
			SupportsFields: true,
			CursorParam:    "page",
			Examples: []uai.Example{{
				Name:  "filter-departement",
				Input: map[string]any{"resource_id": "851d342f-9c96-41c1-924a-11a7a7aae8a6", "filters": map[string]string{"code_geo": "01"}, "page_size": 5}, //allow:dynamic-map UAI example input payload
			}},
		}, client.QueryTabular),
	)
}
