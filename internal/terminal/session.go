package terminal

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

const MaxLine = 4096

func Run(in io.Reader, out io.Writer, interactive bool, send func(string) error) error {
	if interactive {
		fmt.Fprintln(out, "to-dox  |  show lists tasks, help lists commands, exit disconnects")
	}
	reader := bufio.NewReaderSize(in, MaxLine+2)
	for {
		if interactive {
			fmt.Fprint(out, "to-dox> ")
		}
		line, more, err := reader.ReadLine()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if more || len(line) > MaxLine {
			for more {
				_, more, err = reader.ReadLine()
				if err != nil && err != io.EOF {
					return err
				}
			}
			fmt.Fprintf(out, "Error: command exceeds %d bytes\n", MaxLine)
			continue
		}
		cmd := strings.TrimSpace(string(line))
		switch cmd {
		case "":
			continue
		case "exit", "quit":
			return nil
		}
		if err := send(cmd); err != nil {
			return err
		}
	}
}
