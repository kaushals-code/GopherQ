package managers

import (
	"fmt"
	"gopherq/queue"
	"log"
)

var allQueues []*queue.Queue

// returns a new queue to where it is called
func MakeNewQueue() int {
	q := queue.New()
	allQueues = append(allQueues, q)
	return q.ID()
}

func getQueueById(id int) (*queue.Queue, error) {
	for _, q := range allQueues {
		if id == q.ID() {
			return q, nil
		}
	}

	return nil, fmt.Errorf("Cannot find the queue with id %d", id)
}

func AddRequest(dom string, qid int) error {
	q, err := getQueueById(qid)

	if err != nil {
		return err
	}

	q.AddRequest(dom)

	return nil
}

func Start(qid int) {
	q, err := getQueueById(qid)

	if err != nil {
		log.Println(err)
	}

	q.Start()
}
