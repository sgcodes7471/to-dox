package terminal

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"to-dox/internal/todo"
)

func TestWorkflow(t *testing.T) {
	var logged []todo.Task
	list := todo.New(func(_ []todo.Task, task *todo.Task) error {
		if task != nil {
			logged = append(logged, *task)
		}
		return nil
	})
	check := func(line, want string) {
		t.Helper()
		if got := Execute(list, line); got != want {
			t.Fatalf("%s returned %q, want %q", line, got, want)
		}
	}
	check("show", "No active tasks.")
	first := strings.TrimPrefix(Execute(list, "add buy tea"), "Added ")
	second := strings.TrimPrefix(Execute(list, "add  draft report"), "Added ")
	check("edit "+first+"  buy  coffee", "Edited "+first)
	check("show", first+"  buy  coffee\n"+second+"  draft report")
	check("del "+second, "Deleted "+second)
	check("done "+first, "Completed "+first)
	check("show", "No active tasks.")
	check("done "+first, "Error: no active task with that ID")
	if len(logged) != 1 || logged[0].Text != "buy  coffee" || fmt.Sprint(logged[0].ID) != first {
		t.Fatalf("unexpected log: %+v", logged)
	}
}

func TestInvalidInput(t *testing.T) {
	list := todo.New(nil)
	task, _ := list.Add("unchanged")
	id := fmt.Sprint(task.ID)
	for _, line := range []string{"add  ", "add \x1b[2J", "add x\ny", "edit " + id, "done +123", "del 0123", "del " + id + " now", "done " + id + " now", "edit abcd x", "del 12345", "show all"} {
		got := Execute(list, line)
		if !strings.HasPrefix(got, "Error:") && !strings.HasPrefix(got, "Usage:") {
			t.Errorf("accepted %q", line)
		}
	}
	if tasks := list.Active(); len(tasks) != 1 || tasks[0] != task {
		t.Fatal("invalid input changed the list")
	}
}

func TestSession(t *testing.T) {
	in := strings.NewReader(strings.Repeat("a", MaxLine*3) + "\n  show  \r\n\nexit\nadd ignored\n")
	var out bytes.Buffer
	var commands []string
	err := Run(in, &out, true, func(cmd string) error {
		commands = append(commands, cmd)
		return nil
	})
	if err != nil || strings.Join(commands, ",") != "show" || !strings.Contains(out.String(), "exceeds") || !strings.Contains(out.String(), "to-dox> ") {
		t.Fatalf("session: %v %q %v", commands, out.String(), err)
	}
}
