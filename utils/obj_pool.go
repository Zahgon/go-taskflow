package utils

import "sync"

// ObjectPool with Type
type ObjectPool[T any] struct {
	pool sync.Pool
}

func NewObjectPool[T any](creator func() T) *ObjectPool[T] { _ = "STUB: not implemented"; return nil }

func (p *ObjectPool[T]) Get() T { _ = "STUB: not implemented"; return *new(T) }

func (p *ObjectPool[T]) Put(x T) { _ = "STUB: not implemented"; return }
