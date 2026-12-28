package catalog

import (
	"errors"
	"sync"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

const EarlierLoan = "(earlier loan)"

type Registry struct {
	mu    sync.Mutex // protects loans
	loans map[int]string
}

func NewRegistry(books []Book) *Registry {
	loans := make(map[int]string, len(books))
	for _, b := range books {
		if b.LoanDays > 0 {
			loans[b.ID] = EarlierLoan
		} else {
			loans[b.ID] = ""
		}
	}
	return &Registry{loans: loans}
}

func (r *Registry) Borrow(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	holder, ok := r.loans[id]
	if !ok {
		return ErrNotFound
	}
	if holder != "" {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

func (r *Registry) Return(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	holder, ok := r.loans[id]
	if !ok {
		return ErrNotFound
	}
	if holder == "" || holder != member {
		return ErrNotBorrowed
	}
	r.loans[id] = ""
	return nil
}

func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	holder := r.loans[id]
	if holder == "" {
		return "", false
	}
	return holder, true
}

func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	count := 0
	for _, holder := range r.loans {
		if holder == "" {
			count++
		}
	}
	return count
}

func (r *Registry) Total() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.loans)
}
