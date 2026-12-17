package foo

import (
)

// Implement an idempotent insert


type Foo interface {
	Insert(uint) (uint, error)
}

func NewFoo() Foo {
	a := &fooImpl{}
	a.Insert(0)

	return nil
}

type fooImpl struct {
}

func (*fooImpl) Insert(value uint) (uint, error) {
	return 0, nil
}
