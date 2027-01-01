package terminal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"to-dox/internal/history"
	"to-dox/internal/todo"
)

func TestShowDetails(t *testing.T) {
	tasks := []todo.Task{
		{ID: 1000, Text: "plain"},
		{ID: 1001, Text: "call", Details: todo.Details{Time: "Morning", Deadline: "12/05 02:00pm", Priority: 2, HasPriority: true}},
		{ID: 1002, Text: "pay", Details: todo.Details{HasPriority: true}},
	}
	want := "1000  plain\n1001  call   Morning  12/05 02:00pm  2\n1002  pay" + strings.Repeat(" ", 28) + "0"
	if got := formatTasks(tasks); got != want {
		t.Fatalf("show = %q, want %q", got, want)
	}
}

func TestActiveDetailsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "active.txt"), []byte("1234  old task -p 3\n"), 0600); err != nil {
		t.Fatal(err)
	}
	open := func() *todo.List {
		t.Helper()
		list, err := history.Open(dir, func() time.Time { return time.Unix(0, 0) })
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	list := open()
	id := strings.TrimPrefix(Execute(list, "add submit -date 31/01 09:30am"), "Added ")
	if got := Execute(list, "edit "+id+` -p 0 -t "after lunch"`); got != "Edited "+id {
		t.Fatal(got)
	}
	if got := Execute(list, "edit "+id+" send draft"); got != "Edited "+id {
		t.Fatal(got)
	}
	list = open()
	rows := strings.Split(Execute(list, "show"), "\n")
	if len(rows) != 2 || rows[0] != "1234  old task -p 3" || strings.Join(strings.Fields(rows[1]), " ") != id+" send draft after lunch 31/01 09:30am 0" {
		t.Fatal(rows)
	}
	if got := Execute(list, "done "+id); got != "Completed "+id {
		t.Fatal(got)
	}
	log, err := os.ReadFile(filepath.Join(dir, "completed.txt"))
	if err != nil || string(log) != "1970-01-01 05:30:00 IST\t"+id+"\tsend draft\n" {
		t.Fatalf("history = %q, %v", log, err)
	}
	if got := Execute(open(), "show"); got != "1234  old task -p 3" {
		t.Fatal(got)
	}
}
