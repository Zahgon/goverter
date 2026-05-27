package main

import (
	"os"

	"github.com/jmattheis/goverter/cli"
	"github.com/jmattheis/goverter/enum"
)

func main() {
	opts := cli.RunOpts{
		EnumTransformers: map[string]enum.Transformer{
			"trim-prefix": trimPrefix,
		},
	}
	cli.Run(os.Args, opts)
}

func trimPrefix(ctx enum.TransformContext) (map[string]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
