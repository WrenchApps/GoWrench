# Plano
Reproduzir substituição em tests/external com Docker. Fechar clientes substituídos apenas após sucesso, invalidando JetStream. Cobrir conclusão tardia em app/cmd com testing/synctest. Validar com suíte Go, race e serviços descartáveis.

## Constitution Check
Antes e após desenho, sem novo YAML ou goroutine de produção. Preservar ordem dos handlers, cancelamento e ciclo de vida da aplicação.
