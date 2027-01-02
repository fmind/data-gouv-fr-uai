package datagouv

import (
	"context"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/fmind/uai"
)

// ProfileTabularInput identifies a tabular resource whose schema profile to fetch.
type ProfileTabularInput struct {
	ResourceID string `json:"resource_id" jsonschema:"Tabular resource UUID or ID" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
}

// TabularColumn summarizes one detected column in a Tabular API resource profile.
type TabularColumn struct {
	Name       string  `json:"name"`
	Format     string  `json:"format"`
	PythonType string  `json:"python_type"`
	Score      float64 `json:"score"`
}

// TabularProfile summarizes the schema and structure of an indexed Tabular API resource.
type TabularProfile struct {
	ResourceID string          `json:"resource_id"`
	DatasetID  string          `json:"dataset_id,omitzero"`
	TotalLines int             `json:"total_lines"`
	Encoding   string          `json:"encoding,omitzero"`
	Separator  string          `json:"separator,omitzero"`
	Columns    []TabularColumn `json:"columns" uai:"nonnull"`
}

type tabularProfileColumnWire struct {
	Format     string  `json:"format"`
	PythonType string  `json:"python_type"`
	Score      float64 `json:"score"`
}

type tabularProfileBodyWire struct {
	Header     []string                            `json:"header"`
	Columns    map[string]tabularProfileColumnWire `json:"columns"`
	Encoding   string                              `json:"encoding"`
	Separator  string                              `json:"separator"`
	TotalLines int                                 `json:"total_lines"`
}

type tabularProfileWire struct {
	DatasetID string                  `json:"dataset_id"`
	Profile   *tabularProfileBodyWire `json:"profile"`
}

// ProfileTabular fetches the detected column schema, encoding, separator, and
// row count for a tabular-api.data.gouv.fr resource without sending any Catalog
// API key.
func (c *Client) ProfileTabular(ctx context.Context, in ProfileTabularInput) (TabularProfile, error) {
	if err := uai.ValidateInput(in); err != nil {
		return TabularProfile{}, err
	}
	rid, err := validateSafeID(in.ResourceID, "resource id")
	if err != nil {
		return TabularProfile{}, err
	}
	var resp tabularProfileWire
	if _, err := c.tabularHTTP.GetJSON(ctx, c.tabularBase+"/resources/"+rid+"/profile/", nil, &resp); err != nil {
		return TabularProfile{}, err
	}
	if resp.Profile == nil {
		return TabularProfile{}, uai.UpstreamError("unexpected data.gouv.fr tabular profile payload", nil)
	}
	return normalizeTabularProfile(rid, resp), nil
}

func normalizeTabularProfile(rid string, resp tabularProfileWire) TabularProfile {
	body := resp.Profile
	seen := make(map[string]struct{}, len(body.Header)+len(body.Columns))
	cols := make([]TabularColumn, 0, max(len(body.Header), len(body.Columns)))
	for _, rawName := range body.Header {
		if _, dup := seen[rawName]; dup {
			continue
		}
		seen[rawName] = struct{}{}
		meta := body.Columns[rawName]
		cols = append(cols, TabularColumn{
			Name:       rawName,
			Format:     strings.TrimSpace(meta.Format),
			PythonType: strings.TrimSpace(meta.PythonType),
			Score:      meta.Score,
		})
	}
	extra := make([]string, 0, len(body.Columns))
	for name := range body.Columns {
		if _, ok := seen[name]; !ok {
			extra = append(extra, name)
		}
	}
	slices.Sort(extra)
	for _, name := range extra {
		meta := body.Columns[name]
		cols = append(cols, TabularColumn{
			Name:       name,
			Format:     strings.TrimSpace(meta.Format),
			PythonType: strings.TrimSpace(meta.PythonType),
			Score:      meta.Score,
		})
	}
	return TabularProfile{
		ResourceID: rid,
		DatasetID:  strings.TrimSpace(resp.DatasetID),
		TotalLines: body.TotalLines,
		Encoding:   strings.TrimSpace(body.Encoding),
		Separator:  body.Separator,
		Columns:    cols,
	}
}

// QueryTabularInput queries structured rows from a tabular resource.
type QueryTabularInput struct {
	ResourceID string            `json:"resource_id" jsonschema:"Tabular resource UUID or ID" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	Filters    map[string]string `json:"filters,omitempty" jsonschema:"Optional Tabular API filter or sort query pairs (for example col__exact=val, col__contains=text, col__sort=desc)"`
	Page       int               `json:"page,omitzero" jsonschema:"1-based result page" uai:"min=1;max=1000"`
	PageSize   int               `json:"page_size,omitzero" jsonschema:"Rows per page (1-100)" uai:"min=1;max=100"`
}

type tabularLinksWire struct {
	Next string `json:"next"`
}

type tabularWire struct {
	Data  []map[string]any `json:"data"` //allow:dynamic-map tabular rows carry arbitrary dataset CSV/Parquet columns
	Meta  map[string]any   `json:"meta"` //allow:dynamic-map upstream tabular metadata is schema-less per resource
	Links tabularLinksWire `json:"links"`
}

// QueryTabular queries paginated rows from tabular-api.data.gouv.fr without
// sending any Catalog API key, returning a byte-bounded uai.Page supporting
// column projection (--fields) and cursor iteration (--jsonl --all-pages).
func (c *Client) QueryTabular(ctx context.Context, in QueryTabularInput) (uai.Page[map[string]any], error) { //allow:dynamic-map tabular rows carry arbitrary dataset CSV/Parquet columns
	if err := uai.ValidateInput(in); err != nil {
		return uai.Page[map[string]any]{}, err
	}
	rid, err := validateSafeID(in.ResourceID, "resource id")
	if err != nil {
		return uai.Page[map[string]any]{}, err
	}
	page := max(1, in.Page)
	pageSize := in.PageSize
	if pageSize == 0 {
		pageSize = 20
	}

	vals := url.Values{
		"page":      {strconv.Itoa(page)},
		"page_size": {strconv.Itoa(pageSize)},
	}
	for k, v := range in.Filters {
		cleanKey := strings.TrimSpace(k)
		if cleanKey == "" {
			return uai.Page[map[string]any]{}, uai.UsageError("tabular filter key must not be empty")
		}
		if strings.EqualFold(cleanKey, "page") || strings.EqualFold(cleanKey, "page_size") {
			return uai.Page[map[string]any]{}, uai.UsageError("use --page or --page-size instead of filters." + cleanKey)
		}
		vals.Set(cleanKey, v)
	}
	var resp tabularWire
	if _, err := c.tabularHTTP.GetJSON(ctx, c.tabularBase+"/resources/"+rid+"/data/?"+vals.Encode(), nil, &resp); err != nil {
		return uai.Page[map[string]any]{}, err
	}
	if resp.Data == nil {
		return uai.Page[map[string]any]{}, uai.UpstreamError("unexpected data.gouv.fr tabular payload", nil)
	}

	meta := make(map[string]any, len(resp.Meta)+1) //allow:dynamic-map upstream tabular metadata plus resource_id
	maps.Copy(meta, resp.Meta)
	meta["resource_id"] = rid

	var total *int
	if rawTotal, ok := resp.Meta["total"]; ok {
		switch n := rawTotal.(type) {
		case float64:
			v := int(n)
			total = &v
		case int:
			v := n
			total = &v
		}
	}

	var nextCursor string
	if strings.TrimSpace(resp.Links.Next) != "" {
		nextCursor = strconv.Itoa(page + 1)
	}
	return uai.Page[map[string]any]{
		Items:      resp.Data,
		Limit:      pageSize,
		Truncated:  nextCursor != "",
		Total:      total,
		NextCursor: nextCursor,
		Meta:       meta,
	}, nil
}
