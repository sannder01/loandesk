package catalog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool {
	return b.LoanDays == 0
}

func LoadCSV(r io.Reader) ([]Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("line 1: missing header")
	}
	if err != nil {
		return nil, fmt.Errorf("line 1: %w", err)
	}
	if len(header) != 3 || header[0] != "id" || header[1] != "title" || header[2] != "loan_days" {
		return nil, fmt.Errorf("line 1: expected header id,title,loan_days")
	}

	seen := make(map[int]int)
	var books []Book

	for row := 2; ; row++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			line := row
			var pe *csv.ParseError
			if errors.As(err, &pe) && pe.Line > 0 {
				line = pe.Line
			}
			return nil, fmt.Errorf("line %d: %w", line, err)
		}

		line, _ := cr.FieldPos(0)
		if line == 0 {
			line = row
		}

		if len(rec) != 3 {
			return nil, fmt.Errorf("line %d: expected 3 fields, got %d", line, len(rec))
		}

		id, err := strconv.Atoi(rec[0])
		if err != nil || id < 0 {
			return nil, fmt.Errorf("line %d: invalid id %q", line, rec[0])
		}

		title := rec[1]
		if strings.TrimSpace(title) == "" {
			return nil, fmt.Errorf("line %d: empty title", line)
		}

		loanDays, err := strconv.Atoi(rec[2])
		if err != nil || loanDays < 0 {
			return nil, fmt.Errorf("line %d: invalid loan_days %q", line, rec[2])
		}

		if firstLine, ok := seen[id]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, id, firstLine)
		}
		seen[id] = line

		books = append(books, Book{
			ID:       id,
			Title:    title,
			LoanDays: loanDays,
		})
	}

	return books, nil
}

func Sequential(books []Book) int {
	count := 0
	for _, b := range books {
		if b.Available() {
			count++
		}
	}
	return count
}
