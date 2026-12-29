# Plano de resiliência
Go 1.26. Manter contexto independente da cadeia para recibos. Derivar contexto do cliente nas integrações. Proteger writers por chave estruturada. Encerrar recursos após drain com orçamento compartilhado. Estado local sincronizado do breaker com geração e relógio injetável para testes.
## Constitution Check
I–IV e VIII. Sem novo tipo de action ou dependência. YAML opcional validado antes de servir, guardas e Next preservados. V–VII. Testes com loopback, race e correlação por span. Mensagens estáveis nos erros de publicação. Revisão após desenho sem desvios.
