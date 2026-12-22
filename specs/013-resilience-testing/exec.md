# Execução — Resiliência HTTP

[Especificação](spec.md) · [Plano](plan.md) · [Tarefas](tasks.md) · [Código](../../tests/integration/resilience_test.go)

Base local 6461788, Docker Desktop, Go 1.23.

    go test ./tests/integration -run TestResilience

A caracterização passou. HTML com 502, JSON incompleto com 200 e corpo vazio com 204 foram encaminhados. Enquanto o destino aguardava liberação, uma rota independente respondeu. Os grupos externos core e kafka também confirmaram 500 após fechamento dos respectivos clientes. Esse fechamento é uma simulação local, sem desligar o serviço inteiro.

**Falha do produto reproduzida.** Quando o destino recusou a conexão, o handler HTTP tentou acessar uma resposta nula após o erro de transporte. Houve panic e o cliente recebeu EOF. A rota independente continuou respondendo. O modo estrito falhou ao exigir uma resposta 5xx controlada. Ver `app/handlers/http_request_client_handler.go`, no uso de response.StatusCode depois de HttpClientDo.

Comandos adicionais — `./tests/external/run.ps1 core`, `./tests/external/run.ps1 kafka` e o [diagnóstico estrito](../../tests/README.md).
