package queue

import (
	"github.com/kaushals-code/gopherq/workerpool"
)

var id = 1
var DEF_CHAN_CAP = 10000

func New() *Queue {
	id++

	return &Queue{
		id:         id - 1,
		workerpool: workerpool.NewWorkerPool(DEF_CHAN_CAP),
		totalReqs:  0,
	}
}
