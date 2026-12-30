# Kubernetes gateway (#118)
Branch feature/helm-gateway, RC 1.2

## US1 P1
An operator installs two replicas and exposes one Service. GET /orders/42?expand=items reaches orders at /42?expand=items. POST /payments reaches payments at / with its body. Verify selected headers and status. Backends remain private.

## US2 P2
An operator changes the manifest, rolls pods under traffic and removes the release. Invalid configuration must not receive traffic. Verify readiness and in-flight responses. Support existing Secrets, optional Ingress and CPU scaling.

## Success
Both routes pass through a single address. No client redirect or cluster API credentials are required. Document provider prerequisites and state limits in both languages. Discovery and live reload are deferred.

## US3 P1 · Distribute the chart
A reviewer downloads a PR archive without registry credentials. RC image builds never publish charts. A maintainer can manually publish the chart for a successful image build at the selected RC commit. Only the approved promotion publishes the official chart. Pull the exact OCI version and verify the packaged bytes. Public download depends on package visibility.
US4 · O leitor passa da instalação pelo GHCR ao teste local sem instruções de publicação ou permissões administrativas nos dois idiomas.

## US5 · Orientação para guias futuros
Quem escreve um guia encontra em AGENTS.md critérios para ensinar uma pessoa a executar e conferir o exemplo. Manter a demonstração Helm e registrar sua revisão didática como pendência.
US6 · A pessoa instala pelo chart local, verifica /hello e escolhe entre configurar sua API ou simular dois serviços. Consegue identificar os recursos e encerrar o teste.
US7 · Ver os destinos de GET e POST antes de executar a simulação.
