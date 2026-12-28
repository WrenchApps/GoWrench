# GW-06 · Rotação de JWKS
## US1 (P1)
Como operador quero rotacionar chaves no emissor sem reiniciar o GoWrench.
## Aceite
Com api.authorization.type jwks, após troca de kid a nova chave deve retornar 200 e a antiga 401 sem reiniciar. Aceitar sobreposição apenas enquanto a chave consta no conjunto. Com jwksRefreshIntervalInSeconds: 1, reconsultar o emissor na primeira solicitação após um segundo. Falhas sem chaves válidas retornam 401. Preservar HMAC, rotas públicas e 403.
Sem alterar políticas de claims, algoritmos, papéis ou configuração de outros métodos.

## Configuração e contratos

```yaml
api:
  authorization:
    type: jwks
    jwksUrl: "https://issuer.example.invalid/keys"
    algorithm: RS256
    jwksRefreshIntervalInSeconds: 300
```

- Omissão ou zero usa 300 s. Rejeitar valor negativo e intervalo positivo em HMAC na inicialização.
- Um processo compartilha uma consulta por URL entre requisições simultâneas. Não consultar outras URLs a partir dos dados do token.
- O primeiro token com kid desconhecido pode antecipar a atualização. Após uma antecipação ou falha, limitar novas tentativas por até 10 s ou pelo intervalo configurado se menor.
- Carregamento inicial e renovação têm prazo de 5 s. Com falha de rede, chaves válidas em cache podem ser usadas até a expiração. Depois, responder 401 até recuperar o emissor.
- A retirada entra em vigor quando o conjunto atualizado é carregado. Substituição com o mesmo kid depende da expiração.
