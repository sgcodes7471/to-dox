package history

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"to-dox/internal/todo"
)

func TestAppendIST(t *testing.T) {
	now := func() time.Time { return time.Date(2026, 12, 31, 18, 31, 2, 0, time.UTC) }
	s := files(t.TempDir(), now)
	for _, task := range []todo.Task{{ID: 1010, Text: "first"}, {ID: 9901, Text: "दूसरा"}} {
		if err := s.save(nil, &task); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(s.log)
	want := "2027-01-01 00:01:02 IST\t1010\tfirst\n2027-01-01 00:01:02 IST\t9901\tदूसरा\n"
	if err != nil || string(got) != want {
		t.Fatalf("history = %q, %v", got, err)
	}
}

func openList(t *testing.T, dir string) *todo.List {
	t.Helper()
	list, err := Open(dir, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestRestart(t *testing.T) {
	dir := t.TempDir()
	list := openList(t, dir)
	a, err := list.Add("first")
	if err != nil {
		t.Fatal(err)
	}
	b, err := list.Add("次  task")
	if err != nil {
		t.Fatal(err)
	}
	a.Text = "updated"
	if err := list.Edit(a.ID, a.Text); err != nil {
		t.Fatal(err)
	}
	list = openList(t, dir)
	if !slices.Equal(list.Active(), []todo.Task{a, b}) {
		t.Fatal(list.Active())
	}
	if err := list.Delete(b.ID); err != nil {
		t.Fatal(err)
	}
	list = openList(t, dir)
	if !slices.Equal(list.Active(), []todo.Task{a}) {
		t.Fatal(list.Active())
	}
	if err := list.Done(a.ID); err != nil {
		t.Fatal(err)
	}
	if len(openList(t, dir).Active()) != 0 {
		t.Fatal("completed task returned")
	}
	data, err := os.ReadFile(files(dir, time.Now).log)
	if err != nil || strings.Count(string(data), "\n") != 1 || !strings.HasSuffix(string(data), "\tupdated\n") {
		t.Fatalf("%q %v", data, err)
	}
}

func TestFailedSnapshot(t *testing.T) {
	dir := t.TempDir()
	s := files(dir, time.Now)
	list := openList(t, dir)
	a, err := list.Add("keep")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(s.next, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := list.Add("reject"); err == nil {
		t.Fatal("add accepted")
	}
	if list.Edit(a.ID, "reject") == nil || list.Delete(a.ID) == nil || list.Done(a.ID) == nil {
		t.Fatal("change accepted")
	}
	if !slices.Equal(list.Active(), []todo.Task{a}) || !slices.Equal(openList(t, dir).Active(), []todo.Task{a}) {
		t.Fatal("failed write changed state")
	}
	if _, err := os.Stat(s.log); !os.IsNotExist(err) {
		t.Fatal("unexpected log")
	}
}

func TestFailedHistory(t *testing.T) {
	dir := t.TempDir()
	list := openList(t, dir)
	task, err := list.Add("keep me")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(files(dir, time.Now).log, 0700); err != nil {
		t.Fatal(err)
	}
	if list.Done(task.ID) == nil || !slices.Equal(openList(t, dir).Active(), []todo.Task{task}) {
		t.Fatal("a failed completion removed the task")
	}
}

func TestBadSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := files(dir, time.Now).active
	const invalid = "1000  one\n1000  duplicate\n"
	if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, time.Now); err == nil {
		t.Fatal("accepted duplicate IDs")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != invalid {
		t.Fatal("overwrote invalid snapshot")
	}
}

func TestRecoverCompletion(t *testing.T) {
	line := "2026-12-31 23:59:59 IST\t1234\tfinish\n"
	for _, tail := range []string{"", line[:10], line} {
		dir := t.TempDir()
		s := files(dir, time.Now)
		for path, data := range map[string]string{s.active: "1234  finish\n", s.next: "", s.log: "previous\n" + tail} {
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.prepare(9, line); err != nil {
			t.Fatal(err)
		}
		want := "previous\n"
		if tail == line {
			want += line
		}
		for range 2 {
			if (len(openList(t, dir).Active()) == 0) != (tail == line) {
				t.Fatalf("wrong recovery for %q", tail)
			}
			if data, err := os.ReadFile(s.log); err != nil || string(data) != want {
				t.Fatalf("%q %v", data, err)
			}
		}
	}
}

func TestImport(t *testing.T) {
	for _, input := range []string{"", "invalid\n", "1234  one\n1234  two\n", "0111  bad\n"} {
		if Import(t.TempDir(), strings.NewReader(input)) == nil {
			t.Fatalf("accepted %q", input)
		}
	}
	dir := t.TempDir()
	if err := Import(dir, strings.NewReader("1234  old  task\n")); err != nil {
		t.Fatal(err)
	}
	if Import(dir, strings.NewReader("No active tasks.\n")) == nil {
		t.Fatal("overwrote active tasks")
	}
	list := openList(t, dir)
	if !slices.Equal(list.Active(), []todo.Task{{ID: 1234, Text: "old  task"}}) {
		t.Fatal(list.Active())
	}
	if err := Import(t.TempDir(), strings.NewReader("No active tasks.\n")); err != nil {
		t.Fatal(err)
	}
}
