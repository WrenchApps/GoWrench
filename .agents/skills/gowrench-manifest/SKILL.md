---
name: gowrench-manifest
description: Criar ou revisar YAML do GoWrench e evoluir settings Go, merge de arquivos, validações e referências entre IDs.
---

# Manifestos do GoWrench

Confira as tags `yaml` em `app/manifest` e compare com o exemplo mais próximo, como `configAppProxy.yaml` ou `configAppRateLimit.yaml`. Preserve a grafia de `actionId` e `flowActionId`. Rastreie cada ID do endpoint até a action e suas dependências.

## Ao alterar o esquema

1. Localize o struct dono da opção. Siga o padrão dos blocos opcionais por ponteiro. Diferencie ausência e valor zero quando afetar o comportamento.
2. Em `app/manifest/application_settings/application_settings.go`, confira `ParseToApplicationSetting` e `Merge`. O carregamento de vários arquivos percorre um mapa em `ParseMapToApplicationSetting`. Garanta que o campo chegue ao resultado combinado sem depender da ordem de iteração. Confira o valor lido, pois uma chave desconhecida pode passar sem erro.
3. Para regras locais, use `Valid() validation.ValidateResult` com `AddError`, `Append` ou `AppendValidable`. Identifique campo e ID no erro. Confira se a validação do pai alcança o bloco.
4. Para relações entre blocos, confira as regras em `application_settings` e o registro em `app/cross_validation/run_cross_settings_validation.go`. Para coleções com IDs, avalie duplicidade e resolução em `app/manifest_cross_funcs`. A montagem da cadeia ignora alguns erros de busca, então valide referências antes dessa etapa.

Distinga a carga em `app/cmd/main.go` da validação em `HealthCheckEndpoint` de `app/startup/initial_page.go` (GET /hc). A montagem da cadeia pode ocorrer antes dessa validação. Nos testes, defina `ApplicationSettingsStatic` antes de chamar `application.Valid()` e `cross_validation.Valid()`. Restaure o global com `t.Cleanup` e evite paralelismo nesses testes. Exercite um YAML antigo, um com a opção nova e um inválido. Para mudanças de merge, teste duas configurações nas duas ordens.

## Dependências da configuração

Para `keys`, `tls` e conexões DynamoDB, confira a coleção após `Merge`, a referência do consumidor e a regra registrada em `app/cross_validation/run_cross_settings_validation.go`. Compare `configAppSignature.yaml`, `configAppTls.yaml` ou `configAppDynamodb.yaml` conforme o caso. Siga a carga em `app/startup/keys`, `app/startup/tls_load` ou `app/startup/connections`. Teste ausência, ID desconhecido e erro de carga sem usar credenciais reais. Verifique quais erros chegam ao health check e isole o resultado global em cache nos testes.
