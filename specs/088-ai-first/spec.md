# AI First · Configurar por intenção

## US1 · P1 · Compartilhar um link
Um consumidor deve conseguir passar um único URL à IA e descrever sua API. O arquivo precisa funcionar sem JavaScript, trazer um exemplo mínimo e indicar referências, receitas, limites e validação.

## US2 · P1 · Manter a orientação atualizada
Portal PT-BR e EN com prompt copiável. Verificar links locais e cobertura dos manifestos publicados no CI. Registrar a regra para futuras entregas.

## US3 · P1 · Homologar sem substituir latest
Executar CI e regressão nos pushes rc/* e manter imagens de homologação identificáveis por execução. Preservar as tags existentes na main.

## US4 · P1 · Testar e acompanhar versões
Usar a imagem pública sem compilar. Documentar RC e versão major.minor sem patch, histórico e notas bilíngues. Exceção solicitada para PR único na main.

Build final — rc/X.Y gera X.Y-rc.N e a tag autorizada vX.Y gera X.Y. Main mantém latest e número de build.
A validação do índice e o pipeline devem passar no Sonar sem suprimir alertas.
