# Sua primeira API

Use Docker com contêineres Linux. Salve o YAML abaixo como `hello.yaml` em uma pasta vazia ou [baixe o arquivo](https://wrenchapps.github.io/GoWrench/examples/hello.yaml). Abra o terminal nessa pasta.

## 1. Confira o manifesto

O repositório já inclui `docs/examples/hello.yaml`. O endpoint seleciona a action ligando `actionId` a `id`.

```yaml
service:
  name: hello
  version: "1.0.0"

api:
  endpoints:
    - route: /hello
      method: get
      # Connect the route to the action below. / Liga a rota à action abaixo.
      actionId: greeting

actions:
  - id: greeting
    type: httpRequestMock
    http:
      mock:
        statusCode: 200
        contentType: application/json
        body: '{"message":"Hello, GoWrench!"}'
```

## 2. Execute a imagem pública

No Bash ou PowerShell, use a [imagem do Docker Hub](https://hub.docker.com/r/wrenchapps/wrench/tags). O comando usa a imagem deste guia. Veja [versões e notas](releases.md).

```bash
docker pull wrenchapps/wrench:latest
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/hello.yaml -v "${PWD}/hello.yaml:/hello.yaml:ro" wrenchapps/wrench:latest
```

Execute as outras receitas na raiz do repositório com essa mesma imagem pública.

## 3. Confira a resposta

Mantenha o contêiner em execução. Abra [http://127.0.0.1:9090/hello](http://127.0.0.1:9090/hello) ou execute em outro terminal (Windows PowerShell 5.1 → `curl.exe`).

```bash
curl -i http://127.0.0.1:9090/hello
```

Espere o status **200**, `Content-Type: application/json` e este corpo.

```json
{"message":"Hello, GoWrench!"}
```

Use Ctrl+C no primeiro terminal para parar. Altere `body` no YAML e repita o comando `docker run`. O arquivo é lido na inicialização, então você pode reutilizar a imagem.

[Encadear duas actions](flow.md) · [Solução de problemas](troubleshooting.md)
