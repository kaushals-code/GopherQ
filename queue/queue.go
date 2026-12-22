package queue

import (
	"gopherq/request"
	"gopherq/workerpool"
)

type Queue struct {
	id         int
	workerpool *workerpool.WorkerPool
	totalReqs  int
}

func (q Queue) ID() int {
	return q.id
}

func (q *Queue) AddRequest(dom string) {
	r := request.NewRequest(dom)

	q.workerpool.AddReqToPool(*r)
	q.totalReqs++
}

func (q *Queue) Start() {
	q.workerpool.Start()
	q.workerpool.Wait()
}
