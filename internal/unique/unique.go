package unique

import (
	"errors"
	"sync"
)

// For implementing iodempotnte operations: check uniqueness of a value!

// ErrDuplicate indicates that a value already exists in the store, i.e. value is non-unique
var ErrDuplicate = errors.New("value already exists")

// Foo is an API for checking uniqueness of a given value
type Foo interface {

	// Insert stores value if it is not already present.
	// Returns (true, nil) if newly inserted, or (false, ErrDuplicate) if already present.
	// Implementation is backed by a map in memory.
	// Time complexity: O(1) amortized.
	// Space complexity: O(n) over the store's lifetime (the in-memory grows indefinetly).
	Insert(uint) (bool, error)
}

func NewFoo() Foo {
	return &fooImpl{
		store: make(map[uint]struct{}),
	}
}

type fooImpl struct {
	mu sync.Mutex
	store map[uint]struct{}
}

func (f *fooImpl) Insert(value uint) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, exists := f.store[value]; exists {
		return false, ErrDuplicate
	}
	f.store[value] = struct{}{}

	return true, nil
}
