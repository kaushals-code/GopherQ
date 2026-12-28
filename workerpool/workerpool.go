package workerpool

import (
	"github.com/kaushals-code/gopherq/request"
	"sync"
)

var id = 1
// var WORKERS_CNT = 

type WorkerPool struct {
	id   int
	reqs chan request.Request
	wg   sync.WaitGroup
	wc   int // worker count
}

func (w *WorkerPool) ID() int {
	return w.id
}

func NewWorkerPool(capacity int) *WorkerPool {
	id++
	return &WorkerPool{
		id:   id - 1,
		reqs: make(chan request.Request, capacity),
		wc: 1,
	}	
}

func (w *WorkerPool) AddReqToPool(r request.Request) {
	w.reqs <- r
}

func (w *WorkerPool) Start() {
	// cnt := w.Count_Calculate()
	cnt := len(w.reqs) / 30
	if cnt == 0 {
		cnt = 1
	}

	for i := 0; i < cnt; i++ {
		w.wg.Add(1)
		nw := MakeNewWorker()
		w.wc++
		nw.Start(w.reqs, &w.wg, w)
	}
}

func (w *WorkerPool) AddWorker() {
	w.wg.Add(1)
	nw := MakeNewWorker()
	w.wc++
	nw.Start(w.reqs, &w.wg, w)
}

// Need to implement this as a new service
/*
func (w *WorkerPool) Count_Calculate() int {
	cnt := len(w.reqs)
	worker_count := (cnt + 29) / 30
	if worker_count < 1 {
		worker_count = 1
	}
	return worker_count
}   
*/

func (w *WorkerPool) Wait() {
	close(w.reqs)
	w.wg.Wait()
}
