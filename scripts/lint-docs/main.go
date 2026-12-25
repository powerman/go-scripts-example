// Lint-docs checks markdown files using other scripts.
// It is an example of a mise task in Go which runs binaries of other Go scripts.
package main

import (
	"github.com/alecthomas/kong"
)

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Description("Check that tables of contents in markdown files are up to date"+
			" and their local links aren't broken."),
		kong.UsageOnError(),
	)
	ctx.BindTo(WireApp(), (*App)(nil))
	ctx.FatalIfErrorf(ctx.Run())
}
