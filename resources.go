package datagouv

import (
	"context"
	"strings"

	"github.com/fmind/uai"
)

// DownloadResourceInput downloads one resource file safely into a confined directory.
type DownloadResourceInput struct {
	DatasetID  string `json:"dataset_id" jsonschema:"Dataset ID or slug" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	ResourceID string `json:"resource_id" jsonschema:"Resource ID within the dataset" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	Output     string `json:"output" jsonschema:"Relative destination path inside the download directory" uai:"minlen=1;maxlen=256"`
	Force      bool   `json:"force,omitzero" jsonschema:"Overwrite existing destination file atomically"`
}

// DownloadResource streams one dataset resource URL directly into baseDir via
// httpclient.Download -> uai.WriteFileConfined (os.Root, 0600, atomic overwrite),
// searching the full untruncated dataset resource list.
func (c *Client) DownloadResource(ctx context.Context, baseDir string, in DownloadResourceInput) (uai.DownloadReceipt, error) {
	if err := uai.ValidateInput(in); err != nil {
		return uai.DownloadReceipt{}, err
	}
	wire, err := c.getDatasetRaw(ctx, in.DatasetID)
	if err != nil {
		return uai.DownloadReceipt{}, err
	}
	targetURL := ""
	for _, res := range wire.Resources {
		if res.ID == in.ResourceID {
			targetURL = strings.TrimSpace(res.URL)
			break
		}
	}
	if targetURL == "" {
		return uai.DownloadReceipt{}, uai.NotFoundError("resource not found in dataset")
	}
	return c.downloadHTTP.Download(ctx, targetURL, nil, baseDir, in.Output, c.maxDownload, in.Force)
}
