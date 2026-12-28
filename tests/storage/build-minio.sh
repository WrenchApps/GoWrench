#!/bin/sh
set -eu
version=v0.0.0-20250907161309-07c3a429bfed
export CGO_ENABLED=0
out="$1"
cd /tmp
go mod download "github.com/minio/minio@$version"
cd "$(go env GOMODCACHE)/github.com/minio/minio@$version"
go build -p 3 -o "$out" .
