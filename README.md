# to-dox

A terminal task list for Linux and WSL. All terminals share the same list. Active tasks and completion history survive container restarts and replacement.

## Upgrade an existing installation

**Leave the old container running.** Exit any open prompts and pause edits while upgrading. From the original project directory, run

```bash
bash install.sh --upgrade && to-dox
```

The installer copies active tasks from the original in-memory service before replacing it. Run `show` to check the IDs and text. Tasks lost before this upgrade cannot be recovered from the completion log.

## Install

Use a Linux project directory and a local Docker Engine running in the same Linux or WSL distribution. You need Bash, the Docker CLI with access to that engine, and `man` from `man-db`. Docker builds and tests the Go binary. No host Go installation is required.

From the project directory, run

```bash
bash install.sh
to-dox
```

In this WSL workspace the project directory is `/workspace/projects/to-dox`. Use `to-dox -start` for the same prompt. Run `man to-dox` at the Linux shell to read the manual.

The installer uses `/usr/local` for root and `~/.local` otherwise. If your shell cannot find the command, run `export PATH="$HOME/.local/bin:$PATH"` and add that line to your shell profile. If you use a custom manual search path, include the install prefix's `share/man` directory.

## Start with Docker Compose

From the project directory, run `bash install.sh` once to build the image, prepare the history volume and install the launcher. Then start the service and open a prompt.

```bash
docker compose up -d
to-dox
```

You can also open the prompt with `docker compose exec to-dox /to-dox`. Use `exit` to disconnect. To switch from the standalone launcher after upgrading, run `docker stop to-dox` before `docker compose up -d`.

## Use the prompt

| Command | Result |
| --- | --- |
| `show` | List active tasks in creation order |
| `add Pay the invoice` | Add a task and print its random ID |
| `edit 4821 Pay the March invoice` | Replace the task text |
| `done 4821` | Log the task and remove it from `show` |
| `del 4821` | Remove the task without logging it |
| `help` | List commands |
| `exit` or Ctrl-D | Disconnect and leave the container running |

Use the ID printed by `add` in place of `4821`. Enter text directly, without surrounding quotes. A command fits on one line up to 4096 bytes. IDs range from 1000 through 9999 and are unique among active tasks.

## Storage

Every successful change updates `data/active.txt` in the project. The server restores active IDs, text and creation order when it starts. Deleted and completed tasks stay off the list.

The first successful `done` creates `data/completed.txt` in the project. Each line contains the date and time in India Standard Time, the ID and the final text separated by tabs.

```text
2026-12-31 21:04:08 IST	4821	Pay the March invoice
```

The named Docker volume `to-dox-history` points to the project's `data` directory. It survives container removal. Back up that directory before moving or deleting the project.

See [Operations](docs/operations.md) for updates, troubleshooting and the Docker smoke test. See [Architecture](docs/architecture.md) for data flow and failure behavior.
