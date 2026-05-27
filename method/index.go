package method

import (
	"github.com/jmattheis/goverter/xtype"
)

type IndexEntry[T any] struct {
	Def  *Definition
	Item *T
}

type IndexID struct {
	sig    xtype.Signature
	idx    int
	update bool
}

func NewIndex[T any]() *Index[T] { _ = "STUB: not implemented"; return nil }

type Index[T any] struct {
	Exact  *xtype.SignatureMap[[]IndexEntry[T]]
	Update []*T
}

func (l *Index[T]) GetAll() []*T { _ = "STUB: not implemented"; return nil }

func (l *Index[T]) RegisterOverrideOverlapping(t *T, def *Definition) {
	_ = "STUB: not implemented"
	return
}

func (l *Index[T]) RegisterUpdate(t *T, def *Definition) (IndexID, error) {
	_ = "STUB: not implemented"
	return *new(IndexID), nil
}

func (l *Index[T]) Register(t *T, def *Definition) (IndexID, error) {
	_ = "STUB: not implemented"
	return *new(IndexID), nil
}

func checkOverlap(left, right *Definition) error { _ = "STUB: not implemented"; return nil }

func (l *Index[T]) ByID(id IndexID) *T { _ = "STUB: not implemented"; return nil }

func (l *Index[T]) Has(sig xtype.Signature) bool { _ = "STUB: not implemented"; return false }

func (l *Index[T]) Get(sig xtype.Signature, m map[string]*xtype.Type) (*T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func satisfiedError[T any](sig xtype.Signature, available map[string]*xtype.Type, hits []IndexEntry[T]) error {
	_ = "STUB: not implemented"
	return nil
}

func AvailableContextDebug(required, available map[string]*xtype.Type) []string {
	_ = "STUB: not implemented"
	return nil
}

func satisfiesContext(required, m map[string]*xtype.Type) bool {
	_ = "STUB: not implemented"
	return false
}
