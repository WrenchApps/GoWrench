# Execução 061-storage-s3

Docker Go 1.23. `gofmt`, `go test -v ./...` e `go test -race ./storage/...` passaram. TestStorage passou separadamente com GW_TEST_MINIO em servidor local da versão RELEASE.2025-09-07T16-13-09Z, incluindo 6 MiB. A suíte comum pula S3 sem endpoint. AWS e R2 reais não executados. O uploader do SDK compatível com Go 1.23 está depreciado e deve ser reavaliado ao atualizar o Go.
