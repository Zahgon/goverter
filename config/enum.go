package config

import (
	"github.com/jmattheis/goverter/enum"
)

const (
	EnumActionPanic  = "@panic"
	EnumActionError  = "@error"
	EnumActionIgnore = "@ignore"
)

type EnumMapping struct {
	Transformers []ConfiguredTransformer
	Map          map[string]string
}

type ConfiguredTransformer struct {
	Name        string
	Transformer enum.Transformer
	Config      string
}

func parseTransformer(ctx *context, name, config string) (ConfiguredTransformer, error) {
	_ = "STUB: not implemented"
	return *new(ConfiguredTransformer), nil
}

func IsEnumAction(s string) bool { _ = "STUB: not implemented"; return false }

func validateEnumAction(s string) error { _ = "STUB: not implemented"; return nil }

func parseIDPattern(cwd, rest string) (pattern enum.IDPattern, err error) {
	_ = "STUB: not implemented"
	return *new(enum.IDPattern), nil
}
