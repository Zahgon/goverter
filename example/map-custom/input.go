package example

// goverter:converter
type Converter interface {
	// goverter:map URL | PrependHTTPS
	// goverter:map . FullName | GetFullName
	// goverter:map Age | DefaultAge
	// goverter:map Value | strconv:Itoa
	Convert(Input) (Output, error)
}

type Input struct {
	URL string

	FirstName string
	LastName  string

	Value int
}
type Output struct {
	URL      string
	FullName string
	Age      int

	Value string
}

func GetFullName(input Input) string { _ = "STUB: not implemented"; return "" }

func PrependHTTPS(url string) string { _ = "STUB: not implemented"; return "" }
func DefaultAge() int                { _ = "STUB: not implemented"; return 0 }
