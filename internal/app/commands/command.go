package commands

import "flag"

type CLICommand interface {
	Init(*flag.FlagSet) error
	Execute() error
}
