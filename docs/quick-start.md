# Your first API

Build a local endpoint with a predictable response. You need Docker running with Linux containers and a terminal at the root of the GoWrench repository. No database or credentials are required.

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

## 2. Build and run

Run these commands in Bash or PowerShell. The first builds the image from the checked-out source. The second mounts the YAML read-only and exposes the service on the local machine.

```bash
docker build -t gowrench:local .
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/hello.yaml -v "${PWD}/docs/examples/hello.yaml:/hello.yaml:ro" gowrench:local
```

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
