# Plano de implementação do Minehost

Comece pela [preparação](00-preparacao.md). Abra uma entrega para consultar o responsável atual, a branch, as tarefas e os resultados por sistema. A página do marco reúne os pré-requisitos e a demonstração conjunta.

## Sequência e acompanhamento

Siga a ordem da [matriz L05](../entregas-mvp.md#fluxo-dupla), com uma funcionalidade em desenvolvimento por vez. O primeiro teste com servidor real ocorre em M3. A primeira troca completa entre Fedora e Windows ocorre em M4.

| Entrega | Responsável inicial | Depende de | Marco |
|---|---|---|---|
| [M1A · Reserva exclusiva](m1/M1A-reserva.md) | Augusto | [Preparação](00-preparacao.md) | [M1](01-troca-simulada.md) |
| [M1B · Diário e retomada](m1/M1B-diario.md) | Vitor | [M1A](m1/M1A-reserva.md) | [M1](01-troca-simulada.md) |
| [M2A · Firebase, identidade e reserva](m2/M2A-firebase.md) | Augusto | [M1B](m1/M1B-diario.md) | [M2](02-publicacao-remota.md) |
| [M2B · Objetos, elegibilidade e publicação](m2/M2B-drive.md) | Vitor | [M2A](m2/M2A-firebase.md) | [M2](02-publicacao-remota.md) |
| [M3A · Supervisor, cliente e CLI](m3/M3A-supervisor.md) | Augusto | [M2B](m2/M2B-drive.md) | [M3](03-partida-real.md) |
| [M3B · JVM Worker e servidor real](m3/M3B-jvm-worker.md) | Vitor | [M3A](m3/M3A-supervisor.md) | [M3](03-partida-real.md) |
| [M4A · Troca e recuperação pela CLI](m4/M4A-troca-host.md) | Augusto | [M3B](m3/M3B-jvm-worker.md) | [M4](04-troca-entre-pcs.md) |
| [M4B · GUI de partida](m4/M4B-gui-partida.md) | Vitor | [M4A](m4/M4A-troca-host.md) | [M4](04-troca-entre-pcs.md) |
| [M5A · Administração e assistente](m5/M5A-administracao.md) | Augusto | [M4B](m4/M4B-gui-partida.md) | [M5](05-distribuicao.md) |
| [M5B · Mundos, cotas e retenção](m5/M5B-mundos-armazenamento.md) | Vitor | [M5A](m5/M5A-administracao.md) | [M5](05-distribuicao.md) |
| [M5C · Paridade e validação integrada](m5/M5C-paridade.md) | Vitor | [M5B](m5/M5B-mundos-armazenamento.md) | [M5](05-distribuicao.md) |
| [M5D · Instalação, atualização e distribuição](m5/M5D-distribuicao.md) | Augusto | [M5C](m5/M5C-paridade.md) | [M5](05-distribuicao.md) |

## Onde registrar o trabalho

- **Arquivo da entrega** — Atualize o estado, a branch, as tarefas e a validação por plataforma. Acrescente uma linha por execução e sistema com o commit testado, os IDs, as evidências e as pendências.
- **Passagem de trabalho** — Altere o responsável atual no arquivo da entrega. Preserve a atribuição inicial, a branch recebida e o histórico. Indique o próximo passo.
- **Índice e páginas de marco** — Atualize apenas quando mudar a estrutura, uma dependência ou uma orientação comum. Mantenha os resultados de cada entrega no respectivo arquivo.

## Como executar uma entrega

1. Ler a entrega, o marco, os [requisitos](../especificacao-minecraft-host-compartilhado.md), os [ADRs](../adr/README.md) e a [matriz L05](../entregas-mvp.md). A matriz atribui os 127 critérios. Cada página indica os IDs pelos quais a entrega responde, inclusive testes que terminam mais tarde.
2. Seguir o [fluxo de branches](../entregas-mvp.md#fluxo-dupla). Usar os estados Não iniciada, Em andamento, Bloqueada e Integrada. Antes de começar, corrigir impedimentos herdados e registrar o responsável atual no arquivo da entrega.
3. Executar os [ensaios previstos](../decisoes-pendentes.md#ensaios-a-prever-no-plano) antes de depender da solução. Para cada prova, registrar hipótese, ambiente, procedimento, critério, resultado e evidência. Se falhar, revisar a decisão afetada antes da integração dependente.
4. Marcar as tarefas realizadas, executar as [verificações disponíveis](../testes/README.md#tarefas) e registrar o commit, os IDs testados e as pendências no arquivo da entrega. Usar Aprovado, Falhou ou Não executado por sistema. Se houver resultados mistos, discriminar por critério no registro.
5. Quem conclui integra localmente com merge sem fast-forward, testa e publica na main. Quem recebe valida as pendências no próprio sistema e pode corrigir incompatibilidades em commit separado. A validação cruzada pode ficar pendente enquanto o mesmo autor avança em tarefas independentes.

## Quando fechar um marco

Demonstrar o resultado descrito na página do marco e registrar evidências sem segredos. Se faltar uma integração posterior, manter o critério parcial identificado até o reteste. As provas de M1 não substituem L07 e L08. O protótipo Wails não encerra a paridade da GUI. Reservar os cenários entre PCs para a dupla.

Para concluir M5, revisar todos os critérios, incluindo os subitens, e vincular cada resultado a um teste ou roteiro. Demonstrar exclusividade, troca nos dois sentidos e retomada de envio interrompido nos pacotes do mesmo commit. Não recomendar o mundo principal com validações críticas pendentes. Publicar manualmente somente após a decisão de lançamento.
