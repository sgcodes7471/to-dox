#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")"
name=${TO_DOX_NAME:-to-dox}
volume=$name-history
prefix=${PREFIX:-$HOME/.local}
if (( EUID == 0 )); then prefix=${PREFIX:-/usr/local}; fi
data=$(pwd -P)/data
if (( $# > 1 )) || [[ -n ${1:-} && $1 != --upgrade ]]; then
    echo 'Usage: bash install.sh [--upgrade]' >&2
    exit 2
fi

docker info >/dev/null
if docker volume inspect "$volume" >/dev/null 2>&1; then
    device=$(docker volume inspect -f '{{.Options.device}}' "$volume")
    if [[ $device != "$data" ]]; then
        echo "$volume already points to $device. Install from the original project." >&2
        exit 1
    fi
fi

docker build -t "$name:local" .
if [[ ! -d $data ]]; then
    mkdir -m 700 "$data"
    if (( EUID == 0 )); then chown 65532:65532 "$data"; fi
fi
docker volume create --driver local --opt type=none --opt o=bind \
    --opt "device=$data" "$volume" >/dev/null

if [[ ! -e .env ]]; then
    printf 'TO_DOX_USER=%s\n' "$(stat -c '%u:%g' "$data")" >.env
fi

install -Dm755 bin/to-dox "$prefix/bin/to-dox"
install -Dm644 docs/to-dox.1 "$prefix/share/man/man1/to-dox.1"
echo "Installed $prefix/bin/to-dox"
echo "Active tasks: $data/active.txt"
echo "History: $data/completed.txt"
if [[ :$PATH: != *":$prefix/bin:"* ]]; then
    echo "Add $prefix/bin to PATH before using to-dox and man to-dox."
fi
if ! docker container inspect "$name" >/dev/null 2>&1; then exit 0; fi
if [[ ${1:-} != --upgrade ]]; then
    echo "The existing container is unchanged. Run bash install.sh --upgrade before stopping the original in-memory version."
    exit 0
fi
label() { docker container inspect -f "{{index .Config.Labels \"$1\"}}" "$name"; }
if [[ $(label app.to-dox) != "$volume" ]]; then
    echo "Container $name does not belong to this installation." >&2
    exit 1
fi
if [[ $(label app.to-dox.persistence) != 1 && $(docker container inspect -f '{{.State.Running}}' "$name") == true ]]; then
    snapshot=$(mktemp)
    trap 'rm -f -- "$snapshot"' EXIT
    printf 'show\n' | docker exec -i "$name" /to-dox >"$snapshot"
    docker run --rm -i --network none --read-only --cap-drop ALL \
        --user "$(stat -c '%u:%g' "$data")" --mount "type=volume,src=$volume,dst=/data" \
        "$name:local" import <"$snapshot"
    echo "Saved the original container's active tasks."
fi
if [[ -n $(label com.docker.compose.project) ]]; then
    docker compose up -d --no-build --force-recreate to-dox
else
    docker stop "$name" >/dev/null
fi
