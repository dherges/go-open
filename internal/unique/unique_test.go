package unique

import (
	"testing"
)

func TestNewFoo(t *testing.T) {
	got := NewFoo()
	if got == nil {
		t.Errorf("Expected NewFoo() to return non-nil value!, got=%v", got)
	}
}
