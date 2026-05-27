package xtype

import (
	"golang.org/x/tools/go/types/typeutil"
)

func NewSignatureMap[T any]() *SignatureMap[T] { _ = "STUB: not implemented"; return nil }

// Implements a hash map with a Signature key. Uses the hash of types.Type via typeutil.
type SignatureMap[T any] struct {
	table map[hashedSignature][]entry[T]
}

type entry[T any] struct {
	key   Signature
	value T
}

type hashedSignature struct {
	source uint32
	target uint32
}

func (m *SignatureMap[T]) At(key Signature) (T, bool) {
	_ = "STUB: not implemented"
	return *new(T), false
}

func (m *SignatureMap[T]) Set(key Signature, value T) { _ = "STUB: not implemented"; return }

func (m *SignatureMap[T]) Values() []T { _ = "STUB: not implemented"; return nil }

func hash(t Signature) hashedSignature { _ = "STUB: not implemented"; return *new(hashedSignature) }

var theHasher typeutil.Hasher
