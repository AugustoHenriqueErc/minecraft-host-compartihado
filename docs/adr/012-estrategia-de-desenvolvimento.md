# ADR 012 — Entregas sequenciais e validação cruzada

**Decisão aprovada para o MVP** · D28.1 · D28.3 · D28.6 · D29 · D29.1 · L05

## Contexto

A dupla trabalha em sistemas diferentes. A primeira prova precisa demonstrar que uma perda de resposta não duplica a publicação nem permite uma segunda hospedagem.

## Decisão

Começar pela troca simulada em M1, integrar serviços em M2, executar uma partida em M3, trocar entre PCs em M4 e validar a distribuição em M5. Definir contratos, esquemas e procedimentos no início da etapa correspondente. Usar Go `testing`, adaptadores simulados próprios e relógio controlável. A [estratégia de testes](../testes/README.md) combina testes junto ao código com integrações entre hosts simulados. O Taskfile separa as verificações locais das integrações externas e dos testes de ponta a ponta sob demanda. Acompanhar a cobertura dos comportamentos críticos sem impor percentual global mínimo.

Desenvolver uma funcionalidade de cada vez em branch temporária. Os responsáveis são predefinidos e podem trocar. Quem conclui integra localmente com `--no-ff`, testa e envia a `origin/main` sem forçar. Se a base mudar, incorporar e testar novamente. Augusto valida no Fedora e Vitor no Windows. Quem recebe a entrega pode corrigir incompatibilidades em commit separado.

## Alternativas e motivos

Desenvolvimento paralelo e alternância obrigatória aumentariam a coordenação necessária entre duas pessoas. A ordem sequencial reduz conflitos, mas pode adiar o teste no segundo sistema. O MVP dispensa pull requests e GitHub Actions.

## Consequências

Registrar o commit e o resultado por ambiente. Um merge não comprova compatibilidade nas duas plataformas. Resolver falhas bloqueantes antes de iniciar trabalho dependente. A simulação precisa ser complementada pelos ensaios de integração.

## Verificação

Conferir os resultados por ID na matriz L05.4. Exercitar troca nos dois sentidos, disputa de reserva e interrupção de envio (CA01, CA02, CA04, CA21).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · Seção 8 · [Entregas e critérios por marco](../entregas-mvp.md) · [Pendências e ensaios](../decisoes-pendentes.md) · [Índice](README.md)
