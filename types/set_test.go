package types

import "testing"

type unhashableSetValue struct {
	Value any
}

func TestSetHashDoesNotUseSharedValueForHashingErrors(t *testing.T) {
	first := unhashableSetValue{Value: func() {}}
	second := unhashableSetValue{Value: func() {}}

	set := NewSet[unhashableSetValue]()
	firstHash := set.Hash(first)
	secondHash := set.Hash(second)

	if firstHash == "false" || secondHash == "false" {
		t.Fatalf("hashing errors must not return the shared sentinel: %q, %q", firstHash, secondHash)
	}
	if firstHash == secondHash {
		t.Fatalf("distinct values must not share a fallback hash: %q", firstHash)
	}
}
