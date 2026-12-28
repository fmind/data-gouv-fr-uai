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

	// Empty query, invalid dataset/resource IDs, traversal IDs, and missing resources fail closed.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/1/datasets/ds-many/":
			many := make([]string, 12)
			for i := range many {
				many[i] = `{"id":"r1","title":"Res","format":"CSV"}`
			}
			_, _ = w.Write([]byte(`{"id":"ds-many","title":"Many","resources":[` + strings.Join(many, ",") + `]}`))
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
	if _, err := c.DownloadResource(t.Context(), t.TempDir(), datagouv.DownloadResourceInput{
		DatasetID:  "ds-many",
		ResourceID: "missing-res",
		Output:     "out.csv",
	}); err == nil {
		t.Fatal("expected not found for missing resource")
	}
}
