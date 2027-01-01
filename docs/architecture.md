# Architecture

## One process owns the list

The Bash launcher starts a detached container named `to-dox` on demand. Each prompt is a separate `docker exec` client. The server and clients use the same statically linked Go binary. One command travels over one Linux abstract Unix socket connection. Closing the connection ends the response.

The container has a read-only root filesystem, no external network and no published ports. Its private network namespace scopes the socket name. The launcher uses the current user's numeric UID and GID, or 65532 for a root installation. Anyone with access to the same Docker engine can access the shared list. This is a single-user tool.

## Responsibilities

| Package | Responsibility |
| --- | --- |
| `cmd/to-dox` | Start the server, client or one-time importer |
| `internal/terminal` | Read bounded input, parse commands and format responses |
| `internal/todo` | Own tasks, allocate IDs and serialize state changes |
| `internal/history` | Save and restore active tasks, append IST history and recover interrupted completions |

An unordered pool contains every available ID. Each add picks a random slot and removes it in constant time. Deleting or completing a task returns its ID to the pool. A slice preserves creation order. Lookup and removal take linear time with a maximum of 9000 active tasks.

## Persistence

One server writes to the volume. On startup it reads `active.txt`, validates each row and reserves the restored IDs. A missing file represents a new list. Malformed rows and duplicate IDs stop startup so the original file remains available for repair.

Each mutation holds the list lock while writing and syncing the next list to `.active.next`. The server atomically renames that file to `active.txt` before publishing the change in memory. Failed saves leave the previous list and ID pool intact.

For `done`, the server records the expected log line and its offset in `.completion` before appending it to `completed.txt`. At restart, a complete matching line commits the staged list. An absent or partially written line keeps the task active and any matching partial suffix is removed. If the log conflicts with the marker, startup stops for manual review. The server never reconstructs active tasks from old completion entries.
