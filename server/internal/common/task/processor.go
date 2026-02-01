package task

import (
	"sync"

	"github.com/rs/zerolog/log"
	"xrspace.io/one-migrator/pkg/common/queue"
)

type IExecutable interface {
	Execute()
}

// TODO: implement task worker pool if needed in the future
type Processor[E IExecutable] struct {
	queue queue.IQueue[E]
	// TODO: there's only one coroutine by demand currently,
	// sync.Cond.Signal is good enough for now, should ensure coroutine-safe if needed in the future
	cond *sync.Cond
}

func NewProcessor[E IExecutable](queue queue.IQueue[E]) *Processor[E] {
	return &Processor[E]{
		queue: queue,
		cond:  sync.NewCond(&sync.Mutex{}),
	}
}

func (p *Processor[E]) Start() {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Info().Msgf("Recovered from panic: %v", r)
			}
		}()
		p.monitorTasks()
	}()
}

func (p *Processor[E]) monitorTasks() {
	for {
		p.cond.L.Lock()
		for p.queue.IsEmpty() {
			p.cond.Wait()
		}
		p.cond.L.Unlock()
		task := p.queue.Dequeue()
		task.Execute()
	}
}

func (p *Processor[E]) ScheduleTask(task E) {
	p.queue.Enqueue(task)
	p.cond.Signal()
}
