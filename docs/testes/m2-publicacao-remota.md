# M2 — Publicação remota

[Entrega M2B](../plano-implementacao/m2/M2B-drive.md) · [Estratégia de testes](README.md) · [Política de armazenamento](../armazenamento-e-elegibilidade.md)

## M2B — Cálculo de capacidade

As regras da D09 e da D20 ficam em `internal/storage/capacity.go`. Elas recebem medidas já obtidas e não consultam disco, Drive ou SQLite. Na raiz, executar o comando abaixo no Fedora ou no Windows.

```sh
go test -count=1 -v ./internal/storage
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA77 | Margem mínima e percentual, arredondamento e exemplo de 18,25 GB locais e 7,5 GB no Drive | O chamador informa as etapas e omite a cópia anterior já contabilizada |
| CA31 | Menor saldo entre cota global, grupo e Drive. Saldo exato, déficit de um byte e saldo desconhecido | Medidas fictícias. Privacidade das cotas e bloqueio antes da reserva dependem da integração |
| CA79 | Cinco estados, com limites de 100% e 120% inclusive | Oscilação ao longo do tempo e reação durante a partida pendentes |

Os pisos de criação da CA78 estão definidos como constantes. A verificação antes da reserva e após a geração do mundo depende da integração.

## M2B — Reservas de bytes

O [diário](../diario-local.md) guarda as cotas e os objetos em `internal/adapters/sqlite/reservation.go`. O saldo é conferido e reservado na mesma transação, antes do envio. A operação correspondente já precisa existir no diário.

```sh
go test -count=1 -v ./internal/adapters/sqlite
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA31 | Vinte reservas simultâneas por duas conexões ao mesmo banco. Só quatro cabem, com o orçamento final preservado. Cotas isoladas por grupo e limite global comum | Uma instalação. A mesma conta usada em outro PC não compartilha as reservas |
| CA32 | Reserva mantida após reabrir o banco, repetição sem novo desconto, confirmação e liberação idempotentes | Interrupção de envio real e `retry` pendentes |
| CA27 | Migração da versão 1 para a 2 preserva a operação. Versão futura recusada | Execução nativa no Windows pendente |

**Regras para a integração.** Manter `RESERVED` enquanto o resultado for incerto, inclusive com objeto incompleto no Drive. Chamar `ReleaseBytes` somente após confirmar que o arquivo não ocupa espaço. Registrar em `ObservedAt` o instante anterior à consulta do Drive. Uma confirmação posterior a ele continua descontada, para não contar com espaço já usado. O Drive pode atualizar a cota com atraso, a verificar no L08.

## M2B — Extração segura

O pacote `internal/adapters/ziparchive` confere tamanho e SHA-256, valida todas as entradas e só depois extrai em uma pasta temporária ao lado do destino. O destino precisa estar ausente e só aparece ao final. As restrições de nomes do Windows valem também no Fedora.

```sh
go test -count=1 -v ./internal/adapters/ziparchive
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA03 | Alteração de cada byte e cópia truncada recusadas. Destino existente preservado e nenhuma sobra após falha | Download real e bloqueio da inicialização dependem da integração |
| CA11 | Travessia, caminhos absolutos, links, nomes reservados e colisões de maiúsculas recusados antes de gravar | Recusa do coordenador para UID sem permissão pertence à M2A |
| RNF02 | Limites de bytes e entradas, CRC, tamanhos falsos e ZIP64 com mais de 65.535 entradas | Arquivo individual acima de 4 GB pendente |

**Regras para a integração.** Passar em `Required` o caminho de `level.dat` conforme a estrutura da captura, ainda a definir em M3B. Antes da partida, selecionar no diário a pasta verificada da sessão e preservar a anterior (CA14). Em `TestHostReservation`, reabrir o diário após `LOCAL_ACTIVE` e conferir a mesma pasta sem repetir a gravação. Alterações locais ou perda da reserva devem bloquear a partida. Após uma queda, pastas `.extract-*` podem ser descartadas quando nenhuma extração estiver em curso. O supervisor deve fornecer o hash do perfil local e os caminhos exatos em `AllowedFiles`, incluindo o `level.dat` obrigatório. Nunca construir essa lista a partir das entradas do ZIP recebido. A geração da lista para mundos reais, incluindo arquivos dinâmicos e inventários por UUID, e a identidade interna do mundo continuam pendentes.

**Perfil e conteúdo da captura.** Em `TestHostReservation`, trocar o hash local e conferir a recusa antes do download. Em `TestArchiveRequiresLocalPermission`, incluir entradas fora da lista em um ZIP com tamanho e hash corretos. Conferir a recusa antes da escrita e também na reconciliação. Pastas explícitas precisam ser ancestrais de arquivos permitidos. A comparação distingue maiúsculas de minúsculas.

## M2B — Identidade do objeto e reenvio

O chamador escolhe o `objectId` e o registra no diário antes do envio. `Upload` recebe esse ID e recusa sobrescrever um objeto existente. A publicação consulta se o objeto está ausente, incompleto ou verificado antes de reenviar.

```sh
go test -count=1 -v ./internal/adapters/filesystem ./tests/integration
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA23.2 | Envio interrompido no meio, troca do objeto, reabertura do banco e resposta perdida. Uma única revisão aponta para o objeto verificado | Coordenador em memória e arquivos locais. Migração entre titulares pendente |
| CA04 | Falha durante o envio preserva a revisão anterior e bloqueia o outro host até a publicação | Corte de rede real no L08 |
| RF73 | ZIP de dados já comprimidos, maior que o conteúdo original, aceito | Tamanho extraído ainda não consta da intenção de publicação |

**Regras para a integração.** Informar ausência somente com confirmação do Drive. Falha de rede ou de acesso deve voltar como erro, sem trocar o objeto. Reservar bytes para o objeto substituto e manter a reserva do descartado até confirmar que ele não ocupa espaço.

## M2B — rclone privado

O pacote `internal/adapters/rclone` baixa o rclone v1.76.1 para uma pasta do Minehost. Versão, tamanhos e hashes ficam fixos no código para Linux e Windows, em amd64 e arm64. A assinatura do SHA256SUMS oficial foi conferida com a chave `FBF737ECE9F8AB18604BD2AC93935E02FF3B54FA`, publicada na [página de assinatura do rclone](https://rclone.org/release_signing/). O primeiro comando usa servidores locais. O segundo baixa cerca de 32 MB.

```sh
go test -count=1 -v ./internal/adapters/rclone
task test:rclone
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA37.1 | Outro rclone no PATH ignorado e intacto. Retomada após interrupção, pacote adulterado recusado e versão anterior preservada | Configuração externa e consentimento dependem da integração com o cofre e o Drive |
| RF02.1 | Download oficial executado em Linux amd64. Uso posterior sem rede | Progresso ainda sem CLI ou GUI. Fonte alternativa `downloads.rclone.org` não exercitada |

**Atualizar a versão.** Conferir a assinatura do novo SHA256SUMS, recalcular o hash dos executáveis e trocar versão e valores juntos em `release.go`. Repetir `task test:rclone` nos dois sistemas.

## M2B — Configuração criptografada do rclone

Cada instalação tem uma senha aleatória de 256 bits no cofre do sistema e um arquivo de configuração exclusivo. O Minehost cria o arquivo já criptografado, no formato do rclone. Sem isso, o rclone ignoraria a senha e gravaria as autorizações em texto puro. Uma configuração sem criptografia é recusada a cada comando.

```sh
go test -count=1 -v ./internal/adapters/rclone ./internal/adapters/keyring
task test:rclone
task test:vault
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA54 | Credencial fictícia gravada pelo rclone oficial permanece criptografada e fora das mensagens de erro. Variáveis `RCLONE_*` externas ignoradas | Verificação de logs, backups e ambiente do Java depende do supervisor |
| CA55 | Cofre bloqueado, senha ausente ou trocada preservam o arquivo e não geram outra senha. Uso normal após o desbloqueio | Partida, expiração do Google e reenvio pendentes |

**Entrega da senha.** O rclone recebe a senha pelo ambiente do próprio processo, legível apenas pela mesma conta do sistema. Argumentos e arquivos não a contêm. O Java não herda esse valor. Passar o `client_secret` do Google por argumento o exporia. Definir outro canal na autorização do Drive.

**Senha perdida.** O arquivo não pode ser recuperado. Preservá-lo, orientar o desbloqueio do cofre e, se confirmada a perda, pedir nova autorização do Google. Os arquivos no Drive não dependem dessa senha.

## M2B — Espaço livre do disco

O pacote `internal/adapters/disk` mede o volume de uma pasta, mesmo antes de ela existir, e alimenta as regras da D09 em `internal/storage/disk.go`. A saída do teste mostra o volume e o espaço livre, para comparar com o sistema.

```sh
go test -count=1 -v ./internal/adapters/disk ./internal/storage
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA77 | Exemplo de 18,25 GB aplicado a uma medição, com déficit de um byte recusado | Etapas reais dependem da captura em M3B |
| CA78 | Piso de 5 GB conferido antes da criação | Bloqueio antes da reserva e revalidação após gerar o mundo pendentes |
| CA79 | Medição ausente ou inválida tratada como desconhecida, sem liberar a hospedagem | Consulta a cada 30 segundos e avisos dependem do supervisor |

**Volumes.** No Fedora, `/` e `/home` em btrfs contam como o mesmo volume, conferido com um exemplo de montagem. No Windows, a identidade é o GUID do volume. Pastas de rede e unidades criadas com `subst` podem ficar sem medição, o que bloqueia o início. Somar as pastas do mesmo volume antes de calcular o pico.

## M2B — Objetos pelo rclone

O adaptador em `internal/adapters/rclone/objects.go` implementa o contrato de armazenamento com comandos sobre arquivos individuais. Os testes locais usam um simulador. `task test:rclone` repete o ciclo com o rclone oficial e uma pasta local como destino, sem conta Google.

```sh
go test -count=1 -v ./internal/adapters/rclone
task test:rclone
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA04 | Processo interrompido durante o envio, objeto parcial identificado e cópia anterior preservada | Rede real, cota e autorização do Drive no L08 |
| CA03 | Releitura completa com tamanho e SHA-256. Download adulterado recusado sem deixar temporário | Inicialização com a cópia baixada pendente |
| RNF03 | Objeto existente nunca sobrescrito e nenhum uso de `sync` | Envios simultâneos do mesmo ID dependem do diário |

**Ausência confirmada.** O rclone devolve o mesmo código para pasta inexistente e raiz inacessível. O adaptador consulta a raiz antes de informar ausência. As demais falhas voltam como resultado não confirmado e exigem nova consulta.

**Diferenças do Drive a verificar no L08.** Nomes repetidos na mesma pasta, tratados como divergência. ID físico preenchido e mantido. Exclusão sem passar pela lixeira. Arquivo parcial invisível ou ausente após interrupção. Classificação de falta de cota, acesso negado e falha de rede, hoje reunidas em resultado não confirmado.

O ensaio local não cobre autorização OAuth, cota real nem reconciliação com objetos enviados por outros PCs.

## M2B — Transferências entre contas autorizadas

A hipótese de CA30 é que duas contas editoras da mesma pasta privada do Meu Drive conseguem alternar o envio e a leitura da mesma amostra. Usar somente uma pasta descartável autorizada. O teste cria objetos de teste e o remetente exclui definitivamente cada amostra verificada. Diretórios vazios e arquivos de operações inconclusivas podem permanecer.

### Preparação sem transferência

Usar uma sessão gráfica com navegador padrão e cofre nativo desbloqueado. Confirmar no Meu Drive que a pasta é privada, descartável e compartilhada individualmente com as duas contas editoras. Usar apenas o ID após `/folders/`, sem URL ou parâmetros. Nunca usar a raiz, um Drive institucional ou uma pasta de mundos reais.

O comando [tests/drive](../../tests/drive/main.go) espera o JSON original de aplicativo para computador do projeto `minehost-augusto` em `minehost/credentials/google-oauth.json` no diretório de configuração do usuário. No Fedora, usar `~/.config` ou `$XDG_CONFIG_HOME` e permissão 0600, sem link simbólico. No Windows, usar `%AppData%` e restringir a ACL ao perfil. Excluir credenciais e configurações dos backups e da sincronização. O escopo [drive](https://rclone.org/drive/#drive-scope) permite acesso amplo à conta. O `root_folder_id` configura a raiz do remoto sem restringir a concessão OAuth.

No Fedora, em Bash, substituir o marcador e executar

```bash
export MINEHOST_TEST_FOLDER_ID='ID_DA_PASTA_DESCARTAVEL'
task setup:drive
```

No Windows, em PowerShell, substituir o marcador e executar

```powershell
$env:MINEHOST_TEST_FOLDER_ID = 'ID_DA_PASTA_DESCARTAVEL'
task setup:drive
```

A tarefa inclui a instalação privada, também disponível separadamente em `task setup:rclone`. O instalador reutiliza a versão verificada em `minehost/m2b/minehost-augusto/bin`. O diretório pai mantém o UUID da instalação de ensaio e um arquivo cifrado novo por tentativa. A senha fica no cofre. Executar uma preparação por vez. O rclone abre o navegador primeiro para `m2ba` e depois para `m2bb`. Selecionar contas diferentes, conferindo cada identidade no consentimento. Se necessário, trocar a conta no navegador. O prazo conjunto é de dez minutos. Em caso de falha, conferir navegador, cofre e permissões antes de repetir. Arquivos de tentativas anteriores podem conter autorizações válidas e permanecem cifrados. Uma nova tentativa não revoga as anteriores.

Após consultar a cota pelo rclone, a preparação usa o token de cada remoto em memória para consultar [about.get](https://developers.google.com/workspace/drive/api/reference/rest/v3/about/get) e [files.get](https://developers.google.com/workspace/drive/api/reference/rest/v3/files/get). Confere identidades distintas e o mesmo ID de pasta do Meu Drive fora da lixeira. Cada conta deve poder listar e adicionar arquivos. A lista de [permissões](https://developers.google.com/workspace/drive/api/reference/rest/v3/files) deve estar disponível para pelo menos uma conta, conter apenas usuários individuais e identificar as duas contas como proprietária ou editora. Se nenhuma puder conferir o compartilhamento, incluir o proprietário no ensaio. O rclone continua responsável pelo consentimento e pela renovação.

Para validar sem transferência, executar `task setup:drive` com uma conta autorizada e outra sem acesso à pasta ou somente leitora. Mesmo com OAuth concluído, a preparação deve falhar sem imprimir as sete variáveis. Variáveis de uma execução anterior podem continuar no terminal. Em uma sessão limpa, repetir com duas contas editoras e conferir o sucesso. Registrar apenas o resultado por sistema. A consulta de metadados não comprova escrita real nem vínculo com o Firebase. O ensaio de transferência repete a verificação antes do primeiro envio.

### Execução somente com autorização explícita

1. Copiar as sete atribuições impressas pela preparação para a sessão local. Conferir as permissões da pasta e o destino antes de autorizar o ensaio. A preparação não define a confirmação.
2. No ambiente local, definir `MINEHOST_TEST_RCLONE_ROOT` com a pasta que contém o diretório da versão instalada, `MINEHOST_TEST_RCLONE_CONFIG` com o caminho da configuração e `MINEHOST_TEST_INSTALLATION_ID` com o identificador usado no cofre. Informar em `MINEHOST_TEST_CLIENT_ID` o identificador público do cliente OAuth do proprietário, comum aos dois remotos. Definir `MINEHOST_TEST_REMOTE_A` e `MINEHOST_TEST_REMOTE_B` com os nomes dos remotos sem dois-pontos e `MINEHOST_TEST_FOLDER_ID` com o ID esperado da pasta. Nunca exportar senhas ou tokens.
3. Apenas para a execução autorizada, definir `MINEHOST_TEST_DRIVE=CONFIRMO_PASTA_DESCARTAVEL` e executar `task test:drive`. Remover a confirmação do ambiente ao terminar. Conferir o UUID do mundo descartável antes de investigar qualquer resíduo.
4. Exigir leitura idêntica nos dois sentidos. O teste descarta a resposta de envio e recupera a referência por UUID, tamanho e SHA-256. Registrar sistema, versão, commit e resultado sem dados das contas. Em falha, inspecionar a pasta antes de repetir. Cada execução cria outro UUID.

O teste local `TestTransferBetweenHosts` usa dois clientes simulados. O corte real de rede e a perda da confirmação do Firebase continuam no L08.

## Publicação e leitura com dois diários

Executar `go test -count=1 -run 'TestInitialPublication|TestHostReservation' ./internal/adapters/firebase`. A hipótese é que o segundo host consiga ler exatamente a revisão confirmada pelo primeiro após falhas de envio e de confirmação. Usar ZIP e bancos temporários, com chamadas Firebase simuladas e armazenamento local.

1. Interromper o primeiro objeto, simular autorização revogada na releitura e conferir que a reserva de bytes continua pendente, sem novo envio ou histórico publicado.
2. Recuperar o acesso e corrigir o saldo. Confirmar um novo objeto com a mesma revisão, perder a resposta da publicação e reabrir o diário. Exigir uma única publicação e preservar o objeto incompleto.
3. Entregar o estado produzido ao segundo host com outro UID, instalação, sessão e banco. Recusar saldo insuficiente e arquivo adulterado. Após restaurar os bytes de teste, conferir a extração e a ativação local mesmo após reabrir o segundo diário.

### L08 — Mundo existente e corte TCP local

Executar `task test:l08:local` para os dois ensaios locais ou `go test -count=1 -run '^TestL08ExistingWorld$' ./tests/integration` para exercitar somente o [mundo existente](../../tests/integration/l08_test.go). O teste usa o publicador de sessão, o coordenador em memória, dois diários SQLite e arquivos temporários. Não precisa de conta Google. Os checkpoints são operações concluídas no diário com arquivos de teste associados.

1. Partir da revisão `first` e de dois checkpoints. Fechar a conexão TCP em `127.0.0.1` após enviar metade da captura. O receptor deve detectar o fim prematuro e manter o prefixo. Exigir a mesma reserva em `UPLOADING`, a revisão anterior legível e o segundo host bloqueado.
2. Reabrir o diário e avançar cinco segundos no relógio de teste. Exigir outro objeto para a revisão `second`, com `first` como base. Simular a perda da confirmação depois de o coordenador gravar a revisão e liberar a reserva.
3. Reabrir o SQLite, avançar mais cinco segundos e retomar duas vezes. Conferir uma publicação, dois envios contando o parcial, os cinco arquivos esperados e os mesmos registros dos checkpoints. A primeira revisão, os checkpoints e o prefixo interrompido devem continuar idênticos.

O corte TCP ocorre entre o remetente e o receptor do teste na mesma máquina. A publicação de checkpoints remotos, as regras Firebase para revisões posteriores e a interrupção da conexão do rclone com o Google ficam fora deste cenário.

### L08 — Primeira publicação com interrupções

O [ensaio](../../tests/firebase/l08_test.go) usa Auth e Realtime Database locais do projeto fictício `demo-minehost`, regras de M2A e um diário SQLite temporário. Usa a reserva e o publicador do Minehost, com elegibilidade inicial simulada. Não iniciar em paralelo com outro emulador nas mesmas portas.

- Para repetir sem Google, usar `task test:l08:local`. O armazenamento é temporário e o ID físico é simulado.
- Para usar o Drive, preparar as sete variáveis com `task setup:drive`. Somente após autorizar o corte e a exclusão definitiva da amostra em pasta descartável, definir `MINEHOST_TEST_DRIVE=CONFIRMO_PASTA_DESCARTAVEL` e `MINEHOST_TEST_L08=CONFIRMO_CORTE_E_LIMPEZA` apenas para `task test:l08`. O ensaio registra UUIDs aleatórios, tamanho e SHA-256. Conferir esses identificadores em caso de falha antes de repetir. Cada execução usa outro mundo e o diário temporário não sobrevive ao término do teste.

1. Enviar um ZIP com 16 MiB de dados fictícios sem compressão. Após 12 MiB na entrada, injetar uma falha de leitura que cancela o processo de envio. A quantidade lida não mede os bytes recebidos pelo Drive. Conferir a sessão em `UPLOADING`, a reserva de bytes e a ausência de mundo publicado.
2. Reabrir o SQLite e retomar. Se o objeto estiver ausente, reutilizar o UUID. Se estiver incompleto, exigir outro UUID com a mesma revisão e manter a reserva do parcial. O ensaio não exclui objetos parciais.
3. Descartar a resposta HTTP de sucesso do emulador após a gravação da publicação. Exigir `FREE`, uma revisão no histórico, nenhum checkpoint e diário ainda pendente de confirmação.
4. Reabrir o diário e retomar duas vezes sem fornecer os bytes. Exigir a mesma ETag, nenhuma nova escrita ou envio, e operações concluídas. Conferir o tamanho e o SHA-256 pela segunda conta antes de excluir apenas a amostra verificada. Podem restar diretórios vazios.

### Cobertura pendente de L08

Com a dupla e recursos descartáveis autorizados, repetir os cortes separadamente no Drive antes do fim do envio e no Firebase após a gravação. Registrar antes e depois de cada retomada a fase, a reserva, a revisão base, o objeto, o tamanho, o hash, o head e as contagens de histórico e checkpoints. Usar identificadores fictícios nas evidências. Exigir que a última cópia válida permaneça disponível, que um envio parcial receba outro objeto e que a confirmação perdida não gere outro envio ou registro. A prova local da primeira revisão não cobre uma revisão anterior real nem checkpoints remotos.
