// NOTE: CODE BASE IS COPIED FROM https://github.com/eapache/queue/blob/main/v2/queue.go, modified to make it thread safe

package utils

import (
	"sync"
)

// minQueueLen is smallest capacity that queue may have.
// Must be power of 2 for bitwise modulus: x % n == x & (n - 1).
const minQueueLen = 16

// Queue represents a single instance of the queue data structure.
type Queue[V any] struct {
	buf               []*V
	head, tail, count int
	rw                *sync.RWMutex
	tsafe             bool
}

// New constructs and returns a new Queue.
func NewQueue[V any](threadSafe bool) *Queue[V] { _ = "STUB: not implemented"; return nil }

// Length returns the number of elements currently stored in the queue.
func (q *Queue[V]) Len() int { _ = "STUB: not implemented"; return 0 }

// resizes the queue to fit exactly twice its current contents
// this can result in shrinking if the queue is less than half-full
func (q *Queue[V]) resize() { _ = "STUB: not implemented"; return }

// Add puts an element on the end of the queue.
func (q *Queue[V]) Put(elem V) { _ = "STUB: not implemented"; return }

// bitwise modulus

// Top returns the element at the head of the queue. This call panics
// if the queue is empty.
func (q *Queue[V]) Top() V { _ = "STUB: not implemented"; return *new(V) }

// Get returns the element at index i in the queue. If the index is
// invalid, the call will panic. This method accepts both positive and
// negative index values. Index 0 refers to the first element, and
// index -1 refers to the last.
func (q *Queue[V]) Get(i int) V { _ = "STUB: not implemented"; return *new(V) }

// If indexing backwards, convert to positive index.

// bitwise modulus

// Remove removes and returns the element from the front of the queue. If the
// queue is empty, the call will panic.
func (q *Queue[V]) Pop() V { _ = "STUB: not implemented"; return *new(V) }

// bitwise modulus

// Resize down if buffer 1/4 full.

// Remove removes and returns the element from the front of the queue. If the
// queue is empty, the call will panic.
func (q *Queue[V]) TryPop() (V, bool) { _ = "STUB: not implemented"; return *new(V), false }

// bitwise modulus

// Resize down if buffer 1/4 full.
