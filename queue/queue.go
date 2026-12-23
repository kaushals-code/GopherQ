package queue

import (
	"github.com/kaushals-code/gopherq/request"
	"github.com/kaushals-code/gopherq/workerpool"
)

type Queue struct {
	id         int
	workerpool *workerpool.WorkerPool
	// totalReqs  int
}

func (q Queue) ID() int {
	return q.id
}

func (q *Queue) AddRequest(
	method string,
	url string,
	headers string,
	body []byte,
) {
	r := request.NewRequest(method, url, headers, body)

	q.workerpool.AddReqToPool(*r)
	// q.totalReqs++
}

func (q *Queue) Start() {
	q.workerpool.Start()
	q.workerpool.Wait()
}
