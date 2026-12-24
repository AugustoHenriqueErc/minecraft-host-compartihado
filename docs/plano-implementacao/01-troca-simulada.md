# M1 — Troca simulada

[Plano geral](README.md) · [Anterior — Preparação](00-preparacao.md) · [Próximo — Publicação remota](02-publicacao-remota.md)

Usar a [preparação](00-preparacao.md) e os [cenários controlados](../testes/README.md). A disputa pode ser testada em memória em M1A. O marco só fecha com a reabertura dos dois bancos independentes em M1B.

<a id="m1a"></a>

## M1A — Reserva exclusiva

**Responsável inicial** Augusto · **Branch** `feat/reserva` · **Depende de** [Preparação](00-preparacao.md)

Máquina de estados, exclusividade e coordenador simulado. Define o contrato de reserva e publicação usado por M1B.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF03, RF05, RF13, RF19, RF25, RF56.1
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA02, CA07, CA13
- [Riscos](../riscos-seguranca.md) — SEC02, SEC11

- [ ] Concluir a revisão dos contratos de preparação pela dupla.
- [x] Inicializar o módulo na raiz, arquivos ignorados e Taskfile com setup, fmt, lint, test e check. Exercitar TOML com seções e comentários em pasta temporária.
- [x] Modelar as transições de sessão e as recusas por conflito, geração antiga e revisão divergente. Criar os contratos de reserva e publicação com resultados verificáveis.
- [x] Implementar coordenador compartilhado, hosts com identidades independentes e Minecraft simulado. Registrar quantas vezes cada host inicia a partida.
- [x] Sincronizar duas tentativas por barreira em 100 rodadas. Testar criação concorrente, repetição de init e publicação por sessão invalidada.

**Condição de conclusão** — Cada rodada tem um único vencedor e uma única inicialização. O perdedor não altera a reserva nem substitui a revisão.

<a id="m1b"></a>

## M1B — Diário e retomada

**Responsável inicial** Vitor · **Atual** Augusto · **Branch** `feat/diario` · **Depende de** M1A

Diário, arquivos temporários e retomada. Define os registros de intenção e resultado. Integrar com M1A nas duas falhas de M1.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF11, RF18, RF19, RF20, RF23, RF24, RF49
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA14, CA21, CA21.1, CA21.3, CA22, CA22.1, CA27, CA48, CA48.1, CA48.2, CA48.3, CA48.4
- [Riscos](../riscos-seguranca.md) — SEC08, SEC10

- [x] Detalhar L11 com esquema, migrações, diretórios por sistema, precedência das preferências e reabertura. Criar um SQLite real por instalação em diretórios temporários.
- [x] Persistir intenção antes do efeito, associação entre solicitação e operação, tentativas e evidências de conclusão. Rejeitar reutilização do ID com parâmetros divergentes.
- [x] Simular objetos e falhas antes do envio e após o efeito remoto. Reabrir A com o mesmo banco, mantendo o coordenador e o host B intactos.
- [x] Usar relógio controlável para esperar 5, 15 e 45 segundos. Reiniciar durante a espera, esgotar as tentativas e exigir retomada explícita. Cobrir cache parcial e autenticação indisponível.
- [x] Adicionar tarefas test:unit, test:integration, test:race e coverage conforme a estratégia. Registrar os cenários reproduzíveis em docs/testes/m1-troca-simulada.md.

**Condição de conclusão** — Envio incompleto mantém B bloqueado. Se A perdeu a confirmação e B já reservou, reabrir A conclui apenas seu diário. Nenhum efeito se repete.

## Demonstração do marco

Dois hosts simulados usam SQLite separado, arquivos temporários e adaptadores simulados para coordenador, armazenamento e Minecraft. Demonstrar a disputa e as duas falhas descritas abaixo.

## Registro de execução

Adicionar uma linha por execução e sistema. Atualizar o [acompanhamento geral](README.md) e vincular o roteiro correspondente.

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M1A | Base `876864f` + alterações locais | Fedora 45 · Codex | CA02, CA07, CA13 | Um vencedor por rodada, publicação antiga recusada e init preservado | Aprovado em memória | [Roteiro](../testes/m1-troca-simulada.md). Integrada em `effa8d7`. Windows pendente |
| M1B | Base `effa8d7` + alterações locais | Fedora 45 · Codex | CA14, CA21, CA22, CA27, CA48 e subitens aplicáveis | B bloqueado antes da publicação. A reconciliou após avanço de B | Aprovado na simulação | [Evidências e limites](../testes/m1-troca-simulada.md#m1b). Windows, VM e integrações reais pendentes |
| M1A e M1B | `4583ab9` | Windows · dupla, versões a registrar | CA02, CA07, CA13, CA14, CA21, CA22, CA27, CA48 e subitens cobertos pelos testes | `go test ./...` aprovado em `session`, `config`, `sqlite` e `tests/integration` | Aprovado nos testes locais | Pendentes versões do ambiente, build sem cgo, detector de corridas e reinício de VM |
