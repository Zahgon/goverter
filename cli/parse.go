package cli

type Strings []string

func (s Strings) String() string { _ = "STUB: not implemented"; return "" }

func (s *Strings) Set(value string) error { _ = "STUB: not implemented"; return nil }

func Parse(args []string) (Command, error) { _ = "STUB: not implemented"; return *new(Command), nil }

func parseGen(cmd string, args []string) (Command, error) {
	_ = "STUB: not implemented"
	return *new(Command), nil
}

func usageErr(err, cmd string) error { _ = "STUB: not implemented"; return nil }

func usage(cmd string) string { _ = "STUB: not implemented"; return "" }
