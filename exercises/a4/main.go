package main

import "fmt"

type Book struct {
	ID, LoanDays int
}

func ids(books []Book) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, b := range books {
			ch <- b.ID
		}
	}()
	return ch
}

func main() {
	books := []Book{{42, 0}, {7, 30}, {0, 0}, {18, 5}, {23, 0}, {51, 0}}

	ch := ids(books)
	for {
		id, ok := <-ch
		if !ok {
			fmt.Println("closed")
			break
		}
		fmt.Println("id", id)
	}

	count := 0
	for range ids(books) {
		count++
	}
	fmt.Printf("range saw %d IDs\n", count)
}
