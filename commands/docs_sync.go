package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/docs"
)

// DocsSync reads the docs of every edition from the Larakit repository. The
// server also runs it every hour (see bootstrap/app.go).
type DocsSync struct {
	from string
}

func (*DocsSync) Name() string        { return "docs:sync" }
func (*DocsSync) Description() string { return "Read the docs from the Larakit repository" }

func (d *DocsSync) Flags(flags *flag.FlagSet) {
	flags.StringVar(&d.from, "from", "", "Read a clone on this machine instead of GitHub")
}

func (d *DocsSync) Run(ctx context.Context, c *console.Console) error {
	var source docs.Source = docs.NewGitHub()
	if d.from != "" {
		source = docs.Local{Dir: d.from}
	}
	done, err := docs.Sync(ctx, source)
	for _, line := range done {
		c.Line(line)
	}
	if err != nil {
		return err
	}
	c.Success("The docs are up to date.")
	return nil
}
