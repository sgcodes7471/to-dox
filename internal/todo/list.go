package todo

import (
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

type Task struct {
	ID   int
	Text string
}

type List struct {
	mu     sync.Mutex
	tasks  []Task
	free   []int
	record func(Task) error
}

func New(record func(Task) error) *List {
	free := make([]int, 9000)
	for i := range free {
		free[i] = 1000 + i
	}
	return &List{free: free, record: record}
}

func validate(text string) error {
	if text == "" || !utf8.ValidString(text) || strings.IndexFunc(text, unicode.IsControl) >= 0 {
		return errors.New("enter a single line of printable text")
	}
	return nil
}

func (l *List) Add(text string) (Task, error) {
	text = strings.TrimSpace(text)
	if err := validate(text); err != nil {
		return Task{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	n := len(l.free)
	if n == 0 {
		return Task{}, errors.New("all 9000 IDs are in use")
	}
	i := rand.IntN(n)
	task := Task{ID: l.free[i], Text: text}
	l.free[i] = l.free[n-1]
	l.free = l.free[:n-1]
	l.tasks = append(l.tasks, task)
	return task, nil
}

func (l *List) Active() []Task {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.tasks)
}

func (l *List) index(id int) (int, error) {
	for i, task := range l.tasks {
		if task.ID == id {
			return i, nil
		}
	}
	return -1, errors.New("no active task with that ID")
}

func (l *List) Edit(id int, text string) error {
	text = strings.TrimSpace(text)
	if err := validate(text); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	i, err := l.index(id)
	if err != nil {
		return err
	}
	l.tasks[i].Text = text
	return nil
}

func (l *List) Delete(id int) error { return l.remove(id, false) }
func (l *List) Done(id int) error   { return l.remove(id, true) }

func (l *List) remove(id int, completed bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	i, err := l.index(id)
	if err != nil {
		return err
	}
	if completed {
		if err := l.record(l.tasks[i]); err != nil {
			return err
		}
	}
	l.tasks = slices.Delete(l.tasks, i, i+1)
	l.free = append(l.free, id)
	return nil
}
