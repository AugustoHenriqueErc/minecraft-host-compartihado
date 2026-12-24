# Plano de implementação do Minehost

**M2A é a entrega ativa.** A base local da M2B já está na `main`. M1A integrada em `effa8d7` e M1B em `d6d6a9e`. [L07 executada no Fedora](../testes/l07-firebase.md). Ver [preparação](00-preparacao.md). O primeiro teste com servidor real ocorre em M3. A primeira troca completa entre Fedora e Windows ocorre em M4.

## Sequência e acompanhamento

Seguir de cima para baixo, com uma entrega em desenvolvimento por vez. A coluna atual começa com a atribuição prevista. Atualizar antes de assumir ou transferir uma entrega. Manter a branch recebida com os commits existentes. Registrar separadamente a integração e a validação em cada sistema.

| Entrega | Inicial | Atual | Branch | Estado | Fedora · Augusto | Windows · Vitor |
|---|---|---|---|---|---|---|
| [M1A · Reserva exclusiva](01-troca-simulada.md#m1a) | Augusto | Augusto | `feat/reserva` | Integrada | [Aprovado na simulação](../testes/m1-troca-simulada.md) | Testes locais aprovados. Roteiro completo pendente |
| [M1B · Diário e retomada](01-troca-simulada.md#m1b) | Vitor | Augusto | `feat/diario` | Integrada | [Simulação aprovada](../testes/m1-troca-simulada.md#m1b) | Testes locais aprovados. Roteiro completo pendente |
| [M2A · Firebase, identidade e reserva](02-publicacao-remota.md#m2a) | Augusto | Augusto | `feat/firebase-reserva` | Em andamento | [L07 aprovada no emulador](../testes/l07-firebase.md). Login, renovação e cofre aprovados em simulação. [Grupos, convites e jogadores aprovados no emulador](../testes/m2a-bootstrap.md#jogadores). [Primeira reserva testada](../testes/m2a-bootstrap.md#primeira-reserva) | Não executado |
| [M2B · Objetos, elegibilidade e publicação](02-publicacao-remota.md#m2b) | Vitor | Augusto | `feat/drive` | Em andamento | Testes locais aprovados. [Capacidade, reservas, extração, reenvio, rclone privado e configuração criptografada](../testes/m2-publicacao-remota.md) testados em Linux. Drive e L08 pendentes | Testes locais e rclone oficial aprovados em `63b470e`. Cofre pendente |
| [M3A · Supervisor, cliente e CLI](03-partida-real.md#m3a) | Augusto | Augusto | `feat/supervisor` | Não iniciada | Não executado | Não executado |
| [M3B · JVM Worker e servidor real](03-partida-real.md#m3b) | Vitor | Vitor | `feat/jvm-worker` | Não iniciada | Não executado | Não executado |
| [M4A · Troca e recuperação pela CLI](04-troca-entre-pcs.md#m4a) | Augusto | Augusto | `feat/troca-host` | Não iniciada | Não executado | Não executado |
| [M4B · GUI de partida](04-troca-entre-pcs.md#m4b) | Vitor | Vitor | `feat/gui-partida` | Não iniciada | Não executado | Não executado |
| [M5A · Administração e assistente](05-distribuicao.md#m5a) | Augusto | Augusto | `feat/administracao` | Não iniciada | Não executado | Não executado |
| [M5B · Mundos, cotas e retenção](05-distribuicao.md#m5b) | Vitor | Vitor | `feat/mundos-armazenamento` | Não iniciada | Não executado | Não executado |
| [M5C · Paridade e validação integrada](05-distribuicao.md#m5c) | Vitor | Vitor | `feat/paridade` | Não iniciada | Não executado | Não executado |
| [M5D · Instalação, atualização e distribuição](05-distribuicao.md#m5d) | Augusto | Augusto | `feat/distribuicao` | Não iniciada | Não executado | Não executado |

## Como executar uma entrega

1. Ler o marco, os [requisitos](../especificacao-minecraft-host-compartilhado.md), os [ADRs](../adr/README.md) e a [matriz L05](../entregas-mvp.md). A matriz atribui os 127 critérios. Cada página indica os IDs pelos quais a entrega responde, inclusive testes que terminam mais tarde.
2. Seguir o [fluxo de branches](../entregas-mvp.md#fluxo-dupla). Usar os estados Não iniciada, Em andamento, Bloqueada e Integrada. Antes de começar, corrigir impedimentos herdados e registrar quem está com a entrega.
3. Executar os [ensaios previstos](../decisoes-pendentes.md#ensaios-a-prever-no-plano) antes de depender da solução. Para cada prova, registrar hipótese, ambiente, procedimento, critério, resultado e evidência. Se falhar, revisar a decisão afetada antes da integração dependente.
4. Marcar as tarefas realizadas, executar as [verificações disponíveis](../testes/README.md#tarefas) e registrar o commit, os IDs testados e as pendências na página do marco. Usar Aprovado, Falhou ou Não executado por sistema. Se houver resultados mistos, discriminar por critério no registro.
5. Quem conclui integra localmente com merge sem fast-forward, testa e publica na main. Quem recebe valida as pendências no próprio sistema e pode corrigir incompatibilidades em commit separado. A validação cruzada pode ficar pendente enquanto o mesmo autor avança em tarefas independentes.

## Quando fechar um marco

Demonstrar o resultado descrito ao fim de cada página e registrar evidências sem segredos. Se faltar uma integração posterior, manter o critério parcial identificado até o reteste. As provas de M1 não substituem L07 e L08. O protótipo Wails não encerra a paridade da GUI. Reservar os cenários entre PCs para a dupla.

Para concluir M5, revisar todos os critérios, incluindo os subitens, e vincular cada resultado a um teste ou roteiro. Demonstrar exclusividade, troca nos dois sentidos e retomada de envio interrompido nos pacotes do mesmo commit. Não recomendar o mundo principal com validações críticas pendentes. Publicar manualmente somente após a decisão de lançamento.
