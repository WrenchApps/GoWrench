# Plano — Cache entre versões

Compartilhar Redis entre binários de duas revisões e comparar respostas e chamadas nos dois sentidos. Usar binários Linux em Docker Compose, Redis descartável e um destino HTTP local. Executar cluster.ps1 no job core com histórico Git disponível.

## Constitution Check

Manter YAML, validação e contratos existentes (I–IV). Isolar processos e dados, limitar esperas, medir efeitos e reutilizar a suíte sem dependências novas (V–VIII).
No script de cluster, desativar metadados VCS apenas nos builds de teste e guardar executáveis em volume Docker descartável. Reproduzir o erro com donos distintos no Linux e verificar a limpeza.
