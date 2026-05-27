package enum

import "regexp"

type Config struct {
	Unknown  string
	Enabled  bool
	Excludes IDPatterns
}

type IDPattern struct {
	Path *regexp.Regexp
	Name *regexp.Regexp
}

type IDPatterns []IDPattern

func (ids IDPatterns) Matches(path, name string) bool { _ = "STUB: not implemented"; return false }
