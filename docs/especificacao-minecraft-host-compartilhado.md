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
| Configuração inicial | Criar mundo na versão 26.4, escolher perfil de jogo, cadastrar jogadores e selecionar o perfil de memória do PC. Exigir aceite explícito da EULA por operador. |
| Java gerenciado (D22) | Managed Runtime é o único modo do MVP. O Minehost provisiona Java e JAR oficial no Fedora e Windows. Seleção manual de Java externo fica para o pós-MVP (D23). |
| Execução (D06 aprovada) | O supervisor em Go solicita ao auxiliar local que inicie o JAR oficial do Minecraft em processo Java separado, sem Docker ou WSL2. Usar diretório local próprio por grupo e mundo, versão fixa do jogo e Java compatível. |
| Rede | Uma rede Tailscale (tailnet) por grupo. Java vinculado diretamente ao IP privado do host nessa rede. Porta TCP 25565 configurável. |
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
| Interfaces (D11) | GUI desktop no MVP com prioridade no Windows e CLI independente. Toda operação da GUI deve ter equivalente na CLI, que funciona sem instalar a GUI. Escopo B aprovado na D11.1. Modelo híbrido aprovado na D11.2. Wails aprovado na D11.3. |
| Elegibilidade (D20) | [Alternativa A](armazenamento-e-elegibilidade.md) no MVP. Cada host usa a própria conta. Armazenamento delegado (D21) fica para depois do MVP. |
| Custos | Evitar servidor pago permanente. Documentar limites e cotas de armazenamento e serviços. Não ativar cobrança automaticamente. |

**Fora do MVP** — Bedrock, mods, plugins, troca sem desconexão, hospedagem 24 horas, fusão de mundos divergentes, painel web e sincronização contínua dos arquivos em uso. Também ficam para depois o editor completo de propriedades e a importação de mundos externos por pasta ou ZIP, inclusive de jogador único.

## 3. Experiência de uso

**D28.4 — CLI com Cobra (B aprovada).** Usar Cobra para manter consistentes os comandos, subcomandos, opções e textos de ajuda em português à medida que a CLI crescer. Restringir a dependência à interface de terminal. A CLI interpreta os argumentos e chama o Minehost Client. A GUI usa o mesmo cliente diretamente. Manter as regras de sessão e a validação de permissões fora dos comandos Cobra (RF44–RF45).

Usar o nome provisório `minehost`. Os exemplos representam a interface a implementar.

| Comando | Comportamento obrigatório |
|---|---|
| `minehost group list` / `minehost group select ID` | Listar grupos autorizados e selecionar o contexto local. Mostrar o grupo e o mundo antes de qualquer alteração. |
| `minehost setup` | Configura a máquina e autentica o operador. Permite criar o grupo ou entrar em um grupo existente. |
| `minehost doctor` | Testa dependências, permissões, cofre, credenciais, conectividade, espaço e porta. Informa como corrigir cada falha. |
| `minehost init --new` | Cria um mundo no grupo selecionado como OWNER ou ADMIN. Exige grupo existente e recusa substituir um mundo inicializado. |
| `minehost status` | Exibe estado remoto, host, endereço, revisão publicada, horário e pendências locais. Distingue indisponibilidade de servidor livre. |
| `minehost world list` / `minehost world select ID` | Listar nomes e IDs dos mundos, modos, versões e revisão atual ou selecionar um mundo localmente. |
| `minehost storage status` / `minehost storage usage --world ID` | Consultar saldos pessoais, consumo por grupo e utilização por mundo. |
| `minehost storage quota set VALOR [--group ID]` / `minehost storage reserve set VALOR` | Ajustar limite global ou contribuição por grupo e reserva mínima pessoal. |
| `minehost start` | Confirma elegibilidade, reserva o mundo, baixa a revisão publicada, valida, inicia e informa o endereço após o servidor ficar pronto. |
| `minehost link` / `minehost unlink` | Vincular ou desvincular o próprio perfil Minecraft no grupo selecionado (RF09.3). |
| `minehost requests list` / `minehost requests approve ID` / `minehost requests deny ID` | Listar e decidir pedidos da partida como host atual. Mostrar ação, solicitante, mundo e consequências antes de confirmar. |
| `minehost join` | Exibe o endereço do host ativo para usar em Multiplayer → Conexão direta. Não abre outro servidor. |
| `minehost stop` | Avisa os jogadores, encerra, envia, verifica, publica e libera. Só o host atual executa a parada local. |
| `minehost stop --remote` | OWNER ou ADMIN solicita a parada controlada da sessão exibida (RF84). |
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
| `minehost supervisor status` | Mostrar o estado observado do supervisor e, quando disponíveis, PID, tempo de execução e sessão associada (RF51.1–RF51.2). |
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
- **RF03** — Em grupo existente com estado válido e livre, somente OWNER ou ADMIN pode criar um mundo, inclusive o primeiro. Reservar o grupo atomicamente antes de gerar o mundo. Criar a revisão inicial com servidor parado e validar a leitura remota antes de publicar. Em falha, preservar o grupo e oferecer retomada da mesma operação pelo diário, sem duplicar o mundo. Os demais PCs usam a revisão publicada sem repetir a inicialização.
- **RF04** — Compartilhar perfil de jogo versionado com versão, hash do JAR oficial e versão compatível do Java, nome da pasta do mundo, dificuldade, modo, whitelist e parâmetros comuns. Manter memória, caminhos, credenciais e IP específicos em cada PC. Recusar perfil incompatível antes de abrir o mundo.

### Sessões

- **RF05** — Antes de iniciar, verificar pendências locais e elegibilidade conforme RF29–RF31 antes de adquirir reserva exclusiva conforme seção 5. Se ocupado, informar o host e sair. Não iniciar com dados em cache se o estado remoto estiver inacessível.
- **RF06** — Baixar a revisão indicada pelo coordenador para diretório temporário. Validar tamanho, SHA-256, formato, identidade do mundo, espaço para extração e presença de level.dat. Preservar a cópia local anterior até concluir a substituição. Nunca gerar um mundo vazio em resposta a erro de leitura.
- **RF07** — Executar o servidor sobre dados locais. Antes de entrar em RUNNING, exigir processo Java ativo, conclusão da inicialização nos logs da sessão, resposta a uma consulta administrativa do auxiliar e resposta compatível ao Server List Ping no endereço do jogo. A consulta local não comprova acesso remoto pelo Tailscale. Publicar o endereço Tailscale somente após confirmação. Distinguir processo Java em execução de servidor pronto. Se o jogo já puder ter escrito dados, conservar a reserva em caso de erro.
- **RF07.1 — Ciclo do Minecraft (L04.2.4, B aprovada).** Distinguir `STARTING` (JVM iniciada e servidor em inicialização), `LOADING_WORLD` (geração ou carregamento do mundo), `READY` (verificações da RF07 concluídas), `STOPPING` (parada controlada em andamento), `STOPPED` (encerramento normal confirmado) e `CRASHED` (saída inesperada confirmada). Quando faltar evidência do estado atual, exibir `UNKNOWN` como condição de observação. A perda de comunicação por si só não comprova queda do Java.
- **RF08** — Permitir entrada dos jogadores autorizados, inclusive do próprio host. Fechar o cliente ou terminal não encerra a sessão. Desativar reinício automático do processo Java após reboot e impedir dois comandos locais concorrentes.
- **RF09** — Enviar avisos e oferecer o assistente de partida no chat conforme RF09.1–RF09.5 (D31). No encerramento, avisar no chat com antecedência configurável, solicitar gravação completa e parada normal. Confirmar a gravação antes de solicitar a parada. Exigir evidências do salvamento final nos registros, ausência de falhas críticas de escrita e término do processo correto com código esperado. Só então capturar e validar os arquivos finais. Em timeout, queda ou encerramento forçado, sinalizar recuperação e preservar arquivos. Nunca publicar automaticamente uma parada duvidosa.
- **RF09.1** — **Avisos.** O supervisor de Partida fornece eventos ao JVM Worker, que usa modelos em português via `tellraw` pelo console local, com RCON desligado. Identificar as mensagens com `[Minehost]`. Avisar a todos sobre início, sucesso após verificação remota, falha ou suspensão dos checkpoints e retomada confirmada. Permitir silenciar início e sucesso por mundo. Manter alertas de falha e contagem regressiva de encerramento, indicando se haverá troca de host. Enviar detalhes técnicos apenas à CLI e à GUI. Registrar falhas de entrega sem bloquear o salvamento. Após a parada, informar publicação e liberação apenas na CLI e GUI.
- **RF09.2** — **Assistente Vanilla.** Durante `RUNNING`, aceitar `!mh` ou `!mh help` para abrir um menu privado clicável (alternativa C), também acessível por `/trigger minehost`. Oferecer `!mh status` (tempo de partida, último checkpoint verificado e próxima tentativa ou suspensão), `!mh vincular`, `!mh backup` e `!mh troca`. O prefixo é mensagem pública. Responder em privado e mostrar apenas ações disponíveis. Usar objetivos do tipo `trigger` habilitados pelo Worker para os botões, sem OP ou plugins. Consumir e limpar ativações, inclusive ao reconectar ou reiniciar, antes de reabilitar os objetivos. Limitar o prefixo a consultas e abertura de fluxos. Exigir ativação pelo próprio jogador para pedidos e confirmações.
- **RF09.3** — **Identidade por grupo.** Permitir ajuda e status a qualquer jogador admitido. Para solicitar ou aprovar ações, vincular o UUID do perfil Minecraft autenticado pelo servidor em `online-mode=true` ao UID Firebase de membro ativo (RF60). Distinguir o UUID do jogador do UUID da instalação (RF01). Ao escolher Vincular, o Worker identifica o jogador conectado pela ativação do trigger e o supervisor envia um código aleatório de uso único em mensagem privada. Restringir o desafio ao grupo, sessão e UUID, com validade de cinco minutos, limite de tentativas e invalidação ao sair. Na CLI autenticada, `minehost link` solicita o código sem eco e exibe grupo e perfil para confirmação. Confirmar também no jogo, em privado, exibindo a conta solicitante. Consumir o desafio e gravar no Firebase atomicamente, com validação das duas partes e unicidade nos dois sentidos por grupo. Recusar conflitos. Nunca aceitar UUID autodeclarado, apelido ou linha de chat como prova de identidade. Omitir códigos dos logs e do histórico de comandos do Minehost. Não expor credenciais.
- **RF09.4** — **Pedidos.** OWNER, ADMIN e OPERATOR vinculados podem solicitar um checkpoint ou se oferecer para assumir a hospedagem. Encaminhar o pedido identificado ao host atual na CLI e GUI e, se conectado e vinculado, em menu privado com Aprovar e Recusar. Exigir confirmação explícita do host inclusive em pedido próprio de backup. Recusar troca para si mesmo. Informar ao solicitante a decisão ou expiração. Backup aprovado usa RF21–RF22, respeita cotas, retenção e prioridade da parada, sem acumular capturas ou alterar a agenda de 15 minutos. Na troca, avisar que todos serão desconectados e exigir confirmação específica de encerramento. Executar RF09–RF11. O candidato confere a revisão e o estado `FREE`, revalida elegibilidade e executa `minehost start` no próprio PC. O pedido não transfere a reserva nem garante preferência. Se a publicação falhar, manter a reserva e orientar o host original a usar `minehost retry`.
- **RF09.5** — **Controle.** O Worker aceita apenas operações tipadas (RF53). Interpretar somente mensagens de jogador da sessão atual com sintaxe conhecida. Reservar nomes de objetivos sem sobrescrever objetivos existentes no mundo. Em caso de conflito, desabilitar o menu e orientar o host. Nunca executar texto como shell, CLI ou console. O supervisor valida grupo, mundo, sessão, conexão, vínculo, papel e reserva a cada ação. Vincular cada confirmação ao pedido, autor autorizado e sessão, consumi-la uma só vez e expirar pedidos após dois minutos. Limitar frequência por jogador e manter um pedido pendente por tipo e sessão. Invalidar pedidos ao perder controle, reiniciar, desconectar o solicitante ou revogar acesso. Sem identidade ou autorização verificável, suspender ações privilegiadas. Auditar IDs, ação, horário e resultado. Permitir remover o próprio vínculo com `minehost unlink` após confirmação. Revogar o vínculo ao remover o membro e exigir novo pareamento para substituir o perfil. Vincular não concede papel, OP ou acesso ao Drive.
- **RF10** — Com o servidor parado, preparar a captura final da sessão, calcular SHA-256, enviar para o caminho exclusivo do objeto (RF20.2), reler o conteúdo remoto e comparar tamanho e hash. Só então atualizar a revisão e liberar o grupo na mesma operação condicional. Mostrar progresso por etapa e confirmar quando for seguro desligar.
- **RF11** — Preservar dados e reserva se faltar rede, espaço, cota ou autorização. Permitir repetir a operação após corrigir a causa. Se a resposta da publicação se perder, conferir no histórico o ID da revisão e a sessão de origem antes de reenviar. Se a publicação já estiver confirmada, reconciliar o diário sem repetir o envio.
- **RF11.1 — Publicação pendente (L04.1.2, B aprovada).** Após parada e salvamento confirmados, manter `UPLOADING` durante o envio, a verificação e as tentativas automáticas da L03.5. Se as tentativas se esgotarem ou houver impedimento que exija intervenção imediata, como cota insuficiente, registrar `PUBLISH_PENDING` no Firebase por alteração condicional da mesma sessão. Preservar a reserva e a revisão oficial. Na CLI e na GUI, orientar o host original a corrigir a causa e retomar. Informar aos demais participantes que aguardam o host, sem expor cotas pessoais.
- **RF11.2 — Retomada.** Sem acesso ao Firebase ou com resultado incerto, registrar a pendência localmente e sinalizar que a fase remota não foi confirmada. Ao reconectar, aplicar RF19.3 antes de alterar a fase. Se a publicação já ocorreu, concluir apenas o diário. Caso ainda esteja pendente e a reserva seja válida, comunicar a pendência. Após correção e solicitação pela GUI ou `minehost retry` no PC original, revalidar a sessão e voltar a `UPLOADING` para retomar a mesma operação.
- **RF12** — Manter histórico e permitir restauração somente com reserva exclusiva. Confirmar revisão de origem e destino. Preservar a revisão anterior até confirmar a restauração como nova publicação. Aplicar a D26 aos arquivos excedentes sem apagar o histórico. Exibir a disponibilidade em `minehost history` e impedir restauração sem arquivo disponível e verificado.

### Supervisor e observabilidade

- **RF13** — O supervisor de Partida gerencia a sessão local. Monitorar processo Java, Minecraft e conectividade. Serializar operações que alterem o mundo. Antes de reassumir o controle, validar diário, identidade do processo Java (PID, instante de criação e vínculo com a sessão e o mundo), canal de controle e reserva remota. Se houver dúvida, preservar dados e reserva para recuperação. Fechar a CLI ou GUI, perder a rede ou sofrer falha do supervisor nunca libera o mundo.
- **RF14** — Usar `log/slog` com arquivos locais JSON Lines, rotação automática, origem (rede, partida ou processo), módulo, sessão quando aplicável e proteção de segredos conforme RNF05. Permitir leitura sem supervisor ativo. Manter o diário de recuperação separado dos logs.
- **RF15 (GUI do MVP)** — Exibir painéis **Rede** (participantes, latência, conectividade e última atualização) e **Partida** (host, fase, revisão e, no host local, jogadores e recursos). Cada painel abre seus logs já filtrados. Distinguir “Sem partida local”, “Hospedado por outro jogador” e “Estado remoto desconhecido”. Oferecer abas **Todos**, **Rede**, **Partida** e **Minecraft**, hora local, níveis de gravidade por texto e cor, busca, filtros por sessão e nível quando disponíveis, acompanhamento ao vivo, pausa da rolagem e cópia de mensagens. Apresentar erros em português com ações sugeridas e detalhes técnicos expansíveis. Permitir consultar o histórico local do supervisor sem iniciar uma partida.

<a id="d112"></a>

- **RF15.1 (D11.2 — alternativa C aprovada)** — Abrir a GUI em **Início**. O modelo híbrido combina uma visão imediata da partida com acesso direto às demais áreas por uma barra lateral permanente. Na ordem, oferecer **Início**, **Partida**, **Rede**, **Mundos**, **Backups**, **Grupo** (Membros, Jogadores e Convites), **Armazenamento**, **Ambientes Java**, **Logs** e **Configurações**.
- **RF15.2 (Início)** — Mostrar grupo e mundo selecionados, host atual, jogadores conectados quando disponíveis, disponibilidade da rede e última publicação do mundo. Oferecer hospedagem quando o grupo estiver livre e o PC for elegível. Para entrar em uma partida disponível, permitir copiar o endereço confirmado (RF72). Priorizar a retomada de envio pendente no PC original. Com estado remoto desconhecido, oferecer diagnóstico e bloquear nova hospedagem. Distinguir dados indisponíveis de uma partida sem jogadores.
- **RF15.3 — Resumo operacional local (L04.2.1, C aprovada).** Acompanhar supervisor, JVM Worker e Minecraft separadamente. Derivar o resumo local das observações disponíveis para identificar o componente afetado sem confundir a queda do supervisor com a parada do jogo. Recalcular após sincronização (RF50), sem persistir o resumo como estado independente nem alterar por ele a fase compartilhada ou a reserva. Em **Início**, apresentar a condição geral e a ação sugerida. No diagnóstico gráfico e em `minehost doctor`, exibir o estado de cada componente. Distinguir falha confirmada, informação desatualizada e estado desconhecido.


- **RF16** — Iniciar Rede em qualquer PC por solicitação explícita, ao abrir a GUI ou ao iniciar uma hospedagem. Monitorar Tailscale, pares e disponibilidade do Firebase. Marcar dados desatualizados em caso de desconexão. A presença de um participante nunca concede ou libera reserva. O monitoramento solicitado explicitamente permanece até `minehost n-supervisor stop`.
- **RF17** — Ativar Partida com `minehost start` antes da reserva. Ao executar `minehost stop`, concluir salvamento, verificação, publicação e liberação antes de encerrar o gerenciamento normal. Em falha, manter a pendência recuperável e a reserva. No novo host, iniciar outra sessão somente após reserva válida. Fechar uma janela ou parar Rede não cancela Partida. Encerrar o processo quando não houver monitoramento solicitado, GUI aberta, sessão ou operação pendente. Comandos de leitura não mantêm o processo ativo.

### Persistência e mundos

<a id="l031"></a>

<a id="l033"></a>

**L03.3 — Fontes oficiais e reconciliação orientada pelo diário (B aprovada).** Separar a confirmação da publicação da disponibilidade do arquivo permite preservar o progresso local sem substituir uma revisão válida de outro host.

| Fonte | Informação que determina | Limite |
|---|---|---|
| Firebase | Grupos, membros, permissões, reserva, host, revisão oficial (`head`), histórico, metadados de checkpoints publicados e retenção | Uma referência não comprova que o arquivo continua acessível. |
| Google Drive | Existência e disponibilidade do objeto para a conta consultada, mediante leitura e verificação de tamanho e hash | Falha de acesso não comprova exclusão. O envio do ZIP não torna a revisão oficial. |
| SQLite | Diário, etapas das operações locais, pendências, eventos, cotas pessoais configuradas e reservas de bytes | O catálogo é cache. Uma pendência local pode corresponder a uma publicação já confirmada. |
| Disco do host | Mundo em execução e progresso local ainda não publicado | Preservar arquivos divergentes. A data de modificação não autoriza publicação. |
| Cofre e mecanismos da D08 | Credenciais conforme o provedor e a conta (RF56) | O diário mantém apenas referências, sem segredos. |

- **RF18** — Usar como referência um `minehost.db` por instalação e perfil do sistema, compartilhado pelos supervisores. Separar grupos, mundos, sessões, operações, etapas e revisões por IDs estáveis. Incluir `session_events` (início, parada, publicação, falha e recuperação) e `network_events` (mudanças de conectividade e disponibilidade) no MVP, com horário UTC e origem. Permitir eventos de rede sem partida. Não persistir segredos. O catálogo local pode ser reconstruído a partir do Firebase, o diário pendente deve ser preservado.
- **RF18.1 — Cache sob demanda (L03.1.1, B).** Para consultar o histórico sem conexão e evitar sincronizar todo o catálogo, guardar no SQLite os metadados das consultas autorizadas realizadas nesse PC. Separar por projeto, UID, grupo e, quando aplicável, mundo. Atualizar a parte consultada após cada leitura remota bem-sucedida. Na GUI e na CLI, indicar a última atualização e distinguir resultado parcial, consulta vazia e dados nunca consultados. Sem conexão, sinalizar dados desatualizados e estado remoto desconhecido. Respeitar RF25 e RF27. O cache não concede permissões, não comprova disponibilidade de arquivos e não autoriza nova hospedagem. Reconstruir o catálogo sem apagar o diário pendente.
- **RF19** — Persistir intenção antes de cada efeito crítico e resultado após confirmação, em transações curtas. Não aguardar rede ou processo Java dentro da transação. Após queda, conferir diário, arquivos, processo Java, reserva e publicação por ID antes de retomar. Em erro de E/S ou corrupção, bloquear novas operações de escrita no mundo, preservar banco, arquivos auxiliares e dados locais, orientar recuperação e nunca liberar automaticamente a reserva.
- **RF19.1 — Operações independentes por sessão (L03.2.4, B aprovada).** Registrar no SQLite uma operação para a inicialização, uma para cada checkpoint, uma para o encerramento e outra para a publicação final. Cada uma tem `operation_id`, estado, etapas e resultado próprios. Vincular as operações ao mesmo projeto, grupo, mundo e `sessionId`. As etapas internas pertencem ao diário da operação. Manter a serialização da RF13 e a prioridade do encerramento. Essa divisão permite retomar a publicação sem repetir a parada do Java.
- **RF19.2 — Continuidade da publicação.** Após confirmar a parada segura, registrar a conclusão do encerramento e a intenção de publicação na mesma transação local. Se houver queda antes desse registro, reconciliar as evidências da parada conforme RF09 e RF19. A conclusão do encerramento local não libera a reserva. Só comunicar sucesso do fluxo completo após confirmar a publicação e a liberação (RF10–RF11).
- **RF19.3 — Reconciliação da publicação.** Partir da pendência no diário e consultar o histórico conforme RF11. Se a mesma revisão e sessão já constarem como publicadas, concluir o registro local mesmo que `head` tenha avançado. Caso contrário, só retomar com autorização, reserva, geração e revisão base válidas. Reaproveitar o objeto enviado após verificar sua identidade, tamanho e hash. Se a sessão foi invalidada ou outra publicação substituiu a base, isolar o progresso divergente sem alterar o histórico ou a reserva atual. Se a consulta for inconclusiva, preservar dados e pendência até nova verificação.
- **RF20** — Identificar cada mundo por `worldId` estável. Isolar diretório, perfil, versão exata do Minecraft, Java compatível, JAR oficial por hash, modo, opção hardcore, revisões e objetos no Drive. Rejeitar seleção ambígua, versão incompatível ou troca durante sessão ou pendência. Vincular retomada e restauração ao mundo original. O segundo PC seleciona o mundo existente sem repetir a criação.
- **RF20.1 — Identificação híbrida (L03.2.1, D aprovada).** Usar UUIDv7 para novos grupos, mundos, revisões e checkpoints, permitindo ordenar por criação sem depender de nomes. Exibir nomes amigáveis para grupos e mundos na GUI e na CLI, com o ID disponível para conferir a seleção. Renomear preserva o ID, as referências no Firebase e no SQLite e os caminhos dos objetos existentes. Respeitar o contexto de projeto e grupo da RF25. A ordem dos UUIDs é apenas indicativa. A revisão oficial é a apontada por `head`, mesmo com relógios divergentes.
- Preservar os identificadores externos nos formatos de origem (projeto e UID Firebase, UUID do perfil Minecraft e IDs do Drive). Manter o UUID persistente da instalação (RF01), o ID aleatório da sessão (seção 5) e a distinção entre solicitação e operação (RF49).
- **RF20.2 — Revisão e arquivo independentes (L03.2.2, B aprovada).** A chave `revisionId` identifica a revisão no histórico do mundo. Cada novo ZIP remoto recebe um UUID próprio (`objectId`) em `worlds/{worldId}/snapshots/{objectId}.zip`. O Drive atribui seu próprio `fileId`. Registrar no diário a revisão e o objeto antes do envio. Se o objeto estiver incompleto, preservar a revisão e usar outro objeto sem sobrescrever o anterior. Vincular ao histórico apenas o objeto verificado (RF10–RF11, RNF03).
- Ao migrar uma revisão, conferir tamanho e SHA-256 da cópia de destino contra a revisão original. Substituir a referência física condicionalmente, somente se a referência anterior ainda for a esperada. Preservar ID, autoria, sessão, parentesco e data de publicação. A migração não altera `head` nem consome outra vaga de retenção. Uma restauração cria uma nova revisão conforme RF12.

- **RF21** — O supervisor de Partida agenda checkpoints aos 15, 30, 45 minutos e assim por diante desde a entrada em RUNNING. Serializar com parada e recuperação. Se o anterior continuar ativo, registrar o atraso e não acumular tarefas. Dar prioridade ao encerramento seguro.
- **RF22** — Registrar a operação no diário e obter uma cópia local consistente para a versão do servidor. Confirmar gravação completa e estabilizar todos os arquivos incluídos antes de copiá-los. Se for necessário suspender o salvamento automático, o auxiliar deve armar um temporizador independente antes da suspensão e solicitar e confirmar a retomada ao concluir ou falhar a captura local, perder o supervisor ou esgotar o prazo. Invalidar a captura se a proteção interromper a cópia ou a retomada ficar incerta. Se não houver garantia de consistência, descartar a tentativa, alertar e preservar a última cópia válida. Compactar e enviar somente a cópia isolada.
- **RF22.1 — Condição de salvamento (L04.2.4).** Mostrar o salvamento separadamente do ciclo do Minecraft, pois o servidor pode continuar `READY` durante uma captura. Usar `ENABLED` para salvamento automático confirmado, `SUSPENDED` para suspensão temporária confirmada, `FLUSHING` durante a gravação completa solicitada, `RESUMING` enquanto se aguarda a confirmação da retomada, `FAILED` para falha de gravação confirmada e `UNKNOWN` quando faltarem evidências. A conclusão de `FLUSHING` não confirma a reativação do salvamento automático. Preservar a obrigação de retomá-lo após suspensão, inclusive se o supervisor cair (RF55).
- **RF23 — Identidade do checkpoint (L03.2.3 aprovada).** Atribuir um `checkpointId` a cada captura local válida (RF22). Vinculá-la ao mundo, à sessão que a produziu (`sessionId`) e à revisão oficial de origem (`baseRevisionId`). Registrar no diário o checkpoint e o objeto antes do envio. Cada novo ZIP recebe um `objectId` próprio em `worlds/{worldId}/checkpoints/{sessionId}/{objectId}.zip` e o `fileId` atribuído pelo Drive.
- **RF23.1 — Registro e retomada.** Reler o objeto e validar tamanho e SHA-256 antes de marcar a cópia como verificada no SQLite e registrar os metadados em `/groups/{groupId}/checkpoints/{worldId}/{sessionId}/{checkpointId}` no Firebase. Exigir titularidade e geração válidas. Incluir a revisão de origem, versão do perfil, horário da captura, tamanho, hash e referência física (`objectId`, `fileId` e caminho). Em resposta incerta, conferir esse registro antes de repetir. Nunca alterar `head` nem liberar a reserva ao registrar um checkpoint. Exibir no status o horário da última cópia remota verificada, alertas e atrasos.
- **RF23.2 — Reenvio e migração.** Reutilizar o procedimento da RF20.2 para evitar duplicar capturas. Ao reenviar a mesma captura após envio incompleto ou migrar o arquivo, preservar `checkpointId`, sessão, revisão de origem e horário. Só trocar a referência anterior após verificar o destino e confirmar que a referência esperada ainda está vigente. Contar a captura uma única vez na retenção e revalidar o objeto físico antes da limpeza (D26).
- **RF24** — Em `minehost recover`, comparar progresso local, revisão oficial e checkpoints verificados da sessão interrompida. Após confirmar o fim da execução anterior e obter autorização exclusiva, conferir linhagem, perfil, integridade e conteúdo antes de oferecer restauração explícita como nova revisão. Preservar os dados divergentes e impedir uso de cópia obsoleta sobre revisão mais nova.
- **RF25** — Identificar cada grupo pelo par `projectId` e `groupId` no cliente. Aplicar `groupId` em toda consulta, caminho e operação, inclusive no SQLite, no cache e nos logs exibidos por grupo. Usar pasta e configuração do rclone específicas por grupo. Validar permissões no Firebase por ação, inclusive leitura de checkpoints. Alinhar compartilhamento no Drive, acesso Tailscale e whitelist ao grupo ativo. Ao trocar de grupo, limpar a seleção de mundo. Bloquear a troca durante hospedagem ou pendência local. Revogar acessos externos separadamente e documentar que cópias já baixadas podem permanecer nos PCs.

- **RF26** — O criador recebe o papel OWNER. Enquanto o grupo existir, impedir a saída, remoção, rebaixamento ou substituição do OWNER na aplicação e nas regras do Firebase. A transferência assistida fica fora do MVP. OWNER e ADMIN podem promover membros a ADMIN. Somente OWNER pode remover ou rebaixar um ADMIN. OWNER, ADMIN e OPERATOR podem hospedar mediante reserva válida. OPERATOR não administra membros. Quem só joga pode entrar sem instalar o Minehost, sem UID do Firebase, sem acesso aos backups, sem rclone e sem autorizar o Drive. Exigir autorização da conta Minecraft na whitelist do grupo e do dispositivo na rede privada. Aplicar RF01 e as verificações de hospedagem de RF02 apenas a quem hospeda. A autorização para jogar vale em todos os mundos do grupo, independentemente do perfil salvo no backup.
- **RF27** — Validar papéis no Firebase com a identidade autenticada e as permissões anteriores à operação. Impedir autopromoção, alteração indireta de papéis por escrita no grupo inteiro e acesso cruzado. A mudança de papel não libera a reserva. A aplicação deve distinguir alteração no Firebase de conclusão verificada nos serviços externos.

- **RF28** — Confiar nos membros habilitados a hospedar. No MVP, aceitar apenas pasta privada do Meu Drive com editores individuais. Informar que Drives compartilhados institucionais ainda não são suportados. Verificar acesso entre contas e espaço da conta que envia. Indicar cota desconhecida quando necessário. Não presumir propriedade centralizada, exclusão definitiva ou espaço recuperado pela simples remoção de um arquivo da pasta.

- **RF29** — Aplicar a [política de cotas](armazenamento-e-elegibilidade.md) por conta e grupo. Só o titular altera limites. Preservar a privacidade das contas e registrar objetos, proprietários e reservas de bytes no SQLite. Aplicar a limpeza automática adiada por proprietário da D26 no MVP. Reservar o serviço centralizado para o pós-MVP.
- **RF30** — Exibir elegibilidade por mundo no diagnóstico e revalidar antes da reserva de hospedagem. Conferir papel, recursos locais, acesso e saldo efetivo para checkpoint e publicação. Bloquear o início se a capacidade for insuficiente ou desconhecida, indicando a causa. Preservar acesso ao jogo.
- **RF31** — Revalidar o saldo e reservar bytes antes de cada upload. Alertar sobre checkpoints atrasados e preservar capacidade para a publicação final. Em falha de publicação aplicar RF11. Não delegar uploads no MVP.

- **RF32** — Resolver o executável Java para o perfil selecionado e verificar a origem e o hash do JAR antes de iniciar. Usar argumentos separados, sem shell, com memória definida localmente. Manter executáveis fora das revisões e ignorar scripts de inicialização presentes nas cópias. Aplicar as mesmas regras de sessão em ambos os sistemas. Se o supervisor perder o controle do processo, bloquear a partida duplicada e orientar a recuperação.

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
<a id="d113"></a>

**D11.3 — Wails (alternativa A aprovada).** Usar Wails para a GUI desktop no Windows e no Fedora. A interface web dá liberdade para compor o painel híbrido, os gráficos de desempenho e os logs ao vivo. A experiência de Vitor com desenvolvimento web facilita a adoção pela dupla. Em contrapartida, a equipe precisará manter a integração entre a interface web e o código Go e validar o empacotamento em cada sistema.

A camada Go da GUI chama o Minehost Client diretamente e repassa resultados e eventos à interface web. A CLI usa o mesmo cliente e permanece independente do Wails.

**D28.5 — SvelteKit com TypeScript.** Usar rotas e layout compartilhado para a navegação da D11.2. Gerar arquivos estáticos com `@sveltejs/adapter-static`, desativar SSR e incorporar a saída no aplicativo Wails. Manter as operações no Go e dispensar um servidor Node.js em execução. Conferir a configuração no [guia do Wails](https://wails.io/docs/next/guides/sveltekit/) e na [documentação do SvelteKit](https://svelte.dev/docs/kit/single-page-apps).

| Decisão aprovada | Aplicação no frontend |
|---|---|
| D28.5.1 — Tailwind CSS e shadcn-svelte | Padronizar o visual e incorporar os componentes comuns conforme cada tela precisar deles. Manter os componentes específicos do Minehost separados. |
| D28.5.2 — Lucide Svelte e LayerChart | Usar Lucide Svelte para ícones e integrar LayerChart ao implementar os gráficos de desempenho. Usar componentes próprios para indicadores simples e animações nativas do Svelte. |
| D28.5.3 — Estado nativo do Svelte | Usar runes para reatividade, context para componentes relacionados e stores quando o compartilhamento ou os eventos exigirem. Atualizar a apresentação pelos eventos do Wails. O Go continua responsável pelas operações e pela validação dos comandos. |
| D28.5.4 — npm | Usar npm no Fedora e no Windows e versionar o `package-lock.json` junto ao `package.json` para reproduzir a instalação das dependências. |

<a id="d111"></a>
**D11.1 — Escopo da GUI no MVP (alternativa B aprovada).** O jogador deve conseguir administrar o grupo, hospedar e resolver problemas comuns sem aprender comandos. A GUI orienta o próximo passo e permite expandir detalhes técnicos. A CLI exige familiaridade com comandos em troca de diagnósticos mais detalhados e controle avançado dos supervisores. Essas operações técnicas adicionais podem ficar exclusivas da CLI.

A GUI deve cobrir os seguintes fluxos, respeitando o papel do membro e a identidade do host.

- **Acesso e administração.** Configurar o projeto, autenticar, ingressar, gerenciar membros, convites e jogadores e configurar a rede de forma assistida.
- **Mundos e ambiente.** Criar, selecionar e configurar mundos, gerenciar Java, consultar capacidade e ajustar cotas pessoais e retenção conforme as permissões.
- **Partida.** Acompanhar Rede, Partida e logs, consultar e copiar o endereço, iniciar a hospedagem, responder a pedidos, encerrar e cancelar a contagem enquanto permitido.
- **Diagnóstico e recuperação.** Diagnosticar falhas, retomar publicações, consultar o histórico, restaurar cópias e orientar a recuperação de sessões órfãs. Preservar as confirmações de risco da RF12, RF78 e seção 5. Somente OWNER ou ADMIN pode invalidar uma sessão na recuperação excepcional (D19.1).

- **RF45** — Para cada operação oferecida na GUI, disponibilizar um comando ou opção da CLI com entradas, permissões, efeitos e informações de resultado equivalentes. Incluir consultas e acompanhamento de operações. A apresentação pode variar. A CLI pode oferecer operações adicionais.

- **RF46** — Usar gRPC com Protocol Buffers sobre os transportes da D25.1. Definir comandos, consultas, respostas, erros e fluxos de eventos em arquivos `.proto` a partir de `minehost.v1`. Preservar a compatibilidade dentro da versão e criar nova versão para mudanças incompatíveis. Identificar operações longas por `operation_id`. Manter o código Go gerado nos adaptadores, sem acoplar o domínio ao gRPC. A CLI pode apresentar JSON independentemente do protocolo interno.

- **RF47** — Restringir o canal do Minehost Client ao usuário autorizado por permissões do socket e diretório no Fedora e ACL do named pipe no Windows. A cada inicialização, o supervisor deve gerar um token de 256 bits com `crypto/rand`, invalidar o anterior e disponibilizar o novo por mecanismo local protegido (D08). Exigir o token em cada chamada gRPC, inclusive na abertura de streams. Verificar também as permissões da operação e do grupo aplicável. Manter o token fora de argumentos, logs e backups.

### Reconexão e recuperação do cliente (D25.4)

- **RF48** — O Minehost Client deve tentar reconexão imediata após falha transitória e depois aplicar espera exponencial com limite e variação aleatória. Respeitar o prazo das consultas da CLI e o cancelamento do monitoramento contínuo. Interromper tentativas repetidas diante de falha persistente de autorização e exibir diagnóstico. Marcar dados desatualizados e bloquear comandos que alterem a sessão até confirmar o estado. Desconectar o cliente não cancela uma operação aceita.
- **RF49** — Antes do envio de um comando com efeitos, o cliente gera um `request_id` estável para a solicitação lógica. Antes de executar, o supervisor registra no SQLite, em uma transação, a associação única ao `operation_id`, solicitante, contexto e parâmetros relevantes sem segredos. Após reautorizar, devolver a operação original para repetições equivalentes e recusar reutilização divergente. Se a resposta se perder, consultar pelo `request_id` antes de reenviar com o mesmo ID. Reconciliar efeitos incertos conforme RF19. Serializar solicitações distintas conforme RF13.
- **RF49.1 — Vínculo entre solicitação e operação.** O `request_id` de `stop` identifica a solicitação de encerramento. Acompanhar também a publicação correspondente na mesma sessão. Um checkpoint agendado recebe `operation_id` próprio sem exigir solicitação da CLI ou GUI. Ao executar `retry`, associar a nova solicitação à publicação pendente já identificada no diário. Preservar o identificador da operação e da revisão após reinício do supervisor. Revalidar o contexto antes de retomar.
- **RF50** — Identificar cada execução por `supervisor_instance_id`. Entregar estado inicial e eventos sequenciais sem lacunas na mesma assinatura. Na mesma instância, retomar após o último evento aplicado se o buffer circular em memória cobrir a lacuna. Caso contrário, sincronizar o estado completo. Ao mudar de instância, obter a credencial vigente, reautenticar e exigir nova sincronização. Consultar operações pendentes e indicar recuperação até a validação de RF13. Persistir eventos críticos conforme RF18, gravar logs em arquivos rotativos conforme RF14 e manter métricas instantâneas em memória.
- **RF51** — Após queda inesperada confirmada, coordenar clientes e JVM Worker com exclusão mútua local para iniciar uma única instância do supervisor. O Worker pode iniciar o supervisor mesmo com CLI e GUI fechadas. Usar limite compartilhado de três tentativas automáticas em qualquer janela de cinco minutos. Se esgotado, orientar recuperação assistida. Respeitar paradas intencionais e reinícios planejados. Falha isolada do canal ou da autenticação não autoriza reinício. Preservar o Java e a reserva conforme RF39 e RF40.
- **RF51.1 — Ciclo local do supervisor (L04.2.2 aprovada).** Distinguir os sete estados abaixo da fase da sessão no Firebase. Toda nova instância passa por `STARTING`, inclusive após falha. Se houver uma partida a reassumir, seguir para `RECOVERING` e validar RF54 antes de retomar o controle. O encerramento normal segue `STOPPING → STOPPED` conforme RF17.

| Estado do supervisor | Significado |
|---|---|
| `STOPPED` | Parada controlada confirmada. |
| `STARTING` | Inicialização dos serviços e das dependências locais. |
| `RUNNING` | Funcionamento normal, inclusive quando apenas Rede está ativa. |
| `DEGRADED` | Funcionamento parcial. Identificar as capacidades indisponíveis e voltar a `RUNNING` quando forem restabelecidas. |
| `RECOVERING` | Reconstrução do estado local e validação do controle da partida. Preservar a reserva e o Java existente. |
| `STOPPING` | Encerramento controlado do supervisor em andamento. |
| `FAILED` | Falha confirmada que impede o funcionamento do supervisor. Aplicar RF51 em caso de queda inesperada. |

- **RF51.2 — Observação pelos clientes (alternativa B).** Quando a CLI ou GUI não puder confirmar o estado atual, exibir `UNKNOWN` com o último estado conhecido e a hora da última comunicação, se disponíveis. Essa condição existe apenas na observação do cliente. A perda de contato isolada não confirma parada ou falha nem autoriza reinício. Aplicar RF48 e RF50 para reconectar, sincronizar e atualizar o diagnóstico.


### Canal e ciclo de vida do JVM Worker (D25.5)

- **RF52** — Criar um Worker por sessão após preparar o mundo e antes de iniciar o Java. Usar serviço gRPC com Protobuf separado da API do cliente, em socket Unix no Fedora ou named pipe local no Windows, restrito ao usuário autorizado. Gerar token aleatório de 256 bits exclusivo da sessão, entregar por canal protegido e armazenar conforme D08. Preservá-lo nos reinícios do supervisor. Excluir de argumentos, logs e backups. O Worker só finaliza normalmente após a saída do Java e o registro durável do resultado local. Invalidar a credencial e fechar o canal ao finalizar.
- **RF52.1 — Ciclo do JVM Worker (L04.2.3 aprovada).** Acompanhar o ciclo do Worker separadamente da execução do Java e da condição de segurança. A perda do supervisor muda o vínculo de controle, mas por si só não indica falha no Worker.

| Estado do Worker | Significado |
|---|---|
| `STARTING` | Inicializa o Worker e prepara o canal de controle. |
| `ATTACHED` | Um supervisor autenticado detém o controle exclusivo. |
| `DETACHED` | Sem supervisor conectado, mantém as proteções locais da RF55. |
| `REATTACHING` | Valida a reassociação conforme RF54. Se aceita, volta a `ATTACHED`. Se recusada, volta a `DETACHED` enquanto o Worker estiver saudável. |
| `STOPPING` | Finaliza o gerenciamento e registra o resultado local da execução do Java. |
| `STOPPED` | Encerramento controlado concluído após a saída do Java e o registro durável do resultado. |
| `FAILED` | Falha crítica confirmada no próprio Worker. |

- **RF52.2 — Segurança do Worker (L04.2.3.1, C aprovada).** Exibir no diagnóstico a condição de segurança ao lado do estado do Worker. Usar `NORMAL` quando o salvamento e as condições operacionais estiverem saudáveis, `WARNING` para risco sem comprometimento confirmado, `CRITICAL` quando a proteção dos dados exigir intervenção imediata e `UNKNOWN` quando não for possível confirmar a segurança. Reavaliar a condição pelas evidências de salvamento e recursos. A reconexão isolada não elimina um alerta. Em condição crítica, aplicar RF55 e RF55.1, inclusive os limites para parada de emergência.

- **RF53** — Permitir apenas operações tipadas de controle do Java, consulta, eventos, avisos validados, menus e leitura e controle dos objetivos reservados ao assistente (RF09.2), identificação de jogadores conectados por UUID, salvamento, parada e preparação, conclusão ou cancelamento de checkpoints. Não oferecer console genérico. O Worker interpreta e confirma respostas e protege a retomada do salvamento (RF22). Partida agenda, copia, compacta e publica.
- **RF54** — Autenticar o supervisor e identificar sua instância. Antes de retomar comandos, confrontar diário, versão do protocolo, grupo, mundo, sessão, instância do Worker, PID e criação do Java, salvamento, operação pendente e reserva remota (RF13). Transferir o controle de forma exclusiva e rejeitar comandos da instância anterior mesmo se ela reconectar. Sem confirmação da reserva, permitir diagnóstico local e manter as proteções do Worker. Divergência exige recuperação assistida.
- **RF55** — Ao perder o supervisor, entrar em modo degradado. Invalidar capturas interrompidas, verificar a retomada do salvamento, registrar eventos locais e avisar os jogadores da suspensão dos checkpoints. Só afirmar que a gravação local está ativa após confirmação. Aplicar RF51 se a queda for confirmada. Não acessar Firebase ou Drive nem liberar a reserva. A ausência do supervisor por si só não encerra o Java. Monitorar falha de escrita, suspensão persistente e espaço crítico (D09). Admitir parada controlada em último recurso se houver controle seguro do Java correto. Preservar resultados incertos para recuperação.
- **RF55.1 — Degradação local e recuperação compartilhada (L04.1.3, B aprovada).** Manter a fase compartilhada durante a reassociação se o Worker confirmar Java saudável e salvamento ativo. Falhas isoladas de rede, Firebase ou checkpoint não exigem `RECOVERY`. Aplicar as proteções locais da RF55 e da RF67. Se a parada foi segura e apenas a publicação está bloqueada, aplicar RF11.1.
- Exigir `RECOVERY` após saída inesperada do Java, parada duvidosa, falha crítica de gravação ou divergência de identidade do processo ou da sessão após as verificações da RF54. Preservar a reserva. Sem acesso autorizado ao Firebase, registrar a falha localmente quando possível e marcar a última fase conhecida como desatualizada. Ao reconectar, validar a sessão e a geração antes de registrar a transição. Nunca alterar a reserva de outra sessão. A remoção emergencial segue RF68.3.

### Credenciais e configurações locais (D08)

- **RF56** — Acessar o cofre da conta do usuário pela porta `SecretStore`, com adaptadores para o Gerenciador de Credenciais do Windows e o Secret Service no Fedora (GNOME Keyring). Usar o desbloqueio do sistema, sem senha mestra própria. Separar as credenciais por provedor e conta. Aplicar a distribuição abaixo.

| Informação | Armazenamento no MVP |
|---|---|
| Preferências, caminhos, memória e prazos | `config.toml` local sem segredos (D28.2). |
| Diário, operações e referências às credenciais | SQLite operacional sem valores secretos (RF18). |
| Firebase | Token de renovação no cofre por projeto e conta. Token de acesso à sessão em memória. |
| Google Drive | O rclone administra o OAuth em configuração criptografada exclusiva do Minehost. Guardar a senha dessa configuração no cofre e fornecê-la ao rclone por canal protegido. |
| Tailscale | Credenciais geridas pelo próprio Tailscale. |
| Tokens IPC do supervisor e do Worker | Arquivos locais temporários separados, restritos ao usuário, fora dos mundos e das exportações. |

- **RF56.1 — Preferências locais (D28.2, B aprovada).** Usar um único `config.toml` por instalação e perfil do sistema operacional. Permitir edição manual, pela CLI e pela GUI. As três formas de edição compartilham os mesmos valores. O TOML permite organizar as opções por seção e documentá-las com comentários. Manter o diário e as cotas pessoais no SQLite e as credenciais nos destinos definidos na RF56.
- **RF57** — Proteger o diretório e os arquivos de execução desde a criação com permissões do proprietário no Fedora e ACL no Windows. Substituir o token do supervisor a cada início (RF47). Preservar o token do Worker enquanto durar a sessão, inclusive após queda do supervisor (RF52). Antes de limpar arquivos obsoletos, confirmar que nenhuma instância ou sessão ativa depende deles.
- **RF58** — Exibir em `minehost doctor` e na GUI a disponibilidade do cofre e o estado das autorizações sem revelar valores. Se o cofre estiver bloqueado ou ausente, orientar desbloqueio ou renovação, sem gravar segredos em texto puro como alternativa. Preservar logs, diário, reserva e diagnóstico local autenticado. Manter a partida em modo degradado se necessário. Exigir controle validado e espaço para capturas locais e respeitar RF54 na reassociação. Bloquear nova hospedagem ou publicação sem as autorizações necessárias. Manter envios pendentes até recuperar o acesso e só liberar a reserva após publicação verificada.

### Ingresso por link (D04)

- **RF59** — Disponibilizar aos membros autorizados um link permanente `minehost://` por grupo, reutilizável por vários participantes sem expiração automática. Permitir abertura direta pelo sistema operacional e colagem na GUI e na CLI mesmo sem registro do protocolo. Validar formato e destino e apresentar o projeto e o grupo para confirmação antes da autenticação. Não incluir tokens de sessão, credenciais do Drive ou chaves privadas no link. Exigir identidade autenticada e autorização no Firebase para acessar o grupo. Ignorar qualquer papel alegado pelo link. O ingresso não concede acesso ao Drive.

- **RF60** — Autenticar usuários do Minehost exclusivamente pelo provedor Google do Firebase. Para ingressar em um grupo existente, exigir convite prévio para o e-mail da conta Google (RF64). Validar no Firebase o provedor, o e-mail verificado e a correspondência com o convite pendente. Exibir o grupo, o papel OPERATOR e a validade na CLI e na GUI. Somente após aceite explícito, vincular o UID autenticado como OPERATOR e consumir o convite atomicamente. Usar o UID no grupo para acessos posteriores. Após remoção, exigir novo convite. O link permanente continua válido para os demais. O acesso exclusivo ao jogo independe desse fluxo.

### Cadastro de jogadores (D18 e D19)

- **RF61** — Separar por grupo os membros do Minehost, identificados por UID Firebase e papel OWNER, ADMIN ou OPERATOR, dos jogadores, identificados pelo UUID do perfil Minecraft e nome para exibição. Apenas OWNER e ADMIN podem cadastrar, alterar ou remover jogadores pela GUI e CLI. Aplicar a mesma restrição nas regras do Firebase. O host aplica a whitelist atual do grupo, inclusive após restaurações. Hospedar como OPERATOR não permite editar o cadastro nem autorizar a própria entrada.
- O vínculo opcional entre os dois cadastros segue RF09.3. Vincular um perfil não autoriza sua entrada no jogo. Ao remover um membro, invalidar seu vínculo e as ações pendentes sem excluir automaticamente o jogador. Ao remover um jogador, invalidar o vínculo e as ações pelo jogo sem alterar o papel do membro. Para revogação completa, conferir ambos os cadastros e os acessos externos (SEC11).

### Configuração assistida do proprietário (D04)

- **RF62** — Oferecer o mesmo assistente na GUI e em `minehost setup`. Com o Realtime Database inicialmente bloqueado, identificar o projeto, autenticar o proprietário pelo Google e mostrar e-mail verificado e UID. Fornecer modelos de regras e de cadastro inicial para publicação manual no console. Manter o UID autorizado em `/bootstrap/ownerUid`, fora dos grupos e protegido contra escrita por clientes, inclusive pelo OWNER. Não solicitar credenciais administrativas. Se a configuração estiver incompleta, permitir retomar a verificação sem substituir dados. O primeiro login nunca atribui autoridade.
- **RF63** — Permitir que somente o UID cadastrado administrativamente crie grupos no projeto. Validar essa identidade nas regras do Firebase e registrar o mesmo UID como único OWNER de cada novo grupo na mesma operação atômica que cria o grupo e o estado inicial da seção 5, sem sobrescrever grupos existentes. Após a confirmação, oferecer na GUI e na CLI um assistente opcional para criar o primeiro mundo, convidar membros, configurar a rede ou deixar para depois. Adiar ou interromper o assistente preserva o grupo. Permitir novas criações sem repetir a configuração inicial. Se o registro estiver ausente ou a titularidade divergir, bloquear alterações administrativas afetadas e orientar recuperação pelo console. Manter convites, papéis, jogadores, mundos, reservas, histórico, link e pasta do Drive separados por grupo. A associação em um grupo não autoriza acesso aos demais.

### Convites individuais (D04)

- **RF64** — Apenas OWNER e ADMIN podem emitir convites. Validar a permissão do emissor na emissão. O convite vale por sete dias corridos a partir da emissão, pelo relógio do Firebase. No instante de vencimento, recusar o aceite. A perda posterior do papel do emissor não cancela convites pendentes. O administrador compartilha manualmente o link permanente do grupo. O Minehost não envia e-mails no MVP.
- A autenticação por si só não consome o convite. Após recusa explícita ou expiração, exigir nova emissão com identificador e prazo próprios. Reenviar o link não renova o convite. A validade não afeta membros já admitidos. Só é possível promover a ADMIN após o ingresso. OWNER e ADMIN podem remover operadores conforme RF27.

### Sessões Firebase e continuidade da partida (D04)

- **RF65** — Centralizar no supervisor o login, a renovação e a saída pela CLI e GUI. Persistir o login entre reinícios até logout, invalidação ou revogação. Identificar a sessão por projeto Firebase e UID, conforme D08. Reutilizá-la entre grupos do mesmo projeto, verificando a associação atual e o papel em cada grupo. Manter os tokens fora da CLI, GUI e JVM Worker.
- **RF65.1 — Diagnóstico do Firebase (L04.3.2, B aprovada).** Mostrar na CLI e na GUI três dimensões independentes. Isso permite identificar se a correção depende da conexão, do login ou da associação a um grupo específico.

| Dimensão e escopo | Estados |
|---|---|
| Conectividade com o Firebase | `UNKNOWN` sem diagnóstico conclusivo, `CONNECTING` durante a verificação, `ONLINE` com serviço acessível e `OFFLINE` quando inacessível. |
| Autenticação por projeto e conta | `SIGNED_OUT` sem login, `AUTHENTICATING` durante o login, `AUTHENTICATED` com sessão válida, `REFRESHING` durante a renovação, `REAUTH_REQUIRED` quando for necessário novo login e `UNKNOWN` se a validade for incerta. |
| Autorização da conta por grupo | `AUTHORIZED` com associação ativa e papel confirmado, `PENDING_INVITE` com convite válido aguardando aceite, `ACCESS_DENIED` com recusa confirmada de acesso ao grupo e `UNKNOWN` se não for possível confirmar a autorização. |

Uma falha transitória de comunicação não comprova revogação nem exige novo login. Sinalizar dados antigos e usar `UNKNOWN` na dimensão que não puder ser confirmada. Um convite pendente não concede acesso (RF60). A recusa de acesso a um grupo preserva o login e as associações aos demais. Negar uma ação incompatível com o papel do membro não muda sua associação `AUTHORIZED` (RF27).

- **RF66** — Enquanto houver atividade, renovar antes da expiração do ID token e conferir a validade antes de operações críticas. Ao retomar o uso, renovar se necessário. Coordenar uma renovação por vez por projeto e conta. Se a resposta indicar expiração recuperável, tentar uma renovação adicional e reconciliar a operação antes de repeti-la (RF11 e RF49). Atualizar o cofre se houver novo token de renovação. Distinguir permissão negada no grupo, falha transitória e credencial inválida. Neste último caso, parar as tentativas automáticas e pedir novo login.
- **RF67** — Na falta de conectividade ou autenticação, preservar diário, arquivos e reserva. Suspender operações remotas que dependam de autorização indisponível. Permitir a continuidade com Java saudável e salvamento confirmado. Fazer capturas locais consistentes somente com controle validado e espaço suficiente, preservando margem para a gravação final. Alertar progressivamente sobre o tempo sem checkpoint remoto confirmado e recursos disponíveis. O tempo isolado não encerra a partida. Em risco de perda de dados, aplicar RF39–RF40 e RF55. Permitir reautenticação durante a pendência. Antes de retomar, conferir projeto, UID, grupo, papel, sessão e reserva atuais. Uma divergência exige recuperação assistida.
- **RF68** — Ao solicitar logout local, indicar a conta, o projeto e os grupos afetados. Se estiver hospedando, oferecer cancelar ou confirmar o encerramento normal. Só apagar as credenciais Firebase locais dessa conta e projeto após resolver operações críticas, confirmar a publicação final e verificar a liberação da reserva. Em falha, manter a pendência recuperável. Preservar associações aos grupos e autorizações independentes do Drive e Tailscale. Para remoção normal do host pelo Minehost (exceção na RF68.3), exigir a mesma conclusão da sessão antes de aceitar a remoção. Verificar a reserva no Firebase no momento da alteração, inclusive em escritas diretas. Respeitar RF26. Se o provedor revogar o acesso antes disso, aplicar RF67 sem presumir que a reserva foi liberada.
- **RF68.1 — Saída planejada (D19.2 e D19.2.1).** Para preservar os mundos sem depender da conta de quem sai, aplicar a [migração assistida](matriz-permissoes.md#d19) em todos os mundos. Preservar a revisão atual, a retenção, a última cópia válida de cada tipo e os arquivos protegidos ou em uso. Com consentimento do destino, verificar as cópias em conta que permanece antes de atualizar referências, sem alterar a autoria nem apagar originais. Se faltar espaço, aguardar ou permitir ao OWNER ajustar a retenção dentro da D26 e recalcular. Revalidar inventário e reserva antes de concluir a saída. Manter a saída pendente se faltar alguma cópia necessária.
- **RF68.2 — Remoção assistida (D19.3).** Como cada serviço controla seu próprio acesso, aplicar a remoção autorizada no Firebase e sincronizar a whitelist automaticamente apenas se o cadastro de jogador também for removido (RF61). Orientar a revogação manual no Drive e, quando aplicável, no Tailscale. Conferir OP à parte. Exibir na GUI e CLI resultado, data e origem de cada verificação. Manter pendências visíveis até confirmação, inclusive após a remoção no Firebase.
- **RF68.3 — Remoção emergencial do host (D19.4, B).** Para proteger o grupo quando o host perde a confiança dos membros, somente o OWNER pode remover o host ADMIN ou OPERATOR sem aguardar publicação final ou migração. Na GUI e na CLI, identificar grupo, host e sessão e exigir confirmação explícita do risco de perder progresso e acesso a cópias. Validar no Firebase a autoridade anterior à operação, o host, a sessão e a geração. Em uma única alteração condicional, revogar a associação no grupo, invalidar vínculo e pedidos pendentes, bloquear publicações da sessão, preservar a reserva em RECOVERY e registrar autor, alvo, grupo, sessão, motivo e horário. Se a sessão mudou, recusar e reavaliar. Aplicar RF68.2 aos acessos externos. Manter o bloqueio até recuperação pela D19.1.

### Rede privada por grupo (D07)

- **RF69** — Associar cada grupo a uma tailnet distinta. Oferecer configuração manual assistida na GUI e CLI, com orientações para entrada na rede, políticas de acesso à porta do jogo e testes entre PCs. O administrador aplica as políticas. Não exigir credenciais da API administrativa. Distinguir autorização de rede, whitelist e associação no Firebase. Sinalizar verificações inconclusivas. Bloquear o início se a rede esperada não puder ser identificada ou estiver incorreta.
- **RF70** — Rede identifica o endereço Tailscale do host atual. Partida gera localmente `server-ip` e `server-port` antes de iniciar o Java. Ignorar endereços restaurados. Recusar IP ausente, genérico ou alheio e porta ocupada. Antes do anúncio (RF07), conferir as escutas IPv4 e IPv6 do processo. Se houver exposição indevida, retirar o anúncio e iniciar parada segura conforme RF09. Nunca recorrer à LAN.
- **RF71** — Manter estados independentes da partida. O estado inicial decorre do diagnóstico. Usar `NOT_INSTALLED` para cliente ausente, `STOPPED` para serviço parado, `AUTH_REQUIRED` para login necessário, `CONNECTING` durante conexão, `OFFLINE` sem rede, `DEGRADED` para rede incorreta, parcial ou não validada e `ONLINE` após validação da rede esperada. Rede online não comprova prontidão do jogo. Manter verificações essenciais durante hospedagem mesmo após parar o monitoramento geral.
- **RF72** — Ao perder a rede privada, marcar o endereço como indisponível, preservar Java, salvamento e reserva e manter checkpoints quando seguros e autorizados. Monitorar o retorno automaticamente. Antes de anunciar de novo, conferir rede, IP, porta, escutas e resposta do jogo. Se o novo endereço exigir reinício do Java, orientar parada controlada e nova hospedagem conforme o protocolo normal. Não iniciar segunda JVM. Exibir o IP Tailscale e a porta confirmados do host atual na CLI e na GUI, com opção de copiar na GUI. O [endereço fixo por grupo](rede-tailscale.md) fica para depois do MVP.
- **RF72.1 — Conectividade e capacidades (L04.3.1, C aprovada).** Avaliar Tailscale, Firebase e Google Drive separadamente. Derivar o resumo de conectividade e as ações disponíveis para o grupo e a sessão atuais. Na GUI e na CLI, mostrar o resultado e o horário da última verificação por serviço, o motivo de cada bloqueio e a ação sugerida. Sinalizar dados desatualizados ou inconclusivos. Recalcular após mudanças e revalidar dependências antes de executar a ação. O resumo por si só não autoriza operações nem altera a reserva.

A tabela considera a perda isolada de cada serviço. As ações locais exigem controle validado, salvamento seguro e espaço suficiente conforme RF55 e RF67. As demais dependências e permissões devem estar válidas. Em falhas simultâneas, aplicar todas as restrições pertinentes.

| Capacidade | Sem Tailscale | Sem Firebase | Sem Drive |
|---|---|---|---|
| Manter o Java ativo e salvar localmente | Sim | Sim | Sim |
| Fazer captura local consistente | Sim | Sim | Sim |
| Jogar pela rede privada em partida ativa | Não | Sim | Sim |
| Publicar checkpoint remoto | Sim | Não | Não |
| Encerrar localmente com segurança | Sim | Sim | Sim |
| Concluir publicação final pelo fluxo normal | Sim | Não | Não |
| Iniciar nova hospedagem | Não | Não | Não |

Distinguir parada local de publicação confirmada. Com envio pendente, aplicar RF11.1–RF11.2. Se apenas a confirmação se perdeu, conferir o histórico antes de repetir efeitos (RF19.3).


### Capacidade e alertas de armazenamento (D09)

- **RF73** — Registrar os tamanhos reais compactado (`bytes`) e extraído (`uncompressedBytes`) nas revisões. Validar a extração efetiva. Aplicar a [política D09](armazenamento-e-elegibilidade.md) para margem, pico local por volume, saldo para checkpoint e revisão final e geração.
- **RF74** — Monitorar disco e Drive nos intervalos e pontos de revalidação da D09. Exibir separadamente estado, saldo, necessidade, déficit e ação corretiva na CLI e GUI do titular. Priorizar o salvamento local e a revisão final. Nunca liberar a reserva por falta de espaço.
- **RF74.1 — Diagnóstico do Google Drive (L04.3.3 aprovada).** Mostrar separadamente as quatro dimensões em `minehost doctor` e na GUI. Uma conta autorizada pode ter acesso diferente em cada grupo e espaço suficiente para apenas algumas operações.

| Dimensão | Estados |
|---|---|
| Conectividade | `UNKNOWN` se inconclusiva, `CONNECTING` durante a verificação, `ONLINE` se o serviço estiver acessível e `OFFLINE` se estiver inacessível. |
| Autorização da conta pelo rclone | `NOT_CONFIGURED` sem configuração, `AUTHORIZING` durante a autorização, `AUTHORIZED` com credenciais válidas, `REFRESHING` durante a renovação, `REAUTH_REQUIRED` quando for necessária nova autorização e `UNKNOWN` se a validade for incerta. |
| Acesso à pasta do grupo | `NOT_CONFIGURED` sem pasta definida, `READ_WRITE` com leitura e escrita confirmadas, `READ_ONLY` com acesso restrito à leitura, `ACCESS_DENIED` com recusa confirmada e `UNKNOWN` se inconclusivo. |
| Capacidade por operação | Aplicar `HEALTHY`, `WARNING`, `LOW`, `CRITICAL` e `UNKNOWN` conforme a [D09](armazenamento-e-elegibilidade.md). Restringir valores pessoais ao titular (RF74–RF75). |

- **RF74.2 — Verificação por arquivo.** Conferir as permissões necessárias sobre cada objeto durante transferências e migrações. Uma recusa isolada bloqueia a operação afetada sem invalidar o diagnóstico da pasta, da conta ou do serviço. Com pasta `READ_ONLY`, permitir downloads autorizados e bloquear envios e novas hospedagens. A escrita na pasta não autoriza excluir arquivos de terceiros. Aplicar D26 e RF85.

- **RF75** — Usar o assistente da partida (RF09.1) para avisar o host vinculado e conectado, em privado, ao entrar em alerta de capacidade. Avisar todos quando houver impacto na partida, como suspensão de checkpoints, risco de parada ou retomada confirmada. Não divulgar saldos, contas ou cotas no chat. Evitar repetir a mesma mensagem a cada verificação. Manter diagnóstico local mesmo se o host não estiver no jogo.

### Retenção de cópias por mundo (D26)

- **RF76** — Permitir apenas ao OWNER configurar na CLI e na GUI dois limites inteiros por mundo, com mínimo de um por tipo. Manter por padrão os três checkpoints e as duas revisões oficiais mais recentes, incluindo a atual. Aplicar a [limpeza adiada por titular](armazenamento-e-elegibilidade.md) com consentimento, revalidando a política antes de excluir. Não excluir a revisão atual, a última cópia válida de cada tipo nem arquivos protegidos ou em uso. Só tornar uma revisão excedente elegível após confirmar a publicação da substituta. Preservar os metadados e distinguir exclusão pendente de exclusão confirmada.

### Primeira partida e configurações (D10)

- **RF77** — Oferecer na CLI e na GUI os mesmos dois níveis de edição para OWNER e ADMIN. No básico, solicitar nome, mostrar a versão fixa Java Vanilla 26.4 e permitir escolher modo, dificuldade, seed (aleatória por padrão) e Hardcore com confirmação explícita. Aplicar os parâmetros de geração ao criar o mundo. Inicializar somente mundos novos. Preservar a recuperação das cópias do próprio Minehost.

| Perfil inicial | Modo | Dificuldade | Hardcore |
|---|---|---|---|
| Sobrevivência (padrão) | Sobrevivência | Normal | Não |
| Criativo | Criativo | Pacífica | Não |
| Hardcore | Sobrevivência | Difícil | Sim |
| Aventura | Aventura | Normal | Não |

No avançado, oferecer limite de jogadores (10), PvP (ativo), geração de estruturas (ativa), raio de proteção do spawn (16 blocos) e regras de jogo de uma lista validada para a versão. Rejeitar combinações incompatíveis com Hardcore. Manter autenticação online e whitelist obrigatórias, RCON desligado e IP gerenciado pelo Minehost.

- **RF78** — Em Hardcore, permitir a OWNER e ADMIN restaurar revisão ou checkpoint conforme RF12. Antes de prosseguir, exigir confirmação adicional de que voltar no tempo pode desfazer mortes. A decisão cabe ao usuário. Manter Hardcore ativo e publicar uma nova revisão.
- **RF79** — Guardar um único perfil de memória do servidor por computador, comum a todos os mundos e grupos, fora das revisões e sem sincronização. Oferecer os valores iniciais abaixo, sujeitos a teste nos dois PCs.

| Perfil | Heap inicial | Heap máximo |
|---|---|---|
| Econômico | 1 GB | 2 GB |
| Equilibrado | 1 GB | 4 GB |
| Desempenho | 2 GB | 6 GB |
| Alta capacidade | 2 GB | 8 GB |

Antes de iniciar, verificar a memória disponível para o heap máximo, o restante da JVM, o sistema e o cliente Minecraft no mesmo PC. Se faltar memória, bloquear a partida e sugerir um perfil menor quando viável. Aplicar mudanças no próximo início.

- **RF80** — OWNER e ADMIN configuram a duração padrão por mundo (60 segundos inicialmente). O host pode escolher de 15 a 300 segundos por encerramento, inclusive na troca de host. Avisar no chat no início, aos 30 e 10 segundos restantes e de 5 a 1, omitindo marcas já passadas ou repetidas. Até começar a gravação final, permitir ao host cancelar e avisar os jogadores do cancelamento. Em emergência, encurtar a espera quando necessário para proteger os dados. Preservar RF09–RF11, inclusive a reserva até confirmar a publicação.
- **RF80.1 — Contagem compartilhada (L04.1.1, B aprovada).** Registrar `COUNTDOWN` no Firebase para que os demais PCs acompanhem a parada cancelável pela CLI e GUI, inclusive fora do jogo. Mostrar o tempo restante e indicar se haverá troca de host. Manter os avisos no chat da RF80. A partida continua ativa e reservada. Só o host pode cancelar, inclusive em parada remota. O supervisor serializa o cancelamento e o início da gravação final. Se cancelar primeiro, voltar a `RUNNING` na mesma sessão, sem preferência para o candidato. Ao iniciar a gravação final, passar a `STOPPING` e recusar cancelamentos posteriores. O fim do prazo exibido nunca libera a reserva.
- **RF81** — Na inicialização, permitir que o host reduza a distância de visão do servidor (`view-distance`) apenas no próprio PC. Preservar o valor original no perfil compartilhado e excluir o ajuste local das revisões. Usar sempre a distância de simulação (`simulation-distance`) definida para o mundo, independentemente do host (D10.5).

### Administração e visibilidade (D19.5–D19.9)

Aplicar a [matriz de permissões](matriz-permissoes.md) na GUI, CLI e nas regras do Firebase, inclusive para escritas diretas. Separar as permissões gerais das restritas ao OWNER.

- **RF82 — Grupo e mundos (D19.5 e D19.6).** OWNER e ADMIN editam nome, descrição e configurações gerais do grupo e podem criar, configurar, arquivar e desarquivar mundos. Somente OWNER altera a pasta do grupo. ADMIN e OPERATOR podem sair conforme RF68.1. Um mundo `ACTIVE` pode ser hospedado se elegível. Um mundo `ARCHIVED` conserva histórico e cópias sob a D26, fica oculto da lista padrão e não aceita hospedagem até ser reativado. Impedir arquivamento de mundo em uso.
- **RF83 — Exclusão definitiva (A).** Para simplificar a administração, somente OWNER pode excluir um mundo ou grupo, imediatamente após confirmação explícita, sem prazo de recuperação. Identificar o alvo e os mundos afetados e informar a irreversibilidade. Na gravação condicional, revalidar papel, alvo, estado FREE e ausência de publicação ou recuperação pendente. Se houver disputa com nova reserva, impedir que ambas vençam. Excluir o registro no Minehost não autoriza apagar arquivos do Drive. Preservar outros grupos e o cadastro administrativo do projeto (RF63).
- **RF84 — Encerramento remoto (D19.7, C).** Para encerrar uma partida mesmo com o host longe do teclado, permitir a OWNER e ADMIN solicitar pela GUI ou CLI a parada controlada de uma sessão remota específica. Mostrar grupo, mundo, host e desconexão dos jogadores antes da confirmação do solicitante. Validar UID e papel no Firebase e revalidar autorização, sessão e reserva no supervisor do host antes de agir. Sem aceite adicional do host, executar uma única vez a contagem, os avisos, o salvamento, a parada e a publicação normais (RF80, RF09–RF11). Preservar o cancelamento pelo host até a gravação final. Não conceder acesso ao console nem aceitar comandos arbitrários. Recusar pedidos vencidos, revogados ou de outra sessão. Se o supervisor estiver inacessível, não programar uma parada para quando voltar. Em resposta incerta, reconciliar pelo ID do pedido. Só informar liberação após publicação confirmada. Os pedidos de troca da RF09.4 continuam exigindo aceite do host.
- **RF85 — Exclusão manual de backups (D19.8).** Somente OWNER autoriza a exclusão individual de uma cópia elegível. Exigir consentimento do titular e revalidar RF76 na execução. Manter metadados e distinguir pendência de exclusão confirmada. A limpeza automática da D26 permanece independente.
- **RF86 — Visibilidade (D19.9).** Membros ativos consultam grupo, membros e papéis, host, estado da partida, mundos, configurações compartilhadas, revisões, checkpoints e consumo agregado por mundo. Restringir auditoria administrativa a OWNER e ADMIN. Não expor cotas, consumo pessoal, credenciais ou logs locais de terceiros. Preservar a visão limitada do jogador sem associação (D31).

## 5. Protocolo de exclusividade e recuperação

**Regra central** — Apenas uma sessão autorizada pode escrever no mundo. O Drive armazena os arquivos. A autorização vem de uma única transação no coordenador. Consultar uma pasta e depois criar um arquivo chamado lock permite corrida entre dois computadores.

<a id="l02"></a>

**L02 — Criação independente com assistente opcional (C aprovada).** Separar a criação do grupo da geração do primeiro mundo permite organizar a rede e convidar membros antes de hospedar. O OWNER pode inclusive delegar a criação do primeiro mundo a um ADMIN. Criar `/groups/{groupId}` somente se ausente (RF63), com seu único OWNER e o seguinte valor inicial em `/groups/{groupId}/state`, sem sessão nem mundos.

```json
{"schema": 1, "generation": 0, "phase": "FREE"}
```

Um grupo livre sem mundos aceita a criação de um mundo. A hospedagem exige uma revisão publicada. Se o grupo existir sem estado válido, bloquear reservas e orientar a recuperação assistida com conferência do registro e do histórico. Nunca recriar o estado automaticamente. Se a resposta da criação do grupo se perder, reler o registro e reconciliar a operação antes de repetir (RF49).

Exemplo de estado livre após a primeira publicação. A chave do mundo permanece igual mesmo que o nome mude. O campo `head` referencia a chave da revisão no histórico.

```json
{
  "schema": 1,
  "generation": 4,
  "phase": "FREE",
  "session": null,
  "worlds": {
    "019b5123-4567-7abc-8def-123456789abc": {
      "name": "criativo_amigos_MPMG",
      "head": "019b5124-7890-7c12-9123-abcdef123456",
      "history": {
        "019b5124-7890-7c12-9123-abcdef123456": {
          "parent": null,
          "sessionId": "uuid-da-sessao",
          "object": {
            "objectId": "cb473024-54ec-4912-a117-a31ae9a1c709",
            "fileId": "id-do-arquivo-no-drive",
            "path": "worlds/019b5123-4567-7abc-8def-123456789abc/snapshots/cb473024-54ec-4912-a117-a31ae9a1c709.zip"
          },
          "sha256": "substituir-por-64-digitos-hexadecimais",
          "bytes": 123456,
          "uncompressedBytes": 234567,
          "profileHash": "sha256-do-perfil",
          "authorUid": "uid-do-autor",
          "publishedAt": "2026-12-20T22:00:00Z"
        }
      }
    }
  }
}
```

1. Ler o estado do grupo existente com `X-Firebase-ETag: true`. Exigir leitura conclusiva, estado válido e `FREE`. Para hospedar, conferir mundo ativo e revisão válida. Para criar qualquer mundo, conferir RF03 e disponibilidade do nome e do identificador no grupo. Preservar os demais mundos. Disputar a transição para `PREPARING` com `PUT` e `If-Match` usando o ETag recebido. Mesmo para mundos distintos, só o vencedor inicia o Java. Após HTTP 412, reler o estado e informar a disputa sem sobrescrever o vencedor.
2. Manter a reserva no nível do grupo. Toda referência a head e histórico corresponde a `worlds/{worldId}`. Registrar na reserva o worldId, UID, ID da máquina, ID aleatório da sessão, revisão base, finalidade e horário. Incrementar generation a cada alteração. Manter diário local persistente antes de efeitos externos. Em resposta incerta, reler e conferir a identidade da operação.
3. Fluxo normal de estados: FREE → PREPARING → RUNNING → COUNTDOWN → STOPPING → UPLOADING → FREE. Inicialização e restauração podem ir de PREPARING para UPLOADING. Com salvamento final confirmado, permitir `STOPPING → PUBLISH_PENDING` quando o envio já estiver impedido e `UPLOADING → PUBLISH_PENDING → UPLOADING` conforme RF11.1–RF11.2. Se houver dúvida sobre a parada ou a integridade dos dados após possíveis escritas, exigir `RECOVERY`. Sem rede, preservar a reserva e o diário.
4. Em cada mudança, conferir sessão, proprietário, geração esperada e revisão base. Publicar histórico, novo head e liberação juntos no mesmo PUT condicional. Um cliente antigo jamais deve avançar o head após perder a reserva. Se a preparação falhar antes de iniciar o Java, sem possibilidade de escrita no mundo ou de publicação pendente, cancelar a reserva condicionalmente sem alterar o head.
5. Não liberar por tempo, ausência de ping ou Tailscale offline. Um PC isolado ainda pode estar executando o jogo. Se o coordenador ficar indisponível durante a partida, permitir parada local segura, manter pendência e impedir nova hospedagem até reconciliação.
6. Após queda, preferir recuperação no PC original. Verificar processo Java, diário e arquivos, fazer cópia de segurança e orientar validação do mundo antes de publicar. Se a retomada for inviável, um OWNER ou ADMIN ativo pode intervir individualmente, inclusive quando o OWNER era o host. Exigir registro de como confirmou a parada do Java antigo, cópia verificada e aceite da possível perda de progresso. Sem esses requisitos, manter o bloqueio. Validar papel, sessão, geração e revisão base ao invalidar a sessão e gravar a auditoria na mesma operação condicional. Preservar a revisão oficial e a associação do membro. Restaurar um checkpoint exige nova reserva (RF12). Ao retornar, o antigo host deve isolar dados divergentes sem publicá-los.
   - Após remoção emergencial, a sessão revogada não pode publicar nem liberar a reserva, mesmo que o antigo host seja readmitido. Preservar a revisão oficial. Exigir a recuperação do item 6 antes de nova hospedagem.
7. Aplicar regras Firebase com acesso negado por padrão e permissões por grupo, ação e UIDs autorizados, cadastrados fora do estado mutável. Proteger histórico, titularidade, avanço de geração e transições. Restringir a recuperação excepcional a OWNER ou ADMIN e registrar motivo, horário, UID e sessão anterior. Testar regras no emulador. O modelo pressupõe amigos confiáveis usando a CLI. A coordenação não impede que alguém rode uma cópia manualmente.

<a id="l034"></a>

### L03.4 — Atomicidade por serviço com reconciliação (B aprovada)

Cada serviço confirma sua parte separadamente. O diário permite retomar a operação entre essas confirmações sem exigir um coordenador central próprio.

1. **SQLite.** Registrar a intenção e os identificadores em transação curta antes do efeito externo. Encerrar a transação antes de aguardar a rede ou o Java (RF19).
2. **Drive.** Quando houver envio, verificar o objeto remoto antes de referenciá-lo no Firebase. Uma falha posterior pode deixar um ZIP sem referência. Preservar a última cópia válida e reconciliar antes de reenviar ou excluir.
3. **Firebase.** Confirmar cada linha da tabela em uma única gravação atômica ou rejeitá-la por inteiro. Validar permissões e condições de concorrência no momento da gravação, inclusive em escritas diretas.
4. **SQLite.** Registrar o resultado confirmado em nova transação curta. Se a resposta se perder ou o supervisor cair antes desse registro, consultar o resultado remoto pelos IDs originais antes de repetir qualquer efeito (RF19.3 e RF23.1).

| Operação no Firebase | Alterações confirmadas juntas |
|---|---|
| Criar grupo | Grupo, único OWNER e estado inicial livre com geração zero (RF63). |
| Aceitar convite | Associação do UID como OPERATOR e consumo do convite (RF60). |
| Reservar o grupo | Host, máquina, sessão, mundo, revisão base, finalidade, horário, fase `PREPARING` e incremento da geração. |
| Publicar revisão | Entrada no histórico com o objeto verificado, novo `head`, incremento da geração e liberação da reserva em `FREE`. |
| Registrar checkpoint | Metadados e referência do objeto verificado, atualização da lista ativa e pendências de retenção aplicáveis por titular. Preservar `head` e reserva. |
| Recuperação excepcional | Invalidação da sessão anterior, atualização da geração e registro de auditoria após as confirmações da D19.1. |
| Remoção emergencial | Revogação da associação, invalidação do vínculo e pedidos, bloqueio da sessão, reserva mantida em `RECOVERY`, avanço da geração e auditoria (RF68.3). |

Para checkpoints, revalidar sessão, geração e política de retenção na gravação. O registro fica fora de `state` (RF23.1). Um `PUT` apenas em `state` não abrange essa operação. A limpeza física no Drive segue a D26 separadamente. Uma revisão excedente só se torna elegível após a publicação confirmada da substituta (RF76).

<a id="l035"></a>

### L03.5 — Recuperação automática limitada (B aprovada)

Após uma falha transitória de comunicação com o Drive ou o Firebase, o supervisor faz até três novas tentativas para a etapa pendente. Aguardar **5 segundos** após a falha inicial, **15 segundos** após a primeira tentativa malsucedida e **45 segundos** após a segunda. Registrar o progresso no diário para que reiniciar o supervisor não reinicie a contagem. Essa política permite superar interrupções breves sem repetir indefinidamente operações de resultado incerto.

A cada tentativa, consultar primeiro o resultado da etapa pelos IDs registrados. Se já estiver confirmada, atualizar o diário e prosseguir. Se a consulta for inconclusiva, repetir apenas a verificação dentro do limite. Antes de repetir uma escrita, confirmar que ainda é necessária e revalidar as permissões e condições da operação (RF19.3, RF67).

| Etapa | Evidência e ação |
|---|---|
| Envio ao Drive | Reutilizar o objeto se tamanho e hash conferirem. Se estiver comprovadamente incompleto, usar outro `objectId` sem alterar a identidade lógica da revisão ou do checkpoint. |
| Publicação | Consultar o histórico pela revisão e sessão. Se a publicação estiver ausente e a reserva continuar válida, retomar a gravação condicional. Isolar dados divergentes se a sessão tiver sido invalidada (RF19.3). |
| Registro de checkpoint | Consultar o `checkpointId` na sessão original e conferir a referência. Se ainda faltar o registro, aplicar RF23.1 e respeitar a prioridade da parada. |
| Limpeza | Conferir o arquivo pela conta titular e pelo ID. Se a exclusão estiver confirmada, concluir a pendência. Se o arquivo permanecer, revalidar consentimento, retenção e proteções antes de excluir. Perda de acesso não comprova exclusão. |

Ao esgotar as tentativas, preservar a pendência e informar a etapa e a ação necessária na GUI e na CLI. Manter o monitoramento de conectividade sem reiniciar automaticamente o ciclo esgotado. Para publicação pendente, oferecer retomada na GUI ou por `minehost retry` no PC original. O esgotamento nunca libera a reserva.

Falta de espaço ou cota exige correção antes de retomar. Em corrupção do SQLite, bloquear escritas e orientar recuperação (RF19). Para credenciais expiradas, aplicar o limite próprio da RF66. A reconexão do cliente (RF48) e o reinício do supervisor (RF51) mantêm suas políticas independentes.

<a id="l044"></a>

### L04.4 — Diário de operações locais (B aprovada)

**RF19.4 — Estado e etapa independentes.** O estado indica como prosseguir. A etapa identifica o trabalho em curso, como captura, envio, verificação ou confirmação no Firebase. Essa separação permite retomar a mesma operação sem repetir etapas confirmadas. Persistir no SQLite o estado, a etapa, os IDs e o contexto da RF19.1, o último resultado confirmado e, quando aplicável, motivo do bloqueio, intenção de cancelar, número de tentativas e horário da próxima. Atualizar o diário conforme RF19. Exibir na CLI e na GUI a etapa, o estado e a próxima ação, sem segredos.

| Estado local | Quando usar | Como sair |
|---|---|---|
| `PENDING` | Intenção registrada, execução ainda não iniciada. | Ir para `RUNNING` após validação, `BLOCKED` se faltar um requisito ou `CANCELLING` se o cancelamento for aceito. |
| `RUNNING` | Etapa em execução. | Avançar a etapa após confirmação. Concluir, cancelar se permitido, bloquear, registrar falha definitiva ou reconciliar um resultado incerto. |
| `WAITING_RETRY` | Falha transitória com tentativa disponível na L03.5. | Ao vencer a espera, ir para `RECONCILING`. Preservar prazo e contador após reinício. |
| `RECONCILING` | Resultado incerto, retomada ou interrupção durante um efeito. | Conferir evidências. Concluir o que já ocorreu, voltar a `RUNNING` ou `CANCELLING` apenas quando seguro, aguardar nova tentativa ou bloquear. |
| `BLOCKED` | Falta de espaço, autorização, controle seguro ou tentativas esgotadas. | Corrigir a causa e passar por `RECONCILING` com o mesmo ID. Após esgotar tentativas, exigir retomada explícita. |
| `CANCELLING` | Cancelamento aceito antes do ponto irreversível. | Interromper novas etapas e confirmar os efeitos do cancelamento. Se houver dúvida, reconciliar mantendo a intenção de cancelar. |
| `CANCELLED` | Cancelamento seguro confirmado. | Terminal. |
| `COMPLETED` | Resultado da operação confirmado. | Terminal. Encerrar o Java e publicar são operações distintas (RF19.2). |
| `FAILED` | Falha definitiva comprovada, como captura inválida descartada após confirmar a retomada do salvamento. | Terminal. Preservar diagnóstico. Uma nova operação autorizada recebe outro ID. |

**RF19.5 — Retomada e cancelamento.** Um resultado desconhecido nunca basta para registrar falha definitiva. Aplicar as esperas da L03.5 a falhas transitórias de comunicação, inclusive ao reconciliar. Após reinício, conferir efeitos em andamento antes de retomar. Uma operação bloqueada por envio pendente mantém os IDs originais ao receber `retry`. Repetir uma solicitação já concluída devolve o resultado registrado conforme RF49. Os estados terminais do diário não liberam a reserva por conta própria.

Aceitar cancelamento apenas onde o fluxo o prevê. Fechar uma interface ou interromper o acompanhamento não cancela trabalho aceito. Na contagem, serializar cancelamento e gravação final conforme RF80.1. Se o cancelamento vencer, persistir a decisão, avisar os jogadores e impedir a gravação final desse pedido. Se a confirmação remota se perder, reconciliar a mesma sessão antes de concluir o cancelamento. Se a gravação já começou, recusar o cancelamento e prosseguir com a parada segura.

<a id="l045"></a>

### L04.5 — Transições e recuperação entre componentes (aprovada)

**RF19.6 — Prioridade das evidências.** Proteger primeiro o salvamento e os arquivos locais. Em seguida validar controle, sessão, geração e autorização antes de alterar o estado compartilhado. Se houver falhas simultâneas, aplicar todas as restrições. Uma gravação duvidosa exige recuperação mesmo se o Drive também estiver indisponível. Sem acesso ao coordenador, preservar no diário o resultado local e indicar que a fase remota está desatualizada. Ao reconectar, comparar o histórico e a reserva antes de escrever. Nunca reproduzir transições antigas sobre uma sessão nova.

| Ocorrência | Resposta local e responsável | Efeito na reserva do grupo |
|---|---|---|
| Falha na preparação sem início do Java nem publicação pendente | O supervisor do host verifica que não houve escrita. Se a resposta da reserva se perdeu, identifica primeiro o vencedor. | Somente o titular confirmado pode desfazer `PREPARING → FREE` condicionalmente, preservando `head`. |
| Cancelamento da contagem | Somente o host decide, inclusive em encerramento remoto. | `COUNTDOWN → RUNNING` na mesma sessão. Se a gravação venceu, seguir para `STOPPING`. |
| Queda do supervisor com Java saudável | Worker mantém proteções, suspende checkpoints e aplica RF51. Nova instância valida RF54 antes de assumir. | Manter a fase. O Worker não escreve no Firebase. |
| Perda de rede ou autenticação | O host mantém o salvamento seguro e suspende operações dependentes. Renovar conforme RF66 ou pedir login na mesma conta. Aplicar RF72.1. | Preservar a reserva. Uma parada local segura pode deixar publicação pendente. |
| Falha isolada de checkpoint | O Worker confirma a retomada do salvamento. O supervisor preserva a última cópia válida. | Manter a fase. Se a retomada for incerta, aplicar recuperação assistida. |
| Parada segura e envio interrompido | O host original reconcilia e retoma pela GUI ou `minehost retry`. | `UPLOADING` nas tentativas, `PUBLISH_PENDING` se exigir intervenção e a escrita for autorizada. Só a publicação confirmada libera o grupo pelo fluxo normal. |
| Java caiu, controle divergente ou gravação duvidosa | Host original usa `minehost recover`. Isolar dados divergentes e validar identidade, arquivos e histórico. | `RECOVERY` quando possível. Após validar a mesma reserva e uma cópia final segura, retomar a publicação autorizada. Sem evidência suficiente, manter bloqueio. |
| Remoção emergencial ou impossibilidade de retorno do host | Só OWNER pode remover em emergência. Se a retomada for inviável, OWNER ou ADMIN ativo aplica D19.1. | A remoção mantém `RECOVERY`. Somente a invalidação excepcional auditada do item 6 libera a reserva antiga sem publicar, preservando `head`. Exigir nova reserva para hospedar ou restaurar. |

Uma nova hospedagem sempre exige leitura atual de `FREE`, revisão válida e nova reserva. Tempo decorrido, ausência de resposta e fim das tentativas locais nunca comprovam liberação.

## 6. Dados, rede e segurança

- **RNF01** — Incluir a pasta completa do mundo, dimensões, entidades, regiões, playerdata, advancements, stats, datapacks e configurações compartilhadas necessárias. Usar lista explícita de arquivos permitidos. Excluir credenciais, logs, caches, binários, configurações locais e segredos de RCON. Validar inventários por UUID.
- **RNF02** — Usar arquivos ZIP com suporte a ZIP64, extração segura e limites de expansão. Recusar caminhos absolutos, travessia de diretórios, links, nomes incompatíveis e colisões de maiúsculas/minúsculas. Usar diretórios temporários no mesmo sistema de arquivos e registrar etapas para recuperação após falha.
- **RNF03** — Usar rclone para copiar objetos individuais. Nunca executar sync destrutivo sobre dados ativos. Não sobrescrever objetos existentes. Se uma tentativa deixou um arquivo incompleto, usar outro UUID e registrar apenas o objeto verificado. Não escolher a versão por data do arquivo.
- **RNF04** — No MVP, vincular a porta do jogo exclusivamente ao endereço Tailscale do PC na rede do grupo ativo. Testar nos dois sistemas. Restringir a comunicação aos PCs autorizados do grupo ativo, sem encaminhar portas no roteador. Não expor RCON ou outros serviços. Manter online-mode e whitelist ativos.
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
| CA06 | Desligar abruptamente o host durante a partida. | O outro PC permanece bloqueado. Priorizar o PC original. Testar intervenção de OWNER e ADMIN, recusa de OPERATOR e bloqueio sem confirmação de parada. Rejeitar invalidação após publicação concorrente e publicação tardia após invalidação. |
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
| CA18 (GUI) | Abrir a GUI com grupo livre, partida remota disponível, envio local pendente e estado remoto desconhecido. Navegar pela barra lateral e voltar a Início. Abrir os logs pelos dois painéis, alternar as quatro abas, buscar, filtrar, pausar, copiar uma mensagem e fechar a janela durante a partida. Reabrir o histórico após o encerramento. | Início oferece, respectivamente, hospedar em PC elegível, copiar endereço, retomar envio ou diagnosticar. A barra lateral mantém acesso às áreas da RF15.1. Cada painel seleciona a origem correta, a partida continua ao fechar a GUI e o histórico do supervisor permanece acessível. |
| CA18.1 | Durante uma partida, interromper o supervisor mantendo o Worker e o Java ativos. Comparar Início, diagnóstico gráfico e `minehost doctor` durante a perda de contato e após reassociação. | Com dados incompletos, indicar incerteza sobre os componentes sem confirmação atual. Quando a degradação estiver confirmada, identificar a causa. Recalcular o resumo após sincronização sem inferir parada do jogo ou liberação do grupo. |
| CA19 | Ativar Rede nos dois PCs, consultar pares e estado, iniciar uma partida em A, parar o monitoramento de Rede em A e simular desconexão. | Um processo por PC ativo. A partida continua protegida, B identifica dados indisponíveis e não assume a reserva. |
| CA20 | Consultar estado, jogadores, métricas e histórico de Partida. Simular falha de envio, repetir a publicação e trocar de host com Rede ativa em B. | A pendência bloqueia a troca até a publicação. Só B hospeda após a troca. Rede continua disponível em B. Sem uso ou pendências, o processo de A encerra. |
| CA21 | Interromper o processo antes e depois de cada etapa crítica, inclusive após publicação remota sem confirmação local. Testar também reinício abrupto em VM descartável. | Retomada preserva a revisão correta, evita publicação duplicada e mantém a reserva se houver dúvida. |
| CA21.1 | Com o ZIP enviado e o diário pendente, simular reserva ainda válida, publicação já confirmada seguida de outra revisão, sessão invalidada sem publicação e Firebase indisponível. | Respectivamente, reutilizar o objeto verificado, concluir apenas o diário, isolar os dados divergentes ou aguardar confirmação. Nunca retroceder `head` nem liberar a reserva de outro host. |
| CA21.2 | No emulador, testar cada linha da L03.4 com uma alteração válida e outra com uma condição violada. Disputar publicação com invalidação da sessão e registro de checkpoint com alteração da retenção. Simular queda após a confirmação remota e antes do registro local. | Cada operação aplica todas as alterações previstas ou nenhuma. Nunca observar novo `head` com a reserva antiga nem checkpoint com pendências calculadas por política obsoleta. Ao retomar, reconciliar o diário sem repetir o efeito confirmado. |
| CA21.3 | Com relógio simulado, interromper a comunicação em cada etapa da L03.5. Reiniciar o supervisor durante a espera. Simular confirmação tardia, indisponibilidade persistente e acesso negado na limpeza. | Respeitar esperas sucessivas de 5, 15 e 45 segundos sem zerar a contagem. Não repetir efeitos confirmados nem presumir exclusão. Após três falhas adicionais, manter pendência e monitoramento sem quarta tentativa automática. Permitir retomada manual da publicação após correção. |
| CA22 | Simular banco corrompido e falha de escrita em cópias de teste. Conferir eventos de rede e partida após reinício normal. | Falhas bloqueiam abertura do mundo sem recriar o banco. Eventos confirmados persistem em banco íntegro. |
| CA22.1 | Consultar parte do histórico na GUI, ficar offline e reabrir pela CLI. Comparar com consulta vazia e mundo nunca consultado. Trocar de conta, reconectar e reconstruir o catálogo com envio pendente. | Identificar horário, cobertura e estado remoto desconhecido. Bloquear nova hospedagem offline e isolar contas. Atualizar a consulta após reconexão e preservar o diário pendente. |
| CA23 | Alternar entre criativo e hardcore na versão 26.4 nos dois PCs. Tentar iniciar ambos e restaurar no mundo errado. | Somente uma hospedagem. Perfis, diretórios e históricos isolados. Restauração cruzada recusada. |
| CA23.1 | Criar mundos de mesmo nome em grupos diferentes. Renomear um deles e repetir a seleção pelo ID original. Publicar outra revisão com relógio local atrasado. | Conferir UUIDv7 de grupo, mundo, revisão e checkpoint. A GUI e a CLI identificam o mundo correto. O histórico e os objetos existentes continuam acessíveis pelo mesmo ID de mundo. A revisão oficial segue `head`. |
| CA23.2 | Interromper o envio de uma revisão, reenviar para outro objeto e perder a resposta da publicação. Retomar e migrar a cópia para outro titular. Repetir a migração com hash divergente. | Uma única revisão aponta para o ZIP verificado. A retomada reconhece a publicação. A migração válida troca apenas a referência física. A divergência preserva o vínculo anterior. |
| CA24 | Simular 46 minutos de partida, uploads lentos, falha de rede e parada durante checkpoint. | Em condições normais há três capturas. Sem sobreposição, liberação antecipada ou perda da cópia válida em falha. Status indica atraso. |
| CA24.1 | Interromper o envio de um checkpoint, reenviar a mesma captura, perder a resposta do Firebase e retomar. Migrar o arquivo e repetir com destino corrompido. Criar outra captura na mesma sessão. | O reenvio e a migração mantêm uma única entrada na retenção, com origem e horário intactos. Só o objeto verificado substitui a referência anterior. A nova captura recebe outro ID. Nenhuma dessas operações altera a revisão oficial ou libera a reserva. |
| CA25 | Interromper o supervisor durante a captura e testar recuperação em outro PC após perda do original. | Salvamento retomado se o servidor continua ativo. Cópia incompleta recusada. Restauração autorizada e validada gera nova revisão sem apagar histórico. |
| CA26 | Usar grupos com nomes de mundo iguais, um operador em comum e membros distintos. Revogar um membro e tentar acesso cruzado. | Seleção, histórico e arquivos isolados. Acesso indevido negado no Firebase, Drive e rede após revogação nos respectivos serviços. |
| CA27 | Compilar com CGO desabilitado e testar em Fedora e Windows. | GORM abre o banco, aplica migrations e passa pelos testes de concorrência, durabilidade e retomada em ambos. |
| CA28 | No emulador, testar promoção por ADMIN, remoção e rebaixamento por OWNER e tentativas de contornar permissões por escrita direta ou conjunta. | Só as transições autorizadas passam. OPERATOR hospeda sem receber administração. |
| CA29 | Conectar jogador autorizado a dois mundos sem Minehost, UID Firebase ou rclone. Testar separadamente tentativa de hospedagem e acesso aos backups sem autorização. | Pode jogar em ambos. Hospedagem e leitura de backups negadas. Trocar de grupo respeita o papel no destino. |
| CA30 | Alternar uploads entre dois hosts em uma pasta do Meu Drive, baixar nos dois sentidos e simular bloqueio de compartilhamento ou falta de cota. Tentar selecionar um Drive compartilhado institucional. | Recusar o Drive institucional com orientação para usar Meu Drive. Cada upload usa a conta do host. Falhas são diagnosticadas sem perda de dados, liberação indevida ou exigência de Drive compartilhado institucional. |
| CA31 | Variar cota global, limite por grupo, reserva pessoal, uploads pendentes e saldo desconhecido. Testar saldo exato e déficit de um byte. | O menor saldo determina elegibilidade. Falhas não reservam o mundo e não impedem jogar. Nenhum membro altera cota alheia. |
| CA32 | Esgotar espaço durante checkpoint e antes da publicação final. Corrigir o saldo e executar retry. | Preserva checkpoint anterior e progresso local, mantém reserva até publicação confirmada e reconcilia o consumo sem duplicidade. |
| CA32.1 | Com dois PCs, simular cota insuficiente após parada segura, esgotar tentativas de envio e perder a resposta de uma publicação concluída. Reconectar e tentar retomar. | Enquanto houver tentativas, exibir `UPLOADING`. Com intervenção necessária e Firebase acessível, ambos veem `PUBLISH_PENDING`, sem nova reserva. Só o host original retoma a mesma publicação. Uma confirmação tardia encerra a pendência local sem reabrir a sessão. |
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
| CA43 | No Fedora e Windows, mapear cada operação da GUI ao equivalente na CLI. Testar sucesso e falha em condições equivalentes, inclusive acesso negado quando aplicável. Concluir os fluxos da D11.1 sem abrir o terminal, incluindo retomada de envio, restauração e recuperação de sessão órfã. Executar a CLI sem instalar a GUI. | Mesmos resultados, efeitos, eventos relevantes e códigos de erro para a mesma operação. A GUI usa o cliente sem iniciar processos da CLI. A CLI funciona de forma independente. |
| CA44 | Exercitar comandos e eventos do cliente pelo socket Unix no Fedora e pelo named pipe no Windows. Verificar os canais abertos e tentar acesso remoto. | O cliente autorizado funciona nos dois sistemas. O canal não aceita conexões remotas nem abre porta TCP administrativa. |
| CA45 | Executar uma prova de conceito gRPC pelo socket Unix no Fedora e pelo named pipe no Windows. Testar uma consulta, um erro, uma operação longa e o fluxo de eventos com um cliente v1 anterior a uma extensão compatível do contrato. | O cliente interpreta respostas e erros e acompanha a operação pelo mesmo `operation_id` nos dois sistemas. |
| CA46 | No Fedora e Windows, testar chamadas e streams com token válido, ausente, inválido e anterior ao reinício. Testar outra conta local com token válido e uma ação sem permissão no grupo. | Apenas o usuário autorizado com token atual e permissão para a operação obtém acesso. Recusas preservam a sessão e a reserva. Nenhum token aparece em argumentos, logs ou backups. |
| CA47 | Interromper o IPC com supervisor ativo, cancelar o acompanhamento e simular autorização recusada. | Dados marcados como desatualizados, comandos de alteração bloqueados e prazos respeitados. Sem reinício indevido ou repetição contínua de chamadas recusadas. |
| CA48 | Perder a resposta após aceite, reiniciar o supervisor e repetir o pedido com o mesmo ID. Variar os parâmetros em seguida. | Recuperar o mesmo resultado ou operação sem repetir efeitos. Recusar parâmetros divergentes. |
| CA48.1 | Iniciar uma sessão, executar dois checkpoints agendados e encerrar. Simular queda antes e depois do registro da parada segura e durante o envio. Reiniciar o supervisor e executar `retry`. | Cinco operações distintas compartilham a sessão. A retomada preserva os IDs da publicação e da revisão, sem repetir a parada, iniciar outra JVM ou duplicar a revisão. A reserva permanece até a publicação confirmada. |
| CA48.2 | Simular falta de espaço e esgotamento de tentativas durante o envio. Reiniciar o supervisor e retomar após a correção. Repetir uma solicitação terminal e descartar uma captura comprovadamente inválida. | Distinguir etapa e estado. Manter prazos e IDs em espera ou bloqueio, reconciliar antes de escrever e não reabrir operações terminais. Falha definitiva da captura não libera a reserva. |
| CA48.3 | Interromper a comunicação após aceitar cancelamento e antes de confirmar a volta a `RUNNING`. Reiniciar o supervisor e repetir com a gravação final já iniciada. | Preservar a decisão vencedora. Reconciliar o cancelamento sem iniciar a parada ou, se a gravação venceu, recusar o cancelamento. Não liberar a reserva. |
| CA48.4 | Combinar perda de autenticação e falha no salvamento com Drive indisponível. Reautenticar no PC original e testar reserva válida e sessão já invalidada. | A dúvida sobre os dados exige recuperação. Não usar `retry` para publicar uma captura incerta. Uma sessão antiga não altera a reserva nova. Exigir os critérios da D19.1 para intervenção excepcional. |
| CA49 | Reconectar com eventos disponíveis, depois com buffer esgotado e após troca de instância. | Retomar a sequência sem duplicação ou obter novo estado completo. Após reinício, reautenticar e conferir operações pendentes antes de liberar controles. |
| CA50 | Com GUI, CLI e Worker concorrentes e depois só com o Worker, simular quedas sucessivas, falha na inicialização, parada intencional e reinício planejado. | No máximo uma instância e três tentativas automáticas em cinco minutos. Ao atingir o limite sem recuperação, orientar o operador. Respeitar ações intencionais e preservar Java e reserva. |
| CA50.1 | Interromper apenas a comunicação do cliente com o supervisor ativo. Reconectar e depois simular queda confirmada do supervisor com o Java ainda ativo. | O cliente mostra `UNKNOWN` e os últimos dados conhecidos sem iniciar outra instância. Após queda confirmada, a nova instância passa por `STARTING` e `RECOVERING` antes de reassumir a partida. A sincronização atualiza a observação sem iniciar outra JVM. |
| CA51 | Testar o canal do Worker nos dois sistemas com token do cliente, de outra sessão e da sessão atual. Encerrar e abrir nova partida. | Somente o supervisor autorizado controla o Worker. Recusar credenciais antigas, operações genéricas e acesso remoto. Preservar o resultado final antes de fechar o canal. |
| CA52 | Reiniciar o supervisor, reconectar a instância antiga e simular divergência de identidade ou indisponibilidade do Firebase. | Apenas uma instância validada controla o mesmo Java. Na dúvida, permitir diagnóstico e preservar a reserva sem iniciar nova JVM. |
| CA53 | Com interfaces fechadas, interromper o supervisor durante uma captura. Simular recuperação bem-sucedida e limite de reinícios esgotado. | Worker invalida a captura e confirma retomada ou sinaliza incerteza. Sem recuperação, mantém modo degradado e avisos, sem publicar nem encerrar por mera ausência do supervisor. |
| CA53.1 | Derrubar o supervisor com o Java saudável e salvamento confirmado. Repetir com falha crítica de escrita ou saída inesperada do Java e Firebase indisponível. Reconectar com a mesma reserva e depois com outra sessão. | Na primeira situação, manter `RUNNING` durante a reassociação. Nas falhas críticas, preservar evidências locais e registrar `RECOVERY` somente com autorização e reserva correspondente. Nunca liberar ou modificar a reserva de outra sessão. |
| CA53.2 | Desconectar o supervisor com o Java ativo, recusar uma reassociação e depois aceitar uma válida. Repetir com falha crítica de gravação. Testar também a parada normal. | A recusa retorna a `DETACHED` com proteções ativas. A validação completa restaura `ATTACHED`. A tentativa de reconexão não limpa `CRITICAL` nem causa `FAILED` por si só. Na parada normal, só registrar `STOPPED` após a saída do Java e a persistência do resultado. |
| CA53.3 | Acompanhar inicialização e captura com suspensão temporária. Atrasar a confirmação de retomada, interromper o canal e comparar com saída inesperada e parada normal. | Só indicar `READY` após RF07. Mostrar a gravação sem substituir o estado da partida. Não antecipar `ENABLED`. Distinguir observação inconclusiva de `CRASHED` e `STOPPED`. |
| CA54 | No Fedora e Windows, configurar e renovar credenciais fictícias. Verificar CLI, GUI, SQLite, configuração, argumentos, ambiente do Java, logs e backups. | O diagnóstico informa o estado sem revelar valores. Nenhum segredo aparece em destinos indevidos. O rclone usa configuração dedicada criptografada. |
| CA55 | Bloquear ou tornar indisponível o cofre durante uma partida, reiniciar o supervisor e simular expiração das autorizações. Restaurar acesso e repetir o envio. | Diagnóstico e diário locais disponíveis. Sem retomada indevida, armazenamento alternativo em texto puro ou liberação antecipada. Publicar uma única revisão após renovação. |
| CA56 | Testar acesso aos arquivos IPC por outra conta e reiniciar o supervisor com Worker ativo. Finalizar a sessão e executar limpeza. | A outra conta não lê os tokens. Somente o token do supervisor muda no reinício. A limpeza preserva a sessão ativa e remove tokens obsoletos confirmados. |
| CA57 | Tentar sair como OWNER, removê-lo, rebaixá-lo ou transferir o papel pela aplicação e por escrita direta no Firebase, inclusive no grupo inteiro. | Recusar as alterações e preservar o OWNER, os demais papéis e a reserva. |
| CA58 | No Fedora e Windows, abrir o mesmo link pelo sistema e colá-lo na GUI e na CLI sem registro do protocolo. Testar duas contas autorizadas, uma sem acesso, revogação, destino inválido e papel adulterado. | Confirmar o destino antes do login e rejeitar destinos inválidos. O link permanece válido para os demais após revogar uma conta. O Firebase impede acesso indevido e elevação de papel. O link não expõe credenciais. |
| CA59 | Abrir o link com conta sem convite, outro e-mail, e-mail não verificado ou provedor diferente. Com a conta Google convidada, simular dois aceites simultâneos e tentar reutilizar o convite após remoção. | Somente a conta autorizada ingressa como OPERATOR, uma única vez. O acesso posterior depende do UID e da associação ativa. A remoção impede reingresso pelo convite consumido. |
| CA60 | No Vanilla 26.4, com dois jogadores sem OP e RCON desligado, testar prefixo, menu, checkpoint, falha de envio e encerramento. | Só o destinatário vê o menu e as respostas. Avisos respeitam as preferências. Nenhum sucesso antecipado. A publicação final aparece fora do jogo. |
| CA61 | Testar pareamento entre grupos, código vencido, reutilização, vínculos concorrentes, mudança de nome, desvinculação e remoção. | Exigir confirmação das duas partes. Preservar unicidade por grupo e identidade pelo UUID. Revogar pedidos e impedir uso do vínculo removido. |
| CA62 | Simular chat forjado, trigger antigo, pedido sem vínculo, recusa, expiração, aprovação duplicada e backup automático simultâneo. | Nenhuma execução indevida, nenhum comando livre e no máximo uma captura em curso. Só o host confirma. |
| CA63 | Aprovar troca, interromper o envio final e depois repetir com sucesso. | Todos recebem o aviso antes da parada. O segundo PC só inicia após publicação verificada, liberação, elegibilidade e nova reserva exclusiva. |
| CA64 | Cadastrar e remover jogadores como OWNER e ADMIN. Como OPERATOR hospedando, tentar alterar a lista pela CLI, GUI e escrita direta no Firebase. Testar remoção separada de cada cadastro em um grupo. | Só OWNER e ADMIN alteram jogadores. Papel ou vínculo isolado não dá entrada. Cada remoção invalida o vínculo sem apagar o outro cadastro nem afetar outro grupo. |
| CA65 | Na GUI e CLI, interromper e retomar a configuração. No emulador, testar primeiro login de terceiro, UID ausente ou divergente, escrita direta no cadastro protegido e duas criações concorrentes do mesmo grupo. | Sem promoção automática ou troca de titularidade. Só o UID autorizado cria o grupo, uma única vez. O grupo nasce livre, com geração zero e sem sessão ou mundos. Adiar o assistente e retomar preserva os dados existentes. |
| CA65.1 | No emulador, disputar a primeira criação como OWNER e ADMIN com nomes iguais e depois distintos. Repetir como OPERATOR, com grupo inexistente e com grupo sem estado, inclusive por escrita direta. | Só uma reserva vence por disputa. O perdedor não inicia o Java. Recusar duplicatas, criação sem permissão e inicialização implícita de grupo ou estado. |
| CA65.2 | Perder a resposta da primeira reserva e interromper a geração em ensaios separados. Retomar no PC original e repetir com identidade de operação divergente. | Conferir diário e reserva antes de prosseguir. Preservar grupo e dados locais, impedir retomada divergente e publicar uma única revisão inicial após recuperação válida. |
| CA66 | Criar dois grupos no mesmo projeto sem recadastrar o OWNER. Testar um membro exclusivo e outro com papéis distintos, inclusive por acesso direto ao banco. Repetir um identificador de grupo em outro projeto. | O OWNER é o mesmo nos dois grupos do projeto. Cada grupo aplica as próprias permissões e reserva. Convites, arquivos, credenciais de projetos distintos e dados locais não se confundem. |
| CA67 | Pela CLI e GUI, autenticar sem aceitar, recusar e tentar reutilizar o convite. Testar aceites distintos antes do vencimento, no instante de sete dias e depois dele, com relógio local divergente. | Só o aceite explícito dentro do prazo cria associação. Recusa e expiração exigem novo convite. O mesmo link funciona com a nova emissão. O vencimento não remove membros. |
| CA68 | Emitir convites como OWNER e ADMIN. Remover ou rebaixar o emissor antes do aceite. Tentar convidar como OPERATOR ou conceder ADMIN diretamente, inclusive por escrita no Firebase. | Convites legítimos preservam o prazo original e só admitem OPERATOR. Recusar emissão indevida e papel adulterado. Permitir promoção posterior e remoção de operadores por OWNER ou ADMIN. |
| CA69 | Reiniciar o PC e abrir CLI e GUI no mesmo projeto. Simular expiração próxima, expiração inesperada e rotação da credencial. | Retomar o login no cofre, coordenar as renovações e preservar a credencial vigente. Não duplicar operações nem misturar contas ou projetos. |
| CA69.1 | Na CLI e GUI, usar a mesma conta em três grupos com associação OPERATOR, convite pendente e acesso revogado. Tentar excluir um mundo no primeiro. Simular indisponibilidade do Firebase e depois credencial inválida. | Exibir `AUTHORIZED`, `PENDING_INVITE` e `ACCESS_DENIED` nos grupos correspondentes. Negar a exclusão sem alterar a associação. A falha de rede isolada não exige login. Credencial inválida confirmada exige `REAUTH_REQUIRED` apenas para a conta e o projeto afetados. |
| CA70 | Solicitar logout durante partida, cancelar, confirmar com falha de envio e depois concluir a publicação. | Cancelar mantém a partida. A falha preserva a pendência e permite reautenticar. Só concluir logout após liberação confirmada, sem apagar outros logins ou vínculos. |
| CA71 | Simular queda prolongada do Firebase, credencial inválida, disco insuficiente e falha de gravação. Reautenticar com UID divergente e depois com o correto. | Alertar progressivamente. Nenhuma parada apenas por tempo. Só capturar com segurança e retomar operações remotas após revalidar autoridade e reserva. |
| CA72 | Tentar remover o host pelo fluxo normal com a partida ativa, durante envio pendente e depois da publicação e liberação. Testar também escrita direta, disputa com nova reserva e revogação externa. | Adiar a remoção enquanto houver reserva do membro. Após liberação, permitir remoção autorizada apenas no grupo escolhido. Perda externa de acesso nunca libera o mundo. |
| CA72.1 | Simular saída com arquivos em dois mundos, espaço insuficiente e migração interrompida. Testar ajuste de retenção como OWNER e ADMIN. | Só OWNER ajusta. A saída aguarda a verificação de todas as cópias necessárias. A retomada preserva autoria e originais e evita duplicação. |
| CA72.2 | Remover só o membro e depois também o jogador. Manter compartilhamento direto no Drive e simular falha de rede. | Preservar o acesso ao jogo no primeiro caso e sincronizar a whitelist no segundo. Identificar pendências externas e distinguir teste de confirmação manual. |
| CA72.3 | No emulador, tentar remoção emergencial como ADMIN, OPERATOR e OWNER, inclusive por escrita direta e em disputa com a publicação final. Após revogação, tentar publicar e liberar a sessão antiga, inclusive após readmissão. | Só o OWNER remove o host da sessão confirmada. Se a publicação vencer, recusar o pedido desatualizado. Se a revogação vencer, conferir auditoria, revisão preservada, reserva em RECOVERY e rejeição de comandos antigos. Impedir nova hospedagem até cumprir D19.1. |
| CA73 | Iniciar no Fedora e Windows com IP antigo restaurado, endereço ausente, rede errada e porta ocupada. Inspecionar escutas IPv4 e IPv6. | Usar só o IP atual da tailnet esperada. Recusar condições inválidas e nunca anunciar escuta ampla. |
| CA74 | Alternar entre dois grupos em redes distintas com a mesma porta. Usar um participante comum e um exclusivo de cada rede. | O participante autorizado entra na rede correta. O externo não alcança a porta. Testar a whitelist separadamente. |
| CA75 | Parar o monitoramento geral durante partida. Derrubar e recuperar a conexão com o mesmo IP e depois com outro IP. | Estados de rede independentes, sem perda da reserva. Reanunciar automaticamente apenas após revalidação. Conferir se o endereço copiado na GUI coincide com o IP e a porta atuais exibidos na CLI. Se a escuta não acompanhar a mudança, orientar recuperação sem exibir o IP antigo como disponível. |
| CA76 | Com o cliente ausente, serviço parado, login necessário e conexão parcial, executar o diagnóstico na CLI e GUI. | Distinguir estados, orientar correção e informar quando a política não puder ser confirmada. |
| CA76.1 | Durante a partida, interromper cada serviço isoladamente e depois Firebase e Tailscale juntos. Comparar GUI e CLI. Restaurar um serviço por vez. | Conferir as capacidades da RF72.1 e os motivos dos bloqueios. Com falhas simultâneas, restaurar só o Tailscale permite voltar a jogar após revalidação, mas a publicação continua bloqueada sem Firebase. A parada local não libera a reserva. |
| CA77 | Testar margem mínima e percentual, mundo de 3 GB compactado e 5 GB extraído e cópia anterior já contabilizada. | Conferir os picos por etapa, sem dupla contagem. No exemplo da D09, exigir 18,25 GB locais e 7,5 GB efetivos no Drive. |
| CA78 | Testar pisos de criação e primeira publicação maior que a previsão. | Bloquear antes da reserva se faltar capacidade preliminar. Após geração, preservar dados e permitir retomada sem recriar o mundo. |
| CA79 | Simular oscilações nos limites de 100% e 120%, cota desconhecida, falta de espaço remoto e risco local. | Distinguir os cinco estados e os dois recursos. Adiar checkpoint sem comprometer a revisão final. Cota remota insuficiente não força parada. |
| CA79.1 | Usar a mesma conta em duas pastas, uma com escrita e outra somente para leitura. Simular recusa em um arquivo da primeira durante migração, saldo insuficiente e perda de conectividade. Comparar CLI e GUI. | Exibir as quatro dimensões separadamente. A recusa individual preserva a referência original e não bloqueia outros arquivos acessíveis. Permitir leitura autorizada na segunda pasta sem oferecer hospedagem. Distinguir falta de espaço de falha de rede e preservar os valores pessoais do titular. |
| CA80 | No Vanilla 26.4, alternar alertas, suspensão e retomada com host conectado e ausente. | Aviso preventivo privado, impacto coletivo anunciado sem dados de cota, sem repetições por sondagem. Diagnóstico disponível fora do jogo. |
| CA81 | Conferir os padrões em dois mundos. Alterar cada limite separadamente pela GUI e CLI e tentar gravar zero, frações ou alterar como ADMIN ou OPERATOR via Firebase. | Padrões 3 e 2. Apenas OWNER altera valores inteiros positivos. O outro tipo e o outro mundo permanecem intactos. |
| CA82 | Com uma revisão retida, falhar a publicação e depois concluí-la. Alternar hosts, reduzir e ampliar limites antes da limpeza e testar uma restauração concorrente. | Preservar a revisão atual até a substituição confirmada. Só excluir excedentes ainda elegíveis com consentimento do titular. Preservar arquivos em uso e histórico. Arquivo excluído deixa de ser restaurável. |
| CA83 | Criar os quatro perfis na CLI e GUI. Testar opções avançadas, alteração de segurança e entrada por pasta ou ZIP. | Conferir padrões e versão. Exigir confirmação de Hardcore e recusar propriedades protegidas e importação externa. |
| CA84 | Cancelar e depois confirmar restauração em Hardcore após uma morte. | Cancelar preserva a revisão atual. Confirmar com autorização e reserva cria nova revisão com Hardcore ativo. |
| CA85 | Alternar mundos e hosts com perfis distintos e cliente aberto. Simular memória insuficiente. | Cada PC conserva seu perfil. Bloquear início inviável e orientar ajuste. |
| CA86 | Testar parada e troca com 15, 60 e 300 segundos, valores fora da faixa, cancelamento e emergência. | Validar limites e avisos sem duplicação. Cancelar antes da gravação mantém a sessão. Encurtar a espera preserva salvamento e publicação. |
| CA86.1 | Com dois PCs, acompanhar a contagem pela GUI, CLI e chat em parada local, remota e troca de host. Tentar cancelar como solicitante remoto e como host no limite da gravação final. Cortar a rede do observador. | Só o host cancela. Prevalece uma única transição de `COUNTDOWN` para `RUNNING` ou `STOPPING`. Preservar sessão e reserva nos dois casos. O observador desconectado sinaliza dados desatualizados e não assume o mundo ao zerar o contador. |
| CA87 | Reduzir a visão apenas no PC A, publicar e alternar a hospedagem para B e de volta para A. | B usa a visão do mundo e A conserva a redução local. Ambos aplicam a mesma distância de simulação. |
| CA88 | Arquivar como ADMIN, tentar hospedar, reativar e disputar exclusão com nova reserva. Testar exclusão de grupo e mundo por cada papel, cancelamento e publicação pendente. | Arquivar preserva dados. Só OWNER exclui após confirmação e com grupo livre. Não há período de recuperação. Preservar outros grupos, cadastro do projeto e arquivos do Drive. |
| CA89 | Com dois PCs, solicitar parada remota como OWNER, ADMIN e OPERATOR. Repetir pedido, revogar papel antes da execução, trocar sessão, desconectar o supervisor e simular falha no envio. | Apenas OWNER e ADMIN autorizados iniciam uma única parada controlada sem aceite local. Não executar pedido obsoleto na reconexão. Respeitar cancelamento conforme RF80 e manter reserva se a publicação falhar. |
| CA90 | Solicitar exclusão manual por cada papel. Retirar consentimento ou proteger a cópia antes da execução. | Só OWNER autoriza. Sem consentimento ou elegibilidade, preservar o arquivo. Após exclusão confirmada, conservar metadados. |
| CA91 | Consultar dados com cada papel pela GUI, CLI e Firebase. Tentar consultar outro grupo. | Membros veem totais por mundo. Apenas OWNER e ADMIN consultam auditoria. Nenhum papel obtém dados pessoais de armazenamento ou logs alheios. Grupos permanecem isolados. |

## 8. Instruções de entrega ao Codex

Seguir a [estratégia de entregas do MVP (L05 aprovada)](entregas-mvp.md). A primeira integração usa dois hosts simulados para testar concorrência e retomada antes da integração real. Os cinco marcos vinculam funcionalidades, dependências, responsáveis e critérios de aceitação, inclusive os subitens.

**D28.1 — Testes em Go (A aprovada).** Para reduzir as dependências e manter as falhas reproduzíveis, usar o pacote `testing` da biblioteca padrão no MVP, com casos em tabela e pequenas funções auxiliares. Implementar adaptadores simulados próprios para coordenação, armazenamento e Minecraft. Controlar o relógio nos testes de checkpoints e novas tentativas. A adoção de Testify é opcional e fica para depois do MVP.

**D28.3 e D29.1 — Desenvolvimento sequencial.** Seguir o [fluxo de integração local](entregas-mvp.md#fluxo-dupla) com responsáveis predefinidos e intercambiáveis. Quem conclui a funcionalidade faz o merge local e publica a `main` após as verificações. Registrar separadamente os resultados de Augusto no Fedora e Vitor no Windows. Os testes automatizados rodam localmente, sem GitHub Actions nem exigência de pull request.

1. Inspecione o repositório e respeite as instruções locais. Registre premissas e um plano curto. Se não houver configuração real, implemente com dados fictícios e emuladores.
2. Implemente primeiro a máquina de estados, o diário local e os testes de concorrência. Depois integre armazenamento, execução Java, rede e comandos. Separe adaptadores externos da lógica de sessão para permitir falhas simuladas.
3. Entregue fontes, exemplos sem segredos, CLI e GUI desktop, regras do Firebase, instruções de build e testes, README em português e guia de recuperação. Inclua instalação em cada SO, criação do cliente OAuth próprio e autorização individual no rclone, compartilhamento da pasta, cadastro dos UIDs de cada grupo, configuração do Tailscale nos dois sentidos e primeira partida.
4. Automatize testes unitários, integração com emulador e testes de arquivos temporários. Forneça roteiro manual reproduzível com dois PCs e mundo descartável. Não use o mundo real para validar falhas.
5. Ao concluir, relacione CA01–CA91 aos testes do MVP e informe o que passou, falhou ou depende dos dois PCs. Não declare integração real com serviços ou plataformas sem executá-la. Não aceite EULA, crie recursos externos ou altere arquivos reais dos jogadores durante o desenvolvimento.

**Definição de pronto** — A implementação deve demonstrar o ciclo completo de troca nos dois sentidos, a recusa de sessão concorrente e a recuperação de envio interrompido. Identificar explicitamente qualquer validação ainda pendente antes do uso com o mundo principal.

## 9. Referências técnicas

- [Firebase REST — escritas condicionais com ETag](https://firebase.google.com/docs/reference/rest/database)
- [Firebase — regras de segurança](https://firebase.google.com/docs/database/security)
- [rclone — Google Drive](https://rclone.org/drive/)
- [Tailscale — servidor privado de jogos](https://tailscale.com/docs/use-cases/personal-or-at-home-use/share-private-game-server)
- [Minecraft — servidor Java oficial](https://www.minecraft.net/en-us/download/server)
- [Minecraft — EULA](https://www.minecraft.net/eula)
