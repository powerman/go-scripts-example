// Outdated shows what `mise run bump` would upgrade.
// It is an example of a mise task in Go
// which filters the output of external commands through pipes.
package main

import (
	"github.com/alecthomas/kong"
)

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Description("Show tools of mise.toml and Go modules of scripts which `mise run bump` would upgrade."+
			" It changes nothing."),
		kong.UsageOnError(),
	)
	ctx.BindTo(WireApp(), (*App)(nil))
	ctx.FatalIfErrorf(ctx.Run())
}
