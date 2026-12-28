package main

import "fmt"

func main() {
	ids := make(chan int, 2)
	show := func(step string) {
		fmt.Printf("%-14s len=%d cap=%d\n", step, len(ids), cap(ids))
	}

	show("make")
	ids <- 42
	show("send 42")
	ids <- 7
	show("send 7")
	fmt.Println("receive", <-ids)
	show("after receive")
	ids <- 0
	show("send 0")
	close(ids)
	for id := range ids {
		fmt.Println("range", id)
	}
	show("drained")
}
