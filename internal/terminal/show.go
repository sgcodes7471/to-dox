package terminal

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"to-dox/internal/todo"
)

func formatTasks(tasks []todo.Task) string {
	var name, when, deadline int
	for _, t := range tasks {
		name = max(name, utf8.RuneCountInString(t.Text))
		when = max(when, utf8.RuneCountInString(t.Time))
		deadline = max(deadline, len(t.Deadline))
	}
	rows := make([]string, len(tasks))
	for i, t := range tasks {
		row := fmt.Sprintf("%d  %-*s  %-*s  %-*s  %s", t.ID, name, t.Text, when, t.Time, deadline, t.Deadline, t.PriorityText())
		rows[i] = strings.TrimRight(row, " ")
	}
	return strings.Join(rows, "\n")
}
