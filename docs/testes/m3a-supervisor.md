# M3A — Contrato local do supervisor

[Entrega](../plano-implementacao/m3/M3A-supervisor.md) · [ADR 009](../adr/009-comunicacao-entre-processos.md) · [Protobuf](../../proto/supervisor/v1/supervisor.proto)

## L12 e L13 — Reconhecimento de isolamento

O RPC aditivo `AcknowledgeIsolation` recebe mundo, ID da publicação e confirmação explícita. Usa a credencial local da instância e revalida papel, UID, instalação e contexto no controlador. Serializa com início, parada e reconciliação pelo mesmo mutex. Aceita operação isolada mesmo com supervisor degradado; não muda o estado global do supervisor. Exige parada segura no diário e só modifica a operação original por versão, sem nova solicitação ou migração SQLite. Após persistir o resultado terminal, remove apenas o vínculo volátil daquela sessão. Repetir após resposta perdida ou reinício revalida o acesso e devolve o resultado sem nova gravação.

`DIVERGENT` identifica o bloqueio; `ISOLATION_ACKNOWLEDGED` identifica a falha reconhecida, sem sucesso de publicação. `INVALID_TRANSITION` recusa outra condição. Faltando confirmação, retorna `INVALID_WORLD`; acesso incompatível retorna `OPERATION_DENIED`. Servidor anterior sem o RPC retorna `NOT_READY` pelo cliente. Não registrar caminhos, credenciais ou conteúdo dos arquivos na resposta. O [roteiro C4](m3a-etapa-c.md#reconhecimento-explícito-da-pendência-local) cobre o contrato local; a integração Firebase permanece separada.

## L12 — Proposta inicial do canal do cliente

O contrato `minehost.v1` separa o estado da instância local das operações por mundo. O canal do Worker será independente. As chamadas abaixo descrevem o comportamento esperado na integração. O executável de desenvolvimento oferece consulta e assinatura. Com um controlador injetado, o servidor também atende aos comandos e à consulta de operações.

| Chamada | Comportamento esperado |
|---|---|
| `GetStatus` | Ler estado e cursor da mesma instância. A consulta não inicia uma partida. |
| `WatchStatus` | Entregar a sincronização inicial e as mudanças na mesma assinatura. Cancelar a assinatura encerra apenas o acompanhamento. |
| `GetWorld` | Consultar por projeto, grupo e mundo. Devolver a revisão atual e o papel confirmado para a conta do supervisor. |
| `ListGroups` | Revalidar o papel nos grupos conhecidos localmente para a conta autenticada. |
| `ListWorlds` | Revalidar o grupo selecionado e consultar os mundos publicados sem alterar a seleção. |
| `PreviewInvitation` | Conferir o convite da conta autenticada após confirmação do destino. Devolver referência e vencimento. |
| `DecideInvitation` | Revalidar a emissão e registrar a decisão explícita. O Firebase decide a validade. |
| `Select` | Gravar o grupo ou mundo da conta autenticada com pedido único e confirmação local. |
| `GetSelection` | Consultar o grupo ou a seleção completa após revalidar acesso. |
| `Start` | Solicitar hospedagem de mundo existente com projeto, grupo, mundo, revisão base e `request_id`. Validar a revisão, elegibilidade e autorização antes de reservar. |
| `Stop` | Exigir o mesmo contexto de mundo e a sessão alvo. Uma solicitação antiga não pode parar uma nova sessão. |
| `GetOperation` | Consultar por um único identificador de solicitação ou operação, após conferir solicitante e contexto. |

Autenticar cada chamada e abertura de fluxo com a credencial vigente da instância no transporte local protegido. Validar o usuário do sistema e reautorizar cada ação no grupo. Não incluir credenciais nos dados de negócio, erros ou registros. Após troca de instância, obter a credencial atual antes de abrir outra assinatura.

### Sequência e sincronização

O supervisor começa em `STARTING` com sequência zero. O [histórico circular](../../internal/supervisor/status.go) pertence à instância inteira e contém apenas mudanças do ciclo local. Nenhum evento contém dados de grupos. O cursor reúne o identificador da instância e a última sequência aplicada pelo cliente.

- Sem cursor, com outra instância, com sequência futura ou com lacuna maior que a capacidade, substituir a observação por um estado completo.
- Se o cursor já estiver atualizado ao conectar, confirmar o estado completo uma vez. Durante a assinatura, aguardar a mudança seguinte sem repetir o estado.
- Com lacuna coberta, aplicar os eventos após o cursor em ordem. Com capacidade dois e sequência atual dois, o cursor zero recebe um e dois. Se a sequência atual avançar para três antes da leitura, o mesmo cursor zero exige sincronização completa.
- O cliente só alcançou a posição anunciada quando a sequência aplicada atingir `latest_sequence`. Perda de contato implica `UNKNOWN` no cliente, com os últimos dados e horário conhecidos. Bloquear ações de alteração até sincronizar e validar a recuperação da sessão. A perda de contato, por si só, não autoriza reinício.

### Aceite, repetição e cancelamento

Antes do envio, gerar um `request_id` por intenção lógica. No supervisor, registrar em uma transação SQLite o vínculo com `operation_id`, identidade autenticada, ação, projeto, grupo, mundo e revisão base ou sessão. Só então iniciar os efeitos. Reautorizar antes de devolver o resultado anterior. Repetir uma parada com a mesma sessão e os mesmos parâmetros devolve a operação original. Trocar a sessão usando o mesmo pedido gera conflito.

Se a resposta se perder ou o prazo expirar, consultar pelo `request_id` antes de reenviar. Só reenviar após ausência confirmada, preservando o identificador. Cancelar a espera ou fechar a CLI não cancela uma operação aceita nem libera reserva. Após resultado incerto, reconciliar pelo diário conforme RF19.

### Erros e compatibilidade

Proposta de códigos para os primeiros casos de L12. O adaptador deve traduzir causas reconhecidas para `Failure` com mensagem e ação em português, sem copiar o erro bruto. Usar detalhes de status gRPC para recusas antes do aceite e `Operation.failure` para falhas da operação registrada.

| Condição | Categoria e código | Ação | Nova tentativa |
|---|---|---|---|
| Referência de mundo incompleta | `VALIDATION / INVALID_WORLD` | Corrigir os identificadores | Não |
| `session.ErrBusy` | `CONFLICT / SESSION_ALREADY_ACTIVE` | Consultar a partida ativa | Não |
| Mesmo pedido com parâmetros divergentes | `CONFLICT / REQUEST_MISMATCH` | Conferir a operação original | Não |
| Credencial local rejeitada | `AUTHENTICATION / INSTANCE_UNAUTHORIZED` | Conferir a instância e renovar a credencial | Não repetir com a mesma credencial |
| `session.ErrDenied` | `PERMISSION / OPERATION_DENIED` | Conferir o papel no grupo | Não |
| `session.ErrUncertain` | `NETWORK / RESULT_UNCERTAIN` | Consultar e reconciliar antes de repetir | Somente a consulta |
| Login Firebase ausente ou inválido | `AUTHENTICATION / LOGIN_REQUIRED` | Entrar na mesma conta e consultar o pedido | Sem repetição automática |
| Cofre indisponível | `AUTHENTICATION / VAULT_UNAVAILABLE` | Desbloquear o cofre e consultar o pedido | Após correção, consultar antes de reenviar |
| Falha transitória na renovação | `NETWORK / AUTH_UNAVAILABLE` | Conferir conexão e consultar o pedido | Após correção, consultar antes de reenviar |
| Causa desconhecida | `INTERNAL / INTERNAL_ERROR` | Consultar o diagnóstico local | Não |

Esses erros de autenticação são traduzidos por `commandError` quando a autoridade recusa aceite, consulta ou reconhecimento de isolamento. O catálogo reutiliza a tradução, preservando `WORLD_UNAVAILABLE` para a falha transitória de consulta já publicada. A recusa do token IPC permanece distinta da sessão Firebase. O campo `retryable` não autoriza repetir efeitos sem consulta. Depois do aceite, uma falha de execução permanece `RESULT_UNCERTAIN` até reconciliação; não inferir ausência de efeitos a partir de falha de login posterior.

`TestAuthenticationFailures` confere códigos, categorias, ação, repetibilidade e ausência de segredo fictício mesmo em erros encapsulados. `TestSupervisorMatch` exercita pelo IPC real e SQLite a recusa antes do registro, a preservação do ID, a consulta após reautorização e a repetição de STOP concluído sem alterar sua versão nem repetir parada, upload ou publicação. A autoridade e o Worker são simulados. Executar `go test -race -run 'TestAuthenticationFailures|TestSupervisorMatch' ./internal/ipc ./tests/integration`.

Manter os números dos campos e dos valores publicados. Reservar nomes e números removidos. Adicionar campos opcionais sem mudar o sentido dos antigos. Estados desconhecidos não habilitam comandos. Mudanças incompatíveis exigem outra versão do pacote e validação com cliente anterior.

### Compatibilidade com snapshot anterior

O ensaio optativo [TestPreviousClientProtocol](../../tests/integration/compatibility_test.go) compila um binário de prova com cliente, IPC e Protobuf originais de `7316fa9593e1bc7c190cf5f4ad8995844eb33cb2`. Exige esse commit no histórico Git local e as dependências no cache Go. Extrai os fontes para um diretório temporário, sem trocar a branch; o build desabilita downloads de módulos e toolchain.

```sh
go test -race -count=1 -tags=compatibility -run '^TestPreviousClientProtocol$' -v ./tests/integration
```

- Cliente anterior contra servidor atual: consulta e assinatura do estado, consulta de STOP concluído e leitura dos campos antigos, ignorando `session_id` e `publication_id` adicionados. A consulta não repete início, parada ou upload.
- Cliente atual contra servidor anterior: consulta e assinatura do estado; Start ainda não implementado e RPC de isolamento ausente retornam `NOT_READY`. O pedido de início mantém seu identificador.
- Os [testes do cliente](../../internal/client/commands_test.go), incluídos na suíte padrão, recusam estados desconhecidos e respostas inválidas. Start e Stop preservam o `request_id`, inclusive quando gerado pelo cliente, para consulta posterior, sem repetição automática. Campos opcionais ausentes e campos futuros desconhecidos continuam aceitos nos estados conhecidos.

O processo antigo usa um programa de prova com os pacotes daquele commit, não uma CLI antiga distribuída. O detector de corrida instrumenta o teste atual; o binário antigo usa build normal. O ensaio não valida todas as versões, o canal futuro do Worker, migração SQLite ou execução nativa no Windows. A tag é separada da suíte padrão porque exige histórico local e recompila o snapshot.

### Fronteira da composição e L13

O [contrato proposto do Worker](m3-worker-contrato.md) detalha identidades, chamadas, reassociação exclusiva, resultados duráveis e os casos de L06/L09 para revisão com Vitor. A interface Go interna `Worker.Stop` não define o conteúdo do RPC: recebe o ID de STOP e confirma somente a parada segura. O controlador chama `FinalCaptures.Capture` separadamente com o ID da publicação. A composição local deve produzir o ZIP após obter a evidência de parada do processo Worker.

O controlador serializa início, parada, publicação e reconhecimento pelo mesmo mutex da instalação. A consulta de operações usa autorização e diário sem adquirir esse mutex; não deve aguardar upload. O canal mantém o estado da instância separado do estado remoto da partida. A intenção precede os efeitos, e fechar o cliente não cancela o trabalho aceito.

A composição no executável continua pendente: antes de habilitar hospedagem, fornecer autoridade com elegibilidade real, coordenador da mesma conta/instalação, Worker com prontidão e parada segura, capturas e armazenamento autorizado. O catálogo de consultas sozinho não satisfaz essas condições. Não usar Worker simulado como alternativa no executável nem marcar RUNNING por haver login. Concluir L06/L09 e o canal restrito com Vitor, L10 para rede, compatibilidade entre binários em L12 e logs/limpeza em L13. A verificação em simuladores não encerra esses ensaios.

## Como verificar

Na raiz, executar `go test -race -count=20 ./internal/supervisor`. Os [testes](../../internal/supervisor/status_test.go) cobrem troca de instância, lacuna no limite, consumidor lento, sequência futura, cancelamento e duas assinaturas independentes.

Para validar o esquema com Buf 1.50.0, executar em `proto/`

```sh
npx --yes @bufbuild/buf@1.50.0 build
npx --yes @bufbuild/buf@1.50.0 lint
npx --yes @bufbuild/buf@1.50.0 format --diff --exit-code
```

A validação do esquema não comprova compatibilidade entre binários. Ainda é preciso conectar o diário, verificar os códigos e repetir os exemplos com um cliente v1 anterior.

## Canal local de estado

O [servidor](../../internal/ipc/channel.go) e o [cliente Go](../../internal/client/status.go) recebem o caminho absoluto de um diretório exclusivo sob uma pasta local protegida do usuário, fora dos mundos e backups. O chamador escolhe a pasta pai de confiança. Usar um caminho curto para respeitar o limite do socket Unix. O servidor cria o diretório e recusa um caminho já ocupado. A inicialização publica por renomeação o arquivo temporário de credencial com o UUID da instância e 32 bytes aleatórios. Nunca imprimir, versionar ou anexar esse arquivo. O encerramento normal remove apenas os recursos da instância. Após queda, a validação de arquivos obsoletos ainda depende de RF51 e RF57.

- No Fedora, conferir proprietário, diretório 0700, arquivo e socket 0600. Links no lugar do diretório ou do arquivo são recusados.
- No Windows, usar volume local fixo ou disco em memória. Verificar a ACL do diretório e do arquivo para o SID atual. O named pipe usa nome local por instância e ACL do usuário. O go-winio rejeita clientes remotos.
- O gRPC usa apenas o transporte nativo local, sem TLS, porta TCP administrativa ou proxy. O cliente envia a credencial em metadados a cada chamada. A autenticação da instância não substitui a autorização do grupo. O modelo pressupõe que a conta do sistema seja confiável.

### Verificação em cada sistema

Executar `go test -count=1 -v ./internal/ipc ./internal/client` e, quando disponível, `go test -race ./internal/ipc ./internal/client`. Os testes usam diretórios temporários e o transporte real do sistema. `TestStatusAcrossProcesses` abre o cliente em um processo filho da mesma conta. Ele recebe o caminho do diretório e lê a credencial local para consultar e assinar o estado.

1. Confirmar recusa de uma segunda instância no mesmo diretório, encerramento normal e rotação do UUID e do token. Verificar recusa de credencial truncada e permissões abertas.
2. Consultar e assinar com token atual, ausente, inválido e anterior ao reinício. Esperar `Unauthenticated` nas três recusas. Um comando sem implementação também exige autenticação.
3. Aplicar eventos contíguos, ultrapassar a capacidade do histórico e exigir estado completo. Fechar e reabrir o cliente após reiniciar o servidor. Confirmar sincronização completa mesmo com o cursor antigo. Cancelar uma assinatura e consultar novamente pela mesma conexão.

Pendentes ensaios com outra conta local, pela LAN e Tailscale, bloqueio dos comandos com efeitos, recuperação após queda e execução nativa no Windows. Não registrar metadados de autenticação durante o diagnóstico.

### Reconexão do cliente

O [monitor](../../internal/client/monitor.go) abre uma nova conexão e relê a credencial a cada tentativa. Ao perder contato, emite uma observação `UNKNOWN` com a última atualização e o horário UTC de recebimento. Sem comunicação anterior, o horário permanece ausente. Na retomada, o estado só fica atual ao alcançar a sequência anunciada pelo supervisor. Isso não concede permissão para alterar uma partida.

A primeira tentativa de reconexão é imediata. Se a falha persistir, o limite de espera começa em 250 ms e dobra até 8 s. A espera varia aleatoriamente entre metade do limite e o limite. Esses valores são escolhas iniciais do cliente, independentes das esperas do diário. Uma recusa de autenticação permite uma releitura imediata da credencial. Outra recusa encerra o acompanhamento com `ErrUnauthorized`. Permissões inseguras ou arquivo inválido interrompem a abertura. Cancelar o contexto encerra também a espera. O monitor nunca inicia o supervisor.

Executar `go test -race -count=10 -run '^TestMonitor' ./internal/client`. Os [testes](../../internal/client/monitor_test.go) encerram e recriam o servidor local de forma controlada, alteram uma credencial de teste e conferem a espera exponencial sem aguardar os intervalos reais. A recuperação de um processo que caiu deixando arquivos antigos permanece pendente.

### Regeneração dos adaptadores

Os arquivos gerados estão no repositório. A compilação Go normal dispensa Buf e npm. Para atualizar o contrato, instalar `google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11` e `google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.0` com `go install` e colocar os dois geradores no PATH. A partir da raiz, executar

```sh
npx --yes @bufbuild/buf@1.50.0 generate proto --template proto/buf.gen.yaml
```

Revisar o diff de `internal/adapters/grpc/supervisor/v1` e executar os testes novamente.

## Supervisor de desenvolvimento em primeiro plano

Executar `task build:supervisor`. No Fedora, escolher uma pasta de teste nova dentro do diretório de execução privado do usuário, por exemplo `./bin/minehost-supervisor -dir "$XDG_RUNTIME_DIR/minehost-dev"` com `XDG_RUNTIME_DIR` definido. No Windows, usar `.\bin\minehost-supervisor.exe -dir "$env:LOCALAPPDATA\MinehostDev"` com o perfil local disponível. Escolher sempre caminho absoluto e curto, fora de backups e de mundos reais. O diário fica na pasta indicada e a credencial temporária em `run/`. O diretório de execução do Fedora pode desaparecer ao encerrar a sessão. Este modo serve somente para desenvolvimento.

Aguardar o diagnóstico no terminal. A ausência de Rede e Partida integradas mantém `DEGRADED`. Se o diário tiver operações pendentes, esperar `RECOVERING` sem execução automática, alteração de reserva ou partida Java. Repetir o comando em outro terminal com o mesmo diretório e conferir a recusa. Encerrar o primeiro processo com Ctrl+C e confirmar que o diário permanece e o canal foi removido. Após queda inesperada, não apagar arquivos remanescentes sem confirmar a situação da instância e da partida.

Executar `go test -race ./cmd/minehost-supervisor` para conferir a consulta autenticada, recusa de outra instância antes de abrir o banco e preservação de uma pendência após reinício. O modo em primeiro plano dura até o sinal de encerramento. O ciclo automático de RF17 ainda depende dos serviços.

## Aceite e consulta de comandos no supervisor

Executar `go test -race -count=1 -run '^TestCommandReplay$' ./internal/supervisor`. O [teste](../../internal/supervisor/commands_test.go) usa SQLite real e autorização simulada. Exercita o serviço Go antes da integração com os métodos gRPC de início, parada e consulta de operação.

1. Submeter oito pedidos equivalentes em paralelo. Exigir um único aceite novo, com intenção e vínculo persistidos antes de permitir despacho.
2. Descartar a resposta e reabrir o banco. Consultar por `request_id`, repetir o comando e conferir o mesmo `operation_id`. Outro pedido de início ou parada da instalação deve aguardar enquanto o primeiro estiver pendente.
3. Simular conclusão no diário. Repetir o pedido e consultar pelo identificador da operação, sem reabrir a operação concluída.
4. Trocar a revisão base ou a sessão alvo e conferir o conflito. Recusar consulta e repetição após mudança de UID, instalação, projeto, grupo, mundo ou perda do papel.

A autoridade injetada deve revalidar o acesso em toda chamada. Só pedidos novos exigem preparação da revisão ou reserva atual. Uma pendência recuperada precisa de reconciliação. A prova não executa efeitos sobre o mundo.

## Partida simulada pelo canal local

Executar `go test -race -run '^TestSupervisorMatch$' ./tests/integration`. O [ensaio](../../tests/integration/supervisor_test.go) usa o cliente Go, o canal autenticado e SQLite. A autoridade, o coordenador e o Worker são simulados. Os arquivos ficam em diretórios temporários.

1. Antes de `RUNNING`, esperar `NOT_READY`. Simular uma disputa pela reserva. Conferir `FAILED` com `RESERVATION_REJECTED` e iniciar com novo pedido.
2. Repetir o início, alterar a base com o mesmo pedido e revogar o acesso à consulta. Esperar a operação original, conflito e recusa, respectivamente.
3. Parar pelo `session_id`. Perder a resposta do coordenador depois de publicar. O cliente consulta pelo pedido. A parada fica concluída e o `publication_id` identifica outra operação em `WAITING_RETRY`.
4. Repetir a parada e reabrir o diário. Antes da reconciliação, recusar novo início na instalação. Revogar o acesso e conferir que a versão da publicação permanece intacta.
5. Restaurar o acesso e abrir outra instância com controlador. Ajustar o relógio do teste para perto do prazo persistido. Consultar a operação pelo novo canal e conferir a conclusão pelo histórico após o prazo. Exigir um início, uma parada, um envio e uma publicação.

Com controlador injetado, o servidor verifica as publicações na abertura e após interrupção do publicador. Exige parada concluída da mesma sessão e revalida a autorização. Falha na verificação interrompe a rotina e sinaliza `DEGRADED`. Operações bloqueadas exigem intervenção. O executável de desenvolvimento ainda usa o canal de consulta sem controlador. Se o contexto do cliente expirar, guardar o identificador devolvido por `Submit` e usar `Lookup` com um novo contexto.

## Autorização do mundo no Firebase

Executar `go test -race -run '^TestAuthority$' ./internal/adapters/firebase`. O [teste](../../internal/adapters/firebase/authority_test.go) substitui o transporte HTTP. O adaptador usa a conta local, consulta o mundo e lê o papel do próprio membro. Se o papel estiver ausente, exige confirmação do proprietário pelo campo `ownerUid`. Recusar papel desconhecido ou `OWNER` no registro do membro, projeto divergente e mundo ausente. O ensaio não valida as regras no servidor, o login nem a elegibilidade da instalação.

## Seleção com Firebase emulado

Execute `task test:bootstrap` e confira `TestBootstrapCLI`. O teste compila a CLI e inicia o catálogo do supervisor em processo de teste com gRPC e SQLite temporários. Auth fornece a identidade fictícia de operador. O proprietário do grupo deve coincidir com o cadastro em `bootstrap/ownerUid` para permitir a leitura do estado.

Confira a seleção e a listagem do grupo e do mundo. Após reabrir o diário e o canal, `status` deve recuperar a revisão sem receber IDs. Após remover o operador, o mesmo comando deve sair com código 1 e `OPERATION_DENIED`. O login no navegador e o cofre exigem o ensaio separado abaixo.

## Login opcional no supervisor de desenvolvimento

Sem opções de autenticação o executável continua local. Para um ensaio externo autorizado, usar dois arquivos privados fora do repositório. O JSON de configuração Web do Firebase deve ter os campos de primeiro nível `projectId` e `apiKey`. O JSON OAuth Desktop deve conter `installed` do mesmo projeto. No Fedora, usar modo 0600 e ter `xdg-open` disponível. No Windows, restringir a pasta de credenciais ao usuário pelas permissões do sistema. O leitor dos JSONs externos não valida a ACL no Windows.

Após `task build:supervisor`, no Fedora com diretório de teste persistente e caminho curto, executar

```sh
cred="$HOME/.config/minehost/credentials"
./bin/minehost-supervisor -dir "$HOME/.minehost-dev" -firebase "$cred/firebase-web.json" -oauth "$cred/google-oauth.json" -login
```

No Windows PowerShell, ajustar a pasta privada de credenciais da instalação.

```powershell
$cred = "$env:LOCALAPPDATA\Minehost\credentials"
.\bin\minehost-supervisor.exe -dir "$env:LOCALAPPDATA\MinehostDev" -firebase "$cred\firebase-web.json" -oauth "$cred\google-oauth.json" -login
```

Conferir a confirmação no terminal. Encerrar com Ctrl+C e repetir sem `-login`, mantendo os caminhos. O supervisor lê o projeto e o UID em `firebase-account.json` no diretório privado e solicita renovação pelo cofre nativo. Uma pendência exige a conta original. Se houver pendências de contas diferentes, a seleção única fica bloqueada. O login não habilita comandos de partida. Com o banco configurado, o supervisor mantém a sessão para consultas e verifica a validade do token antes das leituras.

### Ensaios locais sem credenciais reais

- `go test -race -run '^TestLoginRestart$' ./cmd/minehost-supervisor` usa retorno HTTP local, serviços simulados e cofre em memória. Verifica a recusa da conta divergente antes de salvar, os campos da seleção e a renovação com rotação.
- `go test -race -run '^TestPrepareHosting$' ./internal/adapters/firebase` verifica a preparação pela leitura do catálogo M2A, com capacidade simulada. Exige revisão válida e grupo livre antes de conferir espaço. Falha de capacidade, base divergente, grupo ocupado e UID incorreto impedem o início. A preparação não reserva o mundo. O esquema M2A ainda não permite a parada de uma sessão em execução.

## Consulta do mundo por ID

Para habilitar `Client.GetWorld`, incluir no JSON Web o campo opcional `databaseURL` com a URL HTTPS da raiz do Realtime Database padrão do projeto. A integração aceita o banco `<projectId>-default-rtdb` nos domínios Firebase previstos pelo adaptador e o formato anterior `<projectId>.firebaseio.com`. Uma URL incompatível impede a inicialização autenticada. Sem o campo, o login continua disponível e a consulta responde `NOT_READY`.

Cada chamada usa os IDs explícitos de projeto, grupo e mundo. O supervisor obtém a revisão atual e confere novamente o papel da conta local. A resposta não muda a seleção de outros clientes nem reserva o mundo. Uma consulta bem-sucedida não substitui a autorização no início da partida.

Executar `go test -race -count=3 -run 'TestLoginRestart|TestAuthority$' ./cmd/minehost-supervisor ./internal/adapters/firebase`. O teste usa o canal local autenticado e HTTP simulado. Confere a recusa de banco de outro projeto, consulta antes da configuração, acesso como operador e revogação na chamada seguinte. Um projeto divergente retorna `INVALID_WORLD` e um ID de mundo malformado é rejeitado pelo cliente antes do envio.

## CLI de consulta

Executar `task build:cli` para compilar apenas a CLI ou `task build` para incluir o supervisor. Nenhum dos dois exige Wails ou npm. Conferir `./bin/minehost --help` e `./bin/minehost help status`. Os dois comandos de consulta usam `--dir` com a pasta absoluta da instalação, sem acrescentar `run`.

No Fedora, iniciar o supervisor local em um terminal. No segundo terminal executar a consulta com a mesma pasta.

```sh
task dev DIR="$HOME/.minehost-dev"
```

```sh
./bin/minehost supervisor status --dir "$HOME/.minehost-dev"
```

No Windows PowerShell, usar `task dev DIR="$env:LOCALAPPDATA\MinehostDev"` e `.\bin\minehost.exe supervisor status --dir "$env:LOCALAPPDATA\MinehostDev"`. Esperar `DEGRADED` com diário vazio. Encerrar o supervisor com Ctrl+C e repetir a consulta. Esperar `UNKNOWN` e código 1.

O modo local de `task dev` dispensa Firebase. Para uma consulta remota autorizada, iniciar o supervisor com as opções de login e banco descritas acima. Com os IDs do ambiente de teste, executar

```sh
./bin/minehost status --dir "$HOME/.minehost-dev" --project "$PROJECT_ID" --group "$GROUP_ID" --world "$WORLD_ID"
```

A CLI mostra revisão e papel. O estado da partida permanece `UNKNOWN` porque a consulta ainda não traz reserva, host ou endereço. A consulta tem prazo de 15 segundos. Sucesso retorna 0, falha na consulta retorna 1 e argumentos inválidos retornam 2. Conferir com `go test -race -count=3 ./cmd/minehost` sem Firebase externo.

## Seleção persistente por conta

A abertura do diário migra o SQLite para a versão 4. Usar uma pasta de desenvolvimento separada. Binários anteriores à migração recusam o banco atualizado.

Com o supervisor autenticado e o banco configurado, selecionar pelo ID do grupo no projeto atual e depois pelo UUIDv7 do mundo. Para o ensaio externo, usar apenas recursos de teste autorizados.

```sh
./bin/minehost --dir "$HOME/.minehost-dev" group select "$GROUP_ID"
./bin/minehost --dir "$HOME/.minehost-dev" world select "$WORLD_ID"
./bin/minehost --dir "$HOME/.minehost-dev" status
```

Fechar e reabrir o supervisor na mesma pasta e com a mesma conta. Conferir a seleção com `status`. A consulta com os três IDs explícitos continua disponível sem mudar a escolha. IDs parciais são recusados. Ao trocar de grupo, esperar `NO_WORLD` até selecionar outro mundo. Repetir a seleção do mesmo grupo preserva o mundo atual. A seleção não inicia hospedagem nem altera dados no Firebase.

Testar localmente com `go test -race -run 'TestSelection|TestSelectContext|TestLoginRestart' ./internal/adapters/sqlite ./cmd/...`. Os testes verificam a persistência após reabrir o banco, isolamento entre contas, reautorização, recusa de grupo divergente, repetição de pedido antigo e bloqueio desde o início até a publicação. Os testes executam comandos independentes no mesmo processo, com canal local real e acesso remoto simulado.

## Listagem de grupos e mundos

Com login e banco configurados no supervisor, executar em ambiente de teste autorizado

```sh
./bin/minehost --dir "$HOME/.minehost-dev" group list
./bin/minehost --dir "$HOME/.minehost-dev" group select "$GROUP_ID"
./bin/minehost --dir "$HOME/.minehost-dev" world list
```

A política M2A restringe as leituras por grupo. O supervisor usa como candidatos os IDs locais de criação, aceite de convite e seleção de grupo concluídos para o projeto e UID atuais. Consulta o papel de cada um, omite recusas e interrompe a listagem em falha de comunicação. Uma instalação nova pode mostrar lista vazia mesmo para uma conta com grupos em outro PC. Usar `group select ID` com um ID conhecido para conferir o acesso e registrar a seleção local.

Sem grupo selecionado, esperar `NO_SELECTION` em `world list`. Com o grupo selecionado, conferir o nome, o UUID e a revisão publicada. O catálogo M2A não fornece modo e versão. A lista usa a ordem dos IDs, mantém nomes iguais e não seleciona automaticamente um mundo. A leitura do nó de mundos está sujeita ao limite de 1 MiB do adaptador REST.

Para validar sem Firebase externo, executar `go test -race -run 'TestSelection|TestSelectContext|TestLoginRestart|TestWorlds' ./cmd/... ./internal/adapters/sqlite ./internal/adapters/firebase`. Conferir isolamento entre contas, revogação, lista vazia, nomes repetidos, caracteres de controle e rejeição de argumentos extras.

## Colagem manual de convite

O formato inicial da CLI é `minehost://group/PROJETO/GRUPO`. Usar apenas os dois IDs. Não incluir e-mail, papel, token ou parâmetros de consulta. O link identifica o destino. Cada emissão individual tem prazo próprio e só permite ingresso como OPERATOR.

1. Em uma instalação de teste, executar `./bin/minehost setup --dir "$HOME/.minehost-dev"` e colar o link quando solicitado. No Windows usar `.\bin\minehost.exe setup --dir "$env:LOCALAPPDATA\MinehostDev"`. Nenhum argumento recebe o link.
2. Conferir o projeto e o grupo antes de digitar `consultar`. Até essa confirmação a CLI não abre o canal. Nesta etapa o login continua separado no supervisor. Para consulta externa autorizada, o supervisor deve estar autenticado no projeto e com o banco configurado.
3. Conferir o papel e a data UTC da emissão mais recente sem decisão. O Firebase verifica o prazo no envio. Enter cancela. Digitar `aceitar` ou `recusar` apenas para confirmar a respectiva decisão. Recusar consome o convite. O aceite não seleciona o grupo automaticamente e não concede acesso ao Drive.
4. Após uma resposta incerta, consultar novamente pelo mesmo link para reconciliar o diário e executar `group list`. Um convite já consumido pode aparecer como indisponível. Somente a associação atual confirmada permite selecionar o grupo.

O identificador persistente da instalação fica em `installation.id` no diretório privado. A CLI recebe uma referência da emissão e o vencimento. A consulta por e-mail verificado fica no supervisor. O link permanente pode ser reutilizado em nova emissão. O pedido anterior não autoriza decidir sobre ela.

Sem recursos externos, executar `go test -race -run 'TestSetup|TestLoginRestart|TestInvites|TestLink|TestInvitationJournal' ./cmd/... ./internal/group ./internal/supervisor ./internal/adapters/firebase`. Os testes usam respostas simuladas inclusive para o vencimento. A abertura pelo sistema operacional e o login integrado ao assistente ainda não fazem parte do ensaio.


## Coordenador Firebase da hospedagem

O [ensaio do controlador C4](m3a-etapa-c.md#controlador-com-o-adaptador-firebase) substitui o coordenador e a autoridade simulados por adaptadores Firebase contra o emulador. Mantém o contrato L12 e a serialização do controlador, usando START/STOP/PUBLISH já persistidos no diário. O executável de desenvolvimento permanece em consulta; não habilitar hospedagem até compor Worker, rede e armazenamento verificado. O adaptador não recupera automaticamente início ou parada interrompidos antes da confirmação local. A captura final e o armazenamento verificado seguem o [contrato interno de captura](m3a-etapa-c.md#captura-final-e-objetos-verificados), sem alterações no gRPC público.


## Início, parada e consulta pela CLI

A CLI usa `Client.Submit` e `Client.Lookup`, com `start --base`, `stop SESSÃO` e `operation ID [--request]`. Exigir diretório absoluto, projeto, grupo e mundo explícitos. O início exige revisão UUIDv7; a parada exige sessão UUIDv4. Validar antes de acessar o canal. `--request-id` permite repetição segura: imprimir o ID antes do envio e recusar reutilização com parâmetros divergentes no supervisor. O prazo da CLI limita o acompanhamento, sem cancelar efeitos aceitos.

`TestMatchCommandValidation` cobre argumentos, identificadores e ajuda; `TestMatchCommandsUnavailable` confere NOT_READY e a orientação de consulta. `operation` é uma leitura: código zero significa registro encontrado, não sucesso da operação. A parada apresenta o ID de publicação separadamente para evitar confundir STOP concluído com PUBLISH concluído.

O trecho CLI de `TestBootstrapController` compila o executável, abre IPC autenticado com controlador injetado e usa os adaptadores Firebase e de armazenamento verificado. Iniciar, repetir o mesmo pedido e consultar por solicitação deve produzir uma única inicialização. Trocar a base mantendo o pedido deve retornar REQUEST_MISMATCH sem escrita. Perder a resposta da publicação deve permitir consultar WAITING_RETRY pelo ID da publicação; repetir STOP não deve salvar nem enviar novamente. Fechar o canal, reabrir SQLite e reconstruir o controlador deve concluir somente o diário. Revogar o operador deve impedir tanto a consulta quanto um novo início. Executar pelo comando bootstrap do [roteiro C4](m3a-etapa-c.md#ensaio-c4-reproduzível), com detector de corrida.

Esse ensaio usa o binário CLI, mas o supervisor fica composto no processo de teste. Não habilita hospedagem no executável de desenvolvimento, não cria JVM e não aprova Windows nativo ou serviços externos reais.
