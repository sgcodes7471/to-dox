package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"to-dox/internal/todo"
)

func TestAppendIST(t *testing.T) {
	path := filepath.Join(t.TempDir(), "completed.txt")
	now := func() time.Time { return time.Date(2026, 12, 31, 18, 31, 2, 0, time.UTC) }
	for _, task := range []todo.Task{{ID: 1010, Text: "first"}, {ID: 9901, Text: "दूसरा"}} {
		if err := File(path, now)(task); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	want := "2027-01-01 00:01:02 IST\t1010\tfirst\n2027-01-01 00:01:02 IST\t9901\tदूसरा\n"
	if err != nil || string(got) != want {
		t.Fatalf("history = %q, %v", got, err)
	}
	if err := File(filepath.Dir(path), now)(todo.Task{}); err == nil {
		t.Fatal("expected write failure")
	}
}
