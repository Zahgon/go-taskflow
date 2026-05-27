package utils

import (
	"context"
	"sync"
	"sync/atomic"
)

type cotask struct {
	ctx *context.Context
	f   func()
}

func (ct *cotask) zero() { _ = "STUB: not implemented"; return }

type Copool struct {
	panicHandler func(*context.Context, interface{})
	cap          uint
	taskQ        *Queue[*cotask]
	corun        atomic.Int32
	coworker     uint
	mu           *sync.Mutex
	taskObjPool  *ObjectPool[*cotask]
}

// NewCopool return a goroutine pool with specified cap
func NewCopool(cap uint) *Copool { _ = "STUB: not implemented"; return nil }

// Go executes f.
func (cp *Copool) Go(f func()) { _ = "STUB: not implemented"; return }

// CtxGo executes f and accepts the context.
func (cp *Copool) CtxGo(ctx *context.Context, f func()) { _ = "STUB: not implemented"; return }

// SetPanicHandler sets the panic handler.
func (cp *Copool) SetPanicHandler(f func(*context.Context, interface{})) *Copool {
	_ = "STUB: not implemented"
	return nil
}
