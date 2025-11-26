package commnads

import "flag"

type CLICommand interface {
	Init(*flag.FlagSet)
	Execute() error
}
