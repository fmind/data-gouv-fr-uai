package datagouv_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	datagouv "github.com/fmind/data-gouv-fr-uai"
)

func TestClientValidationAndEdgeCases(t *testing.T) {
	t.Parallel()

	// Invalid base URLs fail closed.
	if _, err := datagouv.NewClient(datagouv.Options{CatalogBaseURL: "://bad"}); err == nil {
		t.Fatal("expected error for invalid catalog URL")
	}
	if _, err := datagouv.NewClient(datagouv.Options{TabularBaseURL: "://bad"}); err == nil {
		t.Fatal("expected error for invalid tabular URL")
	}

	// Empty query, invalid dataset/resource IDs, traversal IDs, missing resources, and >10 resource downloads.
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/1/datasets/ds-many/":
			many := make([]string, 12)
			for i := range many {
				id := "res-extra"
				if i == 11 {
					id = "res-12"
				}
				many[i] = `{"id":"` + id + `","title":"Res","format":"CSV","url":"` + srv.URL + `/files/res12.csv"}`
			}
			_, _ = w.Write([]byte(`{"id":"ds-many","title":"Many","resources":[` + strings.Join(many, ",") + `]}`))
		case "/files/res12.csv":
			w.Header().Set("Content-Type", "text/csv")
			_, _ = w.Write([]byte("col\nval12\n"))
		case "/api/1/datasets/", "/api/resources/valid-res/data/":
			_, _ = w.Write([]byte(`{"data":null}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()

	c, err := datagouv.NewClient(datagouv.Options{
		CatalogBaseURL:          srv.URL + "/api/1",
		TabularBaseURL:          srv.URL + "/api",
		AllowLoopbackForTesting: true,
		AllowHTTPForTesting:     true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "   "}); err == nil {
		t.Fatal("expected empty query error")
	}
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "dvf", PageSize: 999}); err == nil {
		t.Fatal("expected unexpected payload error for null data")
	}
	for _, badID := range []string{"abc", "../bad", "bad/id", "bad id"} {
		if _, err := c.GetDataset(t.Context(), datagouv.GetDatasetInput{ID: badID}); err == nil {
			t.Fatalf("expected invalid dataset id %q to fail", badID)
		}
		if _, err := c.QueryTabular(t.Context(), datagouv.QueryTabularInput{ResourceID: badID}); err == nil {
			t.Fatalf("expected invalid resource id %q to fail", badID)
		}
	}
	if _, err := c.QueryTabular(t.Context(), datagouv.QueryTabularInput{ResourceID: "valid-res", PageSize: 999}); err == nil {
		t.Fatal("expected unexpected tabular payload error for null data")
	}

	ds, err := c.GetDataset(t.Context(), datagouv.GetDatasetInput{ID: "ds-many"})
	if err != nil || ds.ResourceCount != 12 || !ds.ResourcesTruncated || len(ds.Resources) != 10 {
		t.Fatalf("expected 10-resource truncation metadata, got %+v err=%v", ds, err)
	}
	// Resource #12 (beyond index 10) MUST still be downloadable via untruncated lookup + streaming Download!
	rec, err := c.DownloadResource(t.Context(), t.TempDir(), datagouv.DownloadResourceInput{
		DatasetID:  "ds-many",
		ResourceID: "res-12",
		Output:     "res12.csv",
	})
	if err != nil || rec.Bytes == 0 || !strings.HasPrefix(rec.SHA256, "sha256:") {
		t.Fatalf("expected resource #12 download to succeed beyond 10-item truncation cap, got rec=%+v err=%v", rec, err)
	}
	if _, err := c.DownloadResource(t.Context(), t.TempDir(), datagouv.DownloadResourceInput{
		DatasetID:  "ds-many",
		ResourceID: "missing-res",
		Output:     "out.csv",
	}); err == nil {
		t.Fatal("expected not found for missing resource")
	}
}
