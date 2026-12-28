package workerpool

import (
	"github.com/kaushals-code/gopherq/request"
	// "github.com/kaushals-code/gopherq/workerpool"
	"math"
	"math/rand"
	"sync"
	"time"
	"net/http"
	"log"
)

var wid = 1

type Worker struct {
	id int
}

func (w *Worker) ID() int {
	return w.id
}

func MakeNewWorker() *Worker {
	wid++
	return &Worker{
		id: wid - 1,
	}
}

func simulateWork() time.Duration {
	const (
		medianMs = 80.0 // typical request
		sigma    = 0.6  // spread; higher = heavier tail
	)

	ms := medianMs * math.Exp(rand.NormFloat64()*sigma)

	// ~2% chance of a slow outlier (slow DB call, GC pause, etc.)
	if rand.Float64() < 0.02 {
		ms += 300 + rand.Float64()*700
	}

	// clamp so tests don't hang or return 0
	ms = math.Max(10, math.Min(ms, 2000))

	return time.Duration(ms * float64(time.Millisecond))
}

func (w *Worker) Start(reqs <-chan request.Request, wg *sync.WaitGroup, wp *WorkerPool) {
	go func() {
		defer wg.Done()

		for req := range reqs {
			// time.Sleep(simulateWork())

			res, err := http.Get(req.URL())

			if err != nil {
				log.Println("There is some error\n")
			}

			log.Printf("%d: %s", req.ID(), res.Status)

			defer res.Body.Close()

			// fmt.Printf("%d ", req.ID())

			// req := wp.Count_Calculate()
			req := len(wp.reqs) / 30
			if req == 0 {
				req = 1
			}

			if wp.wc > req {
				if wp.wc >= 0 {
					// wg.Done()
					wp.wc--
				} else {
					// pass
				}
			} else if wp.wc < req {
				wp.AddWorker()
			}
		}
	}()

	// wg.Done()
}
