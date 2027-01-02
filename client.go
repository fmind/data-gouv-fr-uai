package datagouv

import (
	"strings"

	"github.com/fmind/uai"
	"github.com/fmind/uai/httpclient"
)

// Version is the single source of truth for the SDK User-Agent, CLI version,
// and generated plugin.json manifest version.
const Version = "0.2.0"

// Official data.gouv.fr upstream API bases, secret key, and download ceiling.
const (
	CatalogBaseURL       = "https://www.data.gouv.fr/api/1"
	TabularBaseURL       = "https://tabular-api.data.gouv.fr/api"
	SecretAPIKeyName     = "DATA_GOUV_API_KEY" //nolint:gosec // Secret lookup key name, not a credential.
	DefaultDownloadLimit = 50 << 20
	maxResourcesPerEntry = 10
)

// Options configures a pure Go data.gouv.fr SDK Client.
type Options struct {
	CatalogBaseURL       string
	TabularBaseURL       string
	DownloadAllowedHosts []string
	AllowLoopback        bool
	AllowInsecureHTTP    bool
	MaxDownloadBytes     int64
	Secrets              uai.SecretLookup
}

// Client is a pure Go SDK client for data.gouv.fr Catalog, Tabular, and Downloads.
type Client struct {
	catalogBase   string
	tabularBase   string
	catalogOrigin uai.Origin
	tabularOrigin uai.Origin
	catalogHTTP   *httpclient.Client
	tabularHTTP   *httpclient.Client
	downloadHTTP  *httpclient.Client
	maxDownload   int64
}

// NewClient constructs a host-pinned data.gouv.fr SDK Client using separate
// Catalog, Tabular, and Download transports so optional API keys never leak
// beyond the Catalog origin.
func NewClient(opts Options) (*Client, error) {
	catBase := strings.TrimRight(strings.TrimSpace(opts.CatalogBaseURL), "/")
	if catBase == "" {
		catBase = CatalogBaseURL
	}
	tabBase := strings.TrimRight(strings.TrimSpace(opts.TabularBaseURL), "/")
	if tabBase == "" {
		tabBase = TabularBaseURL
	}
	maxDL := opts.MaxDownloadBytes
	if maxDL <= 0 {
		maxDL = DefaultDownloadLimit
	}
	userAgent := "data-gouv-fr-uai/" + Version

	catOrigin := uai.Origin{
		Name:       "catalog",
		BaseURL:    catBase,
		SecretName: SecretAPIKeyName,
		AuthHeader: "X-API-KEY",
	}
	tabOrigin := uai.Origin{
		Name:    "tabular",
		BaseURL: tabBase,
	}

	catHTTP, err := httpclient.NewForOrigin(catOrigin, func(cfg *httpclient.Config) {
		cfg.AllowLoopback = opts.AllowLoopback
		cfg.AllowInsecureHTTP = opts.AllowInsecureHTTP
		cfg.MaxRetries = httpclient.DefaultMaxRetries
		cfg.Secrets = opts.Secrets
		cfg.UserAgent = userAgent
	})
	if err != nil {
		return nil, err
	}
	tabHTTP, err := httpclient.NewForOrigin(tabOrigin, func(cfg *httpclient.Config) {
		cfg.AllowLoopback = opts.AllowLoopback
		cfg.AllowInsecureHTTP = opts.AllowInsecureHTTP
		cfg.MaxRetries = httpclient.DefaultMaxRetries
		cfg.UserAgent = userAgent
	})
	if err != nil {
		return nil, err
	}
	dlHTTP, err := httpclient.New(httpclient.Config{
		AllowedHosts:      opts.DownloadAllowedHosts,
		AllowPublicHTTPS:  len(opts.DownloadAllowedHosts) == 0,
		AllowLoopback:     opts.AllowLoopback,
		AllowInsecureHTTP: opts.AllowInsecureHTTP,
		MaxResponseBytes:  maxDL,
		MaxRetries:        1,
		UserAgent:         userAgent,
	})
	if err != nil {
		return nil, err
	}
	return &Client{
		catalogBase:   catBase,
		tabularBase:   tabBase,
		catalogOrigin: catOrigin,
		tabularOrigin: tabOrigin,
		catalogHTTP:   catHTTP,
		tabularHTTP:   tabHTTP,
		downloadHTTP:  dlHTTP,
		maxDownload:   maxDL,
	}, nil
}

// Origins returns the declared upstream origin metadata enforced by Client.
func (c *Client) Origins() []uai.Origin {
	return []uai.Origin{c.catalogOrigin, c.tabularOrigin}
}
