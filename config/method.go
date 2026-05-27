package config

import (
	"go/types"
	"regexp"

	"github.com/jmattheis/goverter/method"
)

const (
	configMap     = "map"
	configDefault = "default"
)

var StructMethodContextRegex = regexp.MustCompile(".*")

type Method struct {
	*method.Definition
	Common

	Constructor *method.Definition
	AutoMap     []string
	Fields      map[string]*FieldMapping
	EnumMapping *EnumMapping

	RawFieldSettings []string

	Location    string
	updateParam string
	localOpts   method.LocalOpts
}

type FieldMapping struct {
	Source   string
	Function *method.Definition
	Ignore   bool
}

func (m *Method) Field(targetName string) *FieldMapping { _ = "STUB: not implemented"; return nil }

func parseMethods(ctx *context, rawConverter *RawConverter, c *Converter) error {
	_ = "STUB: not implemented"
	return nil
}

func parseMethod(ctx *context, c *Converter, obj types.Object, rawMethod RawLines) (*Method, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func parseMethodLine(ctx *context, c *Converter, m *Method, value string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func parseMethodMap(remaining string) (source, target, custom string, err error) {
	_ = "STUB: not implemented"
	return "", "", "", nil
}
