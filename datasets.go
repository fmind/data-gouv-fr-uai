package datagouv

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/fmind/uai"
)

// Resource summarizes one dataset resource file on data.gouv.fr.
type Resource struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Format string `json:"format"`
	URL    string `json:"url,omitzero"`
}

// Dataset holds normalized metadata for a data.gouv.fr dataset.
type Dataset struct {
	ID                 string     `json:"id"`
	Title              string     `json:"title"`
	Organization       string     `json:"organization"`
	LastModified       string     `json:"last_modified"`
	Page               string     `json:"page"`
	Resources          []Resource `json:"resources" uai:"nonnull"`
	ResourceCount      int        `json:"resource_count"`
	ResourcesTruncated bool       `json:"resources_truncated"`
}

// SearchDatasetsInput filters catalog dataset search queries.
type SearchDatasetsInput struct {
	Query    string `json:"q" jsonschema:"Full-text search query" uai:"minlen=1;maxlen=200"`
	Page     int    `json:"page,omitzero" jsonschema:"1-based result page" uai:"min=1;max=1000"`
	PageSize int    `json:"page_size,omitzero" jsonschema:"Results per page (1-50)" uai:"min=1;max=50"`
}

// GetDatasetInput identifies a dataset by ID or slug.
type GetDatasetInput struct {
	ID string `json:"id" jsonschema:"Dataset ID or slug" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
}

type resourceWire struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Format string `json:"format"`
	URL    string `json:"url"`
}

type datasetWire struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Organization struct {
		Name string `json:"name"`
	} `json:"organization"`
	LastModified string         `json:"last_modified"`
	Page         string         `json:"page"`
	Resources    []resourceWire `json:"resources"`
}

type searchWire struct {
	Data     []datasetWire `json:"data"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
	NextPage string        `json:"next_page"`
}

// SearchDatasets queries the data.gouv.fr Catalog API v1 and returns a bounded Page.
func (c *Client) SearchDatasets(ctx context.Context, in SearchDatasetsInput) (uai.Page[Dataset], error) {
	if err := uai.ValidateInput(in); err != nil {
		return uai.Page[Dataset]{}, err
	}
	q := strings.TrimSpace(in.Query)
	if q == "" {
		return uai.Page[Dataset]{}, uai.UsageError("search query must not be empty")
	}
	page := max(1, in.Page)
	pageSize := in.PageSize
	if pageSize == 0 {
		pageSize = 20
	}

	vals := url.Values{
		"q":         {q},
		"page":      {strconv.Itoa(page)},
		"page_size": {strconv.Itoa(pageSize)},
	}
	var resp searchWire
	if _, err := c.catalogHTTP.GetJSON(ctx, c.catalogBase+"/datasets/?"+vals.Encode(), nil, &resp); err != nil {
		return uai.Page[Dataset]{}, err
	}
	if resp.Data == nil {
		return uai.Page[Dataset]{}, uai.UpstreamError("unexpected data.gouv.fr datasets payload", nil)
	}

	items := make([]Dataset, 0, len(resp.Data))
	for _, wire := range resp.Data {
		items = append(items, normalizeDataset(wire))
	}
	total := resp.Total
	var nextCursor string
	if resp.NextPage != "" {
		nextCursor = strconv.Itoa(page + 1)
	}
	return uai.Page[Dataset]{
		Items:      items,
		Limit:      pageSize,
		Truncated:  nextCursor != "",
		Total:      &total,
		NextCursor: nextCursor,
	}, nil
}

// GetDataset retrieves metadata and normalized resources for a dataset ID or slug.
func (c *Client) GetDataset(ctx context.Context, in GetDatasetInput) (Dataset, error) {
	if err := uai.ValidateInput(in); err != nil {
		return Dataset{}, err
	}
	wire, err := c.getDatasetRaw(ctx, in.ID)
	if err != nil {
		return Dataset{}, err
	}
	return normalizeDataset(wire), nil
}

func (c *Client) getDatasetRaw(ctx context.Context, rawID string) (datasetWire, error) {
	id, err := validateSafeID(rawID, "dataset id")
	if err != nil {
		return datasetWire{}, err
	}
	var wire datasetWire
	if _, err := c.catalogHTTP.GetJSON(ctx, c.catalogBase+"/datasets/"+id+"/", nil, &wire); err != nil {
		return datasetWire{}, err
	}
	if wire.ID == "" {
		return datasetWire{}, uai.UpstreamError("unexpected data.gouv.fr dataset payload", nil)
	}
	return wire, nil
}

func normalizeDataset(wire datasetWire) Dataset {
	limit := min(len(wire.Resources), maxResourcesPerEntry)
	resources := make([]Resource, 0, limit)
	for _, r := range wire.Resources[:limit] {
		resources = append(resources, Resource{
			ID:     r.ID,
			Title:  strings.TrimSpace(r.Title),
			Format: strings.ToLower(strings.TrimSpace(r.Format)),
			URL:    strings.TrimSpace(r.URL),
		})
	}
	return Dataset{
		ID:                 wire.ID,
		Title:              strings.TrimSpace(wire.Title),
		Organization:       strings.TrimSpace(wire.Organization.Name),
		LastModified:       wire.LastModified,
		Page:               wire.Page,
		Resources:          resources,
		ResourceCount:      len(wire.Resources),
		ResourcesTruncated: len(wire.Resources) > limit,
	}
}

func validateSafeID(raw, label string) (string, error) {
	clean := strings.TrimSpace(raw)
	if len(clean) < 4 || len(clean) > 128 || strings.Contains(clean, "..") {
		return "", uai.UsageError("invalid " + label)
	}
	for _, r := range clean {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.'
		if !ok {
			return "", uai.UsageError("invalid " + label)
		}
	}
	return clean, nil
}
