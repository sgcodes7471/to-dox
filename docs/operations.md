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

The standalone launcher and Compose share the container name. Compose cannot adopt a standalone container. When you are ready to lose the active list, run `docker stop to-dox` on the standalone container before switching to Compose. For a Compose-managed container, use `docker compose down` to remove it or `docker compose up -d --build` to deploy changes. Recreating the service discards active tasks. The external history volume stays intact.

## Troubleshooting

- If `docker info` fails, start the local engine and check your Docker access. On WSL with systemd and Docker Engine installed, use `sudo systemctl start docker`.
- If `man` is missing on Ubuntu, install `man-db`. Check `manpath` if a custom prefix is in use.
- If `done` fails, check free space, volume location, and ownership of `data` and `data/completed.txt`. The directory must be writable by the container UID. Root installations create a directory owned by 65532. Keep it private.
- If the installer reports a different volume path, return to the original project. Moving the project requires stopping the container, backing up the data, and recreating the named volume for the new location.

## Update and stop

Run `bash install.sh` from the original directory to rebuild and update the launcher and manual. The running process keeps its existing image and list until it stops.

For the standalone launcher, **only after you are ready to discard all active tasks**, run `docker stop to-dox`. Docker removes the stopped container. Run `to-dox` to start the updated image. The history stays in the project directory.

## Verification

```bash
bash tests/smoke.sh
```

The smoke test uses a temporary project, install prefix, image, container and volume. It exercises the manual, both launch forms, all task commands, and container replacement. When the Compose plugin is installed, it also checks that both clients see the same tasks and that history survives `docker compose down`. It cleans up its own resources on exit.

The image build also runs `go vet ./...` and `go test -race ./...`. For local development, run the same commands from the repository with Go 1.24 or newer and a C compiler.
