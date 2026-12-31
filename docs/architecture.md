# Architecture

## One process owns the list

The Bash launcher starts a detached container named `to-dox` on demand. Each prompt is a separate `docker exec` client. The server and clients use the same statically linked Go binary. One command travels over one Linux abstract Unix socket connection. Closing the connection ends the response.

The container has a read-only root filesystem, no external network and no published ports. Its private network namespace scopes the socket name. The launcher uses the current user's numeric UID and GID, or 65532 for a root installation. Anyone with access to the same Docker engine can access the shared list. This is a single-user tool.

## Responsibilities

| Package | Responsibility |
| --- | --- |
| `cmd/to-dox` | Start the server or client, connect the socket and history writer |
| `internal/terminal` | Read bounded input, parse commands and format responses |
| `internal/todo` | Own tasks, allocate IDs and serialize state changes |
| `internal/history` | Append UTF-8 lines, convert time to IST and sync the file |

An unordered pool contains every available ID. Each add picks a random slot and removes it in constant time. Deleting or completing a task returns its ID to the pool. A slice preserves creation order. Lookup and removal take linear time with a maximum of 9000 active tasks.

## Completion

The list holds its lock while the history writer appends and syncs the latest text. Two concurrent completions of an active task cannot both log it. An open, write, sync or close error leaves the task active and returns an error to the prompt.

The log and memory do not form a single disk transaction. A late I/O error can leave a partial or complete line on disk. Check the file before retrying an ambiguous completion. A process crash loses the active list. The server never reloads history into memory.
