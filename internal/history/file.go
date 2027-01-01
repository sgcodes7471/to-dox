package history

import (
	"fmt"
	"os"
	"time"
	"bufio"
	"errors"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"to-dox/internal/todo"
)

var ist = time.FixedZone("IST", 5*3600+30*60)

func File(path string, now func() time.Time) func(todo.Task) error {
	return func(task todo.Task) error {
		stamp := now().In(ist).Format("2006-01-02 15:04:05 MST")
		line := fmt.Sprintf("%s\t%d\t%s\n", stamp, task.ID, task.Text)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return err
		}
		_, err = f.WriteString(line)
		if err == nil {
			err = f.Sync()
		}
		closeErr := f.Close()
		if err != nil {
			return err
		}
		return closeErr
	}
}


type store struct {
	active, next, log, pending string
	now                        func() time.Time
}

func files(dir string, now func() time.Time) store {
	return store{
		active:  filepath.Join(dir, "active.txt"),
		next:    filepath.Join(dir, ".active.next"),
		log:     filepath.Join(dir, "completed.txt"),
		pending: filepath.Join(dir, ".completion"),
		now:     now,
	}
}

func Open(dir string , now func() time.Time) (*todo.List, error) {
	s := files(dir, now)
	if err := s.recover(); err != nil {
		return nil, err
	}
	f, err := os.Open(s.active)
	if errors.Is(err, os.ErrNotExist) {
		return todo.New(s.save), nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tasks, err := readTasks(f)
	if err != nil {
		return nil, err
	}
	return todo.Restore(tasks, s.save)
}

func readTasks(r io.Reader) ([]todo.Task, error) {
	scan := bufio.NewScanner(r)
	var tasks []todo.Task
	for scan.Scan() {
		raw, text, ok := strings.Cut(scan.Text(), "  ")
		id, err := strconv.Atoi(raw)
		if !ok || err != nil || len(raw) != 4 || len(tasks) >= 9000 {
			return nil, fmt.Errorf("invalid active task on line %d", len(tasks)+1)
		}
		task, err := activeTask(id, text)
		if err != nil {
			return nil, fmt.Errorf("invalid active task on line %d: %w", len(tasks)+1, err)
		}
		tasks = append(tasks, task)
	}
	return tasks, scan.Err()
}

func Import(dir string, r io.Reader) error {
	input := bufio.NewReader(r)
	first, err := input.Peek(1)
	if err != nil {
		return err
	}
	var tasks []todo.Task
	if first[0] == 'N' {
		const empty = "No active tasks.\n"
		message, err := io.ReadAll(io.LimitReader(input, int64(len(empty)+1)))
		if err != nil || string(message) != empty {
			return errors.New("unexpected response from the old container")
		}
	} else {
		tasks, err = readTasks(input)
		if err != nil { return err }
		
		if _, err := todo.Restore(tasks, nil); err != nil {	return err }
	}
	s := files(dir, time.Now)
	if _, err := os.Stat(s.active); !errors.Is(err, os.ErrNotExist) {
		return errors.New("cannot import over an existing active list")
	}
	return s.save(tasks, nil)
}

func (s store) save(tasks []todo.Task, done *todo.Task) error {
	if _, err := os.Stat(s.pending); !errors.Is(err, os.ErrNotExist) {
		return errors.New("interrupted completion, restart to-dox before making changes")
	}
	f, err := os.OpenFile(s.next, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, task := range tasks {
		fmt.Fprintf(w, "%d  %s\n", task.ID, activeText(task))
	}
	if err := finish(f, w.Flush()); err != nil {
		return err
	}
	if done != nil {
		if err := s.record(*done); err != nil {
			return err
		}
	}
	if err := os.Rename(s.next, s.active); err != nil {
		return err
	}
	if done != nil {
		os.Remove(s.pending)
	}
	return nil
}

func finish(f *os.File, err error) error {
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}
