package todo

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestAddDetails(t *testing.T) {
	list := New(nil)
	want := Details{Time: "after-lunch", Deadline: "29/02 12:05pm", Priority: 2, HasPriority: true}
	for _, input := range []string{
		"send report -t after-lunch -date 29/02 12:05pm -p 2",
		"-p 2 send report -date 29/02 12:05PM -t after-lunch",
		`-date "29/02 12:05pm" -t after-lunch send -p 2 report`,
	} {
		task, err := list.Add(input)
		if err != nil || task.Text != "send report" || task.Details != want {
			t.Fatalf("%q: %+v, %v", input, task, err)
		}
	}
	for input, fields := range map[string]Details{
		"task":                     {},
		`task -t "after lunch"`:    {Time: "after lunch"},
		"task -date 31/12 12:00am": {Deadline: "31/12 12:00am"},
		"task -p 0":                {HasPriority: true},
		"task -p -5":               {Priority: -5, HasPriority: true},
	} {
		task, err := list.Add(input)
		if err != nil || task.Text != "task" || task.Details != fields {
			t.Fatalf("%q: %+v, %v", input, task, err)
		}
	}
}

func TestRejectInvalidDetails(t *testing.T) {
	list := New(nil)
	for _, input := range []string{
		"-p 2", "task -p", "task -p 1.2", "task -p 1 -p 2", "task -t -p 2",
		`task -t ""`, `task -t "unclosed`, "task -date 31/04 01:00pm",
		"task -date 01/01", "task -date 01/01 00:00am", "task -date 01/01 01:60pm",
		"task -date 01/01 13:00pm", "task -date 01/01 1:00pm", "task -date 01/01 09:00",
	} {
		if _, err := list.Add(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	if len(list.Active()) != 0 {
		t.Fatal("invalid flags changed the list")
	}
}

func TestPartialEdit(t *testing.T) {
	list := New(nil)
	want, err := list.Add("send report -t Morning -date 31/01 09:30am -p 2")
	if err != nil {
		t.Fatal(err)
	}
	check := func(input string) {
		t.Helper()
		if err := list.Edit(want.ID, input); err != nil {
			t.Fatal(err)
		}
		if got := list.Active()[0]; got != want {
			t.Fatalf("%q: got %+v, want %+v", input, got, want)
		}
	}
	want.Priority = 0
	check("-p 0")
	want.Time = "after lunch"
	check(`-t "after lunch"`)
	want.Deadline = "01/02 06:00pm"
	check("-date 01/02 06:00pm")
	want.Text, want.Priority = "send draft", 3
	check("-p 3 send draft")
	for _, input := range []string{"", "-t", "rename -p bad", "-p 1 -date 31/04 01:00pm"} {
		if list.Edit(want.ID, input) == nil || list.Active()[0] != want {
			t.Fatalf("invalid edit %q accepted or changed task", input)
		}
	}
}

func TestIDPool(t *testing.T) {
	list := New(nil)
	seen := make(map[int]bool)
	for range 9000 {
		task, err := list.Add("same text")
		if err != nil || task.ID < 1000 || task.ID > 9999 || seen[task.ID] {
			t.Fatalf("invalid result: %+v, %v", task, err)
		}
		seen[task.ID] = true
	}
	if _, err := list.Add("overflow"); err == nil {
		t.Fatal("capacity exceeded")
	}
	if err := list.Delete(1234); err != nil {
		t.Fatal(err)
	}
	if task, err := list.Add("replacement"); err != nil || task.ID != 1234 {
		t.Fatalf("ID not released: %+v, %v", task, err)
	}
}

func TestRestoredIDs(t *testing.T) {
	tasks := make([]Task, 8999)
	for i := range tasks {
		tasks[i] = Task{ID: 1000 + i, Text: "restored"}
	}
	list, err := Restore(tasks, nil)
	if err != nil {
		t.Fatal(err)
	}
	if task, err := list.Add("new"); err != nil || task.ID != 9999 {
		t.Fatalf("invalid remaining ID: %+v, %v", task, err)
	}
}

func TestRecordFailure(t *testing.T) {
	failure := errors.New("disk full")
	list := New(func(_ []Task, done *Task) error {
		if done != nil {
			return failure
		}
		return nil
	})
	task, _ := list.Add("retain me")
	if !errors.Is(list.Done(task.ID), failure) || list.Active()[0] != task {
		t.Fatal("failed completion changed the task")
	}
}

func TestConcurrentDone(t *testing.T) {
	var writes, successes atomic.Int32
	list := New(func(_ []Task, done *Task) error {
		if done != nil {
			writes.Add(1)
		}
		return nil
	})
	task, _ := list.Add("one entry")
	var group sync.WaitGroup
	for range 64 {
		group.Add(1)
		go func() {
			defer group.Done()
			if list.Done(task.ID) == nil {
				successes.Add(1)
			}
		}()
	}
	group.Wait()
	if writes.Load() != 1 || successes.Load() != 1 || len(list.Active()) != 0 {
		t.Fatal("expected one successful completion")
	}
}
