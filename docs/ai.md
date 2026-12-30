# Configure with AI

Send the URL below to your assistant along with the API behavior you need. The file includes a complete example and direct links to fields, actions and tested recipes.

[https://wrenchapps.github.io/GoWrench/llms.txt](https://wrenchapps.github.io/GoWrench/llms.txt)

## Try an order transformation

```text
Read https://wrenchapps.github.io/GoWrench/llms.txt and open the transform.yaml example.
Create POST /orders accepting {"code":"A1","internal":true}
and returning 200 with {"id":"A1","reference":"A1"}.
Provide a complete local YAML manifest without a database.
Include the Docker command, a curl request and the expected response.
List the files you consulted and what you actually tested.
```

Compare the proposal with the [transformation manifest](maps.md) and run the [orders recipe](recipes.md). Check that `internal` is gone and that `id` and `reference` have the same value.

## Adapt it to your project

- Specify the GoWrench version or image tag, route, method and sample input and output. `service.version` identifies your own service.
- For an existing API, share only relevant YAML with secrets and personal data removed. Ask to preserve the other endpoints.
- For [S3](storage.md), specify the provider, operation and object key format. For [authentication](security.md), distinguish incoming access from outbound credentials.
- Check names in the [field index](fields.md) and constraints in the [action catalog](actions.md). Test with dummy data before connecting real services.

If the assistant cannot open links, attach `llms.txt` and the files listed for the task. The links point to published documentation and may differ from an older installation.
