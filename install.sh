#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")"
name=${TO_DOX_NAME:-to-dox}
volume=$name-history
prefix=${PREFIX:-$HOME/.local}
if (( EUID == 0 )); then prefix=${PREFIX:-/usr/local}; fi
data=$(pwd -P)/data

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
echo "History: $data/completed.txt"
if [[ :$PATH: != *":$prefix/bin:"* ]]; then
    echo "Add $prefix/bin to PATH before using to-dox and man to-dox."
fi
if docker container inspect "$name" >/dev/null 2>&1; then
    echo "The running container is unchanged. Stopping it clears active tasks."
fi
