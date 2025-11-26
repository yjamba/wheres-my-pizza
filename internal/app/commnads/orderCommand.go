package commnads

import "flag"

type OrderCommand struct {
	port          *string
	maxConcurrent *int
}

func NewOrderCommand() CLICommand {
	return &OrderCommand{}
}

// Init implements CLICommand.
func (o *OrderCommand) Init(flagSet *flag.FlagSet) {
	o.port = flagSet.String("port", "3000", "Port to run the order service on")
	o.maxConcurrent = flagSet.Int("max-concurrent", 50, "Maximum number of concurrent orders to process")
}

// Execute implements CLICommand.
func (o *OrderCommand) Execute() error {
	panic("unimplemented")
}
