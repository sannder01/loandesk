package catalog

import (
	"fmt"
	"sync"
)

type Result struct {
	ID        int
	Available bool
}

func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, b := range books {
		select {
		case jobs <- b:
		case <-done:
			return
		}
	}
}

func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for b := range jobs {
		res := Result{
			ID:        b.ID,
			Available: b.Available(),
		}
		select {
		case results <- res:
		case <-done:
			return
		}
	}
}

func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic(fmt.Sprintf("catalog.Run: workers must be at least 1, got %d", workers))
	}

	jobs := make(chan Book)
	results := make(chan Result)

	var wg sync.WaitGroup
	wg.Go(func() {
		feed(books, jobs, done)
	})
	for range workers {
		wg.Go(func() {
			worker(jobs, results, done)
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

type Report struct {
	Records   int
	Available int
	Seen      map[int]int
}

func Collect(results <-chan Result) Report {
	rep := Report{
		Seen: make(map[int]int),
	}
	for res := range results {
		rep.Records++
		if res.Available {
			rep.Available++
		}
		rep.Seen[res.ID]++
	}
	return rep
}

func (r Report) Verify(books []Book) error {
	for _, b := range books {
		n := r.Seen[b.ID]
		if n == 0 {
			return fmt.Errorf("missing book id %d", b.ID)
		}
		if n > 1 {
			return fmt.Errorf("duplicate book id %d (seen %d times)", b.ID, n)
		}
	}
	for id, n := range r.Seen {
		if n != 1 {
			return fmt.Errorf("book id %d seen %d times, want 1", id, n)
		}
	}
	if len(r.Seen) != len(books) {
		return fmt.Errorf("seen %d distinct IDs, want %d", len(r.Seen), len(books))
	}
	if r.Records != len(books) {
		return fmt.Errorf("got %d records, want %d", r.Records, len(books))
	}
	want := Sequential(books)
	if r.Available != want {
		return fmt.Errorf("available count %d does not match sequential count %d", r.Available, want)
	}
	return nil
}

func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic(fmt.Sprintf("catalog.WithMutex: workers must be at least 1, got %d", workers))
	}

	var (
		mu    sync.Mutex
		count int
		wg    sync.WaitGroup
	)
	for k := range workers {
		wg.Go(func() {
			for i := k; i < len(books); i += workers {
				if books[i].Available() {
					mu.Lock()
					count++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return count
}
