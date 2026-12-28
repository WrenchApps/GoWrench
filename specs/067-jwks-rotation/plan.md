# GW-06 · Rotação de JWKS
Reutilizar keyfunc e jwt.Parse. Isolar o cache por URL, coordenar atualizações sob demanda sem goroutines permanentes, impor tempo máximo e limitar consultas por kid desconhecido. Testar leituras concorrentes, falhas, retirada e migração.
## Constitution Check
I–IV manter opções existentes e ordem das actions. V–VI isolar estado e credenciais. VII–VIII verificar contrato compartilhado e regressão Go. Após desenho, reutilizar expressões e configuração existentes. Sem alterações em regras de negócio.

## Decisões

O cache anterior mantinha a primeira URL indefinidamente. A biblioteca keyfunc permite atualizar em segundo plano, mas isso exigiria gerenciar o ciclo de vida dos workers e uma política separada para recusar chaves vencidas. Reutilizar keyfunc.Get sob demanda mantém a verificação de assinatura centralizada na biblioteca. Uma atualização por URL publica o conjunto completo. O cancelamento do cliente não deve bloquear a próxima tentativa de outro cliente.

A escolha dos tempos é local ao GoWrench. Para o cenário de troca com sobreposição, consultar a [orientação sobre rotação de chaves](https://learn.microsoft.com/en-us/entra/identity-platform/signing-key-rollover).
