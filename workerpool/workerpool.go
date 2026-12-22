package workerpool

import (
	"github.com/kaushals-code/gopherq/request"
	"sync"
)

var id = 1
var WORKERS_CNT = 9

type WorkerPool struct {
	id   int
	reqs chan request.Request
	wg   sync.WaitGroup
}

func (w *WorkerPool) ID() int {
	return w.id
}

func NewWorkerPool(capacity int) *WorkerPool {
	id++

	return &WorkerPool{
		id:   id - 1,
		reqs: make(chan request.Request, capacity),
	}	
}

func (w *WorkerPool) AddReqToPool(r request.Request) {
	w.reqs <- r
}

func (w *WorkerPool) Start() {

	for i := 0; i < WORKERS_CNT; i++ {
		w.wg.Add(1)
		nw := MakeNewWorker()
		nw.Start(w.reqs, &w.wg)
	}

}

func (w *WorkerPool) Wait() {
	close(w.reqs)
	w.wg.Wait()
}
