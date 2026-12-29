# From configuration to response

At startup GoWrench reads the selected files, interpolates environment variables and merges sections. It prepares connections, keys and certificates and builds a handler chain per endpoint. Restart after editing YAML.

## Inside a request

Stage | What happens
---|---
1 · HTTP | Method and route select the chain. The initial body comes from the client.
2 · Access | Authorization, rate limiting and idempotency run in that order when enabled. A cached response can skip the operation.
3 · Flow | For each action an optional map transforms the input, the action runs and another map can transform its output.
4 · HTTP | The final handler sends the accumulated status, headers and body. Streaming has separate restrictions.

## Where does state live?

Each request has its own `WrenchContext` (request, endpoint and flags) and `BodyContext` (current body, preserved results, status and headers). Preserved results are scoped to one request. To replay a response by key, see [Redis](connections.md).

Follow the [flow example](flow.md). Reverse the two actions and observe how the final response changes.
