package history

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"to-dox/internal/todo"
)

func (s store) record(task todo.Task) error {
	f, err := os.OpenFile(s.log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	stamp := s.now().In(ist).Format("2006-01-02 15:04:05 MST")
	line := fmt.Sprintf("%s\t%d\t%s\n", stamp, task.ID, task.Text)
	info, err := f.Stat()
	if err == nil {
		err = s.prepare(info.Size(), line)
	}
	if err == nil {
		_, err = f.WriteString(line)
	}
	return finish(f, err)
}

func (s store) prepare(offset int64, line string) error {
	tmp := s.pending + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%d\n%s", offset, line)
	if err := finish(f, err); err != nil {
		return err
	}
	return os.Rename(tmp, s.pending)
}

func (s store) recover() error {
	marker, err := os.ReadFile(s.pending)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := os.Stat(s.next); errors.Is(err, os.ErrNotExist) {
		return os.Remove(s.pending)
	} else if err != nil {
		return err
	}
	raw, line, ok := strings.Cut(string(marker), "\n")
	offset, err := strconv.ParseInt(raw, 10, 64)
	if !ok || err != nil || offset < 0 || !strings.HasSuffix(line, "\n") {
		return errors.New("invalid completion marker")
	}
	f, err := os.OpenFile(s.log, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	buf := make([]byte, len(line))
	n, err := f.ReadAt(buf, offset)
	if err != nil && err != io.EOF {
		return err
	}
	if info.Size() != offset+int64(n) || string(buf[:n]) != line[:n] {
		return errors.New("completion log changed during recovery")
	}
	if n == len(line) {
		err = os.Rename(s.next, s.active)
	} else {
		err = f.Truncate(offset)
	}
	if err != nil {
		return err
	}
	return os.Remove(s.pending)
}
