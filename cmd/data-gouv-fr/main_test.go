package main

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

	"github.com/fmind/uai"
	"github.com/fmind/uai/secrets"
	"github.com/fmind/uai/surfaces"
	"github.com/fmind/uai/surfaces/cli"
	"github.com/fmind/uai/surfaces/httpapi"
	uaimcp "github.com/fmind/uai/surfaces/mcp"
	"github.com/fmind/uai/surfaces/uaitest"

	datagouv "github.com/fmind/data-gouv-fr-uai"
	"github.com/fmind/data-gouv-fr-uai/internal/app"
)

type fakeUpstream struct {
	catalog       *httptest.Server
	tabular       *httptest.Server
	sawCatalogKey string
	sawTabularKey string
	secResolver   *secrets.Resolver
}

func newFakeUpstream(tb testing.TB) *fakeUpstream {
	tb.Helper()
	f := &fakeUpstream{}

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
		switch r.URL.Path {
		case "/api/resources/11111111-1111-1111-1111-111111111111/data/":
			_, _ = w.Write([]byte(`{"meta":{"total":1},"data":[{"commune":"Paris","code_commune":"75056"}]}`))
			return
		case "/api/resources/11111111-1111-1111-1111-111111111111/profile/":
			_, _ = w.Write([]byte(`{"dataset_id":"dvf-2026","profile":{"header":["code_commune","commune"],"encoding":"UTF-8","separator":",","total_lines":1,"columns":{"code_commune":{"score":1.0,"format":"string","python_type":"string"},"commune":{"score":1.0,"format":"string","python_type":"string"}}}}`))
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

func (f *fakeUpstream) app(tb testing.TB, dlDir string) *uai.App {
	tb.Helper()
	a, err := app.New(app.Options{
		Version:     datagouv.Version,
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

func TestAllSurfacesAndManifestZeroDrift(t *testing.T) {
	t.Parallel()

	// 1. Pure Go SDK pulls zero CLI, MCP, or HTTP server packages.
	if depCount := uaitest.VerifyPureSDKIsolation(t, "../.."); depCount <= 0 {
		t.Fatalf("expected non-empty pure SDK dependency list, got %d", depCount)
	}

	env := newFakeUpstream(t)
	a := env.app(t, t.TempDir())

	// 2. CLI conformance + projected datasets/tabular queries + dry-run download + semantic exit 5.
	env.sawCatalogKey = ""
	uaitest.VerifyCLI(t, a, uaitest.CLIOptions{
		SampleArgs:       []string{"datasets", "search", "--q", "dvf", "--fields", "title"},
		ExpectOutputText: "Demandes de valeurs foncieres",
		SchemaOpID:       "datasets.search",
	})
	if env.sawCatalogKey != "dg-secret-key" {
		t.Fatalf("expected CLI to fall back to ClientOpts.Secrets for X-API-KEY, got %q", env.sawCatalogKey)
	}

	runCLI := func(args ...string) (int, string, string) {
		var out, errBuf bytes.Buffer
		code := surfaces.Execute(t.Context(), a, append([]string{"data-gouv-fr"}, args...), cli.IO{
			Stdin:     strings.NewReader(""),
			Stdout:    &out,
			Stderr:    &errBuf,
			ConfigDir: t.TempDir(),
		})
		return code, out.String(), errBuf.String()
	}

	if code, out, errOut := runCLI("datasets", "search", "--tag", "dvf", "--file-format", "csv", "--sort", "-last_update", "--fields", "title"); code != uai.ExitOK || !strings.Contains(out, "Demandes de valeurs foncieres") {
		t.Fatalf("CLI datasets search with filters failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, errOut := runCLI("tabular", "profile", "--resource-id", "11111111-1111-1111-1111-111111111111", "--fields", "total_lines,columns"); code != uai.ExitOK || !strings.Contains(out, `"total_lines":1`) || !strings.Contains(out, `"code_commune"`) || strings.Contains(out, `"encoding"`) {
		t.Fatalf("CLI tabular profile with --fields failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, errOut := runCLI("tabular", "query", "--resource-id", "11111111-1111-1111-1111-111111111111", "--filters", "code_commune=75056", "--fields", "commune"); code != uai.ExitOK || !strings.Contains(out, `"commune":"Paris"`) || strings.Contains(out, `"code_commune"`) {
		t.Fatalf("CLI tabular query with --fields failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, errOut := runCLI("resources", "list", "--dataset-id", "dvf-2026", "--fields", "id,format"); code != uai.ExitOK || !strings.Contains(out, `"id":"res-csv-1"`) || !strings.Contains(out, `"format":"csv"`) || strings.Contains(out, `"title"`) {
		t.Fatalf("CLI resources list with --fields failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, errOut := runCLI("resources", "download", "--dataset-id", "dvf-2026", "--resource-id", "res-csv-1", "--output", "dvf.csv", "--dry-run"); code != uai.ExitOK || !strings.Contains(out, `"dry_run":true`) {
		t.Fatalf("CLI dry-run download failed: code=%d out=%s err=%s", code, out, errOut)
	}
	if code, _, _ := runCLI("datasets", "get", "--id", "missing-ds"); code != uai.ExitNotFound {
		t.Fatalf("expected exit 5 for missing dataset, got %d", code)
	}

	// 3. Local MCP stdio (includes LocalOnly resources.download dry-run) and remote MCP HTTP matrix (excludes LocalOnly).
	uaitest.VerifyMCPStdio(t, a, uaitest.MCPStdioOptions{
		ToolName:         "data_gouv_fr_resources_download_dry_run",
		ToolArgs:         map[string]any{"dataset_id": "dvf-2026", "resource_id": "res-csv-1", "output": "dvf.csv"},
		ExpectOutputText: `"dry_run":true`,
		SkillResourceURI: "skill://data-gouv-fr/SKILL.md",
		PromptName:       "dataset-audit",
		PromptArgs:       map[string]string{"dataset_id": "dvf-2026"},
	})
	uaitest.VerifyMCPMatrix(t, a, uaitest.MCPMatrixOptions{
		PublicURL:        "https://data-gouv-fr.example.com",
		ToolName:         "data_gouv_fr_datasets_search",
		ToolArgs:         map[string]any{"q": "dvf", "fields": []string{"title"}},
		ExpectOutputText: "Demandes de valeurs foncieres",
		SkillResourceURI: "skill://data-gouv-fr/SKILL.md",
		PromptName:       "dataset-audit",
		PromptArgs:       map[string]string{"dataset_id": "dvf-2026"},
	})
	// Confirm LocalOnly resources.download is never exposed on HTTP MCP even with AllowMutations.
	mcpSrv, err := uaimcp.NewServer(a, uaimcp.ServerOptions{AllowMutations: true})
	if err != nil {
		t.Fatal(err)
	}
	mcpHandler, err := mcpSrv.NewHTTPHandler(uaimcp.HTTPConfig{Mode: uaimcp.ModeStatelessJSON})
	if err != nil {
		t.Fatal(err)
	}
	listReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://127.0.0.1:8080/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	listReq.Host = "127.0.0.1:8080"
	listReq.Header.Set("Content-Type", "application/json")
	listReq.Header.Set("Accept", "application/json, text/event-stream")
	listRec := httptest.NewRecorder()
	mcpHandler.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK || strings.Contains(listRec.Body.String(), "resources_download") {
		t.Fatalf("expected LocalOnly resources.download omitted from HTTP MCP, got %d body=%s", listRec.Code, listRec.Body.String())
	}

	// 4. Curated HTTP api-agent discovery, typed endpoints, origin isolation, and LocalOnly omission.
	env.sawCatalogKey = ""
	env.sawTabularKey = ""
	uaitest.VerifyAgentHTTP(t, a, uaitest.AgentHTTPOptions{
		PublicURL:   "https://data-gouv-fr.example.com",
		OpSchemaID:  "datasets.search",
		RejectPath:  "/v1/datasets?q=dvf",
		ExpectSkill: true,
		ProbePaths: []string{
			"/.well-known/agent-skills/data-gouv-fr/SKILL.md",
			"/v1/prompts/dataset-audit",
			"/v1/datasets?q=dvf&file_format=csv&sort=-last_update&fields=title",
			"/v1/resources/dvf-2026?fields=id,format",
			"/v1/tabular/11111111-1111-1111-1111-111111111111/profile?fields=total_lines,columns",
			"/v1/tabular/11111111-1111-1111-1111-111111111111?filters%5Bcode_commune%5D=75056&fields=commune",
		},
	})
	if env.sawCatalogKey != "dg-secret-key" || env.sawTabularKey != "" {
		t.Fatalf("origin credential isolation violated: catalog=%q tabular=%q", env.sawCatalogKey, env.sawTabularKey)
	}
	httpHandler, err := httpapi.NewHandler(a, httpapi.Config{PublicURL: "https://data-gouv-fr.example.com", AllowMutations: true})
	if err != nil {
		t.Fatal(err)
	}
	oaReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:8080/openapi.json", http.NoBody)
	oaReq.Host = "127.0.0.1:8080"
	oaRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(oaRec, oaReq)
	if oaRec.Code != http.StatusOK || strings.Contains(oaRec.Body.String(), "resources.download") {
		t.Fatalf("expected LocalOnly resources.download omitted from OpenAPI, got %d body=%s", oaRec.Code, oaRec.Body.String())
	}
	localSchemaReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:8080/schemas/resources.download.json", http.NoBody)
	localSchemaReq.Host = "127.0.0.1:8080"
	localSchemaRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(localSchemaRec, localSchemaReq)
	if localSchemaRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for LocalOnly /schemas/resources.download.json, got %d", localSchemaRec.Code)
	}
	// API-key-authenticated Catalog response must emit Cache-Control: private, no-store (never public).
	authReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:8080/v1/datasets?q=dvf", http.NoBody)
	authReq.Host = "127.0.0.1:8080"
	authRec := httptest.NewRecorder()
	httpHandler.ServeHTTP(authRec, authReq)
	if authRec.Code != http.StatusOK || authRec.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("expected authenticated Catalog response to emit private, no-store, got code=%d cc=%q", authRec.Code, authRec.Header().Get("Cache-Control"))
	}

	// 5. Committed manifests (plugin.json, mcp.json) match app metadata with zero drift.
	uaitest.VerifyManifests(t, a, "../..", uaitest.ManifestOptions{})
}

func TestCompiledBinarySmoke(t *testing.T) {
	t.Parallel()

	binName := "data-gouv-fr"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), binName)
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binPath, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build binary failed: %v\n%s", err, out)
	}
	for _, args := range [][]string{
		{"--version"},
		{"schema"},
		{"schema", "--group", "datasets"},
		{"skill", "check"},
		{"prompt", "check"},
		{"prompt", "render", "dataset-audit", "--arg", "dataset_id=dvf-2026", "--raw"},
		{"manifest", "check", "--dir", "../..", "--expect-version", datagouv.Version},
		{"completion", "bash"},
	} {
		out, err := exec.CommandContext(t.Context(), binPath, args...).CombinedOutput()
		if err != nil || len(out) == 0 {
			t.Fatalf("binary %v failed: %v\n%s", args, err, out)
		}
	}
}
