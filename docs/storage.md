# Object storage

The [local example](examples/storage.yaml) writes to a private volume. Run from the repository root.

```bash
docker pull wrenchapps/wrench:latest
docker run --rm -p 127.0.0.1:9090:9090 -e STORAGE_ROOT=/home/nonroot/objects -e PATH_FILE_CONFIG=/storage.yaml -v "${PWD}/docs/examples/storage.yaml:/storage.yaml:ro" -v wrench-documents:/home/nonroot wrenchapps/wrench:latest
```

In a second terminal, run the commands below. Use `curl.exe` on Windows PowerShell 5.1. The download returns `example` and the list includes `documents/demo`.

```bash
curl -H "X-File-Id: demo" -H "Content-Type: text/plain" --data-binary "example" http://127.0.0.1:9090/upload
curl -H "X-File-Id: demo" http://127.0.0.1:9090/download
curl http://127.0.0.1:9090/documents
```

This unauthenticated example is for local use. Before exposing routes, authorize each operation and scope keys by verified identity. Client headers alone cannot isolate tenants. Validate untrusted content and enforce request size limits at ingress.

## Local manifest · storage.yaml

```yaml
service:
  name: documents
  version: "1.0.0"
connections:
  storage:
    - id: documents
      provider: local
      local:
        root: "{{STORAGE_ROOT}}"
api:
  endpoints:
    - {route: /upload, method: post, actionId: uploadDocument}
    - {route: /download, method: get, actionId: downloadDocument}
    - {route: /documents, method: get, actionId: listDocuments}
actions:
  - id: uploadDocument
    type: objectStorage
    objectStorage:
      connectionId: documents
      operation: put
      key: "documents/{{wrenchContext.request.headers.X-File-Id}}"
      maxBytes: 8388608
  - id: downloadDocument
    type: objectStorage
    objectStorage:
      connectionId: documents
      operation: get
      key: "documents/{{wrenchContext.request.headers.X-File-Id}}"
  - id: listDocuments
    type: objectStorage
    objectStorage:
      connectionId: documents
      operation: list
      prefix: documents/
      after: "{{wrenchContext.request.headers.X-After}}"
      limit: 20
```

## S3 · AWS, MinIO, Cloudflare R2

The `docs/examples/storage-s3.yaml` sample targets disposable MinIO on the same host as the process with an existing `storage-contract` bucket. For separate containers use the Docker network service address. Supply SDK credentials via the environment.

```yaml
service: {name: documents, version: "1"}
connections:
  storage:
    - id: documents
      provider: s3
      s3:
        bucket: storage-contract
        region: us-east-1
        endpoint: http://127.0.0.1:9000
        pathStyle: true
api:
  endpoints:
    - {route: /upload, method: post, actionId: uploadDocumentS3}
    - {route: /download, method: get, actionId: downloadDocumentS3}
actions:
  - id: uploadDocumentS3
    type: objectStorage
    objectStorage:
      connectionId: documents
      provider: s3
      operation: put
      key: "documents/{{wrenchContext.request.headers.X-File-Id}}"
      maxBytes: 8388608
  - id: downloadDocumentS3
    type: objectStorage
    objectStorage:
      connectionId: documents
      provider: s3
      operation: get
      key: "documents/{{wrenchContext.request.headers.X-File-Id}}"
```

Repeat the upload and download commands above. Setting `provider: s3` on the action requires a matching connection. To switch providers without editing actions, use the unrestricted local example.

## Switch providers

Keep the actions unchanged and replace only `connections`. Set the variables in the GoWrench process and restart. Existing files are not migrated.

```yaml
connections:
  storage:
    - id: documents
      provider: s3
      s3:
        bucket: "{{STORAGE_BUCKET}}"
        region: "{{STORAGE_REGION}}"
        endpoint: "{{STORAGE_ENDPOINT}}"
        pathStyle: true
    - id: temporary
      provider: memory
```

Create the bucket first. For MinIO use a reachable endpoint and `pathStyle: true`. For AWS S3 omit `endpoint` and `pathStyle`. For R2 supply the account S3 endpoint and region `auto`. The default AWS credential chain supports workload identities or `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`. Startup validation does not verify network access or permissions.

Each ID must be unique. Memory loses data on restart. Local requires `local.root` pointing to a private dedicated directory per instance. Internal files use derived names and contain metadata. Local listing scans the directory.

## objectStorage action

Set `type: objectStorage`, `objectStorage.connectionId` and `operation`. Choose any action ID. Set `provider: s3` inside `objectStorage` to require S3. Pointing it at Local fails before serving. Omit this constraint for portability. Foreign provider blocks and unknown options inside `objectStorage` are rejected.

| Operation | Input | HTTP 200 result |
|---|---|---|
| put | key and binary body | JSON key, replaces existing object |
| get | key | Attachment with bytes and Content-Type |
| stat | key | key, size in bytes and contentType |
| exists | key | JSON exists flag |
| delete | key | JSON key, even if missing |
| list | optional prefix, after and limit | ordered keys and next when more are available |

Use a literal key or one expression at the end. Keys are up to 1024 UTF-8 bytes. Avoid absolute paths, empty segments, `.`, `..`, backslashes and colons. Pass `next` as the exclusive `after` value (the example uses `X-After`). The default page size is 100, maximum 1000.

`maxBytes` defaults to 32 MiB for put and get actions. Direct uploads using literal or header keys without body, triggers, authorization, rate limiting or idempotency stream the request. Direct downloads without postprocessing, preservation or idempotency stream the response. Composed flows may buffer the entire request before enforcing the limit. Use `body.preserveCurrentBody` and `body.use` to compose steps.

Invalid input returns 400, access denied 403, missing object 404, oversized object 413, unavailable storage 503 and cancellation 504 when a response is still possible.

## Go

Inject `wrench/storage.Storage` into the consumer. Close the reader from `Get`. Use `errors.Is` with package errors. At the Go API level `MaxBytes: 0` means unlimited.

```go
func save(ctx context.Context, store storage.Storage, src io.Reader) error {
    return store.Put(ctx, "documents/demo", src, storage.PutOptions{
        ContentType: "text/plain", MaxBytes: 8 << 20,
    })
}
```
