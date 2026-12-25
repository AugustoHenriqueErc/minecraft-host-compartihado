# M3A — Supervisor, cliente e CLI

[Plano geral](../README.md) · [Marco M3](../03-partida-real.md) · [Demonstração](../03-partida-real.md#demonstracao)

**Estado** Em andamento · **Responsável atual** Augusto · **Inicial** Augusto

**Branch** `feat/supervisor` (base local `9b12e33` de `feat/acesso-pasta-drive`) · **Depende de** [M2B](../m2/M2B-drive.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Estado e eventos por gRPC em socket Unix aprovados entre processos da mesma conta. Reconexão após reinício controlado aprovada |
| Windows · Vitor | Compilação cruzada amd64 aprovada no Fedora. Execução nativa do named pipe pendente |

## Escopo e tarefas

Supervisor, cliente Go, CLI com Cobra (D28.4), Tailscale e diagnóstico. Expor pela CLI a configuração de M2, inclusive colagem do convite. Permitir criar e selecionar mundo por ID com perfil padrão. Verificar elegibilidade e espaço antes da reserva. Testar a parada e a publicação de M2 com o Worker simulado até a integração em M3B.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF05, RF13–RF19, RF30, RF44–RF51, RF57–RF58, RF62, RF65–RF72
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA09, CA10, CA16, CA19, CA20, CA44, CA45, CA46, CA47, CA49, CA50, CA50.1, CA56, CA73, CA74, CA75, CA76, CA76.1
- [Riscos](../../riscos-seguranca.md) — SEC01, SEC02, SEC06, SEC07, SEC10

- [x] Preparar a [proposta inicial de L12](../../testes/m3a-supervisor.md) para o cliente e testar a retomada em memória do estado da instância.
- [ ] Completar L12 com adaptadores, mapeamento de erros, repetição após reautorização, compatibilidade e canal separado do Worker com Vitor. Detalhar concorrência e logs em L13.
- [ ] Executar L10 com Augusto e a dupla em dois PCs. Testar acesso pela tailnet do grupo, isolamento da LAN e de outro grupo, perda e retorno da rede.
- [x] Implementar consulta e assinatura do estado por gRPC com token por instância e verificar o socket Unix entre processos da mesma conta.
- [x] Reconectar o monitor com credencial atual, espera limitada, cancelamento e observação UNKNOWN após perda de contato.
- [x] Iniciar o executável de desenvolvimento com IPC exclusivo, consulta do diário e encerramento por sinal.
- [x] Registrar e consultar pedidos de início e parada com reautorização simulada e deduplicação no SQLite.
- [x] Exercitar início, parada e consulta pelo cliente Go e gRPC com Worker simulado e reconciliação da publicação após reabrir o diário.
- [x] Implementar leitura do papel e do mundo no adaptador Firebase com transporte simulado. Agendar retomada de publicação com controlador injetado após reinício do canal.
- [ ] Conectar os comandos gRPC à autorização real, ao diário e à execução. Validar recuperação de instância e reconciliação dos efeitos. Manter Rede e Partida independentes no supervisor.
- [x] Adicionar login opcional e renovação pelo cofre na inicialização de desenvolvimento. Preparar a primeira hospedagem no adaptador Firebase com elegibilidade injetada.
- [x] Consultar a revisão atual e o papel por IDs no cliente Go e no canal gRPC, reutilizando a sessão Firebase do supervisor.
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
