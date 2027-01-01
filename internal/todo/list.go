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

type Save func([]Task, *Task) error

type List struct {
	mu     sync.Mutex
	tasks  []Task
	free   []int
	save  Save
}

func New(save Save) *List {
	list, _ := Restore(nil, save)
	return list
}

func Restore(tasks []Task, save Save) (*List, error) {
	var used [10000]bool
	for _, task := range tasks {
		if task.ID < 1000 || task.ID > 9999 || used[task.ID] || validate(task.Text) != nil {
			return nil, errors.New("invalid or duplicate active task")
		}
		used[task.ID] = true
	}
	free := make([]int, 0, 9000)
	for id := 1000; id <= 9999; id++ {
		if !used[id] {
			free = append(free, id)
		}
	}
	return &List{tasks: slices.Clone(tasks), free: free, save: save}, nil
}

func (l *List) commit(next []Task, done *Task) error {
	if l.save != nil {
		if err := l.save(next, done); err != nil {
			return err
		}
	}
	l.tasks = next
	return nil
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
	if err := l.commit(append(l.tasks, task), nil); err != nil {
		return Task{}, err
	}
	l.free[i] = l.free[n-1]
	l.free = l.free[:n-1]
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
	next := slices.Clone(l.tasks)
	next[i].Text = text
	return l.commit(next, nil)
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
	var done *Task
	if completed {
		done = &l.tasks[i]
	}
	if err := l.commit(slices.Delete(slices.Clone(l.tasks), i, i+1), done); err != nil {
		return err
	}
	l.free = append(l.free, id)
	return nil
}
