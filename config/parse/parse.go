package parse

import (
	"regexp"
)

func Command(value string) (string, string) { _ = "STUB: not implemented"; return "", "" }

func Enum[T ~string](empty bool, remaining string, values ...T) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func formatValues[T ~string](values []T) string { _ = "STUB: not implemented"; return "" }

func Bool(remaining string) (bool, error) { _ = "STUB: not implemented"; return false, nil }

func String(remaining string) (string, error) { _ = "STUB: not implemented"; return "", nil }

func Regex(remaining string) (*regexp.Regexp, error) { _ = "STUB: not implemented"; return nil, nil }
