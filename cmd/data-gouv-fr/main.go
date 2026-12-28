// Command data-gouv-fr exposes France's data.gouv.fr open-data platform across
// CLI, MCP (stdio + Streamable HTTP), Dual HTTP (api-agent + api-native),
// Agent Skills, and Prompts from one static UAI binary.
package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/fmind/uai/runner"
	"github.com/fmind/uai/transport/cli"

	"github.com/fmind/data-gouv-fr-uai/internal/app"
)

var version = "0.0.0-dev"

func main() {
	os.Exit(run(os.Args, runner.IO{Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}, app.Options{Version: version}))
}

func run(args []string, ioCfg runner.IO, opts app.Options) int {
	signal.Ignore(syscall.SIGPIPE)
	ctx, stop := runner.SignalContext()
	defer stop()

	a, err := app.New(opts)
	if err != nil {
		if ioCfg.Stderr != nil {
			_, _ = ioCfg.Stderr.Write([]byte(err.Error() + "\n"))
		}
		return 1
	}
	return runner.Execute(
		ctx,
		a,
		args,
		ioCfg,
		cli.NewSurface(),
		cli.NewMCPSurface(cli.MCPSurfaceOptions{}),
		cli.NewHTTPAPISurface(nil),
		cli.NewProxySurface(nil),
	)
}
