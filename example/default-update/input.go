package example

// goverter:converter
// goverter:default:update
type Converter interface {
	// goverter:default NewOutput
	Convert(*Input) *Output
}

type Input struct {
	Age  int
	Name *string
}
type Output struct {
	Age  int
	Name *string
}

func NewOutput() *Output { _ = "STUB: not implemented"; return nil }
