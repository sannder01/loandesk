package catalog

import "sync"

type Outcome struct {
	Member string
	BookID int
	Err    error
}

func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	ch := make(chan Outcome)
	var wg sync.WaitGroup

	for k, member := range members {
		wg.Go(func() {
			if len(ids) == 0 {
				return
			}
			for i := range len(ids) {
				id := ids[(k+i)%len(ids)]
				err := reg.Borrow(id, member)
				ch <- Outcome{
					Member: member,
					BookID: id,
					Err:    err,
				}
			}
		})
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	var outcomes []Outcome
	for o := range ch {
		outcomes = append(outcomes, o)
	}
	return outcomes
}

type Summary struct {
	Borrowed  int
	Rejected  int
	PerMember map[string]int
}

func Summarize(outcomes []Outcome) Summary {
	s := Summary{
		PerMember: make(map[string]int),
	}
	for _, o := range outcomes {
		if o.Err == nil {
			s.Borrowed++
			s.PerMember[o.Member]++
		} else {
			s.Rejected++
		}
	}
	return s
}
