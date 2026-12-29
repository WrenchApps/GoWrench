#!/bin/sh
set -eu
dir=$(mktemp -d)
export MINIO_ROOT_USER=storagefixture
MINIO_ROOT_PASSWORD=$(cat /proc/sys/kernel/random/uuid)
export MINIO_ROOT_PASSWORD
export AWS_ACCESS_KEY_ID=$MINIO_ROOT_USER AWS_SECRET_ACCESS_KEY=$MINIO_ROOT_PASSWORD
export GW_TEST_MINIO=http://127.0.0.1:9000
"$1" server "$dir/data" --address 127.0.0.1:9000 --console-address 127.0.0.1:0 --quiet >"$dir/server.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" || true; rm -rf "$dir"' EXIT
curl -fs --retry 30 --retry-connrefused --retry-delay 1 "$GW_TEST_MINIO/minio/health/ready"
kill -0 "$pid"
go test -count=1 -v ./storage/...
go test -count=1 -v -run '^Test(ObjectStorage|StorageS3Example)$' ./tests/integration
