package history

import (
	"errors"
	"strings"

	"to-dox/internal/todo"
)

func activeText(t todo.Task) string {
	if t.Details == (todo.Details{}) {
		return t.Text
	}
	return strings.Join([]string{t.Text, t.Time, t.Deadline, t.PriorityText()}, "\t")
}

func activeTask(id int, text string) (todo.Task, error) {
	fields := strings.Split(text, "\t")
	task := todo.Task{ID: id, Text: fields[0]}
	if len(fields) == 1 {
		return task, nil
	}
	if len(fields) != 4 {
		return todo.Task{}, errors.New("invalid task fields")
	}
	details, err := todo.ParseDetails(fields[1], fields[2], fields[3])
	task.Details = details
	return task, err
}
