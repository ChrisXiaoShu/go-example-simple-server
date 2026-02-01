package queue

import (
	"container/list"
	"sync"
)

var _ IQueue[any] = (*fifoQueue[any])(nil)

type fifoQueue[E any] struct {
	tasks *list.List
	lock  sync.Mutex
}

func NewFIFO[E any]() IQueue[E] {
	return &fifoQueue[E]{
		tasks: list.New(),
	}
}

func (q *fifoQueue[E]) Enqueue(element E) {
	q.lock.Lock()
	defer q.lock.Unlock()

	q.tasks.PushBack(element)
}

func (q *fifoQueue[E]) Dequeue() (element E) {
	q.lock.Lock()
	defer q.lock.Unlock()

	if e := q.tasks.Front(); e != nil {
		q.tasks.Remove(e)
		element = e.Value.(E)
		return
	}

	return
}

func (q *fifoQueue[E]) Peek() (element E) {
	q.lock.Lock()
	defer q.lock.Unlock()

	if e := q.tasks.Front(); e != nil {
		element = e.Value.(E)
		return
	}

	return
}

func (q *fifoQueue[E]) Clear() {
	q.lock.Lock()
	defer q.lock.Unlock()

	q.tasks.Init()
}

func (q *fifoQueue[E]) Size() int {
	q.lock.Lock()
	defer q.lock.Unlock()

	return q.tasks.Len()
}

func (q *fifoQueue[E]) IsEmpty() bool {
	q.lock.Lock()
	defer q.lock.Unlock()

	return q.tasks.Len() == 0
}
