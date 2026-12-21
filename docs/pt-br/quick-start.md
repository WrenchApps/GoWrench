# Sua primeira API

Crie um endpoint local com uma resposta previsível. Você precisa do Docker rodando com contêineres Linux e de um terminal na raiz do repositório GoWrench. O exemplo dispensa banco de dados e credenciais.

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

## 2. Compile e execute

Execute no Bash ou PowerShell. O primeiro comando cria a imagem a partir do código local. O segundo monta o YAML em modo de leitura e expõe o serviço apenas na máquina local.

```bash
docker build -t gowrench:local .
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/hello.yaml -v "${PWD}/docs/examples/hello.yaml:/hello.yaml:ro" gowrench:local
```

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
