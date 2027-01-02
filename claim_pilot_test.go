package datagouv_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/fmind/go-claims"
	"github.com/fmind/uai"
	"github.com/fmind/uai/prompt"
	"github.com/fmind/uai/secrets"
	"github.com/fmind/uai/skill"
	"github.com/fmind/uai/surfaces"
	"github.com/fmind/uai/surfaces/cli"
	"github.com/fmind/uai/surfaces/uaitest"

	datagouv "github.com/fmind/data-gouv-fr-uai"
	"github.com/fmind/data-gouv-fr-uai/internal/app"
)

var modPilot = claims.Module{
	Slug:        "pilot",
	Title:       "data.gouv.fr UAI Multi-Surface Adapter",
	Description: "End-to-end black-box verification of UAI v0.2 surfaces on github.com/fmind/data-gouv-fr-uai using surfaces/uaitest.",
}

type fakeDataGouv struct {
	catalog       *httptest.Server
	tabular       *httptest.Server
	sawCatalogKey string
	sawTabularKey string
	secResolver   *secrets.Resolver
}

func newFakeDataGouv(tb testing.TB) *fakeDataGouv {
	tb.Helper()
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
			_, _ = w.Write([]byte("commune,valeur\nParis,250000\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	tb.Cleanup(f.catalog.Close)

	f.tabular = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.sawTabularKey = r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/resources/11111111-1111-1111-1111-111111111111/data/" {
			_, _ = w.Write([]byte(`{"meta":{"total":1},"data":[{"commune":"Paris","code_commune":"75056"}]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"resource not found"}`))
	}))
	tb.Cleanup(f.tabular.Close)

	secDir := tb.TempDir()
	if err := os.WriteFile(filepath.Join(secDir, datagouv.SecretAPIKeyName), []byte("dg-secret-key\n"), 0o600); err != nil {
		tb.Fatal(err)
	}
	f.secResolver = &secrets.Resolver{
		SecretsDir: secDir,
		LookupEnv:  func(string) (string, bool) { return "", false },
	}
	return f
}

func (f *fakeDataGouv) app(tb testing.TB, dlDir string) *uai.App {
	tb.Helper()
	a, err := app.New(app.Options{
		Version:     "0.1.0-pilot",
		DownloadDir: dlDir,
		ClientOpts: datagouv.Options{
			CatalogBaseURL:    f.catalog.URL + "/api/1",
			TabularBaseURL:    f.tabular.URL + "/api",
			AllowLoopback:     true,
			AllowInsecureHTTP: true,
			Secrets:           f.secResolver,
		},
	})
	if err != nil {
		tb.Fatal(err)
	}
	return a
}

func TestPilotPureGoSDKIsolation(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-PURE-SDK",
		Title:       "Pure Go SDK isolates Catalog credentials from Tabular, confines downloads to 0600 os.Root, and compiles zero transport bloat",
		Description: "Verifies SearchDatasets, GetDataset, QueryTabular (zero X-API-KEY leakage), DownloadResource (0600 + SHA-256 receipt), and uaitest.VerifyPureSDKIsolation.",
		Tags:        []string{"sdk", "security"},
	}, func(c *claims.C) {
		env := newFakeDataGouv(c)
		client, err := datagouv.NewClient(datagouv.Options{
			CatalogBaseURL:    env.catalog.URL + "/api/1",
			TabularBaseURL:    env.tabular.URL + "/api",
			AllowLoopback:     true,
			AllowInsecureHTTP: true,
			Secrets:           env.secResolver,
		})
		if err != nil {
			c.Fatal(err)
		}

		c.Step("Query Catalog and Tabular verifying X-API-KEY stays strictly on Catalog", func() {
			page, err := client.SearchDatasets(c.Context(), datagouv.SearchDatasetsInput{Query: "dvf", PageSize: 10})
			if err != nil || len(page.Items) != 1 || page.Items[0].Organization != "DGFiP" || env.sawCatalogKey != "dg-secret-key" {
				c.Fatalf("SearchDatasets failed: page=%+v key=%q err=%v", page, env.sawCatalogKey, err)
			}
			ds, err := client.GetDataset(c.Context(), datagouv.GetDatasetInput{ID: "dvf-2026"})
			if err != nil || ds.ID != "dvf-2026" || len(ds.Resources) != 1 || ds.Resources[0].Format != "csv" {
				c.Fatalf("GetDataset failed: ds=%+v err=%v", ds, err)
			}
			tab, err := client.QueryTabular(c.Context(), datagouv.QueryTabularInput{
				ResourceID: "11111111-1111-1111-1111-111111111111",
				Filters:    map[string]string{"code_commune": "75056"},
			})
			if err != nil || len(tab.Rows) != 1 || env.sawTabularKey != "" {
				c.Fatalf("QueryTabular failed or leaked key: tab=%+v key=%q err=%v", tab, env.sawTabularKey, err)
			}
		})

		c.Step("Download resource into confined os.Root with 0600 mode and verify pure SDK dependency isolation", func() {
			dlDir := c.TempDir()
			rec, err := client.DownloadResource(c.Context(), dlDir, datagouv.DownloadResourceInput{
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
			depCount := uaitest.VerifyPureSDKIsolation(c, ".")
			if depCount <= 0 {
				c.Fatalf("expected non-empty pure SDK dependency list, got %d", depCount)
			}
			c.Record("pure_sdk_isolated", true)
		})
	})
}

func TestPilotCLISurfaceAndBinary(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-CLI-SURFACE",
		Title:       "Compiled binary and runner expose JSON CLI, --fields, k=v filters, schema, manifest check, dry-run downloads, and semantic exits",
		Description: "Verifies root domain verbs, compact projected JSON, repeatable k=v filters, schema introspection, dry-run download preview, built-in manifest check, skill/prompt checks, and compiled binary execution.",
		Tags:        []string{"cli"},
	}, func(c *claims.C) {
		env := newFakeDataGouv(c)
		dlDir := c.TempDir()
		a := env.app(c, dlDir)
		cfgDir := c.TempDir()

		c.Step("Execute domain commands, uaitest.VerifyCLI, --fields projection, k=v --filters, dry-run download, and semantic exit 5", func() {
			uaitest.VerifyCLI(c, a, uaitest.CLIOptions{
				SampleArgs:       []string{"datasets", "search", "--q", "dvf", "--fields", "title"},
				ExpectOutputText: "Demandes de valeurs foncieres",
				SchemaOpID:       "datasets.search",
			})

			var out, errBuf bytes.Buffer
			code := surfaces.Execute(c.Context(), a, []string{"data-gouv-fr", "datasets", "search", "--q", "dvf", "--fields", "title"}, cli.IO{
				Stdout: &out, Stderr: &errBuf, ConfigDir: cfgDir,
			})
			if code != uai.ExitOK || !strings.Contains(out.String(), `"title":"Demandes de valeurs foncieres"`) || strings.Contains(out.String(), `"organization"`) {
				c.Fatalf("CLI datasets search failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
			}

			out.Reset()
			errBuf.Reset()
			code = surfaces.Execute(c.Context(), a, []string{"data-gouv-fr", "tabular", "query", "--resource-id", "11111111-1111-1111-1111-111111111111", "--filters", "code_commune=75056"}, cli.IO{
				Stdout: &out, Stderr: &errBuf, ConfigDir: cfgDir,
			})
			if code != uai.ExitOK || !strings.Contains(out.String(), `"commune":"Paris"`) {
				c.Fatalf("CLI tabular query with k=v filter failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
			}

			out.Reset()
			errBuf.Reset()
			code = surfaces.Execute(c.Context(), a, []string{"data-gouv-fr", "resources", "download", "--dataset-id", "dvf-2026", "--resource-id", "res-csv-1", "--output", "dvf.csv", "--dry-run"}, cli.IO{
				Stdout: &out, Stderr: &errBuf, ConfigDir: cfgDir,
			})
			if code != uai.ExitOK || !strings.Contains(out.String(), `"dry_run":true`) {
				c.Fatalf("CLI dry-run download failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
			}

			out.Reset()
			errBuf.Reset()
			code = surfaces.Execute(c.Context(), a, []string{"data-gouv-fr", "datasets", "get", "--id", "missing-ds"}, cli.IO{
				Stdout: &out, Stderr: &errBuf, ConfigDir: cfgDir,
			})
			if code != uai.ExitNotFound {
				c.Fatalf("expected exit 5 for missing dataset, got %d err=%s", code, errBuf.String())
			}
		})

		c.Step("Compile cmd/data-gouv-fr binary and verify schema, skill check, prompt render, and bash completion", func() {
			binName := "data-gouv-fr"
			if runtime.GOOS == "windows" {
				binName += ".exe"
			}
			binPath := filepath.Join(c.TempDir(), binName)
			buildCmd := exec.CommandContext(c.Context(), "go", "build", "-o", binPath, "./cmd/data-gouv-fr")
			if out, err := buildCmd.CombinedOutput(); err != nil {
				c.Fatalf("go build binary failed: %v\n%s", err, out)
			}
			for _, args := range [][]string{
				{"schema"},
				{"skill", "check"},
				{"prompt", "render", "dataset-audit", "--arg", "dataset_id=dvf-2026", "--raw"},
				{"completion", "bash"},
			} {
				out, err := exec.CommandContext(c.Context(), binPath, args...).CombinedOutput()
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
		Description: "Uses uaitest.VerifyMCPMatrix to verify live sdkmcp.Client tool calls, skill:// resources, and dataset-audit prompts under short WriteTimeout.",
		Tags:        []string{"mcp"},
	}, func(c *claims.C) {
		env := newFakeDataGouv(c)
		uaitest.VerifyMCPMatrix(c, env.app(c, c.TempDir()), uaitest.MCPMatrixOptions{
			PublicURL:        "https://data-gouv-fr.example.com",
			ToolName:         "data_gouv_fr_datasets_search",
			ToolArgs:         map[string]any{"q": "dvf", "fields": []string{"title"}},
			ExpectOutputText: "Demandes de valeurs foncieres",
			SkillResourceURI: "skill://data-gouv-fr/SKILL.md",
			PromptName:       "dataset-audit",
			PromptArgs:       map[string]string{"dataset_id": "dvf-2026"},
		})
		c.Record("mcp_matrix_verified", []string{"stateless-json@2026-07-28", "stateless-json@2025-11-25", "streamable-sse@2026-07-28", "streamable-sse@2025-11-25"})
	})
}

func TestPilotCuratedHTTPAPI(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-HTTP-API",
		Title:       "Curated HTTP api-agent serves OpenAPI 3.1.0 discovery, typed endpoints, and isolates Catalog credentials from Tabular",
		Description: "Uses uaitest.VerifyAgentHTTP to verify OpenAPI 3.1.0, RFC 9457, .well-known discovery, typed endpoints, and origin credential isolation.",
		Tags:        []string{"http", "security"},
	}, func(c *claims.C) {
		env := newFakeDataGouv(c)
		a := env.app(c, c.TempDir())

		c.Step("Verify api-agent discovery stack, typed endpoints, and Catalog vs Tabular secret isolation", func() {
			env.sawCatalogKey = ""
			env.sawTabularKey = ""
			uaitest.VerifyAgentHTTP(c, a, uaitest.AgentHTTPOptions{
				PublicURL:   "https://data-gouv-fr.example.com",
				OpSchemaID:  "datasets.search",
				RejectPath:  "/v1/datasets?q=dvf",
				ExpectSkill: true,
				ProbePaths: []string{
					"/.well-known/agent-skills/data-gouv-fr/skill.tar.gz",
					"/v1/prompts/dataset-audit",
					"/v1/datasets?q=dvf&fields=title",
					"/v1/tabular/11111111-1111-1111-1111-111111111111?filters%5Bcode_commune%5D=75056",
				},
			})
			if env.sawCatalogKey != "dg-secret-key" || env.sawTabularKey != "" {
				c.Fatalf("origin credential isolation violated: catalog=%q tabular=%q", env.sawCatalogKey, env.sawTabularKey)
			}
			c.Record("agent_http_verified", true)
		})
	})
}

func TestPilotSkillsPromptsAndManifestZeroDrift(t *testing.T) {
	t.Parallel()

	modPilot.Test(t, claims.Spec{
		ID:          "PILOT-BUNDLES-AND-MANIFESTS",
		Title:       "Embedded skill, prompt catalog, loop asset, and generated plugin.json/mcp.json have zero drift",
		Description: "Validates skills/data-gouv-fr/ (including assets/bf-loop.yaml), prompts/dataset-audit.md dry-render, built-in CLI manifest check, and uaitest.VerifyManifests.",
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

		cat, err := prompt.Load(datagouv.PromptFS)
		if err != nil {
			c.Fatalf("prompt.Load failed: %v", err)
		}
		if err := cat.Check(a); err != nil {
			c.Fatalf("prompt.Check failed: %v", err)
		}

		uaitest.VerifyManifests(c, a, ".", uaitest.ManifestOptions{})

		var out, errBuf bytes.Buffer
		if code := surfaces.Execute(c.Context(), a, []string{"data-gouv-fr", "manifest", "check", "--dir", "."}, cli.IO{
			Stdout: &out, Stderr: &errBuf, ConfigDir: c.TempDir(),
		}); code != uai.ExitOK {
			c.Fatalf("built-in manifest check failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
		}
		c.Record("manifests_zero_drift", []string{"plugin.json", "mcp.json"})
	})
}
