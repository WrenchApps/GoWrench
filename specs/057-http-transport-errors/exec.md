# Execução GW-07

Base 0b31005, Go 1.23 em Docker.

- `go test -count=1 -run TestResilience ./tests/integration` reproduziu EOF para conexão recusada e corpo incompleto antes da correção. Após gofmt, os dois cenários retornaram 502 Bad Gateway. Respostas completas e a rota independente foram mantidas.
- `go test -v ./...` e `go test -race -count=1 ./app/handlers ./tests/integration` passaram. O pacote histórico app/manifest continua sem casos ativos.
- `./tests/external/cluster.ps1` passou nos sete cenários. LostResponse passou de EOF para 502 e preservou 409 durante a janela original. Uma repetição após expiração ainda pode produzir novo efeito.

A escrita de headers indica envio possível, sem comprovar o resultado no destino. A janela opcional de proteção é uma mudança separada.
