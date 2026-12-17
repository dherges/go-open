package foo

import (
)

// Implement an idempotent insert


type Foo interface {
	Insert(uint) (uint, error)
}

func NewFoo() Foo {
	return &fooImpl{}
}

type fooImpl struct {
}

func (*fooImpl) Insert(value uint) (uint, error) {
	return 0, nil
}
