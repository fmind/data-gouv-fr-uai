package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/fmind/uai/runner"

	datagouv "github.com/fmind/data-gouv-fr-uai"
	"github.com/fmind/data-gouv-fr-uai/internal/app"
)

func TestRunEntrypoint(t *testing.T) {
	t.Parallel()

	var out, errBuf bytes.Buffer
	code := run([]string{"data-gouv-fr", "schema"}, runner.IO{
		Stdin:     strings.NewReader(""),
		Stdout:    &out,
		Stderr:    &errBuf,
		ConfigDir: t.TempDir(),
	}, app.Options{Version: "0.1.0"})
	if code != 0 || !strings.Contains(out.String(), "datasets.search") {
		t.Fatalf("run(schema) failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}

	errBuf.Reset()
	badCode := run([]string{"data-gouv-fr", "schema"}, runner.IO{Stderr: &errBuf}, app.Options{
		ClientOpts: datagouv.Options{CatalogBaseURL: "://bad"},
	})
	if badCode != 1 || errBuf.Len() == 0 {
		t.Fatalf("expected error code 1 for invalid app options, got %d err=%q", badCode, errBuf.String())
	}
}
