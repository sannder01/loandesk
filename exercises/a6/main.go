package main

import (
	"fmt"
	"sync"
)

func withMutex() int {
	var (
		wg sync.WaitGroup
		mu sync.Mutex
		n  int
	)
	for range 2 {
		wg.Go(func() {
			for range 10000 {
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return n
}

func withChannel() int {
	ch := make(chan int)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			local := 0
			for range 10000 {
				local++
			}
			ch <- local
		})
	}
	go func() {
		wg.Wait()
		close(ch)
	}()

	total := 0
	for v := range ch {
		total += v
	}
	return total
}

func main() {
	fmt.Println("mutex:", withMutex())
	fmt.Println("channel:", withChannel())
}
