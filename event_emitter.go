package event_emitter

import (
	"log"
	"sync"
)

type EventEmitter interface {
	Emit(event string, args ...any)
	On(event string, handler EventHandler)
	Off(event string)
	Shutdown()
}

type eventEmitter struct {
	mu       sync.RWMutex
	handlers map[string][]*Handler
	jobs     chan Job
	wg       sync.WaitGroup
}

func New(workerCount int) EventEmitter {
	e := &eventEmitter{
		handlers: make(map[string][]*Handler),
		jobs:     make(chan Job, workerCount),
	}

	for i := 0; i < workerCount; i++ {
		e.wg.Add(1)
		go e.worker()
	}

	return e
}

func (e *eventEmitter) On(event string, handler EventHandler) {
	e.addListener(event, handler, false)
}

func (e *eventEmitter) Off(event string) {
	e.removeListener(event)
}

func (e *eventEmitter) Emit(event string, args ...any) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if handlers, ok := e.handlers[event]; ok {
		for _, handler := range handlers {
			e.jobs <- Job{
				Handler: handler.Handler,
				Args:    args,
			}
		}
	}
}

func (e *eventEmitter) Shutdown() {
	close(e.jobs)
	e.wg.Wait()

	log.Println("event emitter shutdown")
}

func (e *eventEmitter) worker() {
	defer e.wg.Done()
	for job := range e.jobs {
		job.Handler(job.Args...)
	}
}

func (e *eventEmitter) addListener(event string, handler EventHandler, once bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.handlers[event] = append(e.handlers[event], &Handler{
		Handler: handler,
		Once:    once,
	})
}

func (e *eventEmitter) removeListener(event string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	delete(e.handlers, event)
}
