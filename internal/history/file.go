package history

import (
	"fmt"
	"os"
	"time"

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
