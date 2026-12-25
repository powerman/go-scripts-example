// Toc updates tables of contents in markdown files.
// It is an example of a mise task in Go.
package main

import (
	"github.com/alecthomas/kong"
)

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Description("Update tables of contents between <!-- toc --> and <!-- tocstop --> in markdown files."),
		kong.UsageOnError(),
	)
	ctx.BindTo(WireApp(), (*App)(nil))
	ctx.FatalIfErrorf(ctx.Run())
}
