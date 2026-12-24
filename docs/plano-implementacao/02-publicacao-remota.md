# M2 — Publicação remota

[Plano geral](README.md) · [Anterior — Troca simulada](01-troca-simulada.md) · [Próximo — Primeira partida real](03-partida-real.md)

Antes de M2A, Vitor define a referência do objeto verificado com tamanho e hash. A dupla valida exemplos de resposta incerta. Usar dados fictícios no emulador e contas autorizadas apenas na validação externa. L07 precede a integração das regras e L08 precede a dependência da publicação real.

<a id="m2a"></a>

## M2A — Firebase, identidade e reserva

**Responsável inicial** Augusto · **Branch** `feat/firebase` · **Renovação** `feat/firebase-renovacao` integrada em `cd89235` · **Cofre** `feat/firebase-cofre` integrado em `ef341be` · **Login** `feat/firebase-login` integrado em `0c6ef1d` · **Grupos** `feat/firebase-grupos` integrado em `64c2830` · **Convites** `feat/firebase-convites` integrado em `4583ab9` · **Jogadores** `feat/firebase-jogadores` integrado em `6348e03` · **Atual** `feat/firebase-reserva` · **Depende de** M1B

Autenticação com cofre, criação do grupo, emissão e aceite explícito de convite como OPERATOR, cadastro separado de jogadores por OWNER ou ADMIN e regras de reserva e publicação. Testar permissões e disputa no emulador com armazenamento simulado.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF01, RF03, RF25–RF28, RF56, RF60–RF68
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA05, CA21.2, CA26, CA28, CA57, CA59, CA64, CA65, CA65.1, CA65.2, CA66, CA67, CA68, CA69, CA69.1, CA70, CA71
- [Riscos](../riscos-seguranca.md) — SEC02, SEC10, SEC11

- [x] Executar [L07 no emulador](../testes/l07-firebase.md) antes de depender das regras. Criar `task test:firebase`, repetir a disputa de M1 e tentar publicar após invalidação da sessão.
- [x] Simular retomada e renovação sob demanda por projeto e UID com rotação no cofre (RF56, RF65 e RF66, parciais).
- [x] Implementar o adaptador nativo de cofre Firebase e testar a persistência após login com cofre simulado.
- [x] Implementar o adaptador de login Google com PKCE, retorno local e renovação REST do Firebase. O supervisor fornecerá a abertura do navegador e a configuração do cliente OAuth de computador.
- [ ] Validar login Google e cofre nos dois sistemas e integrar renovação periódica e isolamento por grupo.
- [x] Validar [bootstrap protegido e criação atômica](../testes/m2a-bootstrap.md) com OWNER e estado inicial no emulador. Simular a retomada com SQLite após perda da confirmação.
- [x] Implementar emissão, recusa e aceite explícito como OPERATOR. Testar [convites no emulador](../testes/m2a-bootstrap.md#convites) com e-mail divergente, expiração, concorrência e reutilização.
- [ ] Verificar o instante exato do vencimento e provedor diferente.
- [x] Implementar [cadastro separado de jogadores por UUID](../testes/m2a-bootstrap.md#jogadores) e testar permissões no emulador.
- [x] Disputar a [primeira reserva](../testes/m2a-bootstrap.md#primeira-reserva) no Firebase e reconciliar a confirmação perdida com o diário em simulação.
- [ ] Concluir a substituição do coordenador simulado. Testar criação do primeiro mundo, reserva, histórico e atualização condicional da revisão com armazenamento simulado. Exercitar escritas diretas proibidas.

**Condição de conclusão** — Somente o vencedor autorizado publica. A confirmação perdida não duplica o histórico. Acesso de outro grupo e elevação indevida de papel são recusados.

<a id="m2b"></a>

## M2B — Objetos, elegibilidade e publicação

**Responsável inicial** Vitor · **Atual** Augusto · **Branch** `feat/drive` · **Depende de** M2A

Download e verificação do rclone privado, integração com o cofre de M2A, acesso à pasta, cotas, espaço, integridade e retomada. Integrar com M2A e publicar a referência somente após verificar o objeto. Proteger a última cópia válida.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF06, RF10–RF12, RF20, RF23, RF29–RF31, RF56–RF58, RF73–RF74
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA03, CA04, CA11, CA15, CA23.2, CA24.1, CA30, CA31, CA32, CA33, CA37.1, CA54, CA55, CA77, CA79, CA79.1
- [Riscos](../riscos-seguranca.md) — SEC08, SEC10, SEC12

- [x] Implementar e testar o adaptador local de objetos, a verificação de integridade e os limites iniciais de capacidade.
- [ ] Preparar rclone privado verificado e integrar o cofre. Validar acesso à pasta de cada conta separadamente do aceite no Firebase. Criar task test:drive para recursos autorizados.
- [ ] Executar L08 com Augusto em arquivos descartáveis. Interromper o Drive antes do envio completo e o Firebase após a gravação. Registrar a referência e o histórico antes e depois da retomada.
- [ ] Implementar cálculo de espaço, cota pessoal, reservas de bytes e verificação da cópia por releitura, tamanho e SHA-256. Separar revisão lógica e objeto físico.
- [ ] Integrar envio, publicação condicional, leitura pelo segundo host e recuperação pelo diário. Simular disco cheio, objeto corrompido e autorização revogada. Proteger a última cópia válida.
- [ ] Registrar a prova em docs/testes/m2-publicacao-remota.md. Retestar migração e retenção completas em M5B, inclusive CA23.2 e CA82.

**Condição de conclusão** — O segundo host obtém os mesmos bytes da revisão confirmada. A retomada não duplica revisão nem checkpoint e a reserva só é liberada após confirmação válida.

## Demonstração do marco

Criar grupo, aceitar convite com outra conta e confirmar acesso separado ao Drive. Com arquivos de teste, reservar no Firebase, enviar ao Drive, verificar e publicar. O segundo host lê a revisão. Recuperar uma interrupção sem duplicar o histórico.

## Registro de execução

Adicionar uma linha por execução e sistema. Atualizar o [acompanhamento geral](README.md) e vincular o roteiro correspondente.

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M2A · L07 | Base `d6d6a9e` + alterações locais | Fedora 45 · Codex | CA02, CA05, CA07, CA65–CA65.2 (parcial) | 100 disputas com um vencedor, 50 invalidações e 50 respostas ignoradas | Aprovado no emulador | [Evidências e limites](../testes/l07-firebase.md). Integração com o diário, modelo completo e Windows pendentes |
| M2A · Renovação | Base `6e17277` + alterações locais | Fedora 45 · Codex | CA69 e CA69.1 (parciais) | 32 chamadas por rodada, expiração próxima e inesperada, reinício simulado, rotação com falha de gravação, isolamento e invalidação | Aprovado na simulação | [Testes](../../internal/auth/manager_test.go), `go fmt ./...`, `task check` (vet e testes), `go test -race ./...` e `go build ./...`. Pendentes login, cofre real, renovação periódica, grupos, supervisor, interfaces e Windows |
| M2A · Cofre | Base `cd89235` + alterações locais | Fedora 45 · Codex | RF56, RF65, CA69 e CA69.1 parciais | Isolamento por projeto e UID, falhas de gravação e reautenticação após revogação | Aprovado na simulação | [Testes do cofre](../../internal/adapters/keyring/firebase_test.go), `go fmt ./...`, `task check`, `go test -race ./...`, `go build ./...` e compilação cruzada de auth e keyring para Windows amd64. Pendentes login Google, cofres reais e execução no Windows |
| M2A · Login | Base `ef341be` + alterações locais | Fedora 45 · Codex | RF60, RF62, RF65, RF66 e CA69 parciais | Retorno local, estado inválido, repetição, cancelamento, identidade divergente, retomada e rotação | Aprovado na simulação | [Testes](../../internal/adapters/firebase/auth_test.go), `go fmt ./...`, `task check`, `go test -race ./...`, `go build ./...` e compilação cruzada do adaptador para Windows amd64. Pendentes provedores e cofres reais, supervisor, bootstrap e execução no Windows |
| M2A · Grupos | Base `0c6ef1d` + alterações locais | Fedora 45 · Codex | RF25, RF62, RF63, CA65 parciais | Um vencedor entre duas criações, escritas indevidas recusadas e retomada simulada sem repetir o envio | Aprovado no emulador e em simulação local | [Roteiro](../testes/m2a-bootstrap.md), `task test:bootstrap`, `go fmt ./...`, `task check`, `go test -race ./...` e `go build ./...`. Assistente, contas reais e Windows pendentes |
| M2A · Convites | Base `64c2830` + alterações locais | Fedora 45 · Codex | RF60, RF64, CA59, CA67, CA68 parciais | Um aceite vencedor, papéis e prazos protegidos, recuperação após resposta perdida | Aprovado nos cenários executados | [Limites do ensaio](../testes/m2a-bootstrap.md#convites), `task test:bootstrap`, `task test:firebase` (L07 aprovado), `go fmt ./...`, `task check`, `go test -race ./...`, `go build ./...` e compilação cruzada dos pacotes alterados para Windows amd64. Execução no Windows pendente |
| M2A · Jogadores | Base `4583ab9` + alterações locais | Fedora 45 · Codex | RF61 e CA64 parciais | Cadastro e remoção separados dos papéis, OPERATOR bloqueado para escrita e versão antiga recusada | Aprovado no emulador e em simulação | [Roteiro e pendências](../testes/m2a-bootstrap.md#jogadores), `task test:bootstrap`, `go fmt ./...`, `task check`, `go test -race -count=1 ./...`, `go build ./...` e compilação cruzada de group, firebase e sqlite para Windows amd64. Execução no Windows pendente |
| M2A · Primeira reserva | Base `6348e03` + alterações locais | Fedora 45 · Codex | RF03, CA65.1 e CA65.2 parciais | Um vencedor por disputa e retomada simulada após reabrir o SQLite | Aprovado nos cenários executados | [Roteiro e limites](../testes/m2a-bootstrap.md#primeira-reserva), `task test:bootstrap`, `go fmt ./...`, `task check`, `go test -race -count=1 ./...`, `go build ./...` e compilação cruzada para Windows amd64. Execução no Windows pendente |
| M2B · Base local | `21b4a16` e `2cf1f92` integrados em `a45e4fb` e `6e17277` | Fedora 45 · Codex sobre `6e17277` com alterações locais da M2A | CA31 parcial | Leitura, corrupção, cancelamento, isolamento de caminhos, limites de capacidade e autorização de exclusão | Aprovado localmente | [Testes do adaptador](../../internal/adapters/filesystem/object_test.go) em `task check` e `go test -race ./...`. Drive, L08, publicação remota e execução no Windows pendentes |
| M2B · Capacidade | Base `4583ab9` + alterações em `vitorB` | Linux amd64 em nuvem · Claude Code | CA31, CA77 e CA79 (parciais) | Menor saldo, margens, exemplo da D09 e cinco estados conferidos com medidas fictícias | Aprovado em teste unitário | [Evidências e limites](../testes/m2-publicacao-remota.md). Fedora, Windows e integrações pendentes |
| M2B · Reservas | Base `4583ab9` + alterações em `vitorB` | Linux amd64 em nuvem · Claude Code | CA27, CA31 e CA32 (parciais) | Quatro de vinte disputas aceitas sem exceder o saldo, reabertura, repetição e migração do diário para a versão 2 | Aprovado com SQLite real | [Evidências e limites](../testes/m2-publicacao-remota.md#m2b--reservas-de-bytes). Fedora, Windows, Drive e L08 pendentes |
| M2B · Extração | Base `4583ab9` + alterações em `vitorB` | Linux amd64 em nuvem · Claude Code | CA03 e CA11 (parciais), RNF02 | Cópias adulteradas, caminhos inseguros, colisões e excesso de conteúdo recusados sem deixar arquivos | Aprovado em arquivos temporários | [Evidências e limites](../testes/m2-publicacao-remota.md#m2b--extração-segura). Fedora, Windows, download e troca do mundo ativo pendentes |
| M2B · Base local | `4583ab9` | Windows · dupla, versões a registrar | CA31 parcial | Quatro testes de `internal/adapters/filesystem` com `Acesso negado` ao sincronizar a pasta | Falhou | Correção em `vitorB`, com a sincronização da pasta omitida no Windows. Reteste aprovado em `a463653`, na linha abaixo |
| M2B · Base, capacidade, reservas e extração | `a463653` | Windows · dupla, versões a registrar | CA03, CA11, CA27, CA31, CA32 e CA77 (parciais) | `go test ./...` aprovado, conforme informado pela dupla | Aprovado nos testes locais | Saída e versões a anexar. Drive e L08 pendentes |
| M2B · Identidade e reenvio | Base `a463653` + alterações em `vitorB` | Linux amd64 em nuvem · Claude Code | CA04 e CA23.2 (parciais), RF20.2 | Objeto incompleto substituído sem mudar a revisão, ID preservado após queda e ZIP maior que o conteúdo aceito | Aprovado na simulação | [Evidências e limites](../testes/m2-publicacao-remota.md#m2b--identidade-do-objeto-e-reenvio). Windows aprovado em `0a18cd5`, conforme informado pela dupla. Fedora, Drive e L08 pendentes |
| M2B · rclone privado | Base `72d4b66` + alterações em `feat/rclone-privado` | Linux amd64 em nuvem · Claude Code | CA37.1 (parcial), RF02.1 | Download oficial, retomada, recusa de pacote adulterado e uso sem rede | Aprovado, inclusive com o pacote oficial | [Evidências e limites](../testes/m2-publicacao-remota.md#m2b--rclone-privado). Windows aprovado em `63b470e`, conforme informado pela dupla. Fedora e Drive pendentes |
| M2B · Configuração do rclone | Base `6348e03` + alterações em `feat/rclone-cofre` | Linux amd64 em nuvem · Claude Code | CA54 e CA55 (parciais), RF56 | Configuração criptografada mantida pelo rclone oficial e preservada quando o cofre falha | Aprovado com cofre simulado e rclone oficial | [Evidências e limites](../testes/m2-publicacao-remota.md#m2b--configuração-criptografada-do-rclone). Cofres nativos, Fedora, Windows e Drive pendentes |
