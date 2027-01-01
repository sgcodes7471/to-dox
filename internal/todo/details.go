package todo

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Details struct {
	Time        string
	Deadline    string
	Priority    int
	HasPriority bool
}

func (d Details) PriorityText() string {
	if !d.HasPriority {
		return ""
	}
	return strconv.Itoa(d.Priority)
}

func ParseDetails(when, deadline, priority string) (Details, error) {
	d := Details{Time: when, Deadline: strings.ToLower(deadline)}
	if when != "" && (strings.TrimSpace(when) == "" || validate(when) != nil) {
		return Details{}, errors.New("invalid time label")
	}
	if deadline != "" {
		const layout = "02/01 03:04pm"
		t, err := time.Parse(layout, d.Deadline)
		if err != nil || t.Format(layout) != d.Deadline {
			return Details{}, errors.New("use -date dd/mm hh:mmam or dd/mm hh:mmpm")
		}
	}
	if priority != "" {
		n, err := strconv.Atoi(priority)
		if err != nil {
			return Details{}, errors.New("priority must be an integer")
		}
		d.Priority, d.HasPriority = n, true
	}
	return d, nil
}

func flag(s string) bool {
	return s == "-t" || s == "-date" || s == "-p"
}

func valueFor(key, rest string) (string, string, error) {
	value, tail, _ := strings.Cut(rest, " ")
	if strings.HasPrefix(rest, `"`) || strings.HasPrefix(rest, "'") {
		var closed bool
		value, tail, closed = strings.Cut(rest[1:], rest[:1])
		if !closed || (tail != "" && tail[0] != ' ') {
			return "", "", fmt.Errorf("invalid quoted value for %s", key)
		}
	} else if flag(value) || value == "--" {
		value = ""
	} else if key == "-date" {
		var clock string
		clock, tail, _ = strings.Cut(strings.TrimLeft(tail, " "), " ")
		value += " " + clock
	}
	if strings.TrimSpace(value) == "" {
		return "", "", fmt.Errorf("missing value for %s", key)
	}
	return value, strings.TrimLeft(tail, " "), nil
}

func parseTask(input string, base Task) (Task, error) {
	var name strings.Builder
	options := make(map[string]string)
	for rest := strings.TrimSpace(input); rest != ""; {
		word, tail, _ := strings.Cut(rest, " ")
		tail = strings.TrimLeft(tail, " ")
		if word == "--" {
			name.WriteString(tail)
			break
		}
		if !flag(word) {
			name.WriteString(rest[:len(rest)-len(tail)])
			rest = tail
			continue
		}
		if _, exists := options[word]; exists {
			return Task{}, fmt.Errorf("duplicate flag %s", word)
		}
		value, next, err := valueFor(word, tail)
		if err != nil {
			return Task{}, err
		}
		options[word], rest = value, next
	}
	text := strings.TrimSpace(name.String())
	if text == "" && len(options) > 0 {
		text = base.Text
	}
	if err := validate(text); err != nil {
		return Task{}, err
	}
	details, err := ParseDetails(
		cmp.Or(options["-t"], base.Time),
		cmp.Or(options["-date"], base.Deadline),
		cmp.Or(options["-p"], base.PriorityText()),
	)
	return Task{ID: base.ID, Text: text, Details: details}, err
}
