#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "$0")/.."
tmp=$(mktemp -d)
export TO_DOX_NAME="to-dox-test-${tmp##*.}"
TO_DOX_NAME=${TO_DOX_NAME,,}
export PREFIX=$tmp/local
export PATH=$PREFIX/bin:$PATH
cleanup() {
    docker rm -f "$TO_DOX_NAME" >/dev/null 2>&1 || true
    docker volume rm "$TO_DOX_NAME-history" >/dev/null 2>&1 || true
    docker image rm "$TO_DOX_NAME:local" >/dev/null 2>&1 || true
    rm -rf -- "$tmp"
}
trap cleanup EXIT
cp -R bin cmd docs internal go.mod Dockerfile .dockerignore install.sh compose.yaml "$tmp/"
cd "$tmp"
bash install.sh
MANPAGER="cat" man -M "$PREFIX/share/man" to-dox >/dev/null
send() { printf '%s\n' "$1" | to-dox; }
docker run -d --rm --init --name "$TO_DOX_NAME" --network none \
    --label "app.to-dox=$TO_DOX_NAME-history" --label app.to-dox.persistence=0 \
    --tmpfs /data:mode=1777 "$TO_DOX_NAME:local" >/dev/null
legacy=$(send 'add before upgrade')
legacy=${legacy#Added }
bash install.sh --upgrade
[[ $(send show) == "$legacy  before upgrade" ]]
[[ $(send "del $legacy") == "Deleted $legacy" ]]
[[ $(printf 'show\n' | to-dox -start) == 'No active tasks.' ]]
reply=$(send 'add review draft')
[[ $reply =~ ^Added\ ([1-9][0-9]{3})$ ]]
id=${BASH_REMATCH[1]}
[[ $(send "edit $id review final") == "Edited $id" ]]
[[ $(send show) == "$id  review final" ]]
[[ $(send "done $id") == "Completed $id" ]]
[[ $(send show) == 'No active tasks.' ]]
reply=$(send 'add discard')
[[ $(send "del ${reply#Added }") == "Deleted ${reply#Added }" ]]
[[ $(send show) == 'No active tasks.' ]]
reply=$(send 'add persistent')
active=${reply#Added }
[[ $(send "edit $active keep this task") == "Edited $active" ]]
docker stop "$TO_DOX_NAME" >/dev/null
[[ $(send show) == "$active  keep this task" ]]
[[ $(send "del $active") == "Deleted $active" ]]
docker stop "$TO_DOX_NAME" >/dev/null
[[ $(send show) == 'No active tasks.' ]]
[[ $(wc -l <data/completed.txt) == 1 ]]
grep -Ex "[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2} IST[[:blank:]]${id}[[:blank:]]review final" data/completed.txt
if docker compose version >/dev/null 2>&1; then
    docker stop "$TO_DOX_NAME" >/dev/null
    docker compose config --quiet
    docker compose up -d --no-build
    reply=$(send 'add shared')
    id=${reply#Added }
    docker compose restart
    [[ $(printf 'show\n' | docker compose exec -T to-dox /to-dox) == "$id  shared" ]]
    docker compose down
    docker compose up -d --no-build
    [[ $(send show) == "$id  shared" ]]
    [[ $(send "done $id") == "Completed $id" ]]
    docker compose stop
    [[ $(send show) == 'No active tasks.' ]]
    docker compose down
    [[ $(wc -l <data/completed.txt) == 2 ]]
fi
echo 'Smoke test passed.'
