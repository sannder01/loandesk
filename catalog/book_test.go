package catalog

import (
	"strings"
	"testing"
)

func TestLoadCSVValid(t *testing.T) {
	input := strings.Join([]string{
		"id,title,loan_days",
		"42,The Gopher's Handbook,0",
		"7,Concurrency in Practice,30",
		"0,Data Structures Primer,0",
	}, "\n")

	books, err := LoadCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("LoadCSV returned unexpected error: %v", err)
	}
	if len(books) != 3 {
		t.Fatalf("got %d books, want 3", len(books))
	}
	if books[2].ID != 0 || books[2].Title != "Data Structures Primer" || !books[2].Available() {
		t.Fatalf("book ID 0 parsed incorrectly: %+v", books[2])
	}
	if books[1].Available() {
		t.Fatalf("book ID 7 should not be available")
	}
}

func TestLoadCSVRejected(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantLine string
	}{
		{
			name:     "empty input",
			input:    "",
			wantLine: "line 1",
		},
		{
			name:     "wrong header",
			input:    "book_id,name,days\n1,Go,0\n",
			wantLine: "line 1",
		},
		{
			name:     "too few fields",
			input:    "id,title,loan_days\n1,Go,0\n2,MissingDays\n",
			wantLine: "line 3",
		},
		{
			name:     "too many fields",
			input:    "id,title,loan_days\n1,Go,0,extra\n",
			wantLine: "line 2",
		},
		{
			name:     "non-numeric id",
			input:    "id,title,loan_days\nabc,Go,0\n",
			wantLine: "line 2",
		},
		{
			name:     "negative id",
			input:    "id,title,loan_days\n1,Go,0\n-5,Neg,0\n",
			wantLine: "line 3",
		},
		{
			name:     "empty title",
			input:    "id,title,loan_days\n1,,0\n",
			wantLine: "line 2",
		},
		{
			name:     "whitespace title",
			input:    "id,title,loan_days\n1,   ,0\n",
			wantLine: "line 2",
		},
		{
			name:     "negative loan_days",
			input:    "id,title,loan_days\n1,Go,0\n2,Net,-1\n",
			wantLine: "line 3",
		},
		{
			name:     "non-numeric loan_days",
			input:    "id,title,loan_days\n1,Go,five\n",
			wantLine: "line 2",
		},
		{
			name:     "duplicate id",
			input:    "id,title,loan_days\n7,First,0\n12,Second,0\n7,Duplicate,5\n",
			wantLine: "line 4",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadCSV(strings.NewReader(tc.input))
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantLine) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantLine)
			}
			if tc.name == "duplicate id" && !strings.Contains(err.Error(), "first seen on line 2") {
				t.Fatalf("duplicate error %q does not mention first seen line", err.Error())
			}
		})
	}
}
