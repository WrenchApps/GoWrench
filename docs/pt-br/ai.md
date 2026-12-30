# Configurar com IA

Copie o endereço abaixo e envie ao assistente junto com o que a API precisa fazer. O arquivo contém um exemplo completo e links diretos para os campos, as actions e as receitas validadas.

[https://wrenchapps.github.io/GoWrench/llms.txt](https://wrenchapps.github.io/GoWrench/llms.txt)

## Experimente com um pedido

```text
Leia https://wrenchapps.github.io/GoWrench/llms.txt e consulte o exemplo transform.yaml.
Quero um POST /orders que receba {"code":"A1","internal":true}
e devolva 200 com {"id":"A1","reference":"A1"}.
Gere o YAML completo para rodar localmente, sem banco de dados.
Inclua o comando Docker, um curl e a resposta esperada.
Diga quais arquivos consultou e o que conseguiu testar.
```

Compare a proposta com o [manifesto de transformação](maps.md) e execute a [receita de pedidos](recipes.md). Confira se `internal` desapareceu e se `id` e `reference` têm o mesmo valor.

## Para o seu projeto

- Informe a versão do GoWrench ou a tag da imagem, a rota, o método e um exemplo de entrada e saída. `service.version` identifica o seu serviço.
- Para ajustar uma API existente, envie apenas o trecho necessário do YAML, sem segredos nem dados reais. Peça para conservar os demais endpoints.
- Para [S3](storage.md), informe o provider, a operação e como formar a chave do objeto. Para [autenticação](security.md), indique se a credencial é de entrada ou de saída.
- Confira os nomes no [índice de campos](fields.md) e as restrições no [catálogo de actions](actions.md). Teste com dados fictícios antes de conectar ao ambiente real.

Se a IA não puder abrir links, anexe o `llms.txt` e os arquivos indicados para a tarefa. Os links apontam para a documentação publicada e podem diferir de uma instalação antiga.
