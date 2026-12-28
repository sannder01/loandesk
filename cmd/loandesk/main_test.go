package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunDeterministicAcrossWorkers(t *testing.T) {
	csvPath := filepath.Join("..", "..", "books.csv")

	var outputs []string
	for _, workers := range []int{1, 2, 8} {
		var buf bytes.Buffer
		if err := run(&buf, csvPath, workers, 3); err != nil {
			t.Fatalf("run(workers=%d) returned error: %v", workers, err)
		}
		outputs = append(outputs, buf.String())
	}

	for i := 1; i < len(outputs); i++ {
		if outputs[i] != outputs[0] {
			t.Fatalf("output mismatch between worker counts:\ngot:\n%s\nwant:\n%s", outputs[i], outputs[0])
		}
	}

	wantLines := []string{
		"Loaded 12 books from " + csvPath,
		"Records 12",
		"Sequential 7",
		"Channel 7",
		"Mutex 7",
		"Every ID seen once: true",
		"Cancelled run stopped",
		"Members 3 tried 12 books each",
		"Borrowed 7, rejected 29",
		"Available after simulation 0",
		"Available after returns 7",
	}
	want := strings.Join(wantLines, "\n") + "\n"
	if outputs[0] != want {
		t.Fatalf("unexpected output:\ngot:\n%s\nwant:\n%s", outputs[0], want)
	}
}

func TestRunErrors(t *testing.T) {
	csvPath := filepath.Join("..", "..", "books.csv")

	var buf bytes.Buffer
	err := run(&buf, csvPath, 0, 3)
	if err == nil || err.Error() != "-workers must be at least 1, got 0" {
		t.Fatalf("workers=0 error = %v", err)
	}

	err = run(&buf, csvPath, 4, 0)
	if err == nil || !strings.Contains(err.Error(), "-members") {
		t.Fatalf("members=0 error = %v", err)
	}

	dupPath := filepath.Join(t.TempDir(), "dup.csv")
	content := "id,title,loan_days\n7,First,0\n12,Second,0\n7,Dup,0\n"
	if err := os.WriteFile(dupPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	err = run(&buf, dupPath, 4, 3)
	if err == nil || !strings.Contains(err.Error(), "line 4: duplicate id 7 (first seen on line 2)") {
		t.Fatalf("dup.csv error = %v", err)
	}
}
