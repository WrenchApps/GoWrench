# Execução 064-storage-docs

Docker Go 1.23. `gofmt`, `go test -v ./...` e `go test -race ./storage/...` passaram. TestStorageExample passou com YAML real, variável de ambiente, upload, download e paginação. Scripts tests/storage/build-minio.sh (Go 1.25) e run.sh (Go 1.23) passaram localmente. TestStorage e TestObjectStorage confirmaram os três providers. AWS e R2 reais não testados.
