package patherr

type Error struct {
	Path  []any
	Inner error
}

func (e *Error) Error() string { _ = "STUB: not implemented"; return "" }

func Wrap(err error, path ...any) error { _ = "STUB: not implemented"; return nil }

func Key(v any) any      { _ = "STUB: not implemented"; return *new(any) }
func Index(v int) any    { _ = "STUB: not implemented"; return *new(any) }
func Field(v string) any { _ = "STUB: not implemented"; return *new(any) }
