# Minecraft Java com hospedagem alternada entre Fedora e Windows

Especificação de requisitos v1.0 • 20/12/2026 • Entrega para implementação pelo Codex

[Diagrama de responsabilidades do Minehost](diagramas/responsabilidades.md)

## 1. Resultado esperado

Augusto e um amigo querem jogar juntos ou em horários diferentes no mesmo mundo. Qualquer um deve conseguir assumir a hospedagem após o encerramento e a publicação da sessão anterior, mesmo com o outro computador desligado. Quem já está hospedando pode fechar o cliente e deixar o servidor dedicado rodando para o amigo enquanto o PC estiver ligado.

**Cenário de referência.** Augusto constrói uma casa no Fedora, guarda três diamantes num baú e encerra a sessão. Assim que aparecer “Publicado e liberado”, pode desligar o PC. O amigo inicia no Windows, encontra a casa, retira um diamante e sai. Na próxima sessão no Fedora, o baú contém dois diamantes e cada jogador mantém seu próprio inventário, posição e progresso.

A troca desconecta os jogadores. A duração depende do tamanho do mundo e da conexão. Se um computador cair antes de enviar a sessão, o progresso mais recente pode existir apenas nele.

## 2. Escopo e decisões propostas

| Tema | Decisão para o MVP |
|---|---|
| Ambientes | Fedora Workstation 45 e Windows 10/11, com execução nativa em ambos. Validar versões compatíveis na instalação. |
| Jogo | Minecraft Java Edition Vanilla, servidor dedicado, contas autenticadas, lista de acesso restrita. |
| Configuração inicial | Solicitar versão exata do jogo, nomes dos jogadores, nome do mundo, memória por máquina e criação ou importação. Exigir aceite explícito da EULA por operador. |
| Java gerenciado (D22) | Managed Runtime é o único modo do MVP. O Minehost provisiona Java e JAR oficial no Fedora e Windows. Seleção manual de Java externo fica para o pós-MVP (D23). |
| Execução (D06 aprovada) | O supervisor em Go solicita ao auxiliar local que inicie o JAR oficial do Minecraft em processo Java separado, sem Docker ou WSL2. Usar diretório local próprio por grupo e mundo, versão fixa do jogo e Java compatível. |
| Rede | Tailscale instalado nos PCs participantes e comunicação restrita ao grupo ativo. Porta TCP 25565 configurável. |
| Persistência | Diretório de trabalho local e cópias completas versionadas em pasta privada compartilhada no Google Drive via rclone. |
| Autenticação do Drive (decidida) | Usar OAuth 2.0 com um único cliente de aplicativo para computador criado no projeto Google Cloud do proprietário, no Standard Tier gratuito. Publicar o aplicativo OAuth em produção para uso pessoal (D30). Cada operador autoriza sua conta Google individualmente. Desativar o uso do cliente padrão do rclone. |
| Persistência local (D03) | SQLite local para diário, catálogo de revisões, sessões e eventos. Sem arquivos JSON para esses dados. JSON Lines permanece restrito aos logs técnicos. |
| Acesso aos dados (D14) | GORM no adaptador SQLite com migrations versionadas. Driver inicial em Go puro `github.com/glebarez/sqlite`, sujeito a testes de compatibilidade e durabilidade. |
| Checkpoints (D16) | Cópias remotas a cada 15 minutos de partida no MVP. Preservar a publicação final após parada segura. |
| Permissões (D18) | [Matriz de permissões](matriz-permissoes.md) com papéis exclusivamente por grupo, sem exceções por mundo. A hospedagem temporária não altera o papel do membro. |
| Grupos (D17) | Cada grupo tem seus próprios membros, permissões, mundos e pasta privada no Drive. |
| Mundos (D13) | Vários mundos Vanilla por grupo, com versão registrada por mundo. No MVP, somente [Minecraft Java Edition 26.4](https://www.minecraft.net/en-us/article/minecraft-java-edition-26-4) (D05). Uma hospedagem por grupo e no máximo uma por instalação. Mods em avaliação após o MVP (D15). |
| Coordenação | Firebase Realtime Database via REST com Firebase Authentication. Um projeto por proprietário, com reservas e permissões independentes por grupo (D04). |
| Arquitetura (D01 aprovada) | Monólito modular em Go com arquitetura hexagonal. O núcleo define os casos de uso, as regras de sessão e as portas. Adaptadores implementam as integrações com Firebase, processo Java, rclone e Tailscale. |
| Supervisor (D02 aprovada) | Processo nativo independente, iniciado pelo mesmo executável Go, com tarefas concorrentes em goroutines e comunicação local autenticada. Um processo por PC reúne Rede e Partida com ciclos independentes (D12 aprovada). |
| Controle do Java (D24 aprovada, opção B) | Um processo auxiliar local do mesmo executável Go inicia o Java e mantém seu console e logs independentemente do supervisor. Assim, o supervisor pode reiniciar sem perder os canais do Java nem abrir uma porta administrativa. RCON permanece desligado. |
| Minehost Client (D25 aprovada) | CLI e GUI incorporam o mesmo pacote Go para evitar duplicação da comunicação e manter comportamentos equivalentes. A GUI chama o cliente diretamente, sem executar a CLI. Cada interface cuida da entrada e da apresentação. O supervisor valida permissões e coordena a sessão e o auxiliar da JVM. |
| Interfaces (D11) | GUI desktop no MVP com prioridade no Windows e CLI independente. Toda operação da GUI deve ter equivalente na CLI, que funciona sem instalar a GUI. Tecnologia e escopo adicional da GUI em discussão. |
| Elegibilidade (D20) | [Alternativa A](armazenamento-e-elegibilidade.md) no MVP. Cada host usa a própria conta. Armazenamento delegado (D21) fica para depois do MVP. |
| Custos | Evitar servidor pago permanente. Documentar limites e cotas de armazenamento e serviços. Não ativar cobrança automaticamente. |

**Fora do MVP** — Bedrock, mods, plugins, troca sem desconexão, hospedagem 24 horas, fusão de mundos divergentes, painel web e sincronização contínua dos arquivos em uso. Não converter automaticamente mundos single-player. A importação inicial aceita a pasta de um servidor Java Vanilla compatível já encerrado.

## 3. Experiência de uso

Usar o nome provisório `minehost`. Os exemplos representam a interface a implementar.

| Comando | Comportamento obrigatório |
|---|---|
| `minehost group list` / `minehost group select ID` | Listar grupos autorizados e selecionar o contexto local. Mostrar o grupo e o mundo antes de qualquer alteração. |
| `minehost setup` | Configura a máquina e autentica o operador. Permite criar o grupo ou entrar em um grupo existente. |
| `minehost doctor` | Testa dependências, permissões, cofre, credenciais, conectividade, espaço e porta. Informa como corrigir cada falha. |
| `minehost init --new` ou `minehost init --from DIRETORIO` | Inicializa o mundo uma única vez. Recusa substituir um mundo inicializado. |
| `minehost status` | Exibe estado remoto, host, endereço, revisão publicada, horário e pendências locais. Distingue indisponibilidade de servidor livre. |
| `minehost world list` / `minehost world select ID` | Listar mundos, modos, versões e revisão atual ou selecionar um mundo localmente. |
| `minehost storage status` / `minehost storage usage --world ID` | Consultar saldos pessoais, consumo por grupo e utilização por mundo. |
| `minehost storage quota set VALOR [--group ID]` / `minehost storage reserve set VALOR` | Ajustar limite global ou contribuição por grupo e reserva mínima pessoal. |
| `minehost start` | Confirma elegibilidade, reserva o mundo, baixa a revisão publicada, valida, inicia e informa o endereço após o servidor ficar pronto. |
| `minehost link` / `minehost unlink` | Vincular ou desvincular o próprio perfil Minecraft no grupo selecionado (RF09.3). |
| `minehost requests list` / `minehost requests approve ID` / `minehost requests deny ID` | Listar e decidir pedidos da partida como host atual. Mostrar ação, solicitante, mundo e consequências antes de confirmar. |
| `minehost join` | Exibe o endereço do host ativo para usar em Multiplayer → Conexão direta. Não abre outro servidor. |
| `minehost stop` | Avisa os jogadores, encerra, envia, verifica, publica e libera. Só o host atual pode executar. |
| `minehost retry` | Retoma publicação interrompida sem reiniciar o jogo ou substituir dados novos. |
| `minehost history` | Lista revisões, autor, data, tamanho, integridade conhecida e origem de restaurações. |
| `minehost restore REVISAO` | Valida uma cópia anterior e publica seu conteúdo como nova revisão após confirmação. |
| `minehost recover` | Diagnostica sessão órfã e oferece recuperação guiada com riscos explícitos. |

Toda mensagem ao jogador deve estar em português. Em caso de disputa, mostrar “Servidor ativo no PC de Augusto. Entre em 100.x.y.z:25565” ou “O outro PC está preparando o mundo. Aguarde”. Em falha de envio, mostrar “Sessão salva neste PC. Envio pendente. Execute minehost retry antes de trocar de host”.

### Administração local obrigatória na CLI

| Comando | Comportamento |
|---|---|
| `minehost n-supervisor start` / `minehost n-supervisor stop` | Iniciar ou encerrar o monitoramento local da rede. Preservar a conexão do Tailscale e qualquer hospedagem ativa. |
| `minehost n-supervisor status` / `minehost n-supervisor peers` | Mostrar conectividade, participantes alcançáveis, latência e host conhecido com horário da última atualização. |
| `minehost n-supervisor logs` | Exibir apenas eventos de rede. |
| `minehost s-supervisor status` / `minehost s-supervisor players` | Mostrar fase da sessão local e jogadores conectados. Indicar quando este PC não hospeda. |
| `minehost s-supervisor metrics` / `minehost s-supervisor history` | Mostrar recursos do servidor ou consultar o histórico de revisões de `minehost history`. |
| `minehost s-supervisor logs` | Exibir apenas eventos de gerenciamento da partida local. |
| `minehost supervisor status` | Informar se o processo local está ativo, PID, tempo de execução e sessão associada, se houver. |
| `minehost supervisor health` | Mostrar o diagnóstico do supervisor e de cada dependência, distinguindo falha de estado desconhecido. |
| `minehost supervisor metrics` | Mostrar consumo de CPU, memória e número de goroutines do supervisor. |
| `minehost supervisor logs` | Consultar o histórico local do supervisor, inclusive após encerramento ou falha. |
| `minehost logs` | Consultar os logs do Minecraft separados dos registros do supervisor. Aceitar `-f` e `--follow`. |
| `minehost supervisor restart` | Reiniciar apenas o supervisor, preservando o servidor, a reserva e os jogadores conectados. Recusar se não for possível garantir uma transferência segura de controle. |

Para `minehost supervisor logs` (visão conjunta), `minehost n-supervisor logs` e `minehost s-supervisor logs`, implementar `-f` ou `--follow` para acompanhar, `--tail 50` para limitar as últimas linhas, `--since 30m` para o intervalo recente, `--level warn` para gravidade mínima, `--module firebase` e `--session ID` para filtrar e `--json` para saída estruturada. Permitir combinar filtros. Ctrl+C durante o acompanhamento encerra apenas a visualização.

## 4. Requisitos funcionais

### Instalação e primeiro uso

- **RF01** — Identificar cada operador por UID autenticado e cada instalação por UUID persistente. Usar contas individuais. Validar acesso dos operadores do grupo à mesma pasta do Drive pelo ID e ao mesmo grupo remoto por teste de leitura e escrita de objeto descartável.
  - Habilitar a Google Drive API no projeto do proprietário e configurar a tela de consentimento para os operadores autorizados. Em cada PC, preencher `client_id` e `client_secret` do cliente próprio no rclone e definir `root_folder_id` com o ID da pasta compartilhada. Se faltar a configuração OAuth própria, interromper a configuração e orientar o operador.
  - Deixar o rclone gerenciar a autorização e a renovação dos tokens. Proteger o arquivo de configuração local e excluir segredos e tokens do repositório, dos logs, do perfil compartilhado e dos backups. Manter a autenticação do Firebase independente.
- **RF02** — Diagnosticar o runtime gerenciado e o JAR do perfil, indicando downloads necessários sem exigir Java global. Verificar o rclone, Tailscale, acesso ao coordenador, espaço livre, versão e configuração. Não exigir que o PC do amigo esteja ligado. Testar conectividade entre pares quando ambos estiverem online.
- **RF03** — Na criação, reservar o grupo atomicamente antes de gerar ou importar dados. Criar a revisão inicial com servidor parado e validar a leitura remota. O segundo computador apenas adere ao grupo. Se a inicialização falhar, oferecer retomada sem criar outro mundo.
- **RF04** — Compartilhar perfil de jogo versionado com versão, hash do JAR oficial e versão compatível do Java, nome da pasta do mundo, dificuldade, modo, whitelist e parâmetros comuns. Manter memória, caminhos, credenciais e IP específicos em cada PC. Recusar perfil incompatível antes de abrir o mundo.

### Sessões

- **RF05** — Antes de iniciar, verificar pendências locais e elegibilidade conforme RF29–RF31 antes de adquirir reserva exclusiva conforme seção 5. Se ocupado, informar o host e sair. Não iniciar com dados em cache se o estado remoto estiver inacessível.
- **RF06** — Baixar a revisão indicada pelo coordenador para diretório temporário. Validar tamanho, SHA-256, formato, identidade do mundo, espaço para extração e presença de level.dat. Preservar a cópia local anterior até concluir a substituição. Nunca gerar um mundo vazio em resposta a erro de leitura.
- **RF07** — Executar o servidor sobre dados locais. Antes de entrar em RUNNING, exigir processo Java ativo, conclusão da inicialização nos logs da sessão, resposta a uma consulta administrativa do auxiliar e resposta compatível ao Server List Ping no endereço do jogo. A consulta local não comprova acesso remoto pelo Tailscale. Publicar o endereço Tailscale somente após confirmação. Distinguir processo Java em execução de servidor pronto. Se o jogo já puder ter escrito dados, conservar a reserva em caso de erro.
- **RF08** — Permitir entrada dos jogadores autorizados, inclusive do próprio host. Fechar o cliente ou terminal não encerra a sessão. Desativar reinício automático do processo Java após reboot e impedir dois comandos locais concorrentes.
- **RF09** — Enviar avisos e oferecer o assistente de partida no chat conforme RF09.1–RF09.5 (D31). No encerramento, avisar no chat com antecedência configurável, solicitar gravação completa e parada normal. Confirmar a gravação antes de solicitar a parada. Exigir evidências do salvamento final nos registros, ausência de falhas críticas de escrita e término do processo correto com código esperado. Só então capturar e validar os arquivos finais. Em timeout, queda ou encerramento forçado, sinalizar recuperação e preservar arquivos. Nunca publicar automaticamente uma parada duvidosa.
- **RF09.1** — **Avisos.** O supervisor de Partida fornece eventos ao JVM Worker, que usa modelos em português via `tellraw` pelo console local, com RCON desligado. Identificar as mensagens com `[Minehost]`. Avisar a todos sobre início, sucesso após verificação remota, falha ou suspensão dos checkpoints e retomada confirmada. Permitir silenciar início e sucesso por mundo. Manter alertas de falha e contagem regressiva de encerramento, indicando se haverá troca de host. Enviar detalhes técnicos apenas à CLI e à GUI. Registrar falhas de entrega sem bloquear o salvamento. Após a parada, informar publicação e liberação apenas na CLI e GUI.
- **RF09.2** — **Assistente Vanilla.** Durante `RUNNING`, aceitar `!mh` ou `!mh help` para abrir um menu privado clicável (alternativa C), também acessível por `/trigger minehost`. Oferecer `!mh status` (tempo de partida, último checkpoint verificado e próxima tentativa ou suspensão), `!mh vincular`, `!mh backup` e `!mh troca`. O prefixo é mensagem pública. Responder em privado e mostrar apenas ações disponíveis. Usar objetivos do tipo `trigger` habilitados pelo Worker para os botões, sem OP ou plugins. Consumir e limpar ativações, inclusive ao reconectar ou reiniciar, antes de reabilitar os objetivos. Limitar o prefixo a consultas e abertura de fluxos. Exigir ativação pelo próprio jogador para pedidos e confirmações.
- **RF09.3** — **Identidade por grupo.** Permitir ajuda e status a qualquer jogador admitido. Para solicitar ou aprovar ações, vincular o UUID do perfil Minecraft autenticado pelo servidor em `online-mode=true` ao UID Firebase de membro ativo (RF60). Distinguir o UUID do jogador do UUID da instalação (RF01). Ao escolher Vincular, o Worker identifica o jogador conectado pela ativação do trigger e o supervisor envia um código aleatório de uso único em mensagem privada. Restringir o desafio ao grupo, sessão e UUID, com validade de cinco minutos, limite de tentativas e invalidação ao sair. Na CLI autenticada, `minehost link` solicita o código sem eco e exibe grupo e perfil para confirmação. Confirmar também no jogo, em privado, exibindo a conta solicitante. Consumir o desafio e gravar no Firebase atomicamente, com validação das duas partes e unicidade nos dois sentidos por grupo. Recusar conflitos. Nunca aceitar UUID autodeclarado, apelido ou linha de chat como prova de identidade. Omitir códigos dos logs e do histórico de comandos do Minehost. Não expor credenciais.
- **RF09.4** — **Pedidos.** OWNER, ADMIN e OPERATOR vinculados podem solicitar um checkpoint ou se oferecer para assumir a hospedagem. Encaminhar o pedido identificado ao host atual na CLI e GUI e, se conectado e vinculado, em menu privado com Aprovar e Recusar. Exigir confirmação explícita do host inclusive em pedido próprio de backup. Recusar troca para si mesmo. Informar ao solicitante a decisão ou expiração. Backup aprovado usa RF21–RF22, respeita cotas, retenção e prioridade da parada, sem acumular capturas ou alterar a agenda de 15 minutos. Na troca, avisar que todos serão desconectados e exigir confirmação específica de encerramento. Executar RF09–RF11. O candidato confere a revisão e o estado `FREE`, revalida elegibilidade e executa `minehost start` no próprio PC. O pedido não transfere a reserva nem garante preferência. Se a publicação falhar, manter a reserva e orientar o host original a usar `minehost retry`.
- **RF09.5** — **Controle.** O Worker aceita apenas operações tipadas (RF53). Interpretar somente mensagens de jogador da sessão atual com sintaxe conhecida. Reservar nomes de objetivos sem sobrescrever objetivos existentes no mundo. Em caso de conflito, desabilitar o menu e orientar o host. Nunca executar texto como shell, CLI ou console. O supervisor valida grupo, mundo, sessão, conexão, vínculo, papel e reserva a cada ação. Vincular cada confirmação ao pedido, autor autorizado e sessão, consumi-la uma só vez e expirar pedidos após dois minutos. Limitar frequência por jogador e manter um pedido pendente por tipo e sessão. Invalidar pedidos ao perder controle, reiniciar, desconectar o solicitante ou revogar acesso. Sem identidade ou autorização verificável, suspender ações privilegiadas. Auditar IDs, ação, horário e resultado. Permitir remover o próprio vínculo com `minehost unlink` após confirmação. Revogar o vínculo ao remover o membro e exigir novo pareamento para substituir o perfil. Vincular não concede papel, OP ou acesso ao Drive.
- **RF10** — Com o servidor parado, criar arquivo único por sessão, calcular SHA-256, enviar para caminho exclusivo, reler o conteúdo remoto e comparar tamanho e hash. Só então atualizar a revisão e liberar o grupo na mesma operação condicional. Mostrar progresso por etapa e confirmar quando for seguro desligar.
- **RF11** — Preservar dados e reserva se faltar rede, espaço, cota ou autorização. Permitir repetir a operação após corrigir a causa. Se a resposta da publicação se perder, consultar o histórico pelo ID da sessão antes de reenviar.
- **RF12** — Manter histórico e permitir restauração somente com reserva exclusiva. Confirmar revisão de origem e destino. Preservar a revisão anterior e registrar a restauração como nova publicação. No MVP, alertar sobre espaço e deixar exclusão de backups fora da automação.

### Supervisor e observabilidade

- **RF13** — O supervisor de Partida gerencia a sessão local. Monitorar processo Java, Minecraft e conectividade. Serializar operações que alterem o mundo. Antes de reassumir o controle, validar diário, identidade do processo Java (PID, instante de criação e vínculo com a sessão e o mundo), canal de controle e reserva remota. Se houver dúvida, preservar dados e reserva para recuperação. Fechar a CLI ou GUI, perder a rede ou sofrer falha do supervisor nunca libera o mundo.
- **RF14** — Usar `log/slog` com arquivos locais JSON Lines, rotação automática, origem (rede, partida ou processo), módulo, sessão quando aplicável e proteção de segredos conforme RNF05. Permitir leitura sem supervisor ativo. Manter o diário de recuperação separado dos logs.
- **RF15 (GUI do MVP)** — Exibir painéis **Rede** (participantes, latência, conectividade e última atualização) e **Partida** (host, fase, revisão e, no host local, jogadores e recursos). Cada painel abre seus logs já filtrados. Distinguir “Sem partida local”, “Hospedado por outro jogador” e “Estado remoto desconhecido”. Oferecer abas **Todos**, **Rede**, **Partida** e **Minecraft**, hora local, níveis de gravidade por texto e cor, busca, filtros por sessão e nível quando disponíveis, acompanhamento ao vivo, pausa da rolagem e cópia de mensagens. Apresentar erros em português com ações sugeridas e detalhes técnicos expansíveis. Permitir consultar o histórico local do supervisor sem iniciar uma partida.

- **RF16** — Iniciar Rede em qualquer PC por solicitação explícita, ao abrir a GUI ou ao iniciar uma hospedagem. Monitorar Tailscale, pares e disponibilidade do Firebase. Marcar dados desatualizados em caso de desconexão. A presença de um participante nunca concede ou libera reserva. O monitoramento solicitado explicitamente permanece até `minehost n-supervisor stop`.
- **RF17** — Ativar Partida com `minehost start` antes da reserva. Ao executar `minehost stop`, concluir salvamento, verificação, publicação e liberação antes de encerrar o gerenciamento normal. Em falha, manter a pendência recuperável e a reserva. No novo host, iniciar outra sessão somente após reserva válida. Fechar uma janela ou parar Rede não cancela Partida. Encerrar o processo quando não houver monitoramento solicitado, GUI aberta, sessão ou operação pendente. Comandos de leitura não mantêm o processo ativo.

### Persistência e mundos

- **RF18** — Usar como referência um `minehost.db` por instalação e perfil do sistema, compartilhado pelos supervisores. Separar grupos, mundos, sessões, operações, etapas e revisões por IDs estáveis. Incluir `session_events` (início, parada, publicação, falha e recuperação) e `network_events` (mudanças de conectividade e disponibilidade) no MVP, com horário UTC e origem. Permitir eventos de rede sem partida. Não persistir segredos. O catálogo local pode ser reconstruído a partir do Firebase, o diário pendente deve ser preservado.
- **RF19** — Persistir intenção antes de cada efeito crítico e resultado após confirmação, em transações curtas. Não aguardar rede ou processo Java dentro da transação. Após queda, conferir diário, arquivos, processo Java, reserva e publicação por ID antes de retomar. Em erro de E/S ou corrupção, bloquear novas operações de escrita no mundo, preservar banco, arquivos auxiliares e dados locais, orientar recuperação e nunca liberar automaticamente a reserva.
- **RF20** — Identificar cada mundo por `worldId` estável. Isolar diretório, perfil, versão exata do Minecraft, Java compatível, JAR oficial por hash, modo, opção hardcore, revisões e objetos no Drive. Rejeitar seleção ambígua, versão incompatível ou troca durante sessão ou pendência. Vincular retomada e restauração ao mundo original. O segundo PC seleciona o mundo existente sem repetir a criação.

- **RF21** — O supervisor de Partida agenda checkpoints aos 15, 30, 45 minutos e assim por diante desde a entrada em RUNNING. Serializar com parada e recuperação. Se o anterior continuar ativo, registrar o atraso e não acumular tarefas. Dar prioridade ao encerramento seguro.
- **RF22** — Registrar a operação no diário e obter uma cópia local consistente para a versão do servidor. Confirmar gravação completa e estabilizar todos os arquivos incluídos antes de copiá-los. Se for necessário suspender o salvamento automático, o auxiliar deve armar um temporizador independente antes da suspensão e solicitar e confirmar a retomada ao concluir ou falhar a captura local, perder o supervisor ou esgotar o prazo. Invalidar a captura se a proteção interromper a cópia ou a retomada ficar incerta. Se não houver garantia de consistência, descartar a tentativa, alertar e preservar a última cópia válida. Compactar e enviar somente a cópia isolada.
- **RF23** — Gravar cada checkpoint em objeto exclusivo na pasta do grupo sob `worlds/{worldId}/checkpoints/{sessionId}/{uuid}.zip`. Reler e validar tamanho e SHA-256 antes de registrar metadados no SQLite e em `/groups/{groupId}/checkpoints/{worldId}/{sessionId}/{uuid}` no Firebase. Exigir titularidade e geração válidas, registrar revisão base, versão do perfil e horário da captura. Nunca alterar a revisão oficial nem liberar a reserva nessa etapa. Exibir no status o horário da última cópia remota verificada, alertas e atrasos.
- **RF24** — Em `minehost recover`, comparar progresso local, revisão oficial e checkpoints verificados da sessão interrompida. Após confirmar o fim da execução anterior e obter autorização exclusiva, conferir linhagem, perfil, integridade e conteúdo antes de oferecer restauração explícita como nova revisão. Preservar os dados divergentes e impedir uso de cópia obsoleta sobre revisão mais nova.
- **RF25** — Identificar cada grupo pelo par `projectId` e `groupId` no cliente. Aplicar `groupId` em toda consulta, caminho e operação, inclusive no SQLite, no cache e nos logs exibidos por grupo. Usar pasta e configuração do rclone específicas por grupo. Validar permissões no Firebase por ação, inclusive leitura de checkpoints. Alinhar compartilhamento no Drive, acesso Tailscale e whitelist ao grupo ativo. Ao trocar de grupo, limpar a seleção de mundo. Bloquear a troca durante hospedagem ou pendência local. Revogar acessos externos separadamente e documentar que cópias já baixadas podem permanecer nos PCs.

- **RF26** — O criador recebe o papel OWNER. Enquanto o grupo existir, impedir a saída, remoção, rebaixamento ou substituição do OWNER na aplicação e nas regras do Firebase. A transferência assistida fica fora do MVP. OWNER e ADMIN podem promover membros a ADMIN. Somente OWNER pode remover ou rebaixar um ADMIN. OWNER, ADMIN e OPERATOR podem hospedar mediante reserva válida. OPERATOR não administra membros. Quem só joga pode entrar sem instalar o Minehost, sem UID do Firebase, sem acesso aos backups, sem rclone e sem autorizar o Drive. Exigir autorização da conta Minecraft na whitelist do grupo e do dispositivo na rede privada. Aplicar RF01 e as verificações de hospedagem de RF02 apenas a quem hospeda. A autorização para jogar vale em todos os mundos do grupo, independentemente do perfil salvo no backup.
- **RF27** — Validar papéis no Firebase com a identidade autenticada e as permissões anteriores à operação. Impedir autopromoção, alteração indireta de papéis por escrita no grupo inteiro e acesso cruzado. A mudança de papel não libera a reserva. A aplicação deve distinguir alteração no Firebase de conclusão verificada nos serviços externos.

- **RF28** — Confiar nos membros habilitados a hospedar. No MVP, aceitar apenas pasta privada do Meu Drive com editores individuais. Informar que Drives compartilhados institucionais ainda não são suportados. Verificar acesso entre contas e espaço da conta que envia. Indicar cota desconhecida quando necessário. Não presumir propriedade centralizada, exclusão definitiva ou espaço recuperado pela simples remoção de um arquivo da pasta.

- **RF29** — Aplicar a [política de cotas](armazenamento-e-elegibilidade.md) por conta e grupo. Só o titular altera limites. Preservar a privacidade das contas e registrar objetos, proprietários e reservas de bytes no SQLite. Aplicar a limpeza automática adiada por proprietário da D26 no MVP. Reservar o serviço centralizado para o pós-MVP.
- **RF30** — Exibir elegibilidade por mundo no diagnóstico e revalidar antes da reserva de hospedagem. Conferir papel, recursos locais, acesso e saldo efetivo para checkpoint e publicação. Bloquear o início se a capacidade for insuficiente ou desconhecida, indicando a causa. Preservar acesso ao jogo.
- **RF31** — Revalidar o saldo e reservar bytes antes de cada upload. Alertar sobre checkpoints atrasados e preservar capacidade para a publicação final. Em falha de publicação aplicar RF11. Não delegar uploads no MVP.

- **RF32** — Resolver o executável Java para o perfil selecionado e verificar a origem e o hash do JAR antes de iniciar. Usar argumentos separados, sem shell, com memória definida localmente. Manter executáveis fora das revisões e ignorar scripts de inicialização importados. Aplicar as mesmas regras de sessão em ambos os sistemas. Se o supervisor perder o controle do processo, bloquear a partida duplicada e orientar a recuperação.

### Java gerenciado (D22)

- **RF33** — A partir da versão do Minecraft, determinar o JAR oficial e a versão principal compatível do Java. Selecionar pacote por sistema e arquitetura. Antes de iniciar o servidor, baixar os artefatos ausentes de fontes confiáveis, validar origem, integridade e compatibilidade em diretório temporário e ativar apenas instalações completas. Em falha, preservar a versão funcional e não recorrer ao Java global.
- **RF34** — Executar pelo caminho absoluto privado e controlar as variáveis de ambiente do processo filho, inclusive opções de JVM herdadas. Não alterar PATH, JAVA_HOME, registro do Windows ou configuração do Launcher. Reutilizar runtimes e JARs compatíveis entre mundos, mantendo separados seus dados. Excluir os binários de checkpoints e revisões.
- **RF35** — Registrar no SQLite distribuição, versão completa, sistema, arquitetura, caminho, hash e estado de verificação dos artefatos locais. Registrar por sessão a versão exata do Java e o JAR usados. O perfil compartilhado contém requisitos de compatibilidade, sem caminhos locais.
- **RF36** — Oferecer atualizações de manutenção dentro da versão principal exigida. Instalar lado a lado, testar em ambiente isolado e só então ativar. Preservar a versão anterior para reversão. Bloquear atualização, reversão e limpeza de runtime em uso. Não trocar de versão principal automaticamente nem remover artefatos necessários a perfis, recuperação ou reversão.
- **RF37** — Exibir na GUI o progresso da preparação automática, erros acionáveis, versões instaladas e mundos que as utilizam. Disponibilizar pela GUI e CLI as operações de listar, instalar, verificar, atualizar, reverter e limpar runtimes gerenciados. Usar os [comandos do guia](guia-minehost.md#gerenciar-o-java-do-servidor).

- **RF38** — Mostrar o [aviso de execução local do Java (SEC04)](riscos-seguranca.md#sec04--aviso-ao-operador) na primeira configuração de hospedagem pela CLI e pela GUI. Permitir consultá-lo novamente em `minehost doctor` e no diagnóstico gráfico. Não exigir aceite extra nem isolamento por conta dedicada.
- **RF39** — Tolerância intermediária a falhas (D24, SEC05). O auxiliar aceita apenas operações previstas do supervisor autenticado. Em reinício ou queda isolada do supervisor, manter o mesmo Java, sessão e jogadores. Ao retornar, o supervisor deve autenticar o canal e conferir sessão, processo, diário e reserva antes de reassumir o controle. O supervisor continua responsável pela reserva, pelo agendamento e pela publicação.
- **RF40** — Recuperação assistida. Se o auxiliar falhar ou a reassociação não for segura, preservar reserva, diário e arquivos, bloquear outra instância e orientar o operador. Como último recurso, admitir parada controlada apenas com identidade da sessão, autorização e canal de controle confirmados. Confirmar salvamento e encerramento antes de publicar. Sem controle confiável, não enviar comandos, matar o processo ou liberar a reserva. Recuperação automática após perda do auxiliar ou de todos os processos de gerenciamento fica fora do MVP.

### Confirmação das operações (D05)

- **RF41** — O auxiliar interpreta o console por versão ou família validada e emite eventos vinculados à sessão, instância Java e operação. Serializar comandos que exigem confirmação. Ignorar chat, registros antigos e respostas ambíguas. Recusar versões sem suporte antes de abrir o mundo. Para cada nova versão, validar os sinais de inicialização, gravação, suspensão, retomada e parada nos dois sistemas.
- **RF42** — Confirmar a gravação completa solicitada por `save-all flush` pela resposta atual e conferir os logs de escrita. Se a captura exigir suspensão, confirmar tanto a suspensão quanto a retomada conforme RF22. Validar estrutura, dimensões, dados dos jogadores e integridade da cópia antes de publicar. O hash sozinho não demonstra consistência. Se apenas a captura falhar e a retomada estiver confirmada, alertar e manter o último checkpoint válido.
- **RF43** — Configurar por PC os prazos de inicialização, resposta administrativa, salvamento, captura local e parada. O limite de suspensão do salvamento é independente do supervisor. Se faltar confirmação de controle, retomada ou encerramento, preservar arquivos e reserva e orientar recuperação. O vencimento de um prazo nunca autoriza forçar o encerramento, publicar uma captura incerta ou liberar a reserva.

### Cliente compartilhado e paridade das interfaces (D11 e D25)

- **RF44** — Centralizar no Minehost Client os contratos de comandos, consultas, respostas, erros e eventos do supervisor. Entre cliente e supervisor, usar uma abstração comum em Go com Unix domain socket no Fedora e named pipe restrito ao PC local no Windows, sem abrir porta TCP para esse canal (D25.1). Compartilhar a autenticação do canal e a reconexão entre as interfaces. Manter o protocolo do auxiliar da JVM separado e acessível apenas ao supervisor.
- **RF45** — Para cada operação oferecida na GUI, disponibilizar um comando ou opção da CLI com entradas, permissões, efeitos e informações de resultado equivalentes. Incluir consultas e acompanhamento de operações. A apresentação pode variar. A CLI pode oferecer operações adicionais.

- **RF46** — Usar gRPC com Protocol Buffers sobre os transportes da D25.1. Definir comandos, consultas, respostas, erros e fluxos de eventos em arquivos `.proto` a partir de `minehost.v1`. Preservar a compatibilidade dentro da versão e criar nova versão para mudanças incompatíveis. Identificar operações longas por `operation_id`. Manter o código Go gerado nos adaptadores, sem acoplar o domínio ao gRPC. A CLI pode apresentar JSON independentemente do protocolo interno.

- **RF47** — Restringir o canal do Minehost Client ao usuário autorizado por permissões do socket e diretório no Fedora e ACL do named pipe no Windows. A cada inicialização, o supervisor deve gerar um token de 256 bits com `crypto/rand`, invalidar o anterior e disponibilizar o novo por mecanismo local protegido (D08). Exigir o token em cada chamada gRPC, inclusive na abertura de streams. Verificar também as permissões da operação e do grupo aplicável. Manter o token fora de argumentos, logs e backups.

### Reconexão e recuperação do cliente (D25.4)

- **RF48** — O Minehost Client deve tentar reconexão imediata após falha transitória e depois aplicar espera exponencial com limite e variação aleatória. Respeitar o prazo das consultas da CLI e o cancelamento do monitoramento contínuo. Interromper tentativas repetidas diante de falha persistente de autorização e exibir diagnóstico. Marcar dados desatualizados e bloquear comandos que alterem a sessão até confirmar o estado. Desconectar o cliente não cancela uma operação aceita.
- **RF49** — Antes do envio de um comando com efeitos, o cliente gera um `request_id` estável para a solicitação lógica. Antes de executar, o supervisor registra no SQLite, em uma transação, a associação única ao `operation_id`, solicitante, contexto e parâmetros relevantes sem segredos. Após reautorizar, devolver a operação original para repetições equivalentes e recusar reutilização divergente. Se a resposta se perder, consultar pelo `request_id` antes de reenviar com o mesmo ID. Reconciliar efeitos incertos conforme RF19. Serializar solicitações distintas conforme RF13.
- **RF50** — Identificar cada execução por `supervisor_instance_id`. Entregar estado inicial e eventos sequenciais sem lacunas na mesma assinatura. Na mesma instância, retomar após o último evento aplicado se o buffer circular em memória cobrir a lacuna. Caso contrário, sincronizar o estado completo. Ao mudar de instância, obter a credencial vigente, reautenticar e exigir nova sincronização. Consultar operações pendentes e indicar recuperação até a validação de RF13. Persistir eventos críticos conforme RF18, gravar logs em arquivos rotativos conforme RF14 e manter métricas instantâneas em memória.
- **RF51** — Após queda inesperada confirmada, coordenar clientes e JVM Worker com exclusão mútua local para iniciar uma única instância do supervisor. O Worker pode iniciar o supervisor mesmo com CLI e GUI fechadas. Usar limite compartilhado de três tentativas automáticas em qualquer janela de cinco minutos. Se esgotado, orientar recuperação assistida. Respeitar paradas intencionais e reinícios planejados. Falha isolada do canal ou da autenticação não autoriza reinício. Preservar o Java e a reserva conforme RF39 e RF40.

### Canal e ciclo de vida do JVM Worker (D25.5)

- **RF52** — Criar um Worker por sessão após preparar o mundo e antes de iniciar o Java. Usar serviço gRPC com Protobuf separado da API do cliente, em socket Unix no Fedora ou named pipe local no Windows, restrito ao usuário autorizado. Gerar token aleatório de 256 bits exclusivo da sessão, entregar por canal protegido e armazenar conforme D08. Preservá-lo nos reinícios do supervisor. Excluir de argumentos, logs e backups. O Worker só finaliza normalmente após a saída do Java e o registro durável do resultado local. Invalidar a credencial e fechar o canal ao finalizar.
- **RF53** — Permitir apenas operações tipadas de controle do Java, consulta, eventos, avisos validados, menus e leitura e controle dos objetivos reservados ao assistente (RF09.2), identificação de jogadores conectados por UUID, salvamento, parada e preparação, conclusão ou cancelamento de checkpoints. Não oferecer console genérico. O Worker interpreta e confirma respostas e protege a retomada do salvamento (RF22). Partida agenda, copia, compacta e publica.
- **RF54** — Autenticar o supervisor e identificar sua instância. Antes de retomar comandos, confrontar diário, versão do protocolo, grupo, mundo, sessão, instância do Worker, PID e criação do Java, salvamento, operação pendente e reserva remota (RF13). Transferir o controle de forma exclusiva e rejeitar comandos da instância anterior mesmo se ela reconectar. Sem confirmação da reserva, permitir diagnóstico local e manter as proteções do Worker. Divergência exige recuperação assistida.
- **RF55** — Ao perder o supervisor, entrar em modo degradado. Invalidar capturas interrompidas, verificar a retomada do salvamento, registrar eventos locais e avisar os jogadores da suspensão dos checkpoints. Só afirmar que a gravação local está ativa após confirmação. Aplicar RF51 se a queda for confirmada. Não acessar Firebase ou Drive nem liberar a reserva. A ausência do supervisor por si só não encerra o Java. Monitorar falha de escrita, suspensão persistente e espaço crítico (D09). Admitir parada controlada em último recurso se houver controle seguro do Java correto. Preservar resultados incertos para recuperação.

### Credenciais e configurações locais (D08)

- **RF56** — Acessar o cofre da conta do usuário pela porta `SecretStore`, com adaptadores para o Gerenciador de Credenciais do Windows e o Secret Service no Fedora (GNOME Keyring). Usar o desbloqueio do sistema, sem senha mestra própria. Separar as credenciais por provedor e conta. Aplicar a distribuição abaixo.

| Informação | Armazenamento no MVP |
|---|---|
| Preferências, caminhos, memória e prazos | Arquivo local sem segredos. Formato em discussão na D28. |
| Diário, operações e referências às credenciais | SQLite operacional sem valores secretos (RF18). |
| Firebase | Token de renovação no cofre por projeto e conta. Token de acesso à sessão em memória. |
| Google Drive | O rclone administra o OAuth em configuração criptografada exclusiva do Minehost. Guardar a senha dessa configuração no cofre e fornecê-la ao rclone por canal protegido. |
| Tailscale | Credenciais geridas pelo próprio Tailscale. |
| Tokens IPC do supervisor e do Worker | Arquivos locais temporários separados, restritos ao usuário, fora dos mundos e das exportações. |

- **RF57** — Proteger o diretório e os arquivos de execução desde a criação com permissões do proprietário no Fedora e ACL no Windows. Substituir o token do supervisor a cada início (RF47). Preservar o token do Worker enquanto durar a sessão, inclusive após queda do supervisor (RF52). Antes de limpar arquivos obsoletos, confirmar que nenhuma instância ou sessão ativa depende deles.
- **RF58** — Exibir em `minehost doctor` e na GUI a disponibilidade do cofre e o estado das autorizações sem revelar valores. Se o cofre estiver bloqueado ou ausente, orientar desbloqueio ou renovação, sem gravar segredos em texto puro como alternativa. Preservar logs, diário, reserva e diagnóstico local autenticado. Manter a partida em modo degradado se necessário. Exigir controle validado e espaço para capturas locais e respeitar RF54 na reassociação. Bloquear nova hospedagem ou publicação sem as autorizações necessárias. Manter envios pendentes até recuperar o acesso e só liberar a reserva após publicação verificada.

### Ingresso por link (D04)

- **RF59** — Disponibilizar aos membros autorizados um link permanente `minehost://` por grupo, reutilizável por vários participantes sem expiração automática. Permitir abertura direta pelo sistema operacional e colagem na GUI e na CLI mesmo sem registro do protocolo. Validar formato e destino e apresentar o projeto e o grupo para confirmação antes da autenticação. Não incluir tokens de sessão, credenciais do Drive ou chaves privadas no link. Exigir identidade autenticada e autorização no Firebase para acessar o grupo. Ignorar qualquer papel alegado pelo link. O ingresso não concede acesso ao Drive.

- **RF60** — Autenticar usuários do Minehost exclusivamente pelo provedor Google do Firebase. Para ingressar em um grupo existente, exigir cadastro prévio do e-mail e do papel por quem tem permissão para convidar. Validar no Firebase o provedor, o e-mail verificado e a correspondência com o convite pendente. No aceite, vincular o UID autenticado ao papel autorizado e consumir o convite atomicamente. Usar o UID no grupo para acessos posteriores. Após remoção, exigir novo convite. O link permanente continua válido para os demais. O acesso exclusivo ao jogo independe desse fluxo.

### Cadastro de jogadores (D18 e D19)

- **RF61** — Separar por grupo os membros do Minehost, identificados por UID Firebase e papel OWNER, ADMIN ou OPERATOR, dos jogadores, identificados pelo UUID do perfil Minecraft e nome para exibição. Apenas OWNER e ADMIN podem cadastrar, alterar ou remover jogadores pela GUI e CLI. Aplicar a mesma restrição nas regras do Firebase. O host aplica a whitelist atual do grupo, inclusive após restaurações. Hospedar como OPERATOR não permite editar o cadastro nem autorizar a própria entrada.
- O vínculo opcional entre os dois cadastros segue RF09.3. Vincular um perfil não autoriza sua entrada no jogo. Ao remover um membro, invalidar seu vínculo e as ações pendentes sem excluir automaticamente o jogador. Ao remover um jogador, invalidar o vínculo e as ações pelo jogo sem alterar o papel do membro. Para revogação completa, conferir ambos os cadastros e os acessos externos (SEC11).

### Configuração assistida do proprietário (D04)

- **RF62** — Oferecer o mesmo assistente na GUI e em `minehost setup`. Com o Realtime Database inicialmente bloqueado, identificar o projeto, autenticar o proprietário pelo Google e mostrar e-mail verificado e UID. Fornecer modelos de regras e de cadastro inicial para publicação manual no console. Manter o UID autorizado em `/bootstrap/ownerUid`, fora dos grupos e protegido contra escrita por clientes, inclusive pelo OWNER. Não solicitar credenciais administrativas. Se a configuração estiver incompleta, permitir retomar a verificação sem substituir dados. O primeiro login nunca atribui autoridade.
- **RF63** — Permitir que somente o UID cadastrado administrativamente crie grupos no projeto. Validar essa identidade nas regras do Firebase e registrar o mesmo UID como único OWNER de cada novo grupo em uma criação atômica, sem sobrescrever grupos existentes. Permitir novas criações sem repetir a configuração inicial. Se o registro estiver ausente ou a titularidade divergir, bloquear alterações administrativas afetadas e orientar recuperação pelo console. Manter convites, papéis, jogadores, mundos, reservas, histórico, link e pasta do Drive separados por grupo. A associação em um grupo não autoriza acesso aos demais.

## 5. Protocolo de exclusividade e recuperação

**Regra central** — Apenas uma sessão autorizada pode escrever no mundo. O Drive armazena os arquivos. A autorização vem de uma única transação no coordenador. Consultar uma pasta e depois criar um arquivo chamado lock permite corrida entre dois computadores.

Usar um nó por grupo em `/groups/{groupId}/state`. Exemplo de estado livre após a primeira publicação, com valores ilustrativos.

```json
{
  "schema": 1,
  "generation": 4,
  "phase": "FREE",
  "session": null,
  "worlds": {
    "w1": {
      "name": "criativo_amigos_MPMG",
      "head": "r1",
      "history": {
        "r1": {
          "parent": null,
          "sessionId": "uuid-da-sessao",
          "object": "worlds/w1/snapshots/uuid-da-sessao.zip",
          "sha256": "substituir-por-64-digitos-hexadecimais",
          "bytes": 123456,
          "profileHash": "sha256-do-perfil",
          "ownerUid": "uid-do-autor",
          "publishedAt": "2026-12-20T22:00:00Z"
        }
      }
    }
  }
}
```

1. Ler o nó com `X-Firebase-ETag: true`. Para iniciar, exigir FREE e revisão válida. Para o primeiro mundo, admitir grupo ausente. Em grupo existente, exigir FREE e ausência do mundo solicitado. Proteger contra criação duplicada por nome no grupo. Preservar os outros mundos. Gravar a nova representação com `PUT` e `If-Match` usando o ETag recebido. HTTP 412 significa concorrência. Reler e reavaliar sem sobrescrever o vencedor.
2. Manter a reserva no nível do grupo. Toda referência a head e histórico corresponde a `worlds/{worldId}`. Registrar na reserva o worldId, UID, ID da máquina, ID aleatório da sessão, revisão base, finalidade e horário. Incrementar generation a cada alteração. Manter diário local persistente antes de efeitos externos. Em resposta incerta, reler e conferir a identidade da operação.
3. Fluxo normal de estados: FREE → PREPARING → RUNNING → STOPPING → UPLOADING → FREE. Inicialização e restauração podem ir de PREPARING para UPLOADING. Falhas após possíveis escritas exigem RECOVERY ou a manutenção da reserva existente se a rede cair.
4. Em cada mudança, conferir sessão, proprietário, geração esperada e revisão base. Publicar histórico, novo head e liberação juntos no mesmo PUT condicional. Um cliente antigo jamais deve avançar o head após perder a reserva. Se falhar antes de iniciar qualquer processo de jogo, cancelar a reserva condicionalmente sem alterar o head.
5. Não liberar por tempo, ausência de ping ou Tailscale offline. Um PC isolado ainda pode estar executando o jogo. Se o coordenador ficar indisponível durante a partida, permitir parada local segura, manter pendência e impedir nova hospedagem até reconciliação.
6. Após queda, preferir recuperação no PC original. Verificar processo Java, diário e arquivos, fazer cópia de segurança e orientar validação do mundo antes de publicar. Se o PC estiver perdido, o outro operador deve confirmar que a execução antiga cessou e reconhecer a possível perda de progresso antes de invalidar a sessão por operação condicional auditada. Sem confirmação, manter bloqueio. Ao retornar, o antigo host deve isolar dados divergentes sem publicá-los.
7. Aplicar regras Firebase com acesso negado por padrão e permissões por grupo, ação e UIDs autorizados, cadastrados fora do estado mutável. Proteger histórico, titularidade, avanço de geração e transições. Restringir a recuperação excepcional a operador autorizado e registrar motivo, UID e sessão anterior. Testar regras no emulador. O modelo pressupõe amigos confiáveis usando a CLI. A coordenação não impede que alguém rode uma cópia manualmente.

## 6. Dados, rede e segurança

- **RNF01** — Incluir a pasta completa do mundo, dimensões, entidades, regiões, playerdata, advancements, stats, datapacks e configurações compartilhadas necessárias. Usar lista explícita de arquivos permitidos. Excluir credenciais, logs, caches, binários, configurações locais e segredos de RCON. Validar inventários por UUID.
- **RNF02** — Usar arquivos ZIP com suporte a ZIP64, extração segura e limites de expansão. Recusar caminhos absolutos, travessia de diretórios, links, nomes incompatíveis e colisões de maiúsculas/minúsculas. Usar diretórios temporários no mesmo sistema de arquivos e registrar etapas para recuperação após falha.
- **RNF03** — Usar rclone para copiar objetos individuais. Nunca executar sync destrutivo sobre dados ativos. Não sobrescrever objetos existentes. Se uma tentativa deixou um arquivo incompleto, usar outro UUID e registrar apenas o objeto verificado. Não escolher a versão por data do arquivo.
- **RNF04** — Publicar a porta do jogo somente na interface privada apropriada ou por encaminhamento TCP privado do Tailscale para localhost. Testar nos dois sistemas. Restringir a comunicação aos PCs autorizados do grupo ativo, sem encaminhar portas no roteador. Não expor RCON ou outros serviços. Manter online-mode e whitelist ativos.
- **RNF05** — Aplicar a D08. Excluir segredos de argumentos, ambiente do Java, perfis compartilhados, exportações e backups do mundo. Redigir logs sem segredos ou URLs autenticadas. Não distribuir chaves administrativas. Oferecer renovação de autenticação sem perda do estado local.
- **RNF06** — Documentar permissões locais no Fedora e bloqueios de arquivos no Windows. Evitar depender de permissões POSIX em volumes Windows. Registrar horários em UTC e exibir datas locais. Medir duração, bytes e etapa de cada transferência. Aceitar caminhos com espaços e acentos.

- **RNF07** — Avaliar SQLite local com WAL, `synchronous=FULL`, chaves estrangeiras por conexão, escritas serializadas e migrations versionadas. Validar as opções efetivas ao abrir conexões. Após encerramento anormal, verificar integridade do banco e referências antes da retomada. Não sincronizar o banco ativo pelo Drive nem apagar arquivos WAL na recuperação.

## 7. Critérios de aceitação

| ID | Ensaio | Resultado necessário |
|---|---|---|
| CA01 | Executar o cenário da casa e do baú nos dois sentidos, desligando o host anterior após publicação. | O mundo, os inventários individuais e as dimensões persistem. |
| CA02 | Disparar dois starts simultâneos em 100 rodadas automatizadas com barreira de sincronização. | Uma reserva vencedora por rodada, no máximo um início de servidor. |
| CA03 | Interromper o download ou adulterar um byte da cópia. | A inicialização falha sem substituir dados bons ou gerar outro mundo. |
| CA04 | Cortar a rede durante o envio e executar retry após reconectar. | A revisão antiga continua válida até a verificação. Uma única revisão nova é publicada. |
| CA05 | Perder a resposta HTTP após o servidor aceitar a publicação. | A nova tentativa reconhece a sessão no histórico e não duplica a revisão. |
| CA06 | Desligar abruptamente o host durante a partida. | O outro PC permanece bloqueado. O original recupera os dados ou o operador confirma recuperação excepcional. |
| CA07 | Simular cliente antigo tentando publicar após recuperação. | Escrita recusada, head preservado e cópia divergente isolada. |
| CA08 | Restaurar uma revisão anterior e tentar restaurar com sessão ocupada. | A primeira cria nova revisão sem apagar histórico. A segunda é recusada. |
| CA09 | Simular disco cheio, cota excedida, token expirado e porta ocupada. | Diagnóstico acionável em cada caso e nenhuma perda silenciosa. |
| CA10 | Testar entrada pelo Tailscale nas duas direções e tentativa pela LAN comum. | Amigos autorizados conectam pela rede privada. Porta indisponível pela LAN comum. |
| CA11 | Usar UID sem permissão no grupo e arquivo ZIP com caminho fora do destino. | Coordenador nega acesso e extrator rejeita arquivo sem gravação externa. |
| CA12 | Fechar apenas o jogo do host e depois reiniciar o PC. | O amigo continua após o fechamento do cliente. Após reboot, não ocorre início automático. |
| CA13 | Tentar iniciar dois grupos sobre o mesmo identificador e repetir init. | Apenas uma criação é aceita. Nenhuma revisão é substituída. |
| CA14 | Simular falha entre troca de diretórios e início do processo Java. | Diário permite identificar a cópia válida e retomar sem sobrescrever progresso. |
| CA15 | Testar a instalação sem cliente próprio e depois configurar o mesmo cliente nos dois PCs com contas distintas. Revogar o acesso de uma conta. | A instalação recusa o cliente padrão. Ambas as contas conseguem ler e gravar na mesma pasta antes da revogação. Quando a renovação falha, apenas o operador afetado precisa autorizar novamente. |
| CA16 | Executar status, health, metrics e restart do supervisor durante uma partida e simular queda inesperada e reserva divergente em ensaios separados. | Diagnósticos disponíveis. Com o auxiliar ativo, reinício e queda isolada preservam Java, sessão e jogadores. Após reassociação, solicitar e confirmar um salvamento. Divergência impede reassociação. |
| CA17 | Testar os quatro comandos de logs, todos os filtros e formatos, Ctrl+C, rotação e queda do supervisor. | Fontes distintas, filtros corretos, acompanhamento interrompido sem parar a partida e histórico local do supervisor legível após queda, sem segredos. |
| CA18 (GUI) | Abrir os logs pelos dois painéis, alternar as quatro abas, buscar, filtrar, pausar, copiar uma mensagem e fechar a janela durante a partida. Reabrir o histórico após o encerramento. | Cada painel seleciona a origem correta, a partida continua ao fechar a GUI e o histórico do supervisor permanece acessível. |
| CA19 | Ativar Rede nos dois PCs, consultar pares e estado, iniciar uma partida em A, parar o monitoramento de Rede em A e simular desconexão. | Um processo por PC ativo. A partida continua protegida, B identifica dados indisponíveis e não assume a reserva. |
| CA20 | Consultar estado, jogadores, métricas e histórico de Partida. Simular falha de envio, repetir a publicação e trocar de host com Rede ativa em B. | A pendência bloqueia a troca até a publicação. Só B hospeda após a troca. Rede continua disponível em B. Sem uso ou pendências, o processo de A encerra. |
| CA21 | Interromper o processo antes e depois de cada etapa crítica, inclusive após publicação remota sem confirmação local. Testar também reinício abrupto em VM descartável. | Retomada preserva a revisão correta, evita publicação duplicada e mantém a reserva se houver dúvida. |
| CA22 | Simular banco corrompido e falha de escrita em cópias de teste. Conferir eventos de rede e partida após reinício normal. | Falhas bloqueiam abertura do mundo sem recriar o banco. Eventos confirmados persistem em banco íntegro. |
| CA23 | Alternar entre criativo e hardcore na versão 26.4 nos dois PCs. Tentar iniciar ambos e restaurar no mundo errado. | Somente uma hospedagem. Perfis, diretórios e históricos isolados. Restauração cruzada recusada. |
| CA24 | Simular 46 minutos de partida, uploads lentos, falha de rede e parada durante checkpoint. | Em condições normais há três capturas. Sem sobreposição, liberação antecipada ou perda da cópia válida em falha. Status indica atraso. |
| CA25 | Interromper o supervisor durante a captura e testar recuperação em outro PC após perda do original. | Salvamento retomado se o servidor continua ativo. Cópia incompleta recusada. Restauração autorizada e validada gera nova revisão sem apagar histórico. |
| CA26 | Usar grupos com nomes de mundo iguais, um operador em comum e membros distintos. Revogar um membro e tentar acesso cruzado. | Seleção, histórico e arquivos isolados. Acesso indevido negado no Firebase, Drive e rede após revogação nos respectivos serviços. |
| CA27 | Compilar com CGO desabilitado e testar em Fedora e Windows. | GORM abre o banco, aplica migrations e passa pelos testes de concorrência, durabilidade e retomada em ambos. |
| CA28 | No emulador, testar promoção por ADMIN, remoção e rebaixamento por OWNER e tentativas de contornar permissões por escrita direta ou conjunta. | Só as transições autorizadas passam. OPERATOR hospeda sem receber administração. |
| CA29 | Conectar jogador autorizado a dois mundos sem Minehost, UID Firebase ou rclone. Testar separadamente tentativa de hospedagem e acesso aos backups sem autorização. | Pode jogar em ambos. Hospedagem e leitura de backups negadas. Trocar de grupo respeita o papel no destino. |
| CA30 | Alternar uploads entre dois hosts em uma pasta do Meu Drive, baixar nos dois sentidos e simular bloqueio de compartilhamento ou falta de cota. Tentar selecionar um Drive compartilhado institucional. | Recusar o Drive institucional com orientação para usar Meu Drive. Cada upload usa a conta do host. Falhas são diagnosticadas sem perda de dados, liberação indevida ou exigência de Drive compartilhado institucional. |
| CA31 | Variar cota global, limite por grupo, reserva pessoal, uploads pendentes e saldo desconhecido. Testar saldo exato e déficit de um byte. | O menor saldo determina elegibilidade. Falhas não reservam o mundo e não impedem jogar. Nenhum membro altera cota alheia. |
| CA32 | Esgotar espaço durante checkpoint e antes da publicação final. Corrigir o saldo e executar retry. | Preserva checkpoint anterior e progresso local, mantém reserva até publicação confirmada e reconcilia o consumo sem duplicidade. |
| CA32a | Alternar hosts com o titular anterior offline. Reabrir o aplicativo dele com uma pendência válida e outra que voltou a ser protegida. | O novo host usa a própria cota. Só o titular autorizado exclui o checkpoint ainda elegível. O saldo só aumenta após confirmação. |
| CA33 | Hospedar com outro PC desligado e tentar novamente sem cota própria com outro membro disponível. | A primeira sessão funciona com saldo suficiente. A segunda é bloqueada sem delegação nem exposição de dados pessoais. |
| CA34 | No Windows e Fedora, iniciar pela GUI e encerrar pela CLI, alternar perfis Java e testar JAR adulterado, Java incompatível e PID reutilizado após falha do supervisor. | O jogo roda sem Docker ou WSL2. Recusar binários inválidos antes de abrir o mundo. Não assumir nem encerrar processo alheio. |
| CA35 | Medir com o mesmo mundo e carga em cada sistema a duração dos ticks (p95 e p99), uso de memória e duração da captura, com e sem checkpoint. | Registrar resultados por plataforma e separar tempo de captura do tempo de compactação e envio. |
| CA36 | Testar Fedora e Windows sem Java global, depois com PATH, JAVA_HOME e opções de JVM conflitantes. Alternar mundos 26.4 e tentar iniciar uma versão sem suporte. | A versão sem suporte é recusada antes de abrir o mundo. Cada sessão aceita usa o runtime correto, reutiliza artefatos compatíveis e preserva o ambiente do usuário. |
| CA37 | Interromper download, adulterar pacote e simular falha no teste de atualização. | Pacotes inválidos não são ativados. A instalação anterior e os mundos ficam intactos. |
| CA38 | Exercitar gerenciamento na CLI e GUI, inclusive atualização durante partida, reversão e limpeza. | Runtime em uso permanece intacto. Após a partida, a atualização validada pode ser revertida. O histórico identifica a versão de cada sessão. |
| CA39 | Configurar a primeira hospedagem pela CLI e pela GUI em instalações separadas e reabrir o diagnóstico. | Ambas exibem o risco de acesso aos arquivos pessoais e as recomendações da SEC04, sem exigir aceite adicional. |
| CA40 | Simular perda do auxiliar durante captura com Java ativo. Em outro ensaio, restabelecer um canal autenticado e testar parada controlada como último recurso. | Sem controle, orientar recuperação, preservar arquivos e reserva, bloquear comandos, captura incerta e segunda JVM. Com controle validado, confirmar salvamento e parada antes da publicação normal. |
| CA41 | No Fedora e Windows, iniciar a 26.4 lentamente, omitir cada sinal de RF07 separadamente e simular chat e logs antigos de sucesso. | Só anunciar RUNNING e o endereço após as quatro confirmações atuais. Respeitar os prazos locais. |
| CA42 | Na 26.4, testar gravação e parada normais, falha de escrita, resposta atrasada, timeout e saída inesperada. Reabrir cópias de teste e conferir mundo e inventários. | Publicar apenas cópias consistentes. Na dúvida, preservar arquivos e reserva. Sem encerramento forçado por timeout. |
| CA43 | No Fedora e Windows, mapear cada operação da GUI ao equivalente na CLI. Testar sucesso e falha em condições equivalentes, inclusive acesso negado quando aplicável. Executar a CLI sem instalar a GUI. | Mesmos resultados, efeitos, eventos relevantes e códigos de erro para a mesma operação. A GUI usa o cliente sem iniciar processos da CLI. A CLI funciona de forma independente. |
| CA44 | Exercitar comandos e eventos do cliente pelo socket Unix no Fedora e pelo named pipe no Windows. Verificar os canais abertos e tentar acesso remoto. | O cliente autorizado funciona nos dois sistemas. O canal não aceita conexões remotas nem abre porta TCP administrativa. |
| CA45 | Executar uma prova de conceito gRPC pelo socket Unix no Fedora e pelo named pipe no Windows. Testar uma consulta, um erro, uma operação longa e o fluxo de eventos com um cliente v1 anterior a uma extensão compatível do contrato. | O cliente interpreta respostas e erros e acompanha a operação pelo mesmo `operation_id` nos dois sistemas. |
| CA46 | No Fedora e Windows, testar chamadas e streams com token válido, ausente, inválido e anterior ao reinício. Testar outra conta local com token válido e uma ação sem permissão no grupo. | Apenas o usuário autorizado com token atual e permissão para a operação obtém acesso. Recusas preservam a sessão e a reserva. Nenhum token aparece em argumentos, logs ou backups. |
| CA47 | Interromper o IPC com supervisor ativo, cancelar o acompanhamento e simular autorização recusada. | Dados marcados como desatualizados, comandos de alteração bloqueados e prazos respeitados. Sem reinício indevido ou repetição contínua de chamadas recusadas. |
| CA48 | Perder a resposta após aceite, reiniciar o supervisor e repetir o pedido com o mesmo ID. Variar os parâmetros em seguida. | Recuperar o mesmo resultado ou operação sem repetir efeitos. Recusar parâmetros divergentes. |
| CA49 | Reconectar com eventos disponíveis, depois com buffer esgotado e após troca de instância. | Retomar a sequência sem duplicação ou obter novo estado completo. Após reinício, reautenticar e conferir operações pendentes antes de liberar controles. |
| CA50 | Com GUI, CLI e Worker concorrentes e depois só com o Worker, simular quedas sucessivas, falha na inicialização, parada intencional e reinício planejado. | No máximo uma instância e três tentativas automáticas em cinco minutos. Ao atingir o limite sem recuperação, orientar o operador. Respeitar ações intencionais e preservar Java e reserva. |
| CA51 | Testar o canal do Worker nos dois sistemas com token do cliente, de outra sessão e da sessão atual. Encerrar e abrir nova partida. | Somente o supervisor autorizado controla o Worker. Recusar credenciais antigas, operações genéricas e acesso remoto. Preservar o resultado final antes de fechar o canal. |
| CA52 | Reiniciar o supervisor, reconectar a instância antiga e simular divergência de identidade ou indisponibilidade do Firebase. | Apenas uma instância validada controla o mesmo Java. Na dúvida, permitir diagnóstico e preservar a reserva sem iniciar nova JVM. |
| CA53 | Com interfaces fechadas, interromper o supervisor durante uma captura. Simular recuperação bem-sucedida e limite de reinícios esgotado. | Worker invalida a captura e confirma retomada ou sinaliza incerteza. Sem recuperação, mantém modo degradado e avisos, sem publicar nem encerrar por mera ausência do supervisor. |
| CA54 | No Fedora e Windows, configurar e renovar credenciais fictícias. Verificar CLI, GUI, SQLite, configuração, argumentos, ambiente do Java, logs e backups. | O diagnóstico informa o estado sem revelar valores. Nenhum segredo aparece em destinos indevidos. O rclone usa configuração dedicada criptografada. |
| CA55 | Bloquear ou tornar indisponível o cofre durante uma partida, reiniciar o supervisor e simular expiração das autorizações. Restaurar acesso e repetir o envio. | Diagnóstico e diário locais disponíveis. Sem retomada indevida, armazenamento alternativo em texto puro ou liberação antecipada. Publicar uma única revisão após renovação. |
| CA56 | Testar acesso aos arquivos IPC por outra conta e reiniciar o supervisor com Worker ativo. Finalizar a sessão e executar limpeza. | A outra conta não lê os tokens. Somente o token do supervisor muda no reinício. A limpeza preserva a sessão ativa e remove tokens obsoletos confirmados. |
| CA57 | Tentar sair como OWNER, removê-lo, rebaixá-lo ou transferir o papel pela aplicação e por escrita direta no Firebase, inclusive no grupo inteiro. | Recusar as alterações e preservar o OWNER, os demais papéis e a reserva. |
| CA58 | No Fedora e Windows, abrir o mesmo link pelo sistema e colá-lo na GUI e na CLI sem registro do protocolo. Testar duas contas autorizadas, uma sem acesso, revogação, destino inválido e papel adulterado. | Confirmar o destino antes do login e rejeitar destinos inválidos. O link permanece válido para os demais após revogar uma conta. O Firebase impede acesso indevido e elevação de papel. O link não expõe credenciais. |
| CA59 | Abrir o link com conta sem convite, outro e-mail, e-mail não verificado ou provedor diferente. Com a conta Google convidada, simular dois aceites simultâneos e tentar reutilizar o convite após remoção. | Somente a conta autorizada recebe o papel previsto, uma única vez. O acesso posterior depende do UID e da associação ativa. A remoção impede reingresso pelo convite consumido. |
| CA60 | No Vanilla 26.4, com dois jogadores sem OP e RCON desligado, testar prefixo, menu, checkpoint, falha de envio e encerramento. | Só o destinatário vê o menu e as respostas. Avisos respeitam as preferências. Nenhum sucesso antecipado. A publicação final aparece fora do jogo. |
| CA61 | Testar pareamento entre grupos, código vencido, reutilização, vínculos concorrentes, mudança de nome, desvinculação e remoção. | Exigir confirmação das duas partes. Preservar unicidade por grupo e identidade pelo UUID. Revogar pedidos e impedir uso do vínculo removido. |
| CA62 | Simular chat forjado, trigger antigo, pedido sem vínculo, recusa, expiração, aprovação duplicada e backup automático simultâneo. | Nenhuma execução indevida, nenhum comando livre e no máximo uma captura em curso. Só o host confirma. |
| CA63 | Aprovar troca, interromper o envio final e depois repetir com sucesso. | Todos recebem o aviso antes da parada. O segundo PC só inicia após publicação verificada, liberação, elegibilidade e nova reserva exclusiva. |
| CA64 | Cadastrar e remover jogadores como OWNER e ADMIN. Como OPERATOR hospedando, tentar alterar a lista pela CLI, GUI e escrita direta no Firebase. Testar remoção separada de cada cadastro em um grupo. | Só OWNER e ADMIN alteram jogadores. Papel ou vínculo isolado não dá entrada. Cada remoção invalida o vínculo sem apagar o outro cadastro nem afetar outro grupo. |
| CA65 | Na GUI e CLI, interromper e retomar a configuração. No emulador, testar primeiro login de terceiro, UID ausente ou divergente, escrita direta no cadastro protegido e duas criações concorrentes do mesmo grupo. | Sem promoção automática ou troca de titularidade. Só o UID autorizado cria o grupo, uma única vez. A retomada preserva dados existentes. |
| CA66 | Criar dois grupos no mesmo projeto sem recadastrar o OWNER. Testar um membro exclusivo e outro com papéis distintos, inclusive por acesso direto ao banco. Repetir um identificador de grupo em outro projeto. | O OWNER é o mesmo nos dois grupos do projeto. Cada grupo aplica as próprias permissões e reserva. Convites, arquivos, credenciais de projetos distintos e dados locais não se confundem. |

## 8. Instruções de entrega ao Codex

1. Inspecione o repositório e respeite as instruções locais. Registre premissas e um plano curto. Se não houver configuração real, implemente com dados fictícios e emuladores.
2. Implemente primeiro a máquina de estados, o diário local e os testes de concorrência. Depois integre armazenamento, execução Java, rede e comandos. Separe adaptadores externos da lógica de sessão para permitir falhas simuladas.
3. Entregue fontes, exemplos sem segredos, CLI e GUI desktop, regras do Firebase, instruções de build e testes, README em português e guia de recuperação. Inclua instalação em cada SO, criação do cliente OAuth próprio e autorização individual no rclone, compartilhamento da pasta, cadastro dos UIDs de cada grupo, configuração do Tailscale nos dois sentidos e primeira partida.
4. Automatize testes unitários, integração com emulador e testes de arquivos temporários. Forneça roteiro manual reproduzível com dois PCs e mundo descartável. Não use o mundo real para validar falhas.
5. Ao concluir, relacione CA01–CA66 aos testes do MVP e informe o que passou, falhou ou depende dos dois PCs. Não declare integração real com serviços ou plataformas sem executá-la. Não aceite EULA, crie recursos externos ou altere arquivos reais dos jogadores durante o desenvolvimento.

**Definição de pronto** — A implementação deve demonstrar o ciclo completo de troca nos dois sentidos, a recusa de sessão concorrente e a recuperação de envio interrompido. Identificar explicitamente qualquer validação ainda pendente antes do uso com o mundo principal.

## 9. Referências técnicas

- [Firebase REST — escritas condicionais com ETag](https://firebase.google.com/docs/reference/rest/database)
- [Firebase — regras de segurança](https://firebase.google.com/docs/database/security)
- [rclone — Google Drive](https://rclone.org/drive/)
- [Tailscale — servidor privado de jogos](https://tailscale.com/docs/use-cases/personal-or-at-home-use/share-private-game-server)
- [Minecraft — servidor Java oficial](https://www.minecraft.net/en-us/download/server)
- [Minecraft — EULA](https://www.minecraft.net/eula)
