# M1A — Reserva exclusiva

[Plano geral](../README.md) · [Marco M1](../01-troca-simulada.md) · [Demonstração](../01-troca-simulada.md#demonstracao)

**Estado** Integrada · **Responsável atual** Augusto · **Inicial** Augusto

**Branch** `feat/reserva` · **Depende de** [Preparação](../00-preparacao.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | [Aprovado na simulação](../../testes/m1-troca-simulada.md) |
| Windows · Vitor | Testes locais aprovados. Roteiro completo pendente |

Integração na `main` em `effa8d7`. Ver [validação conjunta no Windows](../01-troca-simulada.md#validacao-conjunta).

## Escopo e tarefas

Máquina de estados, exclusividade e coordenador simulado. Define o contrato de reserva e publicação usado por M1B.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF03, RF05, RF13, RF19, RF25, RF56.1
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA02, CA07, CA13
- [Riscos](../../riscos-seguranca.md) — SEC02, SEC11

- [ ] Concluir a revisão dos contratos de preparação pela dupla.
- [x] Inicializar o módulo na raiz, arquivos ignorados e Taskfile com setup, fmt, lint, test e check. Exercitar TOML com seções e comentários em pasta temporária.
- [x] Modelar as transições de sessão e as recusas por conflito, geração antiga e revisão divergente. Criar os contratos de reserva e publicação com resultados verificáveis.
- [x] Implementar coordenador compartilhado, hosts com identidades independentes e Minecraft simulado. Registrar quantas vezes cada host inicia a partida.
- [x] Sincronizar duas tentativas por barreira em 100 rodadas. Testar criação concorrente, repetição de init e publicação por sessão invalidada.

**Condição de conclusão** — Cada rodada tem um único vencedor e uma única inicialização. O perdedor não altera a reserva nem substitui a revisão.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M1A | Base `876864f` + alterações locais | Fedora 45 · Codex | CA02, CA07, CA13 | Um vencedor por rodada, publicação antiga recusada e init preservado | Aprovado em memória | [Roteiro](../../testes/m1-troca-simulada.md). Integrada em `effa8d7`. Windows pendente |
