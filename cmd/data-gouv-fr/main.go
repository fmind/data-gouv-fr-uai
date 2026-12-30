// Command data-gouv-fr exposes France's data.gouv.fr open-data platform across
// CLI, MCP (stdio + Streamable HTTP), Dual HTTP (api-agent + api-native),
// UTCP, Agent Skills, and Prompts from one static UAI binary.
package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/fmind/uai/cli"
	"github.com/fmind/uai/surfaces"

	"github.com/fmind/data-gouv-fr-uai/internal/app"
)

var version = "0.0.0-dev"

func main() {
	os.Exit(run(os.Args, cli.IO{Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}, app.Options{Version: version}))
}

func run(args []string, ioCfg cli.IO, opts app.Options) int {
	sigPipe := make(chan os.Signal, 1)
	signal.Notify(sigPipe, syscall.SIGPIPE)
	defer signal.Stop(sigPipe)
	ctx, stop := cli.SignalContext()
	defer stop()

	a, err := app.New(opts)
	if err != nil {
		if ioCfg.Stderr != nil {
			_, _ = ioCfg.Stderr.Write([]byte(err.Error() + "\n"))
		}
		return 1
	}
	return surfaces.Execute(ctx, a, args, ioCfg)
}
