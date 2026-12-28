package datagouv

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/fmind/uai"
	"github.com/fmind/uai/httpclient"
	"github.com/fmind/uai/secrets"
)

// Official data.gouv.fr upstream API bases and secret name.
const (
	CatalogBaseURL       = "https://www.data.gouv.fr/api/1"
	TabularBaseURL       = "https://tabular-api.data.gouv.fr/api"
	SecretAPIKeyName     = "DATA_GOUV_API_KEY" //nolint:gosec // Secret lookup key name, not a credential.
	DefaultDownloadLimit = 10 << 20
	maxResourcesPerEntry = 10
)

var defaultDownloadHosts = []string{
	"www.data.gouv.fr",
	"static.data.gouv.fr",
	"object.files.data.gouv.fr",
}

// Options configures a pure Go data.gouv.fr SDK Client.
type Options struct {
	CatalogBaseURL          string
	TabularBaseURL          string
	DownloadAllowedHosts    []string
	AllowLoopbackForTesting bool
	AllowHTTPForTesting     bool
	MaxDownloadBytes        int64
	Secrets                 *secrets.Resolver
}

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

// QueryTabularInput queries structured rows from a tabular resource.
type QueryTabularInput struct {
	ResourceID string            `json:"resource_id" jsonschema:"Tabular resource UUID or ID" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	Filters    map[string]string `json:"filters,omitempty" jsonschema:"Optional exact column filter pairs"`
	Page       int               `json:"page,omitzero" jsonschema:"1-based result page" uai:"min=1;max=1000"`
	PageSize   int               `json:"page_size,omitzero" jsonschema:"Rows per page (1-100)" uai:"min=1;max=100"`
}

// TabularResult returns rows and metadata from tabular-api.data.gouv.fr.
type TabularResult struct {
	ResourceID string           `json:"resource_id"`
	Meta       map[string]any   `json:"meta"`
	Rows       []map[string]any `json:"rows" uai:"nonnull"`
}

// DownloadResourceInput downloads one resource file safely into a confined directory.
type DownloadResourceInput struct {
	DatasetID  string `json:"dataset_id" jsonschema:"Dataset ID or slug" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	ResourceID string `json:"resource_id" jsonschema:"Resource ID within the dataset" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	Output     string `json:"output" jsonschema:"Relative destination path inside the download directory" uai:"minlen=1;maxlen=256"`
	Force      bool   `json:"force,omitzero" jsonschema:"Overwrite existing destination file atomically"`
}

// Client is a pure Go SDK client for data.gouv.fr Catalog, Tabular, and Downloads.
type Client struct {
	catalogBase string
	tabularBase string
	catalogHTTP *httpclient.Client
	tabularHTTP *httpclient.Client
	downloadHT  *httpclient.Client
	secrets     *secrets.Resolver
	maxDownload int64
}

// NewClient constructs a host-pinned data.gouv.fr SDK Client with separate
// Catalog and Tabular transports so optional API keys never leak to Tabular.
func NewClient(opts Options) (*Client, error) {
	catBase := strings.TrimRight(strings.TrimSpace(opts.CatalogBaseURL), "/")
	if catBase == "" {
		catBase = CatalogBaseURL
	}
	tabBase := strings.TrimRight(strings.TrimSpace(opts.TabularBaseURL), "/")
	if tabBase == "" {
		tabBase = TabularBaseURL
	}
	catHost, err := parseOriginHost(catBase)
	if err != nil {
		return nil, uai.UsageError("invalid catalog base URL")
	}
	tabHost, err := parseOriginHost(tabBase)
	if err != nil {
		return nil, uai.UsageError("invalid tabular base URL")
	}
	maxDL := opts.MaxDownloadBytes
	if maxDL <= 0 {
		maxDL = DefaultDownloadLimit
	}
	dlHosts := opts.DownloadAllowedHosts
	if len(dlHosts) == 0 {
		dlHosts = append([]string{catHost}, defaultDownloadHosts...)
	}

	catHTTP, err := httpclient.New(httpclient.Config{
		AllowedHosts:            []string{catHost},
		AllowLoopbackForTesting: opts.AllowLoopbackForTesting,
		AllowHTTPForTesting:     opts.AllowHTTPForTesting,
		MaxRetries:              httpclient.DefaultMaxRetries,
		UserAgent:               "data-gouv-fr-uai/0.1.0",
	})
	if err != nil {
		return nil, err
	}
	tabHTTP, err := httpclient.New(httpclient.Config{
		AllowedHosts:            []string{tabHost},
		AllowLoopbackForTesting: opts.AllowLoopbackForTesting,
		AllowHTTPForTesting:     opts.AllowHTTPForTesting,
		MaxRetries:              httpclient.DefaultMaxRetries,
		UserAgent:               "data-gouv-fr-uai/0.1.0",
	})
	if err != nil {
		return nil, err
	}
	dlHTTP, err := httpclient.New(httpclient.Config{
		AllowedHosts:            dlHosts,
		AllowLoopbackForTesting: opts.AllowLoopbackForTesting,
		AllowHTTPForTesting:     opts.AllowHTTPForTesting,
		MaxResponseBytes:        maxDL,
		MaxRetries:              1,
		UserAgent:               "data-gouv-fr-uai/0.1.0",
	})
	if err != nil {
		return nil, err
	}
	return &Client{
		catalogBase: catBase,
		tabularBase: tabBase,
		catalogHTTP: catHTTP,
		tabularHTTP: tabHTTP,
		downloadHT:  dlHTTP,
		secrets:     opts.Secrets,
		maxDownload: maxDL,
	}, nil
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

type tabularWire struct {
	Data []map[string]any `json:"data"`
	Meta map[string]any   `json:"meta"`
}

// SearchDatasets queries the data.gouv.fr Catalog API v1 and returns a bounded Page.
func (c *Client) SearchDatasets(ctx context.Context, in SearchDatasetsInput) (uai.Page[Dataset], error) {
	q := strings.TrimSpace(in.Query)
	if q == "" {
		return uai.Page[Dataset]{}, uai.UsageError("search query must not be empty")
	}
	page := max(1, in.Page)
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 50 {
		pageSize = 50
	}

	hdrs, err := c.catalogHeaders(ctx)
	if err != nil {
		return uai.Page[Dataset]{}, err
	}
	vals := url.Values{
		"q":         {q},
		"page":      {strconv.Itoa(page)},
		"page_size": {strconv.Itoa(pageSize)},
	}
	var resp searchWire
	if _, err := c.catalogHTTP.GetJSON(ctx, c.catalogBase+"/datasets/?"+vals.Encode(), hdrs, &resp); err != nil {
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
	id, err := validateID(in.ID, "dataset id")
	if err != nil {
		return Dataset{}, err
	}
	hdrs, err := c.catalogHeaders(ctx)
	if err != nil {
		return Dataset{}, err
	}
	var wire datasetWire
	if _, err := c.catalogHTTP.GetJSON(ctx, c.catalogBase+"/datasets/"+id+"/", hdrs, &wire); err != nil {
		return Dataset{}, err
	}
	if wire.ID == "" {
		return Dataset{}, uai.UpstreamError("unexpected data.gouv.fr dataset payload", nil)
	}
	return normalizeDataset(wire), nil
}

// QueryTabular queries rows from a tabular resource without sending any Catalog API key.
func (c *Client) QueryTabular(ctx context.Context, in QueryTabularInput) (TabularResult, error) {
	rid, err := validateID(in.ResourceID, "resource id")
	if err != nil {
		return TabularResult{}, err
	}
	page := max(1, in.Page)
	pageSize := in.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	vals := url.Values{
		"page":      {strconv.Itoa(page)},
		"page_size": {strconv.Itoa(pageSize)},
	}
	for k, v := range in.Filters {
		vals.Set(k, v)
	}
	var resp tabularWire
	if _, err := c.tabularHTTP.GetJSON(ctx, c.tabularBase+"/resources/"+rid+"/data/?"+vals.Encode(), nil, &resp); err != nil {
		return TabularResult{}, err
	}
	if resp.Data == nil {
		return TabularResult{}, uai.UpstreamError("unexpected data.gouv.fr tabular payload", nil)
	}
	meta := resp.Meta
	if meta == nil {
		meta = map[string]any{}
	}
	return TabularResult{
		ResourceID: rid,
		Meta:       meta,
		Rows:       resp.Data,
	}, nil
}

// DownloadResource fetches one dataset resource URL and writes it safely inside
// baseDir via uai.WriteFileConfined (os.Root, 0600, atomic overwrite).
func (c *Client) DownloadResource(ctx context.Context, baseDir string, in DownloadResourceInput) (uai.DownloadReceipt, error) {
	ds, err := c.GetDataset(ctx, GetDatasetInput{ID: in.DatasetID})
	if err != nil {
		return uai.DownloadReceipt{}, err
	}
	targetURL := ""
	for _, res := range ds.Resources {
		if res.ID == in.ResourceID {
			targetURL = res.URL
			break
		}
	}
	if targetURL == "" {
		return uai.DownloadReceipt{}, uai.NotFoundError("resource not found in dataset")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, http.NoBody)
	if err != nil {
		return uai.DownloadReceipt{}, uai.UsageError("invalid resource download URL")
	}
	resp, err := c.downloadHT.Do(ctx, req)
	if err != nil {
		return uai.DownloadReceipt{}, err
	}
	if resp.StatusCode >= 400 {
		return uai.DownloadReceipt{}, uai.UpstreamError(fmt.Sprintf("resource download returned HTTP %d", resp.StatusCode), nil)
	}
	return uai.WriteFileConfined(baseDir, in.Output, resp.Headers.Get("Content-Type"), bytes.NewReader(resp.Body), c.maxDownload, in.Force)
}

func (c *Client) catalogHeaders(ctx context.Context) (map[string]string, error) {
	if c.secrets == nil {
		return map[string]string{}, nil
	}
	key, ok, err := c.secrets.Get(ctx, SecretAPIKeyName)
	if err != nil {
		return nil, err
	}
	if !ok || key == "" {
		return map[string]string{}, nil
	}
	return map[string]string{"X-API-KEY": key}, nil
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

func validateID(raw, label string) (string, error) {
	clean := strings.TrimSpace(raw)
	if len(clean) < 4 || len(clean) > 128 {
		return "", uai.UsageError("invalid " + label)
	}
	for _, r := range clean {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.'
		if !ok {
			return "", uai.UsageError("invalid " + label)
		}
	}
	if strings.Contains(clean, "..") {
		return "", uai.UsageError("invalid " + label)
	}
	return clean, nil
}

func parseOriginHost(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		return "", uai.UsageError("invalid origin URL")
	}
	return strings.ToLower(u.Hostname()), nil
}
