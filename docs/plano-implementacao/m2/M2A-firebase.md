# M2A — Firebase, identidade e reserva

[Plano geral](../README.md) · [Marco M2](../02-publicacao-remota.md) · [Demonstração](../02-publicacao-remota.md#demonstracao)

**Estado** Em andamento · **Responsável atual** Augusto · **Inicial** Augusto

**Branch** `feat/firebase-hospedagem` · **Depende de** [M1B](../m1/M1B-diario.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | [L07 aprovada no emulador](../../testes/l07-firebase.md). Login, renovação e cofre aprovados em simulação. [Grupos, convites e jogadores aprovados no emulador](../../testes/m2a-bootstrap.md#jogadores). [Primeira reserva testada](../../testes/m2a-bootstrap.md#primeira-reserva). [Publicação inicial](../../testes/m2a-bootstrap.md#publicacao-inicial). [Reserva de hospedagem](../../testes/m2a-bootstrap.md#reserva-hospedagem) |
| Windows · Vitor | Não executado |

## Histórico de branches

- **Início** `feat/firebase`
- **Renovação** `feat/firebase-renovacao` integrada em `cd89235`
- **Cofre** `feat/firebase-cofre` integrado em `ef341be`
- **Login** `feat/firebase-login` integrado em `0c6ef1d`
- **Grupos** `feat/firebase-grupos` integrado em `64c2830`
- **Convites** `feat/firebase-convites` integrado em `4583ab9`
- **Jogadores** `feat/firebase-jogadores` integrado em `6348e03`
- **Primeira reserva** `feat/firebase-reserva` integrada em `053b9ef`
- **Publicação inicial** `feat/firebase-publicacao-inicial` integrada em `8c70f33`

## Escopo e tarefas

Autenticação com cofre, criação do grupo, emissão e aceite explícito de convite como OPERATOR, cadastro separado de jogadores por OWNER ou ADMIN e regras de reserva e publicação. Testar permissões e disputa no emulador com armazenamento simulado.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF01, RF03, RF25–RF28, RF56, RF60–RF68
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA05, CA21.2, CA26, CA28, CA57, CA59, CA64, CA65, CA65.1, CA65.2, CA66, CA67, CA68, CA69, CA69.1, CA70, CA71
- [Riscos](../../riscos-seguranca.md) — SEC02, SEC10, SEC11

- [x] Executar [L07 no emulador](../../testes/l07-firebase.md) antes de depender das regras. Criar `task test:firebase`, repetir a disputa de M1 e tentar publicar após invalidação da sessão.
- [x] Simular retomada e renovação sob demanda por projeto e UID com rotação no cofre (RF56, RF65 e RF66, parciais).
- [x] Implementar o adaptador nativo de cofre Firebase e testar a persistência após login com cofre simulado.
- [x] Implementar o adaptador de login Google com PKCE, retorno local e renovação REST do Firebase. O supervisor fornecerá a abertura do navegador e a configuração do cliente OAuth de computador.
- [ ] Validar login Google e cofre nos dois sistemas e integrar renovação periódica e isolamento por grupo.
- [x] Validar [bootstrap protegido e criação atômica](../../testes/m2a-bootstrap.md) com OWNER e estado inicial no emulador. Simular a retomada com SQLite após perda da confirmação.
- [x] Implementar emissão, recusa e aceite explícito como OPERATOR. Testar [convites no emulador](../../testes/m2a-bootstrap.md#convites) com e-mail divergente, expiração, concorrência e reutilização.
- [ ] Verificar o instante exato do vencimento e provedor diferente.
- [x] Implementar [cadastro separado de jogadores por UUID](../../testes/m2a-bootstrap.md#jogadores) e testar permissões no emulador.
- [x] Disputar a [primeira reserva](../../testes/m2a-bootstrap.md#primeira-reserva) no Firebase e reconciliar a confirmação perdida com o diário em simulação.
- [x] Testar a [publicação inicial](../../testes/m2a-bootstrap.md#publicacao-inicial) com armazenamento simulado, histórico e liberação atômica após verificação. Recusar escritas diretas inválidas.
- [x] [Reservar o primeiro mundo publicado](../../testes/m2a-bootstrap.md#reserva-hospedagem) com ETag, revisão base, elegibilidade simulada e bloqueio local compartilhado com a criação.
- [ ] Validar proteção contra exclusão de mundos e da publicação atual antes de ampliar o catálogo, conforme o ADR 013.
- [ ] Concluir a substituição do coordenador simulado para mundos existentes, revisões posteriores e demais transições. Testar geração interrompida, cancelamento e recuperação.

**Condição de conclusão** — Somente o vencedor autorizado publica. A confirmação perdida não duplica a publicação; o avanço por outra sessão segue o ADR 013. Acesso de outro grupo e elevação indevida de papel são recusados.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M2A · L07 | Base `d6d6a9e` + alterações locais | Fedora 45 · Codex | CA02, CA05, CA07, CA65–CA65.2 (parcial) | 100 disputas com um vencedor, 50 invalidações e 50 respostas ignoradas | Aprovado no emulador | [Evidências e limites](../../testes/l07-firebase.md). Integração com o diário, modelo completo e Windows pendentes |
| M2A · Renovação | Base `6e17277` + alterações locais | Fedora 45 · Codex | CA69 e CA69.1 (parciais) | 32 chamadas por rodada, expiração próxima e inesperada, reinício simulado, rotação com falha de gravação, isolamento e invalidação | Aprovado na simulação | [Testes](../../../internal/auth/manager_test.go), `go fmt ./...`, `task check` (vet e testes), `go test -race ./...` e `go build ./...`. Pendentes login, cofre real, renovação periódica, grupos, supervisor, interfaces e Windows |
| M2A · Cofre | Base `cd89235` + alterações locais | Fedora 45 · Codex | RF56, RF65, CA69 e CA69.1 parciais | Isolamento por projeto e UID, falhas de gravação e reautenticação após revogação | Aprovado na simulação | [Testes do cofre](../../../internal/adapters/keyring/firebase_test.go), `go fmt ./...`, `task check`, `go test -race ./...`, `go build ./...` e compilação cruzada de auth e keyring para Windows amd64. Pendentes login Google, cofres reais e execução no Windows |
| M2A · Login | Base `ef341be` + alterações locais | Fedora 45 · Codex | RF60, RF62, RF65, RF66 e CA69 parciais | Retorno local, estado inválido, repetição, cancelamento, identidade divergente, retomada e rotação | Aprovado na simulação | [Testes](../../../internal/adapters/firebase/auth_test.go), `go fmt ./...`, `task check`, `go test -race ./...`, `go build ./...` e compilação cruzada do adaptador para Windows amd64. Pendentes provedores e cofres reais, supervisor, bootstrap e execução no Windows |
| M2A · Grupos | Base `0c6ef1d` + alterações locais | Fedora 45 · Codex | RF25, RF62, RF63, CA65 parciais | Um vencedor entre duas criações, escritas indevidas recusadas e retomada simulada sem repetir o envio | Aprovado no emulador e em simulação local | [Roteiro](../../testes/m2a-bootstrap.md), `task test:bootstrap`, `go fmt ./...`, `task check`, `go test -race ./...` e `go build ./...`. Assistente, contas reais e Windows pendentes |
| M2A · Convites | Base `64c2830` + alterações locais | Fedora 45 · Codex | RF60, RF64, CA59, CA67, CA68 parciais | Um aceite vencedor, papéis e prazos protegidos, recuperação após resposta perdida | Aprovado nos cenários executados | [Limites do ensaio](../../testes/m2a-bootstrap.md#convites), `task test:bootstrap`, `task test:firebase` (L07 aprovado), `go fmt ./...`, `task check`, `go test -race ./...`, `go build ./...` e compilação cruzada dos pacotes alterados para Windows amd64. Execução no Windows pendente |
| M2A · Jogadores | Base `4583ab9` + alterações locais | Fedora 45 · Codex | RF61 e CA64 parciais | Cadastro e remoção separados dos papéis, OPERATOR bloqueado para escrita e versão antiga recusada | Aprovado no emulador e em simulação | [Roteiro e pendências](../../testes/m2a-bootstrap.md#jogadores), `task test:bootstrap`, `go fmt ./...`, `task check`, `go test -race -count=1 ./...`, `go build ./...` e compilação cruzada de group, firebase e sqlite para Windows amd64. Execução no Windows pendente |
| M2A · Primeira reserva | Base `6348e03` + alterações locais | Fedora 45 · Codex | RF03, CA65.1 e CA65.2 parciais | Um vencedor por disputa e retomada simulada após reabrir o SQLite | Aprovado nos cenários executados | [Roteiro e limites](../../testes/m2a-bootstrap.md#primeira-reserva), `task test:bootstrap`, `go fmt ./...`, `task check`, `go test -race -count=1 ./...`, `go build ./...` e compilação cruzada para Windows amd64. Execução no Windows pendente |
| M2A · Publicação inicial | Base `6347d32` + alterações locais | Fedora 45 · Codex | RF03, RF10, CA05, CA21.2 e CA65.2 parciais | Revisão e liberação atômicas, publicação antiga recusada e uma transferência após respostas perdidas | Aprovado no emulador e em simulação local | [Roteiro e limites](../../testes/m2a-bootstrap.md#publicacao-inicial), `task test:bootstrap`, `go fmt ./...`, `task check`, `go test -race -count=1 ./...`, `go build ./...` e compilação cruzada para Windows amd64. Drive, Java e execução no Windows pendentes |
| M2A · Reserva de hospedagem | Base `8c70f33` + alterações locais | Fedora 45 · Codex | RF05, RF25, RF27, CA21.2 e CA26 parciais | Um vencedor, histórico da primeira revisão preservado e retomada sem novo PUT | Aprovado nos cenários executados | [Roteiro e limitações](../../testes/m2a-bootstrap.md#reserva-hospedagem), `task test:bootstrap`, `go fmt ./...`, `task check`, `go test -race -count=1 ./...`, `go build ./...` e compilação cruzada para Windows amd64. Execução nativa no Windows pendente |
