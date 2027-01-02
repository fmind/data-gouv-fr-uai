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
	OrganizationID     string     `json:"organization_id,omitzero"`
	LastModified       string     `json:"last_modified"`
	Page               string     `json:"page"`
	Resources          []Resource `json:"resources" uai:"nonnull"`
	ResourceCount      int        `json:"resource_count"`
	ResourcesTruncated bool       `json:"resources_truncated"`
}

// SearchDatasetsInput filters catalog dataset search queries.
type SearchDatasetsInput struct {
	Query        string   `json:"q,omitzero" jsonschema:"Full-text search query (optional when organization or tag is set)" uai:"minlen=1;maxlen=200"`
	Organization string   `json:"organization,omitzero" jsonschema:"Optional publishing organization ID" uai:"minlen=1;maxlen=64;pattern=^[A-Za-z0-9_-]{1,64}$"`
	Tag          []string `json:"tag,omitzero" jsonschema:"Optional dataset tag filter(s)"`
	FileFormat   string   `json:"file_format,omitzero" jsonschema:"Optional resource file format filter (for example csv or parquet)" uai:"minlen=1;maxlen=32;pattern=^[A-Za-z0-9][A-Za-z0-9._+-]{0,31}$"`
	Sort         string   `json:"sort,omitzero" jsonschema:"Optional sort order (title, created, last_update, reuses, followers, views, prefix with - for descending)" uai:"enum=title|-title|created|-created|last_update|-last_update|reuses|-reuses|followers|-followers|views|-views"`
	Page         int      `json:"page,omitzero" jsonschema:"1-based result page" uai:"min=1;max=1000"`
	PageSize     int      `json:"page_size,omitzero" jsonschema:"Results per page (1-50)" uai:"min=1;max=50"`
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
		ID   string `json:"id"`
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
	if in.Query != "" && q == "" {
		return uai.Page[Dataset]{}, uai.UsageError("search query must not be empty")
	}
	org := strings.TrimSpace(in.Organization)
	if in.Organization != "" && org == "" {
		return uai.Page[Dataset]{}, uai.UsageError("organization must not be empty")
	}
	if len(in.Tag) > 10 {
		return uai.Page[Dataset]{}, uai.UsageError("at most 10 tags may be specified")
	}
	tags := make([]string, 0, len(in.Tag))
	for _, rawTag := range in.Tag {
		tag := strings.TrimSpace(rawTag)
		if tag == "" {
			return uai.Page[Dataset]{}, uai.UsageError("tag must not be empty")
		}
		if len(tag) > 64 {
			return uai.Page[Dataset]{}, uai.UsageError("tag exceeds 64 characters")
		}
		tags = append(tags, tag)
	}
	fileFormat := strings.ToLower(strings.TrimSpace(in.FileFormat))
	if in.FileFormat != "" && fileFormat == "" {
		return uai.Page[Dataset]{}, uai.UsageError("file_format filter must not be empty")
	}
	if q == "" && org == "" && len(tags) == 0 {
		return uai.Page[Dataset]{}, uai.UsageError("at least one of q, organization, or tag is required")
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
	if q != "" {
		vals.Set("q", q)
	}
	if org != "" {
		vals.Set("organization", org)
	}
	for _, tag := range tags {
		vals.Add("tag", tag)
	}
	if fileFormat != "" {
		vals.Set("format", fileFormat)
	}
	if in.Sort != "" {
		vals.Set("sort", in.Sort)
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

func normalizeResource(r resourceWire) Resource {
	return Resource{
		ID:     r.ID,
		Title:  strings.TrimSpace(r.Title),
		Format: strings.ToLower(strings.TrimSpace(r.Format)),
		URL:    strings.TrimSpace(r.URL),
	}
}

func normalizeDataset(wire datasetWire) Dataset {
	limit := min(len(wire.Resources), maxResourcesPerEntry)
	resources := make([]Resource, 0, limit)
	for _, r := range wire.Resources[:limit] {
		resources = append(resources, normalizeResource(r))
	}
	return Dataset{
		ID:                 wire.ID,
		Title:              strings.TrimSpace(wire.Title),
		Organization:       strings.TrimSpace(wire.Organization.Name),
		OrganizationID:     strings.TrimSpace(wire.Organization.ID),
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
