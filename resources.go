package datagouv

import (
	"context"
	"strconv"
	"strings"

	"github.com/fmind/uai"
)

// ListResourcesInput paginates resources belonging to a dataset.
type ListResourcesInput struct {
	DatasetID  string `json:"dataset_id" jsonschema:"Dataset ID or slug" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	FileFormat string `json:"file_format,omitzero" jsonschema:"Optional exact file format filter (for example csv or parquet)" uai:"minlen=1;maxlen=32"`
	Page       int    `json:"page,omitzero" jsonschema:"1-based result page" uai:"min=1;max=1000"`
	PageSize   int    `json:"page_size,omitzero" jsonschema:"Resources per page (1-100)" uai:"min=1;max=100"`
}

// DownloadResourceInput downloads one resource file safely into a confined directory.
type DownloadResourceInput struct {
	DatasetID  string `json:"dataset_id" jsonschema:"Dataset ID or slug" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	ResourceID string `json:"resource_id" jsonschema:"Resource ID within the dataset" uai:"minlen=4;maxlen=128;pattern=^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"`
	Output     string `json:"output" jsonschema:"Relative destination path inside the download directory" uai:"minlen=1;maxlen=256"`
	Force      bool   `json:"force,omitzero" jsonschema:"Overwrite existing destination file atomically"`
}

// ListResources returns a bounded, optionally format-filtered Page of all
// resources belonging to a dataset, enabling discovery beyond the 10-resource
// cap applied by GetDataset.
func (c *Client) ListResources(ctx context.Context, in ListResourcesInput) (uai.Page[Resource], error) {
	if err := uai.ValidateInput(in); err != nil {
		return uai.Page[Resource]{}, err
	}
	wantFormat := strings.ToLower(strings.TrimSpace(in.FileFormat))
	if in.FileFormat != "" && wantFormat == "" {
		return uai.Page[Resource]{}, uai.UsageError("file_format filter must not be empty")
	}
	wire, err := c.getDatasetRaw(ctx, in.DatasetID)
	if err != nil {
		return uai.Page[Resource]{}, err
	}
	filtered := make([]Resource, 0, len(wire.Resources))
	for _, r := range wire.Resources {
		res := normalizeResource(r)
		if wantFormat != "" && res.Format != wantFormat {
			continue
		}
		filtered = append(filtered, res)
	}
	page := max(1, in.Page)
	pageSize := in.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	total := len(filtered)
	start := (page - 1) * pageSize
	if start >= total {
		return uai.Page[Resource]{
			Items: []Resource{},
			Limit: pageSize,
			Total: &total,
		}, nil
	}
	end := min(start+pageSize, total)
	var nextCursor string
	if end < total {
		nextCursor = strconv.Itoa(page + 1)
	}
	return uai.Page[Resource]{
		Items:      filtered[start:end],
		Limit:      pageSize,
		Truncated:  nextCursor != "",
		Total:      &total,
		NextCursor: nextCursor,
	}, nil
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
