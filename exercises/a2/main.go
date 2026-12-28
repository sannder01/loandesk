package main

import (
	"fmt"
	"sync"
)

func main() {
	ids := make(chan int)
	var wg sync.WaitGroup
	wg.Go(func() {
		ids <- 42
	})
	fmt.Println(<-ids)
	wg.Wait()

	snapshot := []int{42, 7, 0, 18, 23, 51}
	ch := make(chan int)
	wg.Go(func() {
		for _, id := range snapshot {
			ch <- id
		}
	})
	for i := range len(snapshot) {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-ch)
	}
	fmt.Println()
	wg.Wait()
}
