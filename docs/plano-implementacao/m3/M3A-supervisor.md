# M3A — Supervisor, cliente e CLI

[Plano geral](../README.md) · [Marco M3](../03-partida-real.md) · [Demonstração](../03-partida-real.md#demonstracao)

**Estado** Em andamento · **Responsável atual** Augusto · **Inicial** Augusto

**Branch** `feat/m3a-contrato-worker` (base `9969264`) · **Anteriores** `feat/m3a-contratos-autenticacao` (base `4d36ff8`), `feat/m3a-controlador-firebase` (base `dc6f5e3`), `feat/m3a-c4-publicacao` (base `9aa209c`), `feat/m3a-encerramento-divergente` (base local `24f43a3`), `feat/m3a-validacao-firebase` (base `cf48787`), `feat/supervisor` (base local `9b12e33` de `feat/acesso-pasta-drive`) · **Depende de** [M2B](../m2/M2B-drive.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Estado e eventos por gRPC em socket Unix aprovados entre processos da mesma conta. Reconexão após reinício controlado aprovada. Etapa B manual aprovada para login, renovação ao reiniciar e recusa com banco bloqueado |
| Windows · Vitor | Compilação cruzada amd64 aprovada no Fedora. Execução nativa do named pipe pendente |

## Escopo e tarefas

Supervisor, cliente Go, CLI com Cobra (D28.4), Tailscale e diagnóstico. Expor pela CLI a configuração de M2, inclusive colagem do convite. Permitir criar e selecionar mundo por ID com perfil padrão. Verificar elegibilidade e espaço antes da reserva. Testar a parada e a publicação de M2 com o Worker simulado até a integração em M3B.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF05, RF13–RF19, RF30, RF44–RF51, RF57–RF58, RF62, RF65–RF72
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA09, CA10, CA16, CA19, CA20, CA44, CA45, CA46, CA47, CA49, CA50, CA50.1, CA56, CA73, CA74, CA75, CA76, CA76.1
- [Riscos](../../riscos-seguranca.md) — SEC01, SEC02, SEC06, SEC07, SEC10

- [x] Validar a seleção, a listagem, a persistência e a revogação pela CLI com Auth e Realtime Database emulados no Fedora.
- [x] Validar manualmente no Fedora o login Google, a persistência da identidade, o cofre, a renovação ao reiniciar e a recusa de leitura no banco bloqueado.
- [ ] Conferir visualmente a identidade no console Firebase e testar renovação durante sessão prolongada.
- [ ] Validar grupos, mundos, convites e hospedagem com acesso autorizado em ambiente real.
- [x] Revisar as regras M2A e elaborar a [proposta da Etapa C para L12 e L13](../../testes/m3a-etapa-c.md).
- [x] Formalizar a [matriz de transições do grupo](../../testes/m3a-etapa-c.md#transicoes) e os resultados esperados para dois ciclos.
- [x] Executar C1 no Fedora com Auth e banco emulados, incluindo isolamento da seleção por projeto e UID.
- [x] Executar C2 no Fedora com decisões concorrentes de convite, edição simultânea de jogador e revogação entre leitura e escrita.
- [x] Executar C3 no Fedora com reserva concorrente até PREPARING no emulador e exclusividade por instalação no simulador.
- [ ] Revisar com a dupla as decisões ainda abertas da matriz (recuperação administrativa e integração).
- [x] Ensaiar dois ciclos C4 no emulador sob o ADR 013, com confirmação perdida e isolamento após avanço por outra sessão.
- [x] Validar o contrato normal de hospedagem além de PREPARING no emulador. A investigação histórica abaixo foi substituída pelo contrato de referência atual do ADR 013.
- [x] Integrar o contrato normal C4 ao controlador em ensaio com Firebase emulado e Worker/objetos simulados.
- [ ] Compor a execução no supervisor e validar recuperação administrativa antes de usar as regras fora do emulador.
- [x] Encerrar explicitamente a pendência local DIVERGENT após isolamento e parada segura, preservando arquivos e estado remoto (ADR 013). Validado com controlador, cliente e CLI locais; contrato Firebase C4 validado no emulador, integração de execução pendente.
- [x] Preparar a [proposta inicial de L12](../../testes/m3a-supervisor.md) para o cliente e testar a retomada em memória do estado da instância.
- [x] Traduzir falhas de login, cofre e renovação nos comandos de partida e validar consulta/repetição após reautorização pelo IPC, sem duplicar efeitos. Autoridade simulada; login real continua pendente. Compatibilidade parcial registrada abaixo.
- [x] Preparar a [proposta de contrato restrito do Worker](../../testes/m3-worker-contrato.md), com fronteiras da composição, repetição, reassociação e roteiro dos ensaios; definição conjunta e implementação continuam pendentes.
- [x] Separar no controlador a confirmação da parada pelo Worker da produção da captura final. Usar IDs distintos de STOP e PUBLISH e testar falhas antes da publicação, preservando reserva e dados. Processo Worker real continua pendente.
- [x] Validar no Fedora o cliente/IPC do snapshot `7316fa9` contra a versão atual nos dois sentidos, com campos aditivos e RPC indisponível. Preservar o pedido após resposta inválida e recusar estados desconhecidos. Outras versões, Worker e Windows nativo permanecem pendentes.
- [ ] Completar L12 com adaptadores, mapeamento de erros, repetição após reautorização, compatibilidade e canal separado do Worker com Vitor. Detalhar concorrência e logs em L13.
- [ ] Executar L10 com Augusto e a dupla em dois PCs. Testar acesso pela tailnet do grupo, isolamento da LAN e de outro grupo, perda e retorno da rede.
- [x] Implementar consulta e assinatura do estado por gRPC com token por instância e verificar o socket Unix entre processos da mesma conta.
- [x] Reconectar o monitor com credencial atual, espera limitada, cancelamento e observação UNKNOWN após perda de contato.
- [x] Iniciar o executável de desenvolvimento com IPC exclusivo, consulta do diário e encerramento por sinal.
- [x] Registrar e consultar pedidos de início e parada com reautorização simulada e deduplicação no SQLite.
- [x] Exercitar início, parada e consulta pelo cliente Go e gRPC com Worker simulado e reconciliação da publicação após reabrir o diário.
- [x] Implementar leitura do papel e do mundo no adaptador Firebase com transporte simulado. Agendar retomada de publicação com controlador injetado após reinício do canal.
- [x] Expor início, parada e consulta de operação na CLI e validar o binário pelo IPC com Firebase emulado, SQLite e armazenamento verificado.
- [ ] Conectar os comandos gRPC à autorização real, ao diário e à execução. Validar recuperação de instância e reconciliação dos efeitos. Manter Rede e Partida independentes no supervisor.
- [x] Adicionar login opcional e renovação pelo cofre na inicialização de desenvolvimento. Preparar a primeira hospedagem no adaptador Firebase com elegibilidade injetada.
- [x] Consultar a revisão atual e o papel por IDs no cliente Go e no canal gRPC, reutilizando a sessão Firebase do supervisor.
- [x] Selecionar grupo e mundo por ID pela CLI, persistir por projeto e UID e reautorizar a consulta após reabertura.
- [x] Listar grupos conhecidos localmente com papel revalidado e consultar nome, ID e revisão dos mundos do grupo selecionado.
- [ ] Completar descoberta de grupos em instalações novas e exibição de modo e versão quando o contrato remoto fornecer esses dados.
- [x] Receber o link por colagem no setup, confirmar o destino, consultar a emissão da conta do supervisor e registrar aceite ou recusa explícitos.
- [ ] Integrar o login ao assistente e validar a abertura de links pelo sistema operacional na etapa de instalação.
- [ ] Conectar login, cofre, convites por colagem, seleção por ID, perfil padrão e elegibilidade. Expor pelo cliente Go e pela CLI Cobra com ajuda em português e validação antes do envio.
- [ ] Implementar diagnóstico e logs JSON Lines protegidos. Validar filtros, rotação, leitura após queda e limpeza com duas CLIs abertas. Manter diário e auditoria intactos.
- [x] Compilar a CLI Cobra independente e o supervisor com task build, iniciar com task dev e consultar o estado local e a revisão por ID.
- [ ] Completar o status remoto da partida e recuperar o controle do Worker simulado após queda.

**Condição de conclusão** — A CLI coordena uma sessão simulada pelos canais locais. Perda de contato produz UNKNOWN e reconciliação. Fechar a interface preserva a sessão.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M3A · L12 inicial | `287612c` | Fedora 45 · Codex | RF44, RF46, RF50, RF51.1 e CA49 parciais | Estado inicial e eventos em sequência, retomada na mesma instância, sincronização após lacuna e troca de instância, cancelamento independente | Aprovado em memória | Buf 1.50.0 build, lint e format. `go fmt ./...`, `task check`, `go test -race ./...`, 20 repetições do pacote supervisor com detector de corrida, `go build ./...` e compilação do teste para Windows amd64 aprovados. Pendentes execução nativa Windows, IPC, integração e L08 de M2B |
| M3A · IPC de estado | `7316fa9` em `feat/supervisor` | Fedora 45 · Codex | RF44, RF46, RF47, RF50, RF57, CA44–CA46, CA49 e CA56 parciais | Cliente separado consultou e assinou pelo socket Unix. Token atual aceito, ausente, inválido e antigo recusados. Permissões abertas recusadas. Reinício com nova credencial, retomada, sincronização completa e cancelamento aprovados | Aprovado no Fedora para a mesma conta | [Roteiro](../../testes/m3a-supervisor.md). `go mod verify`, `go fmt ./...`, `task check`, `go test -race ./...`, `go build ./...`, compilação cruzada Windows amd64 e vet dos pacotes cliente e IPC aprovados. Pendentes Windows nativo, outra conta, LAN, Tailscale, compatibilidade v1 anterior, reconexão automática, recuperação após queda e ações por grupo |
| M3A · Reconexão do monitor | `7316fa9` em `feat/supervisor` | Fedora 45 · Codex | RF48, RF50, RF51.2, CA47, CA49 e CA50.1 parciais | RUNNING, UNKNOWN com último estado e horário, STARTING após reinício controlado. Recusa persistente interrompeu as tentativas. Espera exponencial limitada e cancelamento conferidos | Aprovado em socket Unix local | [Testes](../../../internal/client/monitor_test.go) aprovados dez vezes com detector de corrida. `task check`, `go test -race ./...`, compilação Linux e Windows amd64 aprovados. Pendentes Windows nativo, queda inesperada, reconciliação das operações e bloqueio efetivo dos comandos de alteração |
| M3A · Supervisor em primeiro plano | `a03808f` em `feat/supervisor` | Fedora 45 · Codex | RF13, RF17, RF18, RF51.1 e RF57 parciais | Segunda instância recusada. Diário preservado após SIGINT e SIGTERM. Operação pendente permaneceu inalterada em RECOVERING. Sem pendência, DEGRADED indica somente consulta local | Aprovado no Fedora | [Testes](../../../cmd/minehost-supervisor/main_test.go), `task check`, `go test -race ./...`, `task build:supervisor`, compilação cruzada Windows amd64 e duas inicializações reais em diretório temporário. Pendentes execução Windows, recuperação após queda, serviços e ciclo automático |
| M3A · Aceite de comandos | `538f384` em `feat/supervisor` | Fedora 45 · Codex | RF13, RF49 e CA48 parcial de M1B | Oito chamadas por pedido de início ou parada resultaram em um aceite novo. Consulta e repetição após reabertura preservaram a operação. Parâmetros divergentes, acesso revogado e pedidos distintos com pendência bloqueados | Aprovado com autoridade simulada e SQLite real | [Teste](../../../internal/supervisor/commands_test.go). Após restringir a exclusividade ao aceite do supervisor, isolamento de cotas aprovado. `go fmt ./...`, `task check`, `go test -race ./...`, compilação Linux e cruzada Windows amd64 aprovadas. Pendentes autorização real, execução por gRPC, Worker e Windows nativo |
| M3A · Partida simulada | `b14b92e` em `feat/supervisor` | Fedora 45 · Codex | RF13, RF19, RF49 e CA48 parciais | Reserva recusada permitiu novo pedido. Início e parada deduplicados. Consulta revogada recusada. Publicação reconciliada sem segundo envio | Aprovado em socket Unix e SQLite com simuladores | [Ensaio](../../../tests/integration/supervisor_test.go). Buf lint, go fmt, task check, build Linux e cruzado Windows amd64 aprovados. Primeira suíte com detector de corrida falhou sem causa identificada. Repetições aprovadas, inclusive `go test -count=1 -race ./...`. Pendentes Windows nativo, autoridade real, recuperação automática, canal do Worker e L08 de M2B |
| M3A · Autorização e retomada | `c1c8e09` e `97d474b` | Fedora 45 · Codex | RF13, RF19.2, RF19.3 e RF49.1 parciais | Papel e mundo consultados por HTTP simulado. Publicação pendente bloqueou novo início. Revogação preservou o diário. Novo servidor retomou no prazo sem duplicar envio | Aprovado com simuladores, SQLite e socket Unix | [Roteiro](../../testes/m3a-supervisor.md). Cinco repetições focadas com detector de corrida, go fmt, task check, go test -race -count=1 ./..., build Linux e cruzado Windows amd64 aprovados. Pendentes execução nativa Windows, autenticação e preparação reais no executável, recuperação do Worker e L08 de M2B |
| M3A · Login e preparação | `cc96d42` e `86a8838` | Fedora 45 · Codex | RF05, RF65, RF66 e RF67 parciais | Retorno HTTP local, recusa de UID divergente antes da gravação, seleção persistente e rotação na renovação. Base e capacidade verificadas antes da reserva | Aprovado com serviços, cofre e capacidade simulados | [Roteiro](../../testes/m3a-supervisor.md). Três repetições focadas com detector de corrida, go fmt, task check, go test -race -count=1 ./..., build Linux e cruzado Windows amd64 aprovados. Pendentes login externo com cofre nativo, Windows nativo, sessão compartilhada entre serviços, integração da partida e L08 de M2B |
| M3A · Consulta por ID | `8620d59` | Fedora 45 · Codex | RF44, RF65 e RF66 parciais | Cliente Go consultou a revisão e o papel no canal autenticado. Acesso revogado recusado na chamada seguinte. Banco de outro projeto e ID inválido recusados | Aprovado com socket Unix real e simulação de HTTP e cofre | [Roteiro](../../testes/m3a-supervisor.md). Buf 1.50.0 generate e lint, três repetições focadas, go fmt, task check, go test -race -count=1 ./..., build Linux e cruzado Windows amd64 aprovados. Pendentes Windows nativo, ensaio externo autorizado, CLI, integração da partida e L08 de M2B |
| M3A · CLI inicial | `8c01c9b` | Fedora 45 · Codex | RF44, RF45, RF51.2 e D28.4 parciais | Ajuda em português, validação antes do envio, UNKNOWN sem contato, consulta de revisão e recusa simulada. CLI separada observou DEGRADED. Execução direta do binário em task dev encerrou com código 0 e removeu o canal após SIGINT | Aprovado no Fedora com socket Unix e consulta de mundo simulada | [Roteiro](../../testes/m3a-supervisor.md). go mod verify, go fmt, task check, go test -race -count=1 ./..., três repetições da CLI com detector de corrida, task build:cli, task build, go build e compilação cruzada Windows amd64 aprovados. Pendentes Windows nativo, login externo, estado remoto completo, preferências da CLI e L08 de M2B |
| M3A · Seleção local | `860cb51`, `b2faacf`, `0e7743c` | Fedora 45 · Codex | RF20, RF25, RF49 e RF65 parciais | Migração SQLite v4, isolamento por conta, persistência, deduplicação, troca de grupo, revogação e bloqueio até publicação. Consulta explícita preservou a seleção | Aprovado em SQLite e canal local com acesso remoto simulado | [Roteiro](../../testes/m3a-supervisor.md). Buf 1.50.0 generate e lint, go fmt, task check, go test -race -count=1 ./..., três repetições focadas, task build, go build e compilação cruzada Windows amd64 aprovados. Pendentes Windows nativo, Firebase real, listagem, compatibilidade de versão do mundo, preferências e L08 de M2B |
| M3A · Abertura do canal | `86763be` | Fedora 45 · Codex | RF47 e RF51.2 parciais | Falha intermitente de credencial durante inicialização. Após revalidar permissões quando o arquivo aparece entre leituras, 20 repetições de TestSupervisor passaram com detector de corrida | Aprovado no Fedora | Testes de recusa de permissões inseguras aprovados. Windows nativo pendente |
| M3A · Listagens | `ec94c17`, `fe39fd0`, `8f001f5` | Fedora 45 · Codex | RF20, RF25, RF44 e RF65 parciais | IDs locais isolados por conta, revogação respeitada, mundos homônimos distintos e seleção preservada. Ajuda dos comandos conferida no binário | Aprovado com SQLite, socket Unix e Firebase simulado | [Roteiro](../../testes/m3a-supervisor.md). Buf 1.50.0 generate e lint, go fmt, três repetições focadas, task check, go test -race -count=1 ./..., task build e compilação Linux e cruzada Windows amd64 aprovados. Pendentes descoberta remota completa, modo, versão, Windows nativo, Firebase real e L08 de M2B |
| M3A · Convites por colagem | `0d404a2`, `4399a08`, `371e7a2` | Fedora 45 · Codex | RF59, RF60, RF64, CA58, CA59 e CA67 parciais | Destino confirmado antes da consulta, verificação da conta, cancelamento, recusa e aceite. Releitura após dupla perda de resposta concluiu o diário sem outro envio | Aprovado com SQLite e canal local reais e serviços simulados | [Roteiro](../../testes/m3a-supervisor.md). Buf generate e lint, três repetições focadas, go fmt, task check, go test -race -count=1 ./..., task build, go build e compilação Windows amd64 aprovados. Pendentes login no assistente, emissão pela CLI, ensaio externo autorizado, Windows nativo e L08 de M2B |
| M3A · Firebase emulado | `2692de3` | Fedora 45 · Codex | RF20, RF25 e RF65 parciais | CLI compilada, catálogo do supervisor no processo de teste, gRPC e SQLite reabertos. Corrigido o proprietário fictício divergente do cadastro. Revogação retornou OPERATION_DENIED | L07, bootstrap com TestBootstrapCLI e L08 local aprovados | [Roteiro](../../testes/m3a-supervisor.md). go fmt, task check, task build e go test -race ./... aprovados na rodada local. Pendentes Windows nativo, Firebase real e L08 com Drive real |
| M3A · Etapa B manual | HEAD da rodada não informado. Registro sobre `96e6f1e` | Fedora 45 · Augusto | RF65, RF66 e RF67 parciais | Projeto `minehost-augusto`, app Web registrado e `firebase-web.json` externo ao repositório. `task test:vault`, login Google no navegador, Firebase Authentication e persistência local da identidade aprovados. Ao reiniciar sem `-login`, o supervisor recuperou a credencial do cofre nativo e renovou a sessão | CLI via gRPC aprovada. Supervisor em `DEGRADED` com zero pendências. `group list` sem grupos conhecidos. `group select first` devolveu `OPERATION_DENIED` e código de saída 1. Supervisor permaneceu operacional | Banco com `.read` e `.write` em `false`. Nenhuma regra alterada ou publicada. Pendentes conferência visual da identidade, sessão prolongada, operações autorizadas em grupos e mundos, convites, hospedagem e Windows nativo |
| M3A · C1 | Matriz `a66ce71`, testes `f809b11` | Fedora 45 · Codex | RF65 parcial | Operador limitado ao próprio grupo e vínculo. Acesso anônimo, sem associação, e-mail não verificado, outro provedor e autopromoção recusados. Seleção isolada após reabertura e revogação respeitada | L07 e bootstrap aprovados, inclusive bootstrap com detector de corrida | [Roteiro C1](../../testes/m3a-etapa-c.md). go fmt, task check, go test -race ./..., vet com tags firebase,bootstrap e task build aprovados. Um projeto emulado, troca de projeto apenas local. Windows nativo e operações autorizadas reais pendentes |
| M3A · C2 | `b509abd` | Fedora 45 · Codex | RF60, RF61 e RF64 parciais | Decisão única por convite, vínculo consistente, convite vencido sem efeitos, uma edição vencedora por ETag e recusa após revogação do ADMIN | Bootstrap emulado aprovado com e sem detector de corrida | [Roteiro C2](../../testes/m3a-etapa-c.md). go fmt, task check, go test -race ./..., vet com tags firebase,bootstrap e task build aprovados. Igualdade exata no instante de vencimento conferida apenas na regra. Windows nativo e operações reais pendentes |
| M3A · C3 | `69f0ec9` | Fedora 45 · Codex | RF05 e CA02 parciais | Disputas com UID igual e distinto, revogação entre leitura e escrita, recusa de fase e base inválidas, catálogo preservado. Uma partida simulada por instalação | Bootstrap com e sem detector de corrida. Três repetições focadas com segundo mundo sintético e 100 de exclusividade local com detector de corrida | [Roteiro C3](../../testes/m3a-etapa-c.md). go fmt, task check, go test -race ./..., vet com tags firebase,bootstrap e task build aprovados. Pendentes duas máquinas físicas, Windows nativo, Firebase real e ciclo remoto após PREPARING |

| M3A · Investigação C4 | `c2ad878` marca o início, sem implementação aprovada | Fedora 45 · Codex | RF19.3 e D04 pendentes | Dois ciclos funcionaram na regra experimental, mas a segunda publicação pôde remover uma revisão antiga. A tentativa de validar a contagem falhou ao carregar no emulador por método indisponível | C4 reprovada no teste negativo. Regras restauradas ao estado anterior | [Análise C4](../../testes/m3a-etapa-c.md). Resolver a preservação do histórico e validar escritas diretas antes de retomar a implementação |

## Decisão de escopo de 26/12/2026

Responsável atual e inicial Augusto. Registro na branch `main`, após integração da branch de validação. Aprovado o [ADR 013](../../adr/013-recuperacao-ultima-partida.md). Recuperar apenas a última partida, preservando a cópia anterior até confirmar a substituta. C4 permanece pendente da definição de confirmação de publicações após avanço por outra sessão. Sem mudanças de código, credenciais ou regras nesta rodada. Validação documental local, sem ensaio Fedora ou Windows do novo comportamento.

Documentos do ADR 013 registrados no commit local `60ac8c9`. Proposta de reconciliação conservadora acrescentada ao roteiro C4. Reutilizar isolamento de progresso divergente, mantendo explícita a pendência de encerramento local. Ainda sem implementação ou testes do novo contrato.

Validação parcial do ADR 013 no Fedora. `TestLatestPublicationIsolatesUnconfirmedPredecessor` usa SQLite e arquivos temporários com coordenador simulado expondo apenas a publicação atual. Após confirmação perdida de A e publicação de B, a retomada de A preserva os bytes locais isolados, mantém B intacta e bloqueia a operação em DIVERGENT sem repetir upload ou publicação. Teste focado com detector de corrida aprovado. Não valida Firebase nem encerramento da pendência local.

O commit `4e0108b` registra a validação parcial do isolamento sob o ADR 013. Complemento do teste confere nova abertura do SQLite e recusa de retomada automática e manual, sem alterar versão do diário, bytes isolados, contadores de efeitos ou publicação atual. Execução focada com detector de corrida aprovada no Fedora. O encerramento explícito da pendência permanece por implementar, assim como o contrato Firebase da C4.

## Encerramento local do isolamento — 28/12/2026

Responsável atual e inicial Augusto. Branch `feat/m3a-encerramento-divergente`, base `24f43a3`, alterações ainda sem commit. Escopo: transição local, controlador, gRPC, cliente Go, confirmação na CLI e testes. Sem mudança de esquema SQLite, regras Firebase, dependências ou política de limpeza.

O comando `acknowledge-isolation` reconhece a operação original por ID. Após reautorizar conta, instalação e mundo e conferir a parada segura, registra `FAILED / ISOLATE / ISOLATION_ACKNOWLEDGED`, preservando `DIVERGENT`, a intenção e os arquivos. A repetição consulta o mesmo resultado sem novo evento. O controlador remove somente o vínculo volátil da sessão correspondente. C4, integração do controlador no executável de desenvolvimento, Windows nativo e ensaios externos permanecem pendentes.

| Base e alterações | Sistema e responsável | IDs | Resultado e validação | Pendências |
|---|---|---|---|---|
| `24f43a3` + alterações sem commit | Fedora 45 amd64 · Augusto/Codex · Go 1.27.5 | RF19.3, CA21.1 e CA48 parciais; L12 e L13 | Aprovados testes focados e suíte completa com detector de corrida, `go fmt ./...`, `task check` (inclui vet e testes), `task build`, Buf 1.50.0 build/lint/format e ajuda do binário. SQLite e canal Unix reais, coordenador e arquivos descartáveis. O sandbox recusou inicialmente o socket; repetição fora dessa restrição aprovada. Reconhecimento preserva B e sua reserva, recusa contexto divergente e cancelado, mantém resultado após reinício e permite novo início na mesma instância depois da liberação por B | C4 emulada, Firebase/Drive reais, Windows nativo e integração de execução no supervisor de desenvolvimento |
| `24f43a3` + mesmas alterações sem commit | Windows amd64 · compilação cruzada no Fedora | L12 parcial | `GOOS=windows GOARCH=amd64 go build` dos dois executáveis aprovado | Execução nativa não realizada; IPC, cofre e fluxo completo no Windows continuam pendentes |

Links locais, arquivos novos e `git diff --check` conferidos. Nenhum commit, merge, push ou publicação realizado nesta rodada. Próxima etapa: contrato remoto C4 sob o ADR 013, antes de integrar o ciclo real de hospedagem.

### Integração local solicitada — 28/12/2026

Implementação registrada em `005162a` (`feat(session): encerrar pendência de publicação isolada`), na branch `feat/m3a-encerramento-divergente`. Responsável atual e inicial preservado: Augusto. Após `git fetch origin main`, a main local já continha a referência remota; `git merge --ff-only origin/main` não exigiu atualização. Integração local com `--no-ff`, sem conflitos, incluindo este registro no commit de merge. A M3A permanece em andamento.

| Código integrado e validado | Sistema | Resultado | Limitações |
|---|---|---|---|
| `005162a` sobre `24f43a3`, sem alterações de código na integração | Fedora 45 amd64 · Augusto/Codex | `task check`, `go test -race ./...`, `task build` e `git diff --check` aprovados. Os testes reutilizaram o cache válido da implementação | Windows nativo, C4 e integrações externas não executados nesta rodada. Sem push; branch de implementação preservada |

## C4 — Publicação atual com escrita restrita — 28/12/2026

Responsável atual e inicial Augusto. Branch `feat/m3a-c4-publicacao`, base `9aa209c`. Em andamento. Escopo: regras M2A, reserva do adaptador Firebase, fixtures, testes de dois ciclos e reconciliação no emulador, contrato e documentos pertinentes. A escrita HOST passa de PUT do estado inteiro para PATCH atômico dos campos autorizados, com geração esperada validada nas regras. A criação inicial conserva ETag. Essa revisão técnica do ADR 004 evita conceder permissão de apagar mundos vizinhos. Sem limpeza de arquivos ou publicação de regras externas. Contrato normal aprovado no emulador; integração de execução pendente. Alterações sem commit.


Dois ciclos encerraram nas gerações 11 e 18; uma nova reserva chegou à geração 19. Escritas diretas, exclusão de ancestrais ou mundos vizinhos, publicação incompleta, geração divergente e conta revogada foram recusadas sem mudar o estado. O primeiro ensaio detectou liberação sem publicação pelo ramo de criação inicial; restringir esse ramo à ausência de mundos corrigiu o problema e os ensaios seguintes passaram.

A perda da resposta da reserva foi reproduzida com o adaptador Firebase real, resposta HTTP descartada e SQLite reaberto: a reconciliação recuperou a reserva sem segundo PATCH. A publicação atual foi confirmada por referência completa, incluindo objeto. Após avanço por outra sessão, a retomada isolou a cópia local sem novo upload ou publicação e preservou a nova reserva. O ensaio de publicação usa adaptador de leitura do emulador e efeitos locais controlados; não executa Minecraft nem o ciclo completo do controlador.

| Base e alterações | Sistema e responsável | Validação e resultado | Pendências |
|---|---|---|---|
| `9aa209c` + alterações sem commit | Fedora 45 amd64 · Augusto/Codex · Go 1.27.5 | Aprovados `go fmt ./...`, gofmt dos testes com tags, `task check`, `go test -race ./...`, `go vet -tags=firebase,bootstrap ./tests/firebase`, `task build`, links locais e `git diff --check`. L07 aprovado após a mudança do auxiliar de concorrência compartilhado. Bootstrap e L08 local aprovados com e sem detector de corrida, Firebase CLI 14.27.0 e banco emulado 4.11.2. Testes focados de reserva, publicação e isolamento aprovados. A restrição inicial do sandbox a sockets foi contornada com execução autorizada | Integração no controlador, Minecraft real, recuperação administrativa e Firebase/Drive reais |
| Mesma base e alterações | Windows amd64 · compilação cruzada no Fedora | Build dos executáveis CLI e supervisor aprovado | Execução nativa, IPC e cofre Windows não ensaiados |

A publicação inicial `PUBLISH_FIRST` continua pendente se sua referência já foi substituída antes da confirmação; o teste exige preservar o diário sem repetir criação ou upload. O encerramento local dessa pendência ainda não está implementado. Identidade compartilhada não comprova qual máquina física enviou uma escrita. Nenhum commit, merge, push ou deploy nesta rodada. Próxima etapa: integrar o contrato validado ao controlador, mantendo explícitas essas limitações.


### Integração local da C4 solicitada — 28/12/2026

Responsável atual e inicial Augusto. Implementação registrada em `bc2b5fc` (`feat(firebase): validar publicação atual e reconciliação da C4`), na branch preservada `feat/m3a-c4-publicacao`. Após `git fetch origin main`, `git merge --ff-only origin/main` confirmou a main atualizada em `9aa209c`. Integração local com `--no-ff`, sem conflitos, incluindo este registro no commit de merge. C4 integrada ao código; M3A continua em andamento, com integração de execução no controlador pendente.

| Código validado | Sistema | Resultado | Limitações |
|---|---|---|---|
| `bc2b5fc` sobre `9aa209c`, sem mudanças de código na integração | Fedora 45 amd64 · Augusto/Codex | `task check`, `go test -race ./...`, `task build` e `git diff --check` aprovados; testes reutilizaram cache válido da implementação | Emuladores e compilação Windows não repetidos nesta integração; resultados anteriores preservados. Windows nativo, Firebase/Drive reais e encerramento de PUBLISH_FIRST após substituição continuam pendentes. Sem push |


## Controlador com Firebase — 28/12/2026

Responsável atual e inicial Augusto. Branch `feat/m3a-controlador-firebase`, base `dc6f5e3`. Em andamento, sem commit. Escopo: adaptador do coordenador HOST consumido pelo controlador, autorização da parada, metadados de publicação verificada e ensaio integrado com SQLite e Firebase emulado. Reutilizar o diário START/STOP/PUBLISH e o contrato C4, sem alterar regras ou protocolo gRPC. L11: sessão persistida pelo START identifica a reserva remota; L12: os comandos e códigos existentes permanecem; L13: o controlador serializa os efeitos e o contexto do supervisor, não o da chamada IPC, controla a comunicação remota. A referência física vem de um fornecedor injetado que deve verificar objeto, captura e perfil; no ensaio esse fornecedor e o Worker são simulados. O executável continua sem hospedagem até integrar Worker, rede e armazenamento reais. Integração normal do controlador aprovada no emulador; composição no executável pendente.


| Base e alterações | Sistema e responsável | IDs e resultado | Pendências |
|---|---|---|---|
| `dc6f5e3` + alterações sem commit | Fedora 45 amd64 · Augusto/Codex · Go 1.27.5 | RF05, RF19.3, RF49.1, CA02, CA21.1 e CA48 parciais; L11–L13. `TestBootstrapController` validou quatro partidas, duas com resposta perdida da reserva e da publicação, SQLite reaberto e retomada sem repetir efeitos; duas sem cortes na mesma instância. Sessão errada e conta revogada recusadas. Bootstrap e L08 local completos aprovados com detector de corrida. Testes unitários recusam metadados inválidos, contexto divergente, reserva antiga e recuperação administrativa; confirmam repetição sem escrita de transição já observada e publicação já atual. Aprovados `go fmt ./...`, gofmt dos arquivos com tags, `task check`, `go test -race ./...`, vet com tags, `task build`, links locais e `git diff --check` | Worker, Drive, rede e composição no executável; recuperação de START/STOP antes da parada confirmada; recuperação administrativa; limitação de PUBLISH_FIRST após substituição preservada |
| Mesma base e alterações | Windows amd64 · compilação cruzada no Fedora | CLI e supervisor compilados | Execução nativa, IPC, cofre e ciclo no Windows não realizados |

Nenhum commit, merge, push ou deploy nesta rodada. O contrato de regras C4 e o protocolo gRPC permanecem sem alterações. Próxima etapa: integrar a captura e os metadados verificados do armazenamento ao controlador, antes de habilitar hospedagem no executável. O ensaio usa arquivos descartáveis, perfil e tamanho descompactado fictícios; não comprova conteúdo ZIP, Minecraft ou Drive reais.


### Captura e armazenamento verificados — continuação de 28/12/2026

Responsável atual e inicial Augusto, mesma branch `feat/m3a-controlador-firebase` e base `dc6f5e3`, sem commit. Escopo ampliado após pedido de continuidade: preencher os metadados da captura no controlador, verificar ZIPs finais e conectar o publicador ao contrato de objetos já usado por rclone, com reserva de bytes SQLite. L11 preserva conta Drive, perfil, tamanho descompactado e FileID nos campos existentes; sem migração. L12 altera somente a interface Go interna do Worker, ainda simulada: a parada devolve `Capture` completo. O gRPC público permanece igual. L13 conserva a serialização dos efeitos no controlador. O adaptador de captura é limitado a projeto, grupo, mundo, UID, instalação e perfil; não inicia Java nem acessa mundos reais.

O ensaio do controlador agora usa ZIPs reais com `level.dat` fictício, `PublicationStorage`, validação de conteúdo e armazenamento local descartável. O primeiro ensaio dessa composição aprovou quatro partidas com 24 PATCHes, quatro inicializações, quatro paradas e quatro uploads. O teste de armazenamento inicialmente tentou criar PUBLISH diretamente e foi recusado pelo SQLite; a fixture foi corrigida para registrar STOP e confirmar a parada pela transação existente. Após a correção, passaram os cenários de confirmação perdida do upload e da publicação com reabertura do diário, falta de cota, ZIP inseguro, conta divergente, mudança de FileID e objeto incompleto. A substituição mantém os bytes parciais e sua reserva pendente; nenhum objeto anterior é apagado. Validação completa desta continuação aprovada no Fedora conforme o registro abaixo.


| Base e alterações | Sistema e responsável | Resultado da continuação | Pendências |
|---|---|---|---|
| `dc6f5e3` + alterações sem commit | Fedora 45 amd64 · Augusto/Codex · Go 1.27.5 | Aprovados `go fmt ./...`, gofmt dos testes com tags, `task check`, `go test -race ./...`, `task build`, vet com tags e `git diff --check`. Bootstrap/L08 completos com detector de corrida aprovados em 17,535 s. `TestBootstrapController` com ZIPs reais aprovado também sem detector: quatro partidas e 24 PATCHes, sem duplicação. Capturas recusaram CRC inválido, hash divergente, caminho indevido, symlink, perfil, escopo e tamanho divergentes; isolamento não sobrescreveu destino e retomou a interrupção entre link e remoção | Drive, Minecraft, rede e composição no executável continuam pendentes. A verificação usa um `level.dat` fictício, sem validar o formato NBT ou a prontidão do Minecraft |
| Mesma base e alterações | Windows amd64 · compilação cruzada no Fedora | Build da CLI, supervisor e binário de testes de ziparchive aprovado | Execução nativa não realizada; hard links e sincronização no Windows não validados por inferência |

As intenções antigas sem conta, perfil ou tamanho descompactado completos não podem enviar por `PublicationStorage`: são bloqueadas, preservando diário e captura, e precisam de reconciliação assistida. Uma publicação já comprovada pela referência atual ainda pode concluir somente o diário. Nenhuma migração implícita, limpeza, commit, merge, push ou publicação externa realizada. Próxima etapa: compor o armazenamento autorizado e o Worker no supervisor, respeitando as dependências L06, L09, L10 e L12 da M3A/M3B.

### Registro em commit solicitado — 28/12/2026

Responsável atual e inicial Augusto. Entrega registrada na branch `feat/m3a-controlador-firebase`, sobre `dc6f5e3`, no commit que contém esta seção, com mensagem `feat(supervisor): integrar Firebase e publicação de capturas verificadas`. Código e testes preservam a versão validada acima; esta rodada acrescenta somente o registro documental e a conferência do diff preparado. M3A permanece em andamento, com as pendências de execução e compatibilidade já registradas. Sem merge, push ou deploy nesta rodada.

### Comandos de hospedagem na CLI — 28/12/2026

Responsável atual e inicial Augusto. Mesma branch `feat/m3a-controlador-firebase`, base desta continuação `b11eb3a`. Em andamento; merge com main adiado por solicitação do usuário. M3B segue não iniciada sob responsabilidade de Vitor; não habilitar JVM real antes dos ensaios L06/L09 e do contrato do Worker. Próxima parte da M3A: expor início, parada e consulta de operação pela CLI usando o cliente Go e o gRPC existentes. Exigir contexto explícito, base para início, sessão para parada e identificador estável de solicitação; apresentar esse ID antes do envio. Consultar a publicação separadamente da confirmação da parada. Validar argumentos, indisponibilidade e integração com Firebase emulado e capturas descartáveis. Sem mudança de protocolo ou regra Firebase. Comandos e ensaio CLI aprovados no Fedora conforme o registro abaixo.


| Base e alterações | Sistema e responsável | IDs e resultado | Pendências |
|---|---|---|---|
| `b11eb3a` + alterações sem commit | Fedora 45 amd64 · Augusto/Codex · Go 1.27.5 | RF44, RF45, RF49.1 e CA48 parciais; L12. `start`, `stop` e `operation` usam o cliente Go existente, contexto explícito e solicitação estável. Aprovados testes de argumentos e NOT_READY, ajuda do binário, `go fmt ./...`, `task check`, `go test -race ./...`, `task build`, vet com tags, links locais, arquivos novos e `git diff --check`. Ensaio focado com detector de corrida aprovou cinco partidas (a quinta pelo binário CLI), 30 PATCHes, cinco inícios, cinco paradas e cinco uploads. Repetição sem efeitos, REQUEST_MISMATCH, WAITING_RETRY, reinício IPC/SQLite e revogação aprovados. Bootstrap/L08 completos com detector de corrida aprovados em 15,205 s | Composição no executável de supervisor, Worker real, rede e Drive/Firebase reais. Operações pendentes exigem acompanhar o estado, mesmo quando a consulta retorna código zero |
| Mesma base e alterações | Windows amd64 · compilação cruzada no Fedora | CLI e supervisor compilados | Execução nativa e ciclo por named pipe não realizados |

Guia e roteiro atualizados para distinguir parada concluída de publicação concluída e esclarecer a disponibilidade dos comandos no supervisor de desenvolvimento. Sem commit, merge, push ou deploy nesta continuação. A branch foi preservada e o merge com main permanece adiado conforme solicitado.

### Commit e integração local solicitados — 29/12/2026

Augusto permanece responsável atual e inicial. O usuário autorizou o commit e o merge local da branch `feat/m3a-controlador-firebase` na `main`, substituindo o adiamento registrado acima. M3A permanece em andamento. Alterações da CLI registradas no commit com mensagem `feat(cli): expor início, parada e consulta de operações`, sobre `b11eb3a`.

Validação no Fedora: aprovados `go fmt ./...`, `task check` (formatação, vet e testes), `go test -race ./...`, `task build`, `go vet -tags=firebase,bootstrap ./tests/firebase` e `git diff --check`. Escopo: RF44, RF45, RF49.1 e CA48 parciais, L12. Ensaios Firebase emulado não repetidos nesta rodada; preservadas as evidências anteriores. Windows nativo e serviços reais não executados. Integração local prevista com atualização da `main` por fast-forward e merge `--no-ff`; sem push.

Integração: commit `cf95e5f`, somado ao precursor `b11eb3a`, integrado sem conflitos pelo merge que contém este registro. `main` já estava atualizada com `origin/main` (`dc6f5e3`); conferência por `--ff-only` aprovada. Árvore integrada conferida como idêntica a `cf95e5f` antes deste registro; `task check`, `task build` e conferência do diff preparado aprovados na integração no Fedora. Branch de origem preservada; sem push. As pendências por plataforma e a composição real continuam abertas.


### Continuação L12 e alinhamento documental — 29/12/2026

Responsável atual e inicial Augusto. Branch `feat/m3a-contratos-autenticacao`, base `4d36ff8`, alterações sem commit. M3A permanece em andamento. Escopo desta rodada: tradução de erros na fronteira IPC, reutilização no catálogo, testes de reautorização e alinhamento dos documentos ao ADR 013. Sem alteração de Protobuf, esquema SQLite, regras Firebase ou habilitação de hospedagem no executável.

`LOGIN_REQUIRED`, `VAULT_UNAVAILABLE` e `AUTH_UNAVAILABLE` distinguem falhas de autenticação remota do erro interno e da credencial IPC. `WORLD_UNAVAILABLE` permanece no catálogo para compatibilidade. A consulta e a repetição após reautorização preservam ID, versão e efeitos. Erros depois do aceite continuam exigindo reconciliação. A composição foi examinada: o executável dispõe apenas do catálogo e não pode habilitar hospedagem sem elegibilidade, Worker, rede e armazenamento autorizados. As condições estão detalhadas no roteiro L12/L13.

| Base e alterações | Sistema | Validação | Pendências |
|---|---|---|---|
| `4d36ff8` + alterações desta rodada | Fedora · Augusto/Codex | Aprovados testes focados de autenticação/repetição pelo IPC com detector de corrida, `go fmt ./...`, `task check`, `go test -race ./...` e `task build`; `git diff --check`, links/âncoras locais dos documentos alterados e preservação dos IDs RF/CA conferidos. Autoridade e Worker simulados; SQLite e transporte local reais | Compatibilidade com binário anterior, login prolongado real, composição de execução e ensaios L06/L09/L10 |
| Mesma base e alterações | Windows amd64 · compilação cruzada no Fedora | CLI, supervisor e teste IPC compilados; execução nativa não realizada | Named pipe, cofre e recuperação nativa continuam pendentes |

Guia, especificação, matriz L05, política de armazenamento e tarefas de M2/M4/M5 alinhados à recuperação da última partida. IDs preservados: CA81 identificado como critério histórico substituído, CA82 e critérios de reconciliação ajustados ao ADR 013. Os registros antigos de execução permanecem como evidências históricas; não são aprovação automática do novo escopo. Corrigida também a descrição do ensaio C4 que já usa a CLI compilada.

Próximo passo: concluir com Vitor o canal e as evidências de prontidão/parada do Worker (L12, L06/L09) e validar a rede em L10 antes de compor o ciclo real. Logs e limpeza de L13, recuperação administrativa e `PUBLISH_FIRST` antigo continuam pendentes. Sem ensaios externos, commit, merge ou push nesta rodada.

### Registro em commit solicitado — 29/12/2026

Por solicitação do usuário, alterações da continuação acima registradas no commit que contém esta seção, com mensagem `fix(ipc): distinguir falhas de autenticação e alinhar documentação ao ADR 013`. Branch `feat/m3a-contratos-autenticacao` preservada; Augusto permanece responsável atual e inicial. Mantidas as validações registradas acima, sem mudança posterior no código. Conferência do diff preparado, incluindo o teste novo, aprovada. M3A continua em andamento; sem merge ou push nesta rodada.

### Integração local solicitada — 29/12/2026

Commit `b226d0c` integrado na `main` pelo merge `--no-ff` que contém este registro, sem conflitos. Após `git fetch origin`, a atualização `--ff-only` confirmou a `main` já atualizada. Aprovados na árvore integrada no Fedora: `task check`, `go test -race ./...`, `task build` e `git diff --cached --check`. Windows nativo e serviços externos não executados. Augusto permanece responsável atual e inicial; M3A em andamento. Branch de origem preservada, sem push. A continuação autorizada será o detalhamento do contrato do Worker em L12, respeitando a responsabilidade de Vitor pela M3B e os ensaios pendentes.

### Proposta do canal do Worker — 29/12/2026

Responsável atual e inicial Augusto. Branch `feat/m3a-contrato-worker`, base `9969264`, continuação documental sem commit. M3A em andamento; M3B permanece não iniciada, sob responsabilidade de Vitor. Preparada a proposta de mensagens, comandos, vínculo exclusivo, erros e ensaios no roteiro do Worker, cobrindo RF07, RF09, RF19, RF22 e RF52–RF55.1, L11/L12/L13 e CA48, CA48.1, CA51–CA53.3, CA56.

A leitura da composição identificou que `supervisor.Worker.Stop` retorna `session.Capture`, enquanto RF53 atribui cópia e compactação a Partida. A proposta resolve a fronteira por composição: o processo Worker fornece evidência de parada; o adaptador local produz e verifica o ZIP, sem passar conta Drive ao Worker. Não foi alterada a interface nem habilitada a execução real. Persistência dos resultados usa a direção do ADR 003, sem criar diário paralelo; esquema e concorrência no SQLite ainda precisam de definição com Vitor.

Validação documental no Fedora aprovada: 54 links locais nos três documentos, âncoras, IDs RF/CA e whitespace conferidos, inclusive do arquivo novo; `git diff --check` aprovado. Nenhum teste de Worker executado; L06/L09/L10 e compatibilidade entre binários permanecem pendentes em Fedora e Windows. Os testes aprovados no merge `9969264` não validam o protocolo proposto. Próximo passo: revisar os pontos concretos do roteiro com Vitor antes de gerar Protobuf ou integrar o Worker. Sem mensagem externa, push ou aceite de EULA nesta continuação.

### Separação de parada e captura final — 29/12/2026

Responsável atual e inicial Augusto. Continuação autorizada na branch `feat/m3a-contrato-worker`, base `9969264`, alterações sem commit. M3A permanece em andamento e M3B não iniciada, com Vitor. Escopo: concretizar no consumidor Go a divisão de responsabilidades aprovada em RF09/RF53, sem definir o transporte do Worker.

`Worker.Stop` passa a receber o ID da operação STOP e confirmar somente salvamento e saída seguros. `FinalCaptures.Capture`, injetado separadamente no construtor, recebe o ID da publicação e produz os metadados do ZIP. Todos os chamadores internos e simuladores foram atualizados. O controlador só chama a captura após retorno seguro de Stop e só avança para UPLOADING após metadados válidos. Mantidos Protobuf público, esquema SQLite e regras Firebase. L11 conserva os IDs já persistidos; L12 separa as interfaces internas; L13 mantém a serialização existente.

`TestFinalCaptureRequiresSafeStop` cobre sucesso, parada incerta, erro de captura e metadados incompletos, com SQLite real e dados descartáveis. Confere intenção anterior ao efeito, IDs distintos, ausência de upload/publicação nas falhas, reserva preservada em STOPPING e repetição após reabrir o diário sem novos efeitos. A chamada `Stop` sem erro é um contrato exigido do adaptador: esta rodada não implementa a coleta de evidências do Java.

| Base e alterações | Sistema | Resultado | Pendências |
|---|---|---|---|
| `9969264` + alterações desta rodada | Fedora · Augusto/Codex | Aprovados testes focados com detector de corrida, `go fmt ./...`, `task check`, `go test -race ./...`, `task build`, vet e compilação com tags firebase/bootstrap. `TestBootstrapController` aprovado com detector de corrida no Auth/Database local de `demo-minehost`: cinco partidas, 30 PATCHes, cinco inícios, cinco paradas e cinco uploads, incluindo CLI compilada (3,69 s no teste) | Worker real, consistência do mundo e L06/L09/L10 não validados |
| Mesma base e alterações | Windows amd64 · compilação cruzada no Fedora | CLI, supervisor e binário dos testes de integração compilados | Execução nativa não realizada |

A proposta anterior de combinar parada e captura em um único adaptador foi detalhada como duas dependências do controlador, mantendo a mesma divisão aprovada de responsabilidades. Proposta do Worker e roteiros atualizados; os registros históricos acima descrevem a interface anterior. STOP interrompido antes de `ConfirmStop` ainda exige reconciliação assistida; repetir o pedido apenas consulta o registro e não retoma a captura automaticamente. Sem alteração de mundos reais, commit, merge ou push nesta continuação.

Conferência final aprovada: 70 links locais nos quatro documentos alterados/novos, âncoras, IDs RF/CA, whitespace dos arquivos novos e `git diff --check`.

### Registro em commit solicitado — 29/12/2026

Por solicitação do usuário, proposta do Worker e separação de parada/captura registradas no commit que contém esta seção, com mensagem `refactor(supervisor): separar parada segura da captura final`. Branch `feat/m3a-contrato-worker` preservada; Augusto permanece responsável atual e inicial, com M3A em andamento. Código e testes mantêm a versão validada acima; esta rodada acrescenta apenas o registro e a conferência do diff preparado, incluindo os arquivos novos. Sem merge ou push; ensaios reais e Windows nativo continuam pendentes.

### Compatibilidade parcial do cliente — 29/12/2026

Responsável atual e inicial Augusto. Branch `feat/m3a-contrato-worker` preservada, base `d77168e`, alterações sem commit. M3A em andamento; M3B permanece com Vitor, não iniciada. O usuário fará posteriormente o merge com main. Escopo L12, RF44/RF46/RF50 e CA49 parciais: ensaio local do contrato público com snapshot anterior, sem alterar Protobuf, SQLite ou interface do Worker.

O cliente preserva o identificador do pedido diante de recibo inválido e recusa estados de operação desconhecidos, sem repetir efeitos. Testes unitários cobrem Start/Stop, identificador gerado, correlação, ausência de operação e evolução aditiva. O ensaio optativo compila os pacotes originais de `7316fa9593e1bc7c190cf5f4ad8995844eb33cb2` fora da árvore de trabalho e verifica cliente anterior/servidor atual e cliente atual/servidor anterior. Consulta e assinatura funcionam; campos adicionais são ignorados pelo leitor anterior; RPC indisponível resulta em NOT_READY. Coordenador, Worker e objetos simulados; SQLite e socket Unix reais. O roteiro registra comando, pré-requisitos e limites.

| Base e alterações | Sistema | Resultado | Pendências |
|---|---|---|---|
| `d77168e` + alterações desta rodada | Fedora · Augusto/Codex | Aprovados testes do cliente com detector de corrida, ensaio `TestPreviousClientProtocol` com tag compatibility (1,44 s), `go fmt ./...`, `task check`, `go test -race ./...`, `task build` e vet com tag compatibility. A primeira tentativa do ensaio falhou por executar git archive fora da raiz; corrigido o diretório e fixado o hash completo antes da aprovação | Outras versões e canal do Worker não exercitados; Firebase/Drive e JVM reais não executados |
| Mesma base e alterações | Windows amd64 · compilação cruzada no Fedora | CLI, supervisor e binário de integração com tag compatibility compilados | Execução nativa, named pipe e compatibilidade entre processos no Windows não realizados |

Links locais, âncoras, whitespace dos arquivos novos e `git diff --check` conferidos. Sem commit, merge ou push. L12 permanece parcial; este ensaio não encerra a integração real nem valida todas as versões anteriores.

### Commit e integração autorizados — 29/12/2026

O usuário solicitou agora o merge local com main, substituindo o adiamento anterior. Augusto permanece responsável atual e inicial; M3A em andamento. Compatibilidade e correção do cliente registradas no commit que contém esta seção, com mensagem `fix(client): preservar pedido inválido e validar compatibilidade`. Mantidas as evidências de validação acima. Integração da branch `feat/m3a-contrato-worker`, incluindo `d77168e`, prevista por merge `--no-ff` após fetch e atualização por `--ff-only`. Branch de origem preservada, sem push.

Integração local: `90dd489` e `d77168e` integrados sem conflitos pelo merge que contém este registro. Fetch de origin concluído; main já continha origin/main e a conferência `--ff-only` foi aprovada. Árvore integrada idêntica a `90dd489` antes deste registro. No Fedora, `task check`, `task build` e o ensaio de compatibilidade com detector de corrida passaram na integração. A suíte completa com detector de corrida mantém a evidência anterior, sem repetição nesta rodada. Windows nativo e Worker real continuam pendentes. Branch de origem preservada; sem push.
