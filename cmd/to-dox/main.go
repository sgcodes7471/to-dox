package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"to-dox/internal/history"
	"to-dox/internal/terminal"
	"to-dox/internal/todo"
)

const address = "@to-dox"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "to-dox:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 1 && args[0] == "import" {
		return history.Import("/data", os.Stdin)
	}
	if len(args) == 1 && args[0] == "serve" {
		list, err := history.Open("/data", time.Now)
		if err != nil {
			return fmt.Errorf("restore active tasks: %w", err)
		}
		listener, err := net.Listen("unix", address)
		if err != nil {
			return err
		}
		defer listener.Close()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return err
			}
			go handle(conn, list)
		}
	}
	if len(args) != 0 {
		return errors.New("usage: to-dox")
	}
	info, err := os.Stdin.Stat()
	if err != nil {
		return err
	}
	return terminal.Run(os.Stdin, os.Stdout, info.Mode()&os.ModeCharDevice != 0, func(line string) error {
		conn, err := net.Dial("unix", address)
		if err != nil {
			return err
		}
		defer conn.Close()
		return exchange(conn, line, os.Stdout)
	})
}

func handle(conn net.Conn, list *todo.List) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(30 * time.Second))
	line, err := bufio.NewReaderSize(conn, terminal.MaxLine+1).ReadSlice('\n')
	if err == nil {
		fmt.Fprintln(conn, terminal.Execute(list, string(line)))
	}
}

func exchange(conn net.Conn, line string, out io.Writer) error {
	conn.SetDeadline(time.Now().Add(35 * time.Second))
	if _, err := fmt.Fprintln(conn, line); err != nil {
		return err
	}
	n, err := io.Copy(out, conn)
	if err == nil && n == 0 {
		return errors.New("connection closed without a reply")
	}
	return err
}
