# Execução 060-storage-local

Docker Go 1.23. `gofmt`, `go test -v ./...` e `go test -race ./storage/...` passaram. TestStorage passou com diretório temporário, reabertura e recusa de link simbólico. Usar raiz privada exclusiva da aplicação.
