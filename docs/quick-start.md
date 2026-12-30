# Your first API

Use Docker with Linux containers. Save the YAML below as `hello.yaml` in an empty directory or [download it](https://wrenchapps.github.io/GoWrench/examples/hello.yaml). Open a terminal there.

## 1. Inspect the manifest

The repository includes `docs/examples/hello.yaml`. The endpoint selects the action by matching `actionId` to `id`.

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

## 2. Run the public image

In Bash or PowerShell, use the [Docker Hub image](https://hub.docker.com/r/wrenchapps/wrench/tags). The command uses the image for this guide. See [versions and release notes](releases.md).

```bash
docker pull wrenchapps/wrench:latest
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/hello.yaml -v "${PWD}/hello.yaml:/hello.yaml:ro" wrenchapps/wrench:latest
```

Run the other recipes from the repository root with this same public image.

## 3. Check the response

Keep the container running. Open [http://127.0.0.1:9090/hello](http://127.0.0.1:9090/hello) or run this in a second terminal (Windows PowerShell 5.1 → `curl.exe`).

```bash
curl -i http://127.0.0.1:9090/hello
```

Expect status **200**, `Content-Type: application/json` and this body.

```json
{"message":"Hello, GoWrench!"}
```

Press Ctrl+C in the first terminal to stop. Change `body` in the YAML and run the same `docker run` command again. The file is read at startup, so you can reuse the image.

[Chain two actions](flow.md) · [Troubleshooting](troubleshooting.md)
