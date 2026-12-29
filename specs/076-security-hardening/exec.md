# Execução GW-20 a GW-23
Base ddd5f2f. Docker Linux Go 1.26.12. Sem alterações no Object Storage.

## Dependências
Consulta autenticada de alertas abertos na API do Dependabot. Para cada módulo, comparei a versão em go.mod ao maior first_patched_version entre os alertas. Os 39 avisos (9 críticos) estavam em 14 módulos e os 14 atingem o mínimo informado. O GitHub reavalia a branch padrão após o merge. Não houve fechamento manual.

- JWT v4.5.2 (#1–2), grpc-gateway v2.30.0 (#39), compress v1.20.2 (#34 e #38), gRPC v1.83.2 (#6 e #26–29).
- x/crypto v0.60.0 (#3–4 e #13–25), x/net v0.64.0 (#12).
- OpenTelemetry 1.47.0 (#5, #8–11, #30–33 e #35–37), exportador HTTP de logs 0.23.0 (#7). O SDK requer Go 1.26. Ajustei a API de atributos de logs e o ambiente de build.
- `go mod tidy`, `go mod verify` e `CGO_ENABLED=0 go build -mod=readonly -o /tmp/gowrench ./app/cmd` passaram. `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` apontou cinco avisos em x/net v0.59.0. Após atualizar para v0.64.0, saiu com código 0 e sem apontamentos. Isso não certifica a ausência de vulnerabilidades.

## Regressão
- gofmt e `go test -v ./...` passaram. TestHTTPPrivacy em handlers e integração, TestTLSVerificationPolicy, TestCollectorEndpoint, TestHealthStartup, TestObservability e TestTLSAndSignature executaram. app/manifest histórico não tem testes ativos.
- `go test -race -shuffle=on -count=3 ./app/handlers ./app/manifest/application_settings ./app/startup ./app/startup/token_credentials ./tests/integration` passou.
- `./tests/external/run.ps1 core` passou em TestServices e TestCombinedPolicies.
- mTLS em loopback com CA pelo manifesto. Para OTLP validamos URLs dos três sinais sem transmissão para coletor real. Filtros não classificam todos os possíveis dados pessoais. Validar tags, dashboards e sondas antes da promoção. Para rollback, voltar ao binário e manifesto anteriores juntos, considerando a perda das proteções.

No PR #103 o SonarCloud sinalizou o transporte OTLP legado. A política estrita agora exige HTTPS explícito no coletor ativo. Sem a política, host e porta legados continuam usando HTTP com aviso. Passaram gofmt, go test -v ./... e go test -race ./app/handlers ./app/manifest/application_settings ./app/startup ./tests/integration, incluindo TestCollectorTLSVerification, TestCollectorEndpoint e TestHTTPPrivacy.
