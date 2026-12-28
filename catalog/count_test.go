package catalog

import (
	"fmt"
	"testing"
	"testing/synctest"
)

func lectureSnapshot() []Book {
	return []Book{
		{ID: 42, Title: "The Gopher's Handbook", LoanDays: 0},
		{ID: 7, Title: "Concurrency in Practice", LoanDays: 30},
		{ID: 0, Title: "Data Structures Primer", LoanDays: 0},
		{ID: 18, Title: "Web Apps with Gin", LoanDays: 5},
		{ID: 23, Title: "Testing in Go", LoanDays: 0},
		{ID: 51, Title: "Databases for Gophers", LoanDays: 0},
	}
}

func TestCountsAgree(t *testing.T) {
	cases := []struct {
		name  string
		books []Book
		want  int
	}{
		{
			name:  "empty",
			books: []Book{},
			want:  0,
		},
		{
			name: "all available",
			books: []Book{
				{ID: 1, Title: "A", LoanDays: 0},
				{ID: 2, Title: "B", LoanDays: 0},
				{ID: 3, Title: "C", LoanDays: 0},
			},
			want: 3,
		},
		{
			name: "all on loan",
			books: []Book{
				{ID: 1, Title: "A", LoanDays: 4},
				{ID: 2, Title: "B", LoanDays: 10},
				{ID: 3, Title: "C", LoanDays: 1},
			},
			want: 0,
		},
		{
			name: "only ID 0",
			books: []Book{
				{ID: 0, Title: "Zero", LoanDays: 0},
			},
			want: 1,
		},
		{
			name:  "lecture snapshot",
			books: lectureSnapshot(),
			want:  4,
		},
	}

	workerCounts := []int{1, 2, 8}
	for _, tc := range cases {
		for _, workers := range workerCounts {
			t.Run(fmt.Sprintf("%s/workers=%d", tc.name, workers), func(t *testing.T) {
				seq := Sequential(tc.books)
				if seq != tc.want {
					t.Fatalf("Sequential = %d, want %d", seq, tc.want)
				}

				rep := Collect(Run(tc.books, workers, nil))
				if err := rep.Verify(tc.books); err != nil {
					t.Fatalf("Verify failed: %v", err)
				}
				if rep.Available != seq {
					t.Fatalf("Channel Available = %d, want %d", rep.Available, seq)
				}

				mut := WithMutex(tc.books, workers)
				if mut != seq {
					t.Fatalf("WithMutex = %d, want %d", mut, seq)
				}
			})
		}
	}
}

func TestVerifyRejectsInvalidReport(t *testing.T) {
	books := lectureSnapshot()

	t.Run("missing ID", func(t *testing.T) {
		rep := Collect(Run(books, 2, nil))
		delete(rep.Seen, 23)
		rep.Records--
		rep.Available--
		if err := rep.Verify(books); err == nil {
			t.Fatal("expected Verify to reject missing ID")
		}
	})

	t.Run("duplicate ID", func(t *testing.T) {
		rep := Collect(Run(books, 2, nil))
		rep.Seen[42] = 2
		rep.Records++
		if err := rep.Verify(books); err == nil {
			t.Fatal("expected Verify to reject duplicate ID")
		}
	})

	t.Run("duplicate ID replacing missing ID", func(t *testing.T) {
		rep := Collect(Run(books, 2, nil))
		delete(rep.Seen, 23)
		rep.Seen[42] = 2
		if err := rep.Verify(books); err == nil {
			t.Fatal("expected Verify to reject duplicate/missing swap")
		}
	})
}

func TestRunCancellationNoReads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(lectureSnapshot(), 2, done)

		synctest.Wait()
		close(done)
		synctest.Wait()

		select {
		case _, ok := <-results:
			if ok {
				t.Fatal("expected results to be closed, got a value")
			}
		default:
			t.Fatal("expected results to be closed, channel is still open")
		}
	})
}

func TestRunCancellationAfterOneRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(lectureSnapshot(), 2, done)

		if _, ok := <-results; !ok {
			t.Fatal("expected at least one result before cancellation")
		}
		close(done)
		for range results {
		}
		synctest.Wait()
	})
}

func TestInvalidWorkerCountPanics(t *testing.T) {
	t.Run("Run", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected Run with 0 workers to panic")
			}
		}()
		Run(lectureSnapshot(), 0, nil)
	})

	t.Run("WithMutex", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected WithMutex with 0 workers to panic")
			}
		}()
		WithMutex(lectureSnapshot(), 0)
	})
}
