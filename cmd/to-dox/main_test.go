package main

import (
	"bytes"
	"net"
	"strings"
	"testing"

	"to-dox/internal/todo"
)

func TestSessionsShareTasks(t *testing.T) {
	list := todo.New(nil)
	send := func(line string) string {
		t.Helper()
		server, client := net.Pipe()
		defer client.Close()
		go handle(server, list)
		var out bytes.Buffer
		if err := exchange(client, line, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	id := strings.TrimSpace(strings.TrimPrefix(send("add release"), "Added "))
	if got := send("show"); got != id+"  release\n" {
		t.Fatalf("show: %q", got)
	}
}
