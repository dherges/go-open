package foo

import (
	"testing"
)

func TestNewFoo(t *testing.T) {
	a := NewFoo()
	if a == nil {
		t.Fatal("Expected a to be non-nil!")
	}
}
