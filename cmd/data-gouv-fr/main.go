// Command data-gouv-fr exposes France's data.gouv.fr open-data platform across
// CLI, stateless MCP (stdio + Streamable HTTP), curated HTTP API (api-agent),
// Agent Skills, Prompts, and Agent Plugins 1.1.0 from one static UAI binary.
package main

import (
	"os"

	"github.com/fmind/uai/surfaces"

	datagouv "github.com/fmind/data-gouv-fr-uai"
	"github.com/fmind/data-gouv-fr-uai/internal/app"
)

var version = datagouv.Version

func main() {
	a, err := app.New(app.Options{Version: version})
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	os.Exit(surfaces.Main(a))
}
