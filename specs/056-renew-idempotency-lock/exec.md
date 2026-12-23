# Execução — GW-02

Base b22ed81. Docker Desktop, Go 1.23, Redis 7. [Plano](plan.md) · [Desvio anterior](../047-lock-expiry/exec.md)

## Evidências

- Antes da correção, `./tests/external/cluster.ps1` falhou com os novos cenários de retenção e troca de proprietário. A spec 047 registrava dois efeitos e o primeiro recibo sobrescrevendo o segundo.
- Após `gofmt -w` nos arquivos tocados, `go test -v ./...` passou, incluindo TestRenewIdempLock e TestRenewalStopsWithAction. O pacote histórico app/manifest continua sem testes ativos.
- `go test -race -count=10 ./app/handlers` e `go test -race -shuffle=on -count=3 ./app/handlers ./app/cross_funcs ./app/contexts ./app/startup/token_credentials ./tests/integration` passaram. Verificados cancelamento, retorno, panic, falha de extensão e perda de propriedade.
- `./tests/external/run.ps1 core` passou com TestServices e TestCombinedPolicies.
- `./tests/external/cluster.ps1` passou em sete cenários. Após 21 s, o mesmo token continuava ativo. A segunda réplica recebeu 409 e houve um efeito. A resposta 201 foi reutilizada com o cabeçalho original e TTL configurado de 60 s. LostOwnership e ForeignLock verificaram proteção do novo recibo e do novo lock sem recibo. A comparação com 9df8b01 passou nos dois sentidos.
- `./tests/external/recovery.ps1` passou. Redis ficou parado por uma janela de renovação. A falha foi registrada, o destino respondeu 201 e nenhum resultado foi gravado para /pending. Outra requisição durante a queda recebeu 409.
- `actionlint regression.yaml` passou na versão 1.7.7.

## Redis Cluster e limites

Uma execução adicional em rede Docker isolada usou `redis:7-alpine` com `--cluster-enabled yes` e `CLUSTER ADDSLOTSRANGE 0 16383`. A primeira tentativa sem IP anunciado falhou na conexão. Com cluster-announce-ip e dois endereços apontando ao nó no manifesto temporário, passaram Replicas, LockExpiry, LostOwnership e ForeignLock. Não foi exercitado failover entre nós.

No Redis simples, um script Lua verifica o proprietário e grava com NX na mesma operação. No Cluster, as chaves legadas podem estar em slots distintos. A extensão condicionada ao token precede SET NX e não é atômica com ele. NX impede sobrescrever uma resposta existente. Nenhuma dessas medidas garante efeito único se Redis perder o estado. GW-03 continua reproduzível após perda de resposta. Uma réplica de versão antiga ainda não renova o próprio lock.
