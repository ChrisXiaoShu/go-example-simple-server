package queue

type IQueue[E any] interface {
	Enqueue(element E)
	Dequeue() (element E)
	Peek() (element E)
	Clear()
	Size() int
	IsEmpty() bool
}
