# GoWrench

GoWrench turns a YAML file into an HTTP API. Define which requests to accept, then choose what happens next. You can return a fixed response, call another service or publish a message to Kafka, NATS or SNS.

## Start here

1. [Your first API](quick-start.md) — serve JSON on `GET /hello` with Docker.
2. [Chain two actions](flow.md) — see how one action passes its result to the next.
3. [YAML and environment](reference.md) — look up routes, mock responses and startup options.

## How a request becomes a response

An **endpoint** matches a method and route. Its **action** performs one operation. A **flow** runs several actions in order. The current body, status and headers travel through the chain until GoWrench writes the HTTP response.

When enabled, authorization, rate limiting and idempotency run before the actions. A rejected request or cached response can skip the work.

[Troubleshooting](troubleshooting.md) · [GitHub](https://github.com/WrenchApps/GoWrench) · [Apache 2.0](https://github.com/WrenchApps/GoWrench/blob/main/LICENSE)
