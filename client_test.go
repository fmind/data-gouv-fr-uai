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

	var sawCatalogKey, sawTabularKey, sawCatalogQuery string
	var catalogSrv *httptest.Server
	catalogSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawCatalogKey = r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/1/datasets/":
			sawCatalogQuery = r.URL.RawQuery
			if r.URL.Query().Get("q") == "nullcase" {
				_, _ = w.Write([]byte(`{"data":null}`))
				return
			}
			_, _ = w.Write([]byte(`{"total":1,"page":1,"page_size":20,"data":[{"id":"dvf-2026","title":"Demandes de valeurs foncieres","organization":{"id":"534fff8ea3a7292c64a77f02","name":"DGFiP"},"last_modified":"2026-12-01","page":"https://www.data.gouv.fr/datasets/dvf-2026","resources":[{"id":"res-csv-1","title":"DVF CSV","format":"CSV","url":"` + catalogSrv.URL + `/files/dvf.csv"}]}]}`))
		case "/api/1/datasets/ds-many/":
			many := make([]string, 12)
			for i := range many {
				id := "res-extra"
				format := "CSV"
				if i == 11 {
					id = "res-12"
					format = "PARQUET"
				}
				many[i] = `{"id":"` + id + `","title":"Res","format":"` + format + `","url":"` + catalogSrv.URL + `/files/res12.csv"}`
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
		case "/api/resources/valid-res/profile/":
			_, _ = w.Write([]byte(`{"dataset_id":"dvf-2026","profile":{"header":["code_commune","commune"],"encoding":"UTF-8","separator":",","total_lines":42,"columns":{"commune":{"score":1.0,"format":"string","python_type":"string"},"code_commune":{"score":0.98,"format":"string","python_type":"string"},"extra_col":{"score":0.5,"format":"int","python_type":"int"}}}}`))
		case "/api/resources/null-res/data/":
			_, _ = w.Write([]byte(`{"data":null}`))
		case "/api/resources/null-res/profile/":
			_, _ = w.Write([]byte(`{"profile":null}`))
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
	page, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{
		Query:        "dvf",
		Organization: "534fff8ea3a7292c64a77f02",
		Tag:          []string{"dvf", "opendata"},
		FileFormat:   "CSV",
		Sort:         "-last_update",
		PageSize:     10,
	})
	if err != nil || len(page.Items) != 1 || page.Items[0].Organization != "DGFiP" || page.Items[0].OrganizationID != "534fff8ea3a7292c64a77f02" || sawCatalogKey != "dg-secret-key" {
		t.Fatalf("SearchDatasets failed: page=%+v key=%q err=%v", page, sawCatalogKey, err)
	}
	for _, wantParam := range []string{"q=dvf", "organization=534fff8ea3a7292c64a77f02", "tag=dvf", "tag=opendata", "format=csv", "sort=-last_update"} {
		if !strings.Contains(sawCatalogQuery, wantParam) {
			t.Fatalf("expected catalog query %q to contain %q", sawCatalogQuery, wantParam)
		}
	}
	// Organization or tag alone works without q.
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Tag: []string{"dvf"}, FileFormat: "parquet", Sort: "title"}); err != nil {
		t.Fatalf("SearchDatasets with tag filter without q failed: %v", err)
	}
	if strings.Contains(sawCatalogQuery, "q=") {
		t.Fatalf("expected omitted q param when Query is empty, got %q", sawCatalogQuery)
	}
	tabProfile, err := c.ProfileTabular(t.Context(), datagouv.ProfileTabularInput{ResourceID: "valid-res"})
	if err != nil || tabProfile.ResourceID != "valid-res" || tabProfile.DatasetID != "dvf-2026" || tabProfile.TotalLines != 42 || tabProfile.Encoding != "UTF-8" || tabProfile.Separator != "," || len(tabProfile.Columns) != 3 || tabProfile.Columns[0].Name != "code_commune" || tabProfile.Columns[1].Name != "commune" || tabProfile.Columns[2].Name != "extra_col" || sawTabularKey != "" {
		t.Fatalf("ProfileTabular failed or leaked key: profile=%+v key=%q err=%v", tabProfile, sawTabularKey, err)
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
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{}); err == nil {
		t.Fatal("expected error when q, organization, and tag are all omitted")
	}
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "   "}); err == nil {
		t.Fatal("expected empty query error")
	}
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "dvf", Sort: "bogus"}); err == nil {
		t.Fatal("expected invalid sort value to fail")
	}
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "dvf", Tag: []string{"   "}}); err == nil {
		t.Fatal("expected empty tag to fail")
	}
	if _, err := c.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "dvf", Tag: make([]string, 11)}); err == nil {
		t.Fatal("expected >10 tags to fail")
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
		if _, err := c.ProfileTabular(t.Context(), datagouv.ProfileTabularInput{ResourceID: badID}); err == nil {
			t.Fatalf("expected invalid resource id %q to fail in ProfileTabular", badID)
		}
	}
	if _, err := c.ProfileTabular(t.Context(), datagouv.ProfileTabularInput{ResourceID: "null-res"}); err == nil {
		t.Fatal("expected unexpected tabular profile payload error for null profile")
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

	// 10-resource display truncation still allows listing and downloading resource #12 into confined 0600 os.Root.
	ds, err := c.GetDataset(t.Context(), datagouv.GetDatasetInput{ID: "ds-many"})
	if err != nil || ds.ResourceCount != 12 || !ds.ResourcesTruncated || len(ds.Resources) != 10 {
		t.Fatalf("expected 10-resource truncation metadata, got %+v err=%v", ds, err)
	}
	resPage1, err := c.ListResources(t.Context(), datagouv.ListResourcesInput{DatasetID: "ds-many", PageSize: 10})
	if err != nil || len(resPage1.Items) != 10 || !resPage1.Truncated || resPage1.NextCursor != "2" || resPage1.Total == nil || *resPage1.Total != 12 {
		t.Fatalf("ListResources page 1 failed: page=%+v err=%v", resPage1, err)
	}
	resPage2, err := c.ListResources(t.Context(), datagouv.ListResourcesInput{DatasetID: "ds-many", Page: 2, PageSize: 10})
	if err != nil || len(resPage2.Items) != 2 || resPage2.Truncated || resPage2.NextCursor != "" || resPage2.Items[1].ID != "res-12" {
		t.Fatalf("ListResources page 2 failed: page=%+v err=%v", resPage2, err)
	}
	resFiltered, err := c.ListResources(t.Context(), datagouv.ListResourcesInput{DatasetID: "ds-many", FileFormat: "Parquet"})
	if err != nil || len(resFiltered.Items) != 1 || resFiltered.Items[0].ID != "res-12" || resFiltered.Total == nil || *resFiltered.Total != 1 {
		t.Fatalf("ListResources format filter failed: page=%+v err=%v", resFiltered, err)
	}
	resEmpty, err := c.ListResources(t.Context(), datagouv.ListResourcesInput{DatasetID: "ds-many", Page: 9, PageSize: 10})
	if err != nil || resEmpty.Items == nil || len(resEmpty.Items) != 0 || resEmpty.Truncated || resEmpty.NextCursor != "" {
		t.Fatalf("ListResources beyond end failed: page=%+v err=%v", resEmpty, err)
	}
	if _, err := c.ListResources(t.Context(), datagouv.ListResourcesInput{DatasetID: "ds-many", FileFormat: "   "}); err == nil {
		t.Fatal("expected whitespace file_format filter to fail")
	}
	if _, err := c.ListResources(t.Context(), datagouv.ListResourcesInput{DatasetID: "ab..cd"}); err == nil {
		t.Fatal("expected invalid dataset id to fail in ListResources")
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
