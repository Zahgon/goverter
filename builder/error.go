package builder

// Path defines the path inside an error message.
type Path struct {
	Prefix     string
	SourceID   string
	TargetID   string
	SourceType string
	TargetType string
}

// Error defines a conversion error.
type Error struct {
	Path  []*Path
	Cause string
}

// NewError creates an error.
func NewError(cause string) *Error { _ = "STUB: not implemented"; return nil }

// Lift appends the path to the error.
func (e *Error) Lift(paths ...*Path) *Error { _ = "STUB: not implemented"; return nil }

// ToString converts the error into a string.
func ToString(err *Error) string { _ = "STUB: not implemented"; return "" }

func space(l int) string { _ = "STUB: not implemented"; return "" }
