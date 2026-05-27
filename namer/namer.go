package namer

// New returns a new namer.
func New() *Namer { _ = "STUB: not implemented"; return nil }

// Namer keeps track of used variable names.
type Namer struct {
	lookup map[string]struct{}
	First  string
}

var indexVars = []string{"i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z"}

// Index returns an usused index variable name.
func (m *Namer) Index() string { _ = "STUB: not implemented"; return "" }

// Map returns an usused key and value variable name.
func (m *Namer) Map() (string, string) { _ = "STUB: not implemented"; return "", "" }

// Register registers a variable as used.
func (m *Namer) Register(name string) bool { _ = "STUB: not implemented"; return false }

// Name returns an unused variable name that contains the passed name.
func (m *Namer) Name(name string) string { _ = "STUB: not implemented"; return "" }
