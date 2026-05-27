package errors

// This example illustrates, that goverter automatically handles errors in sub converters

// goverter:converter
// goverter:extend ToDBPerson ToAPIPerson
type Converter interface {
	ToAPIApartment(source DBApartment) APIApartment
	ToDBApartment(source APIApartment) (DBApartment, error)
}

func ToAPIPerson(value DBPerson) APIPerson { _ = "STUB: not implemented"; return *new(APIPerson) }

func ToDBPerson(value APIPerson) (DBPerson, error) {
	_ = "STUB: not implemented"
	return *new(DBPerson), nil
}

type DBApartment struct {
	Position uint
	Owner    DBPerson
}

type DBPerson struct {
	ID        int
	FirstName string
	LastName  string
}

type APIApartment struct {
	Position uint
	Owner    APIPerson
}

type APIPerson struct {
	ID       int
	FullName string
}
