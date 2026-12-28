package main

import (
	"time"
	"log"

	"github.com/kaushals-code/gopherq/managers"
	//"github.com/kaushals-code/gopherq/queue"
	//"github.com/kaushals-code/gopherq/request"
	//"github.com/kaushals-code/gopherq/workerpool"
)

func main() {
	q := managers.MakeNewQueue()
	// main testing url
	url := "https://jsonplaceholder.typicode.com/posts/1"

	// url := "http://localhost:8000/process"

	for i := 0; i < 100000; i++ {
		err := managers.AddRequest(q, "GET", url, "", nil)

		if err != nil {
			log.Println(err)
		}
	}

	t := time.Now()
	managers.Start(q)
	log.Printf("Time Taken: %s", time.Since(t))
}
