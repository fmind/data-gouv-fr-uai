package datagouv_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/fmind/uai/secrets"

	datagouv "github.com/fmind/data-gouv-fr-uai"
)

func TestPureGoSDKOriginIsolationValidationAndDownloads(t *testing.T) {
	t.Parallel()

	// Invalid base URLs fail closed.
	if _, err := datagouv.NewClient(datagouv.Options{CatalogBaseURL: "://bad"}); err == nil {
		t.Fatal("expected error for invalid catalog URL")
	}
	if _, err := datagouv.NewClient(datagouv.Options{TabularBaseURL: "://bad"}); err == nil {
		t.Fatal("expected error for invalid tabular URL")
	}

	var sawCatalogKey, sawTabularKey string
	var catalogSrv *httptest.Server
	catalogSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawCatalogKey = r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/1/datasets/":
			if r.URL.Query().Get("q") == "nullcase" {
				_, _ = w.Write([]byte(`{"data":null}`))
				return
			}
			_, _ = w.Write([]byte(`{"total":1,"page":1,"page_size":20,"data":[{"id":"dvf-2026","title":"Demandes de valeurs foncieres","organization":{"name":"DGFiP"},"last_modified":"2026-12-01","page":"https://www.data.gouv.fr/datasets/dvf-2026","resources":[{"id":"res-csv-1","title":"DVF CSV","format":"CSV","url":"` + catalogSrv.URL + `/files/dvf.csv"}]}]}`))
		case "/api/1/datasets/ds-many/":
			many := make([]string, 12)
			for i := range many {
				id := "res-extra"
				if i == 11 {
					id = "res-12"
				}
				many[i] = `{"id":"` + id + `","title":"Res","format":"CSV","url":"` + catalogSrv.URL + `/files/res12.csv"}`
			}
			_, _ = w.Write([]byte(`{"id":"ds-many","title":"Many","resources":[` + strings.Join(many, ",") + `]}`))
		case "/files/res12.csv":
			w.Header().Set("Content-Type", "text/csv")
			_, _ = w.Write([]byte("col\nval12\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	t.Cleanup(catalogSrv.Close)

	tabularSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawTabularKey = r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/resources/valid-res/data/":
			_, _ = w.Write([]byte(`{"meta":{"total":2},"links":{"next":"https://tabular-api.data.gouv.fr/api/resources/valid-res/data/?page=2"},"data":[{"commune":"Paris","code_commune":"75056"}]}`))
		case "/api/resources/null-res/data/":
			_, _ = w.Write([]byte(`{"data":null}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	t.Cleanup(tabularSrv.Close)

	secDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(secDir, datagouv.SecretAPIKeyName), []byte("dg-secret-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	resolver := &secrets.Resolver{
		SecretsDir: secDir,
		LookupEnv:  func(string) (string, bool) { return "", false },
	}

	c, err := datagouv.NewClient(datagouv.Options{
		CatalogBaseURL:    catalogSrv.URL + "/api/1",
		TabularBaseURL:    tabularSrv.URL + "/api",
		AllowLoopback:     true,
		AllowInsecureHTTP: true,
		Secrets:           resolver,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Catalog gets X-API-KEY while Tabular never receives it.
	page, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "dvf", PageSize: 10})
	if err != nil || len(page.Items) != 1 || page.Items[0].Organization != "DGFiP" || sawCatalogKey != "dg-secret-key" {
		t.Fatalf("SearchDatasets failed: page=%+v key=%q err=%v", page, sawCatalogKey, err)
	}
	tabPage, err := c.QueryTabular(t.Context(), datagouv.QueryTabularInput{
		ResourceID: "valid-res",
		Filters:    map[string]string{"code_commune": "75056"},
		PageSize:   1,
	})
	if err != nil || len(tabPage.Items) != 1 || tabPage.NextCursor != "2" || tabPage.Meta["resource_id"] != "valid-res" || sawTabularKey != "" {
		t.Fatalf("QueryTabular failed or leaked key: page=%+v key=%q err=%v", tabPage, sawTabularKey, err)
	}

	// Input schema validation rejects invalid queries, out-of-range page sizes, bad IDs, and null payloads.
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "   "}); err == nil {
		t.Fatal("expected empty query error")
	}
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "dvf", PageSize: 999}); err == nil {
		t.Fatal("expected PageSize > 50 to fail SDK schema validation")
	}
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "nullcase"}); err == nil {
		t.Fatal("expected unexpected payload error for null datasets data")
	}
	for _, badID := range []string{"abc", "../bad", "ab..cd", "bad/id", "bad id"} {
		if _, err := c.GetDataset(t.Context(), datagouv.GetDatasetInput{ID: badID}); err == nil {
			t.Fatalf("expected invalid dataset id %q to fail", badID)
		}
		if _, err := c.QueryTabular(t.Context(), datagouv.QueryTabularInput{ResourceID: badID}); err == nil {
			t.Fatalf("expected invalid resource id %q to fail", badID)
		}
	}
	if _, err := c.QueryTabular(t.Context(), datagouv.QueryTabularInput{ResourceID: "valid-res", PageSize: 999}); err == nil {
		t.Fatal("expected PageSize > 100 to fail SDK schema validation")
	}
	for _, badFilters := range []map[string]string{
		{"": "x"},
		{"page": "9999"},
		{"PAGE_SIZE": "100000"},
	} {
		if _, err := c.QueryTabular(t.Context(), datagouv.QueryTabularInput{ResourceID: "valid-res", Filters: badFilters}); err == nil {
			t.Fatalf("expected reserved/empty tabular filter %v to fail", badFilters)
		}
	}
	if _, err := c.QueryTabular(t.Context(), datagouv.QueryTabularInput{ResourceID: "null-res"}); err == nil {
		t.Fatal("expected unexpected tabular payload error for null data")
	}

	// 10-resource display truncation still allows downloading resource #12 into confined 0600 os.Root.
	ds, err := c.GetDataset(t.Context(), datagouv.GetDatasetInput{ID: "ds-many"})
	if err != nil || ds.ResourceCount != 12 || !ds.ResourcesTruncated || len(ds.Resources) != 10 {
		t.Fatalf("expected 10-resource truncation metadata, got %+v err=%v", ds, err)
	}
	dlDir := t.TempDir()
	rec, err := c.DownloadResource(t.Context(), dlDir, datagouv.DownloadResourceInput{
		DatasetID:  "ds-many",
		ResourceID: "res-12",
		Output:     "exports/res12.csv",
	})
	if err != nil || rec.Bytes == 0 || !strings.HasPrefix(rec.SHA256, "sha256:") {
		t.Fatalf("expected resource #12 download to succeed beyond 10-item cap, got rec=%+v err=%v", rec, err)
	}
	info, err := os.Stat(filepath.Join(dlDir, "exports/res12.csv"))
	if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Fatalf("expected 0600 file permissions, got %o err=%v", info.Mode().Perm(), err)
	}
	if _, err := c.DownloadResource(t.Context(), dlDir, datagouv.DownloadResourceInput{
		DatasetID:  "ds-many",
		ResourceID: "missing-res",
		Output:     "out.csv",
	}); err == nil {
		t.Fatal("expected not found for missing resource")
	}
}
