package datagouv_test

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fmind/go-claims"
	"github.com/fmind/uai"
	"github.com/fmind/uai/manifest"
	"github.com/fmind/uai/prompt"
	"github.com/fmind/uai/runner"
	"github.com/fmind/uai/secrets"
	"github.com/fmind/uai/skill"
	"github.com/fmind/uai/transport/cli"
	"github.com/fmind/uai/transport/httpapi"
	uaimcp "github.com/fmind/uai/transport/mcp"
	"github.com/fmind/uai/transport/proxy"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	datagouv "github.com/fmind/data-gouv-fr-uai"
	"github.com/fmind/data-gouv-fr-uai/internal/app"
)

var modPilot = claims.Module{
	Slug:        "pilot",
	Title:       "data.gouv.fr UAI Six-Surface Pilot",
	Description: "End-to-end black-box verification of all six UAI surfaces on github.com/fmind/data-gouv-fr-uai.",
}

type fakeDataGouv struct {
	catalog       *httptest.Server
	tabular       *httptest.Server
	sawCatalogKey string
	sawTabularKey string
	secResolver   *secrets.Resolver
}

func newFakeDataGouv(t *testing.T) *fakeDataGouv {
	t.Helper()
	f := &fakeDataGouv{}

	f.catalog = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.sawCatalogKey = r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/1/datasets/":
			_, _ = w.Write([]byte(`{"total":1,"page":1,"page_size":20,"data":[{"id":"dvf-2026","title":"Demandes de valeurs foncieres","organization":{"name":"DGFiP"},"last_modified":"2026-12-01","page":"https://www.data.gouv.fr/datasets/dvf-2026","resources":[{"id":"res-csv-1","title":"DVF CSV","format":"CSV","url":"` + f.catalog.URL + `/files/dvf.csv"}]}]}`))
		case "/api/1/datasets/dvf-2026/":
			_, _ = w.Write([]byte(`{"id":"dvf-2026","title":"Demandes de valeurs foncieres","organization":{"name":"DGFiP"},"last_modified":"2026-12-01","page":"https://www.data.gouv.fr/datasets/dvf-2026","resources":[{"id":"res-csv-1","title":"DVF CSV","format":"CSV","url":"` + f.catalog.URL + `/files/dvf.csv"}]}`))
		case "/files/dvf.csv":
			w.Header().Set("Content-Type", "text/csv")
			_, _ = w.Write([]byte("commune,valeur\nYutz,250000\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	t.Cleanup(f.catalog.Close)

	f.tabular = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.sawTabularKey = r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/resources/11111111-1111-1111-1111-111111111111/data/" {
			_, _ = w.Write([]byte(`{"meta":{"total":1},"data":[{"commune":"Yutz","code_commune":"57757"}]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"resource not found"}`))
	}))
	t.Cleanup(f.tabular.Close)

	secDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(secDir, datagouv.SecretAPIKeyName), []byte("dg-secret-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.secResolver = &secrets.Resolver{
		SecretsDir: secDir,
		LookupEnv:  func(string) (string, bool) { return "", false },
	}
	return f
}

func (f *fakeDataGouv) app(t *testing.T, dlDir string) *uai.App {
	t.Helper()
	a, err := app.New(app.Options{
		Version:     "0.1.0-pilot",
		DownloadDir: dlDir,
		ClientOpts: datagouv.Options{
			CatalogBaseURL:          f.catalog.URL + "/api/1",
			TabularBaseURL:          f.tabular.URL + "/api",
			AllowLoopbackForTesting: true,
			AllowHTTPForTesting:     true,
			Secrets:                 f.secResolver,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestPilotPureGoSDKIsolation(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-PURE-SDK",
		Title:       "Pure Go SDK isolates Catalog credentials from Tabular, confines downloads to 0600 os.Root, and compiles zero transport bloat",
		Description: "Verifies SearchDatasets, GetDataset, QueryTabular (zero X-API-KEY leakage), DownloadResource (0600 + SHA-256 receipt), and asserts go list -deps . contains neither urfave/cli/v3 nor modelcontextprotocol/go-sdk.",
		Tags:        []string{"sdk", "security"},
	}, func(c *claims.C) {
		env := newFakeDataGouv(t)
		client, err := datagouv.NewClient(datagouv.Options{
			CatalogBaseURL:          env.catalog.URL + "/api/1",
			TabularBaseURL:          env.tabular.URL + "/api",
			AllowLoopbackForTesting: true,
			AllowHTTPForTesting:     true,
			Secrets:                 env.secResolver,
		})
		if err != nil {
			c.Fatal(err)
		}

		c.Step("Query Catalog and Tabular verifying X-API-KEY stays strictly on Catalog", func() {
			page, err := client.SearchDatasets(t.Context(), datagouv.SearchDatasetsInput{Query: "dvf", PageSize: 10})
			if err != nil || len(page.Items) != 1 || page.Items[0].Organization != "DGFiP" || env.sawCatalogKey != "dg-secret-key" {
				c.Fatalf("SearchDatasets failed: page=%+v key=%q err=%v", page, env.sawCatalogKey, err)
			}
			ds, err := client.GetDataset(t.Context(), datagouv.GetDatasetInput{ID: "dvf-2026"})
			if err != nil || ds.ID != "dvf-2026" || len(ds.Resources) != 1 || ds.Resources[0].Format != "csv" {
				c.Fatalf("GetDataset failed: ds=%+v err=%v", ds, err)
			}
			tab, err := client.QueryTabular(t.Context(), datagouv.QueryTabularInput{
				ResourceID: "11111111-1111-1111-1111-111111111111",
				Filters:    map[string]string{"code_commune": "57757"},
			})
			if err != nil || len(tab.Rows) != 1 || env.sawTabularKey != "" {
				c.Fatalf("QueryTabular failed or leaked key: tab=%+v key=%q err=%v", tab, env.sawTabularKey, err)
			}
		})

		c.Step("Download resource into confined os.Root with 0600 mode and assert zero CLI/MCP deps in root SDK", func() {
			dlDir := t.TempDir()
			rec, err := client.DownloadResource(t.Context(), dlDir, datagouv.DownloadResourceInput{
				DatasetID:  "dvf-2026",
				ResourceID: "res-csv-1",
				Output:     "exports/dvf.csv",
			})
			if err != nil || rec.Bytes == 0 || !strings.HasPrefix(rec.SHA256, "sha256:") {
				c.Fatalf("DownloadResource failed: rec=%+v err=%v", rec, err)
			}
			info, err := os.Stat(filepath.Join(dlDir, "exports/dvf.csv"))
			if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
				c.Fatalf("expected 0600 file permissions, got %o err=%v", info.Mode().Perm(), err)
			}

			// Verify pure Go SDK root package pulls ZERO CLI or MCP dependencies.
			out, err := exec.CommandContext(t.Context(), "go", "list", "-f", "{{range .Deps}}{{println .}}{{end}}", ".").Output()
			if err != nil {
				c.Fatalf("go list -deps failed: %v", err)
			}
			deps := strings.Split(strings.TrimSpace(string(out)), "\n")
			for _, forbidden := range []string{"github.com/urfave/cli/v3", "github.com/modelcontextprotocol/go-sdk/mcp", "github.com/fmind/uai/runner"} {
				if slices.Contains(deps, forbidden) {
					c.Fatalf("root SDK package pulled forbidden transport dependency %q", forbidden)
				}
			}
			c.Record("pure_sdk_dep_count", len(deps))
		})
	})
}

func TestPilotCLISurfaceAndBinary(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-CLI-SURFACE",
		Title:       "Compiled binary and runner expose JSON CLI, --fields, schema, dry-run downloads, completions, and semantic exit codes",
		Description: "Verifies root domain verbs, compact projected JSON, schema introspection, dry-run download preview, skill check, prompt render, and compiled cmd/data-gouv-fr binary execution.",
		Tags:        []string{"cli"},
	}, func(c *claims.C) {
		env := newFakeDataGouv(t)
		dlDir := t.TempDir()
		a := env.app(t, dlDir)
		cfgDir := t.TempDir()

		c.Step("Execute domain commands, --fields projection, dry-run download, skill check, and prompt render", func() {
			var out, errBuf bytes.Buffer
			code := runner.Execute(t.Context(), a, []string{"data-gouv-fr", "datasets", "search", "--q", "dvf", "--fields", "title"}, runner.IO{
				Stdout: &out, Stderr: &errBuf, ConfigDir: cfgDir,
			}, cli.NewSurface())
			if code != uai.ExitOK || !strings.Contains(out.String(), `"title":"Demandes de valeurs foncieres"`) || strings.Contains(out.String(), `"organization"`) {
				c.Fatalf("CLI datasets search failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
			}

			out.Reset()
			errBuf.Reset()
			code = runner.Execute(t.Context(), a, []string{"data-gouv-fr", "resources", "download", "--dataset-id", "dvf-2026", "--resource-id", "res-csv-1", "--output", "dvf.csv", "--dry-run"}, runner.IO{
				Stdout: &out, Stderr: &errBuf, ConfigDir: cfgDir,
			}, cli.NewSurface())
			if code != uai.ExitOK || !strings.Contains(out.String(), `"dry_run":true`) {
				c.Fatalf("CLI dry-run download failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
			}

			out.Reset()
			errBuf.Reset()
			code = runner.Execute(t.Context(), a, []string{"data-gouv-fr", "datasets", "get", "--id", "missing-ds"}, runner.IO{
				Stdout: &out, Stderr: &errBuf, ConfigDir: cfgDir,
			}, cli.NewSurface())
			if code != uai.ExitNotFound {
				c.Fatalf("expected exit 5 for missing dataset, got %d err=%s", code, errBuf.String())
			}
		})

		c.Step("Compile cmd/data-gouv-fr binary and verify schema, skill check, prompt render, and bash completion", func() {
			binPath := filepath.Join(t.TempDir(), "data-gouv-fr")
			buildArgs := []string{"build"}
			if os.Getenv("GOCOVERDIR") != "" {
				buildArgs = append(buildArgs, "-cover")
			}
			buildArgs = append(buildArgs, "-o", binPath, "./cmd/data-gouv-fr")
			buildCmd := exec.CommandContext(t.Context(), "go", buildArgs...)
			if out, err := buildCmd.CombinedOutput(); err != nil {
				c.Fatalf("go build binary failed: %v\n%s", err, out)
			}
			for _, args := range [][]string{
				{"schema"},
				{"skill", "check"},
				{"prompt", "render", "dataset-audit", "--arg", "dataset_id=dvf-2026", "--raw"},
				{"completion", "bash"},
			} {
				cmd := exec.CommandContext(t.Context(), binPath, args...)
				out, err := cmd.CombinedOutput()
				if err != nil || len(out) == 0 {
					c.Fatalf("binary %v failed: %v\n%s", args, err, out)
				}
			}
			c.Record("compiled_binary_verified", true)
		})
	})
}

func TestPilotMCPRealClientConformance(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-MCP-SURFACE",
		Title:       "Live MCP client negotiates 2026-07-28 and 2025-11-25 across stateless-json and streamable-sse modes",
		Description: "Verifies real sdkmcp.Client calls to data_gouv_fr_datasets_search, skill://data-gouv-fr/SKILL.md resource reads, and dataset-audit prompt rendering under short WriteTimeout.",
		Tags:        []string{"mcp"},
	}, func(c *claims.C) {
		env := newFakeDataGouv(t)
		a := env.app(t, t.TempDir())
		srv, err := uaimcp.NewServer(a, uaimcp.ServerOptions{PublicURL: "https://data-gouv-fr.example.com"})
		if err != nil {
			c.Fatal(err)
		}

		for _, mode := range []uaimcp.HTTPMode{uaimcp.ModeStatelessJSON, uaimcp.ModeStreamableSSE} {
			h, err := srv.NewHTTPHandler(uaimcp.HTTPConfig{Mode: mode})
			if err != nil {
				c.Fatal(err)
			}
			ts := httptest.NewUnstartedServer(h)
			ts.Config.WriteTimeout = 40 * time.Millisecond
			ts.Start()
			t.Cleanup(ts.Close)

			for _, ver := range []string{"2026-07-28", "2025-11-25"} {
				client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "pilot-test", Version: "1.0"}, nil)
				session, err := client.Connect(t.Context(), &sdkmcp.StreamableClientTransport{Endpoint: ts.URL}, &sdkmcp.ClientSessionOptions{ProtocolVersion: ver})
				if err != nil {
					c.Fatalf("connect(%s, %s) failed: %v", mode, ver, err)
				}
				res, err := session.CallTool(t.Context(), &sdkmcp.CallToolParams{
					Name:      "data_gouv_fr_datasets_search",
					Arguments: map[string]any{"q": "dvf", "fields": []string{"title"}},
				})
				if err != nil || res.IsError {
					_ = session.Close()
					c.Fatalf("CallTool(%s, %s) failed: res=%+v err=%v", mode, ver, res, err)
				}
				raw, mErr := json.Marshal(res.StructuredContent)
				if mErr != nil || !strings.Contains(string(raw), "Demandes de valeurs foncieres") {
					_ = session.Close()
					c.Fatalf("unexpected MCP structuredContent: %s err=%v", raw, mErr)
				}
				resRead, err := session.ReadResource(t.Context(), &sdkmcp.ReadResourceParams{URI: "skill://data-gouv-fr/SKILL.md"})
				if err != nil || len(resRead.Contents) == 0 {
					_ = session.Close()
					c.Fatalf("ReadResource failed: %v", err)
				}
				pRes, err := session.GetPrompt(t.Context(), &sdkmcp.GetPromptParams{Name: "dataset-audit", Arguments: map[string]string{"dataset_id": "dvf-2026"}})
				_ = session.Close()
				if err != nil || len(pRes.Messages) == 0 {
					c.Fatalf("GetPrompt failed: %v", err)
				}
			}
		}
		c.Record("mcp_matrix_verified", []string{"stateless-json@2026-07-28", "stateless-json@2025-11-25", "streamable-sse@2026-07-28", "streamable-sse@2025-11-25"})
	})
}

func TestPilotDualHTTPAndNativeProxy(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-DUAL-HTTP",
		Title:       "Dual HTTP serves OpenAPI 3.1.0 api-agent discovery and isolates /catalog and /tabular in api-native proxy",
		Description: "Verifies /openapi.json, /schemas/*, /llms.txt, RFC 9727 api-catalog, Agent Skills archive, /v1/datasets, /v1/tabular, and api-native per-origin credential isolation and traversal blocks.",
		Tags:        []string{"http", "proxy", "security"},
	}, func(c *claims.C) {
		env := newFakeDataGouv(t)
		a := env.app(t, t.TempDir())

		c.Step("Verify api-agent discovery stack and typed endpoints", func() {
			h, err := httpapi.NewHandler(a, httpapi.Config{PublicURL: "https://data-gouv-fr.example.com"})
			if err != nil {
				c.Fatal(err)
			}
			for _, path := range []string{
				"/health",
				"/openapi.json",
				"/schemas/datasets.search.json",
				"/llms.txt",
				"/.well-known/api-catalog",
				"/.well-known/agent-skills/index.json",
				"/.well-known/agent-skills/data-gouv-fr/skill.tar.gz",
				"/v1/prompts/dataset-audit",
				"/v1/datasets?q=dvf&fields=title",
				"/v1/tabular/11111111-1111-1111-1111-111111111111",
			} {
				req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:8080"+path, http.NoBody)
				req.Host = "127.0.0.1:8080"
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					c.Fatalf("api-agent GET %s failed: %d body=%s", path, rec.Code, rec.Body.String())
				}
			}
		})

		c.Step("Verify api-native isolates /catalog X-API-KEY from /tabular and rejects traversal and mutations", func() {
			env.sawCatalogKey = ""
			env.sawTabularKey = ""
			ph, err := proxy.NewHandler(proxy.Config{
				Origins:                 a.Origins,
				ListenAddr:              "127.0.0.1:8081",
				AllowLoopbackForTesting: true,
				AllowHTTPForTesting:     true,
				Secrets:                 env.secResolver,
			})
			if err != nil {
				c.Fatal(err)
			}

			reqCat := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:8081/catalog/datasets/", http.NoBody)
			reqCat.Host = "127.0.0.1:8081"
			rec := httptest.NewRecorder()
			ph.ServeHTTP(rec, reqCat)
			if rec.Code != http.StatusOK || env.sawCatalogKey != "dg-secret-key" {
				c.Fatalf("/catalog proxy failed: code=%d key=%q", rec.Code, env.sawCatalogKey)
			}

			reqTab := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:8081/tabular/resources/11111111-1111-1111-1111-111111111111/data/", http.NoBody)
			reqTab.Host = "127.0.0.1:8081"
			rec = httptest.NewRecorder()
			ph.ServeHTTP(rec, reqTab)
			if rec.Code != http.StatusOK || env.sawTabularKey != "" {
				c.Fatalf("/tabular proxy failed or leaked key: code=%d key=%q", rec.Code, env.sawTabularKey)
			}

			// Traversal and write method fail closed.
			badReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:8081/catalog/ok", http.NoBody)
			badReq.Host = "127.0.0.1:8081"
			badReq.URL.RawPath = "/catalog/public%3badmin"
			badReq.URL.Path = "/catalog/public%3badmin"
			rec = httptest.NewRecorder()
			ph.ServeHTTP(rec, badReq)
			if rec.Code != http.StatusBadRequest {
				c.Fatalf("expected 400 for encoded semicolon traversal, got %d", rec.Code)
			}
			postReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://127.0.0.1:8081/catalog/datasets/", http.NoBody)
			postReq.Host = "127.0.0.1:8081"
			rec = httptest.NewRecorder()
			ph.ServeHTTP(rec, postReq)
			if rec.Code != http.StatusMethodNotAllowed {
				c.Fatalf("expected 405 on read-only proxy POST, got %d", rec.Code)
			}
			c.Record("dual_http_verified", true)
		})
	})
}

func TestPilotSkillsPromptsAndManifestZeroDrift(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-BUNDLES-AND-MANIFESTS",
		Title:       "Embedded skill, prompt catalog, bf.yaml loop asset, and generated plugin.json/mcp.json/server.json have zero drift",
		Description: "Validates skills/data-gouv-fr/ (including assets/bf-loop.yaml), prompts/dataset-audit.md dry-render, and asserts checked-in plugin.json, mcp.json, and server.json match uai/manifest output byte-for-byte.",
		Tags:        []string{"skills", "prompts", "security"},
	}, func(c *claims.C) {
		a, err := app.New(app.Options{Version: "0.1.0"})
		if err != nil {
			c.Fatal(err)
		}

		bundle, err := skill.Load(datagouv.SkillFS, "data-gouv-fr")
		if err != nil {
			c.Fatalf("skill.Load failed: %v", err)
		}
		if _, err := bundle.File("assets/bf-loop.yaml"); err != nil {
			c.Fatalf("expected bf-loop.yaml asset in skill bundle: %v", err)
		}

		cat, err := prompt.Load(datagouv.PromptsFS)
		if err != nil {
			c.Fatalf("prompt.Load failed: %v", err)
		}
		if err := cat.Check(a); err != nil {
			c.Fatalf("prompt.Check failed: %v", err)
		}

		wantPlugin, err := manifest.GeneratePluginJSON(a)
		if err != nil {
			c.Fatal(err)
		}
		wantMCP, err := manifest.GenerateMCPJSON(a, "data-gouv-fr")
		if err != nil {
			c.Fatal(err)
		}
		wantServer, err := manifest.GenerateServerJSON(a, "io.github.fmind/data-gouv-fr-uai", "")
		if err != nil {
			c.Fatal(err)
		}
		if err := manifest.VerifyPluginJSON(wantPlugin); err != nil {
			c.Fatal(err)
		}
		if err := manifest.VerifyMCPJSON(wantMCP); err != nil {
			c.Fatal(err)
		}

		for _, tc := range []struct {
			file string
			want []byte
		}{
			{"plugin.json", wantPlugin},
			{"mcp.json", wantMCP},
			{"server.json", wantServer},
		} {
			committed, err := os.ReadFile(tc.file)
			if err != nil {
				c.Fatalf("read committed %s: %v", tc.file, err)
			}
			if err := manifest.VerifyNoDrift(tc.want, committed, tc.file); err != nil {
				c.Fatalf("manifest drift detected in %s: %v", tc.file, err)
			}
		}
		c.Record("manifests_zero_drift", []string{"plugin.json", "mcp.json", "server.json"})
	})
}
