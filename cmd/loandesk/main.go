package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/sannder01/loandesk/catalog"
)

func run(w io.Writer, path string, workers, members int) error {
	if workers < 1 {
		return fmt.Errorf("-workers must be at least 1, got %d", workers)
	}
	if members < 1 {
		return fmt.Errorf("-members must be at least 1, got %d", members)
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	books, err := catalog.LoadCSV(f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	seq := catalog.Sequential(books)
	rep := catalog.Collect(catalog.Run(books, workers, nil))
	mut := catalog.WithMutex(books, workers)

	if err := rep.Verify(books); err != nil {
		return err
	}
	if rep.Available != seq || mut != seq {
		return fmt.Errorf("counts disagree: sequential=%d channel=%d mutex=%d", seq, rep.Available, mut)
	}

	done := make(chan struct{})
	cancelled := catalog.Run(books, workers, done)
	_, _ = <-cancelled
	close(done)
	for range cancelled {
	}

	reg := catalog.NewRegistry(books)
	memberNames := make([]string, members)
	for i := range members {
		memberNames[i] = fmt.Sprintf("member-%d", i+1)
	}
	ids := make([]int, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}

	outcomes := catalog.Simulate(reg, memberNames, ids)
	summary := catalog.Summarize(outcomes)
	availAfterSim := reg.Available()

	for _, o := range outcomes {
		if o.Err == nil {
			if err := reg.Return(o.BookID, o.Member); err != nil {
				return err
			}
		}
	}
	availAfterReturns := reg.Available()

	fmt.Fprintf(w, "Loaded %d books from %s\n", len(books), path)
	fmt.Fprintf(w, "Records %d\n", rep.Records)
	fmt.Fprintf(w, "Sequential %d\n", seq)
	fmt.Fprintf(w, "Channel %d\n", rep.Available)
	fmt.Fprintf(w, "Mutex %d\n", mut)
	fmt.Fprintf(w, "Every ID seen once: %t\n", true)
	fmt.Fprintf(w, "Cancelled run stopped\n")
	fmt.Fprintf(w, "Members %d tried %d books each\n", members, len(books))
	fmt.Fprintf(w, "Borrowed %d, rejected %d\n", summary.Borrowed, summary.Rejected)
	fmt.Fprintf(w, "Available after simulation %d\n", availAfterSim)
	fmt.Fprintf(w, "Available after returns %d\n", availAfterReturns)
	return nil
}

func main() {
	file := flag.String("file", "books.csv", "path to the books CSV catalog")
	workers := flag.Int("workers", 4, "number of workers")
	members := flag.Int("members", 3, "number of library members")
	flag.Parse()

	if err := run(os.Stdout, *file, *workers, *members); err != nil {
		fmt.Fprintf(os.Stderr, "loandesk: %v\n", err)
		os.Exit(1)
	}
}
