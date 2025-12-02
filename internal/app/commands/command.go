package commands

import (
	"context"
	"flag"
)

type CLICommand interface {
	Init(*flag.FlagSet) error
	Execute(ctx context.Context) error
}
