package terminal

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"to-dox/internal/todo"
)

const help = "show | add <text> | edit <id> <text> | del <id> | done <id> | help | exit"

func split(s string) (string, string) {
	s = strings.TrimSpace(s)
	i := strings.IndexFunc(s, unicode.IsSpace)
	if i < 0 {
		return s, ""
	}
	return s[:i], strings.TrimSpace(s[i:])
}

func Execute(list *todo.List, line string) string {
	cmd, args := split(line)
	switch cmd {
	case "help":
		return help
	case "show":
		if args != "" {
			return "Usage: show"
		}
		tasks := list.Active()
		if len(tasks) == 0 {
			return "No active tasks."
		}
		var out strings.Builder
		for _, task := range tasks {
			fmt.Fprintf(&out, "%d  %s\n", task.ID, task.Text)
		}
		return strings.TrimSuffix(out.String(), "\n")
	case "add":
		task, err := list.Add(args)
		if err != nil {
			return "Error: " + err.Error()
		}
		return fmt.Sprintf("Added %d", task.ID)
	case "edit", "del", "done":
		raw, text := split(args)
		id, err := strconv.Atoi(raw)
		if err != nil || len(raw) != 4 || id < 1000 {
			return "Error: enter a four-digit ID from 1000 to 9999"
		}
		if cmd != "edit" && text != "" {
			return "Usage: " + cmd + " <id>"
		}
		var result string
		switch cmd {
		case "edit":
			err = list.Edit(id, text)
			result = "Edited "
		case "del":
			err = list.Delete(id)
			result = "Deleted "
		case "done":
			err = list.Done(id)
			result = "Completed "
		}
		if err != nil {
			return "Error: " + err.Error()
		}
		return result + raw
	default:
		return "Commands: " + help
	}
}
