package main

import (
	"fmt"
	"managers"
)

func main() {
	q := managers.MakeNewQueue()
	
	for(i := 0; i < 100; i++) {
		q.AddRequest()

}
