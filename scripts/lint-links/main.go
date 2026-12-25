// Lint-links checks local links in markdown files.
// It is an example of a Go script without a mise task, run by another Go script.
package main

import (
	"github.com/alecthomas/kong"
)

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Description("Check that local links in markdown files point to files of the repository"+
			" and to existing headings of markdown files."),
		kong.UsageOnError(),
	)
	ctx.BindTo(WireApp(), (*App)(nil))
	ctx.FatalIfErrorf(ctx.Run())
}
