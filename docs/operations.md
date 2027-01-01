# Operations

## Check the installation

Run these commands in the project directory with the same Linux user and Docker context used for installation.

```bash
docker info
man to-dox
docker volume inspect to-dox-history
printf 'show\n' | to-dox
docker ps --filter name=to-dox
```

The volume's device should be the absolute path to this project's `data` directory. The Docker local volume driver resolves it on the daemon host. Use Docker Engine inside the distribution for WSL projects. A remote engine or a separate Docker Desktop VM may not see the same path.

## Docker Compose

Run `bash install.sh` once from the project directory. It creates the external volume and writes `TO_DOX_USER` to a new `.env` using the owner of the data directory. If you already have an `.env`, the installer leaves it alone. Set `TO_DOX_USER` there to the output of `stat -c '%u:%g' data`.

Use `docker compose config --quiet` to check the configuration, then `docker compose up -d` to start the service. Both `to-dox` and `docker compose exec to-dox /to-dox` connect to the same list. The launcher can restart a service left by `docker compose stop`.

The standalone launcher and Compose share the container name. After upgrading, run `docker stop to-dox` on the standalone container before switching to Compose. For a Compose-managed container, use `docker compose down` to remove it or `docker compose up -d --build` to deploy changes. Both files remain on the external volume.

## Troubleshooting

- If `docker info` fails, start the local engine and check your Docker access. On WSL with systemd and Docker Engine installed, use `sudo systemctl start docker`.
- If `man` is missing on Ubuntu, install `man-db`. Check `manpath` if a custom prefix is in use.
- For write failures, check free space and ownership of `data` and its files. The directory must be writable by the container UID. Root installations create a directory owned by 65532. Keep it private.
- If a completion was interrupted, restart the container and check `show`. Preserve all files in `data`, including hidden files, during recovery. A conflicting log or malformed active list requires inspection before restarting.
- If the installer reports a different volume path, return to the original project. Moving the project requires stopping the container, backing up the data, and recreating the named volume for the new location.

## Update and stop

To migrate from the original release, leave the container running, close its prompts and avoid changes during the upgrade. Run `bash install.sh --upgrade && to-dox` from the original project directory. The installer reads `show` from the live service, validates the tasks and saves them before stopping the old standalone service or recreating the Compose service. An import cannot overwrite an existing `active.txt`. If the old service already stopped, only the previous completion log remains.

After upgrading, stop a standalone container with `docker stop to-dox` and run `to-dox` to start again. Back up the entire `data` directory while the service is stopped. Use the same project path, Docker volume and Linux user when restoring it.

## Verification

```bash
bash tests/smoke.sh
```

The smoke test uses a temporary project, install prefix, image, container and volume. It exercises the manual, both launch forms, all task commands, and container replacement. When the Compose plugin is installed, it also checks that both clients see the same tasks and that history survives `docker compose down`. It cleans up its own resources on exit.

The image build also runs `go vet ./...` and `go test -race ./...`. For local development, run the same commands from the repository with Go 1.24 or newer and a C compiler.
