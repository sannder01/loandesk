package catalog

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestRegistryErrorsAndState(t *testing.T) {
	books := lectureSnapshot()
	reg := NewRegistry(books)

	if reg.Total() != 6 {
		t.Fatalf("Total = %d, want 6", reg.Total())
	}
	if reg.Available() != 4 {
		t.Fatalf("Available = %d, want 4", reg.Available())
	}

	holder, ok := reg.Holder(7)
	if !ok || holder != EarlierLoan {
		t.Fatalf("Holder(7) = (%q, %t), want (%q, true)", holder, ok, EarlierLoan)
	}
	if _, ok := reg.Holder(0); ok {
		t.Fatal("expected book 0 to be available")
	}

	if err := reg.Borrow(999, "alice"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Borrow missing book: got %v, want ErrNotFound", err)
	}
	if err := reg.Borrow(7, "alice"); !errors.Is(err, ErrOnLoan) {
		t.Fatalf("Borrow earlier loan: got %v, want ErrOnLoan", err)
	}
	if err := reg.Return(999, "alice"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Return missing book: got %v, want ErrNotFound", err)
	}
	if err := reg.Return(0, "alice"); !errors.Is(err, ErrNotBorrowed) {
		t.Fatalf("Return available book: got %v, want ErrNotBorrowed", err)
	}
	if err := reg.Return(7, "alice"); !errors.Is(err, ErrNotBorrowed) {
		t.Fatalf("Return earlier loan: got %v, want ErrNotBorrowed", err)
	}

	if err := reg.Borrow(0, "alice"); err != nil {
		t.Fatalf("Borrow(0, alice) unexpected error: %v", err)
	}
	if err := reg.Borrow(0, "bob"); !errors.Is(err, ErrOnLoan) {
		t.Fatalf("Borrow(0, bob): got %v, want ErrOnLoan", err)
	}
	if err := reg.Return(0, "bob"); !errors.Is(err, ErrNotBorrowed) {
		t.Fatalf("Return(0, bob): got %v, want ErrNotBorrowed", err)
	}

	holder, ok = reg.Holder(0)
	if !ok || holder != "alice" {
		t.Fatalf("Holder(0) = (%q, %t), want (\"alice\", true)", holder, ok)
	}
	if reg.Available() != 3 {
		t.Fatalf("Available after borrow = %d, want 3", reg.Available())
	}

	if err := reg.Return(0, "alice"); err != nil {
		t.Fatalf("Return(0, alice) unexpected error: %v", err)
	}
	if reg.Available() != 4 {
		t.Fatalf("Available after return = %d, want 4", reg.Available())
	}
}

func TestRegistryConcurrentBorrow(t *testing.T) {
	reg := NewRegistry([]Book{{ID: 42, Title: "The Gopher's Handbook", LoanDays: 0}})

	const contenders = 100
	errs := make([]error, contenders)
	start := make(chan struct{})

	var wg sync.WaitGroup
	for i := range contenders {
		wg.Go(func() {
			<-start
			errs[i] = reg.Borrow(42, fmt.Sprintf("member-%d", i))
		})
	}
	close(start)
	wg.Wait()

	succeeded := 0
	winner := ""
	for i, err := range errs {
		if err == nil {
			succeeded++
			winner = fmt.Sprintf("member-%d", i)
		} else if !errors.Is(err, ErrOnLoan) {
			t.Fatalf("goroutine %d got unexpected error %v", i, err)
		}
	}

	if succeeded != 1 {
		t.Fatalf("got %d successful borrows, want 1", succeeded)
	}
	holder, ok := reg.Holder(42)
	if !ok || holder != winner {
		t.Fatalf("Holder(42) = (%q, %t), want (%q, true)", holder, ok, winner)
	}
}
