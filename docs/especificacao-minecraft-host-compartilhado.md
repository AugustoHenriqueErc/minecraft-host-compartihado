# Minecraft Java com hospedagem alternada entre Fedora e Windows

Especificação de requisitos v1.0 • 20/12/2026 • Entrega para implementação pelo Codex

## 1. Resultado esperado

Augusto e um amigo querem jogar juntos ou em horários diferentes no mesmo mundo. Qualquer um deve conseguir assumir a hospedagem após o encerramento e a publicação da sessão anterior, mesmo com o outro computador desligado. Quem já está hospedando pode fechar o cliente e deixar o servidor dedicado rodando para o amigo enquanto o PC estiver ligado.

**Cenário de referência.** Augusto constrói uma casa no Fedora, guarda três diamantes num baú e encerra a sessão. Assim que aparecer “Publicado e liberado”, pode desligar o PC. O amigo inicia no Windows, encontra a casa, retira um diamante e sai. Na próxima sessão no Fedora, o baú contém dois diamantes e cada jogador mantém seu próprio inventário, posição e progresso.

A troca desconecta os jogadores. A duração depende do tamanho do mundo e da conexão. Se um computador cair antes de enviar a sessão, o progresso mais recente pode existir apenas nele.

## 2. Escopo e decisões propostas

| Tema | Decisão para o MVP |
|---|---|
| Ambientes | Fedora Workstation 45 com Docker Engine e Compose v2. Windows 10/11 com Docker Desktop em modo Linux e WSL2. Validar versões compatíveis na instalação. |
| Jogo | Minecraft Java Edition Vanilla, servidor dedicado, duas contas autenticadas, lista de acesso restrita. |
| Configuração inicial | Solicitar versão exata do jogo, nomes dos jogadores, nome do mundo, memória por máquina e criação ou importação. Exigir aceite explícito da EULA por operador. |
| Execução | Docker Compose com imagem itzg/minecraft-server fixada por digest e Java compatível. Fixar também a versão do jogo. |
| Rede | Tailscale instalado nos dois PCs e comunicação autorizada nos dois sentidos. Porta TCP 25565 configurável. |
| Persistência | Diretório de trabalho local e cópias completas versionadas em pasta privada compartilhada no Google Drive via rclone. |
| Autenticação do Drive (decidida) | Usar OAuth 2.0 com um único cliente de aplicativo para computador criado no projeto Google Cloud do grupo, no Standard Tier gratuito. Cada operador autoriza sua conta Google individualmente. Desativar o uso do cliente padrão do rclone. |
| Coordenação | Firebase Realtime Database via REST com Firebase Authentication. Dependência adicional proposta para exclusão mútua entre computadores. |
| Arquitetura (D01 aprovada) | Monólito modular em Go com arquitetura hexagonal. O núcleo define os casos de uso, as regras de sessão e as portas. Adaptadores implementam as integrações com Firebase, Docker, rclone e Tailscale. |
| Supervisor (D02 aprovada) | Processo nativo independente, iniciado pelo mesmo executável Go, com tarefas concorrentes em goroutines e comunicação local autenticada. Um processo por PC reúne Rede e Partida com ciclos independentes (D12 aprovada). |
| Interfaces | A CLI é um adaptador de entrada independente, com binários para Linux e Windows e atalhos em Bash e PowerShell. Uma futura interface gráfica usará os mesmos casos de uso. O escopo além dos painéis de Rede e Partida e do visualizador de logs, a tecnologia e o momento de entrega seguem em aberto na [D11](decisoes-pendentes.md). |
| Custos | Evitar servidor pago permanente. Documentar limites e cotas de armazenamento e serviços. Não ativar cobrança automaticamente. |

**Fora do MVP** — Bedrock, mods, plugins, troca sem desconexão, hospedagem 24 horas, fusão de mundos divergentes, painel web e sincronização contínua dos arquivos em uso. Não converter automaticamente mundos single-player. A importação inicial aceita a pasta de um servidor Java Vanilla compatível já encerrado.

## 3. Experiência de uso

Usar o nome provisório `minehost`. Os exemplos representam a interface a implementar.

| Comando | Comportamento obrigatório |
|---|---|
| `minehost setup` | Configura a máquina e autentica o operador. Permite criar o grupo ou entrar em um grupo existente. |
| `minehost doctor` | Testa dependências, permissões, conectividade, espaço e porta. Informa como corrigir cada falha. |
| `minehost init --new` ou `minehost init --from DIRETORIO` | Inicializa o mundo uma única vez. Recusa substituir um grupo inicializado. |
| `minehost status` | Exibe estado remoto, host, endereço, revisão publicada, horário e pendências locais. Distingue indisponibilidade de servidor livre. |
| `minehost start` | Reserva o mundo, baixa a revisão publicada, valida, inicia e informa o endereço após o servidor ficar pronto. |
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

- **RF01** — Identificar cada operador por UID autenticado e cada instalação por UUID persistente. Usar contas individuais. Validar acesso de ambos à mesma pasta do Drive pelo ID e ao mesmo grupo remoto por teste de leitura e escrita de objeto descartável.
  - Habilitar a Google Drive API no projeto do grupo e configurar a tela de consentimento para os dois operadores. Em cada PC, preencher `client_id` e `client_secret` do cliente próprio no rclone e definir `root_folder_id` com o ID da pasta compartilhada. Se faltar a configuração OAuth própria, interromper a configuração e orientar o operador.
  - Deixar o rclone gerenciar a autorização e a renovação dos tokens. Proteger o arquivo de configuração local e excluir segredos e tokens do repositório, dos logs, do perfil compartilhado e dos backups. Manter a autenticação do Firebase independente.
- **RF02** — Verificar Docker, Compose, rclone, Tailscale, acesso ao coordenador, espaço livre, versão e configuração. Não exigir que o PC do amigo esteja ligado. Testar conectividade entre pares quando ambos estiverem online.
- **RF03** — Na criação, reservar o grupo atomicamente antes de gerar ou importar dados. Criar a revisão inicial com servidor parado e validar a leitura remota. O segundo computador apenas adere ao grupo. Se a inicialização falhar, oferecer retomada sem criar outro mundo.
- **RF04** — Compartilhar perfil de jogo versionado com versão, digest da imagem, nome da pasta do mundo, dificuldade, modo, whitelist e parâmetros comuns. Manter memória, caminhos, credenciais e IP específicos em cada PC. Recusar perfil incompatível antes de abrir o mundo.

### Sessões

- **RF05** — Antes de iniciar, verificar pendências locais e adquirir reserva exclusiva conforme seção 5. Se ocupado, informar o host e sair. Não iniciar com dados em cache se o estado remoto estiver inacessível.
- **RF06** — Baixar a revisão indicada pelo coordenador para diretório temporário. Validar tamanho, SHA-256, formato, identidade do mundo, espaço para extração e presença de level.dat. Preservar a cópia local anterior até concluir a substituição. Nunca gerar um mundo vazio em resposta a erro de leitura.
- **RF07** — Executar o servidor sobre dados locais. Aguardar verificação de prontidão com prazo configurável. Publicar o endereço Tailscale somente após confirmação. Distinguir container em execução de servidor pronto. Se o jogo já puder ter escrito dados, conservar a reserva em caso de erro.
- **RF08** — Permitir entrada de ambos, inclusive do próprio host. Fechar o cliente ou terminal não encerra a sessão. Desativar reinício automático do container após reboot e impedir dois comandos locais concorrentes.
- **RF09** — No encerramento, avisar no chat com antecedência configurável, solicitar gravação completa e parada normal. Confirmar pelo processo e registros que o salvamento terminou. Em timeout, queda ou encerramento forçado, sinalizar recuperação e preservar arquivos. Nunca publicar automaticamente uma parada duvidosa.
- **RF10** — Com o servidor parado, criar arquivo único por sessão, calcular SHA-256, enviar para caminho exclusivo, reler o conteúdo remoto e comparar tamanho e hash. Só então atualizar a revisão e liberar o grupo na mesma operação condicional. Mostrar progresso por etapa e confirmar quando for seguro desligar.
- **RF11** — Preservar dados e reserva se faltar rede, espaço, cota ou autorização. Permitir repetir a operação após corrigir a causa. Se a resposta da publicação se perder, consultar o histórico pelo ID da sessão antes de reenviar.
- **RF12** — Manter histórico e permitir restauração somente com reserva exclusiva. Confirmar revisão de origem e destino. Preservar a revisão anterior e registrar a restauração como nova publicação. No MVP, alertar sobre espaço e deixar exclusão de backups fora da automação.

### Supervisor e observabilidade

- **RF13** — O supervisor de Partida gerencia a sessão local. Monitorar Docker, Minecraft e conectividade. Serializar operações que alterem o mundo. Antes de reassumir o controle, validar diário, identidade do container e reserva remota. Se houver dúvida, preservar dados e reserva para recuperação. Fechar a CLI ou GUI, perder a rede ou sofrer falha do supervisor nunca libera o mundo.
- **RF14** — Usar `log/slog` com arquivos locais JSON Lines, rotação automática, origem (rede, partida ou processo), módulo, sessão quando aplicável e proteção de segredos conforme RNF05. Permitir leitura sem supervisor ativo. Manter o diário de recuperação separado dos logs.
- **RF15 (na entrega da GUI)** — Exibir painéis **Rede** (participantes, latência, conectividade e última atualização) e **Partida** (host, fase, revisão e, no host local, jogadores e recursos). Cada painel abre seus logs já filtrados. Distinguir “Sem partida local”, “Hospedado por outro jogador” e “Estado remoto desconhecido”. Oferecer abas **Todos**, **Rede**, **Partida** e **Minecraft**, hora local, níveis de gravidade por texto e cor, busca, filtros por sessão e nível quando disponíveis, acompanhamento ao vivo, pausa da rolagem e cópia de mensagens. Apresentar erros em português com ações sugeridas e detalhes técnicos expansíveis. Permitir consultar o histórico local do supervisor sem iniciar uma partida.

- **RF16** — Iniciar Rede em qualquer PC por solicitação explícita, ao abrir a GUI ou ao iniciar uma hospedagem. Monitorar Tailscale, pares e disponibilidade do Firebase. Marcar dados desatualizados em caso de desconexão. A presença de um participante nunca concede ou libera reserva. O monitoramento solicitado explicitamente permanece até `minehost n-supervisor stop`.
- **RF17** — Ativar Partida com `minehost start` antes da reserva. Ao executar `minehost stop`, concluir salvamento, verificação, publicação e liberação antes de encerrar o gerenciamento normal. Em falha, manter a pendência recuperável e a reserva. No novo host, iniciar outra sessão somente após reserva válida. Fechar uma janela ou parar Rede não cancela Partida. Encerrar o processo quando não houver monitoramento solicitado, GUI aberta, sessão ou operação pendente. Comandos de leitura não mantêm o processo ativo.

## 5. Protocolo de exclusividade e recuperação

**Regra central** — Apenas uma sessão autorizada pode escrever no mundo. O Drive armazena os arquivos. A autorização vem de uma única transação no coordenador. Consultar uma pasta e depois criar um arquivo chamado lock permite corrida entre dois computadores.

Usar um nó por grupo em `/groups/{groupId}/state`. Exemplo de estado livre após a primeira publicação, com valores ilustrativos.

```json
{
  "schema": 1,
  "generation": 4,
  "phase": "FREE",
  "session": null,
  "head": "r1",
  "history": {
    "r1": {
      "parent": null,
      "sessionId": "uuid-da-sessao",
      "object": "snapshots/uuid-da-sessao.zip",
      "sha256": "substituir-por-64-digitos-hexadecimais",
      "bytes": 123456,
      "profileHash": "sha256-do-perfil",
      "ownerUid": "uid-do-autor",
      "publishedAt": "2026-12-20T22:00:00Z"
    }
  }
}
```

1. Ler o nó com `X-Firebase-ETag: true`. Para iniciar, exigir FREE e revisão válida. Para criar, exigir nó ausente. Gravar a nova representação com `PUT` e `If-Match` usando o ETag recebido. HTTP 412 significa concorrência. Reler e reavaliar sem sobrescrever o vencedor.
2. Registrar na reserva o UID, ID da máquina, ID aleatório da sessão, revisão base, finalidade e horário. Incrementar generation a cada alteração. Manter diário local persistente antes de efeitos externos. Em resposta incerta, reler e conferir a identidade da operação.
3. Fluxo normal de estados: FREE → PREPARING → RUNNING → STOPPING → UPLOADING → FREE. Inicialização e restauração podem ir de PREPARING para UPLOADING. Falhas após possíveis escritas exigem RECOVERY ou a manutenção da reserva existente se a rede cair.
4. Em cada mudança, conferir sessão, proprietário, geração esperada e revisão base. Publicar histórico, novo head e liberação juntos no mesmo PUT condicional. Um cliente antigo jamais deve avançar o head após perder a reserva. Se falhar antes de iniciar qualquer processo de jogo, cancelar a reserva condicionalmente sem alterar o head.
5. Não liberar por tempo, ausência de ping ou Tailscale offline. Um PC isolado ainda pode estar executando o jogo. Se o coordenador ficar indisponível durante a partida, permitir parada local segura, manter pendência e impedir nova hospedagem até reconciliação.
6. Após queda, preferir recuperação no PC original. Verificar container, diário e arquivos, fazer cópia de segurança e orientar validação do mundo antes de publicar. Se o PC estiver perdido, o outro operador deve confirmar que a execução antiga cessou e reconhecer a possível perda de progresso antes de invalidar a sessão por operação condicional auditada. Sem confirmação, manter bloqueio. Ao retornar, o antigo host deve isolar dados divergentes sem publicá-los.
7. Aplicar regras Firebase com acesso negado por padrão e apenas dois UIDs autorizados, cadastrados fora do estado mutável. Proteger histórico, titularidade, avanço de geração e transições. Restringir a recuperação excepcional a operador autorizado e registrar motivo, UID e sessão anterior. Testar regras no emulador. O modelo pressupõe amigos confiáveis usando a CLI. A coordenação não impede que alguém rode uma cópia manualmente.

## 6. Dados, rede e segurança

- **RNF01** — Incluir a pasta completa do mundo, dimensões, entidades, regiões, playerdata, advancements, stats, datapacks e configurações compartilhadas necessárias. Usar lista explícita de arquivos permitidos. Excluir credenciais, logs, caches, binários, configurações locais e segredos de RCON. Validar inventários por UUID.
- **RNF02** — Usar arquivos ZIP com suporte a ZIP64, extração segura e limites de expansão. Recusar caminhos absolutos, travessia de diretórios, links, nomes incompatíveis e colisões de maiúsculas/minúsculas. Usar diretórios temporários no mesmo sistema de arquivos e registrar etapas para recuperação após falha.
- **RNF03** — Usar rclone para copiar objetos individuais. Nunca executar sync destrutivo sobre dados ativos. Não sobrescrever objetos existentes. Se uma tentativa deixou um arquivo incompleto, usar outro UUID e registrar apenas o objeto verificado. Não escolher a versão por data do arquivo.
- **RNF04** — Publicar a porta do jogo somente na interface privada apropriada ou por encaminhamento TCP privado do Tailscale para localhost. Testar nos dois sistemas. Restringir a comunicação aos dois PCs, sem encaminhar portas no roteador. Não expor RCON, Docker ou outros serviços. Manter online-mode e whitelist ativos.
- **RNF05** — Proteger tokens no armazenamento seguro do sistema ou em arquivos locais de acesso restrito. Redigir logs sem segredos ou URLs autenticadas. Não distribuir chaves administrativas. Oferecer renovação de autenticação sem perda do estado local.
- **RNF06** — Documentar SELinux no Fedora e volumes Linux no WSL2. Evitar depender de permissões POSIX em volumes Windows. Registrar horários em UTC e exibir datas locais. Medir duração, bytes e etapa de cada transferência. Aceitar caminhos com espaços e acentos.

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
| CA11 | Usar terceiro UID e arquivo ZIP com caminho fora do destino. | Coordenador nega acesso e extrator rejeita arquivo sem gravação externa. |
| CA12 | Fechar apenas o jogo do host e depois reiniciar o PC. | O amigo continua após o fechamento do cliente. Após reboot, não ocorre início automático. |
| CA13 | Tentar iniciar dois grupos sobre o mesmo identificador e repetir init. | Apenas uma criação é aceita. Nenhuma revisão é substituída. |
| CA14 | Simular falha entre troca de diretórios e início do container. | Diário permite identificar a cópia válida e retomar sem sobrescrever progresso. |
| CA15 | Testar a instalação sem cliente próprio e depois configurar o mesmo cliente nos dois PCs com contas distintas. Revogar o acesso de uma conta. | A instalação recusa o cliente padrão. Ambas as contas conseguem ler e gravar na mesma pasta antes da revogação. Quando a renovação falha, apenas o operador afetado precisa autorizar novamente. |
| CA16 | Executar status, health, metrics e restart do supervisor durante uma partida e simular reserva divergente. | Diagnósticos disponíveis. Reinício seguro mantém o mesmo container, sessão e jogadores. Divergência impede reassociação. |
| CA17 | Testar os quatro comandos de logs, todos os filtros e formatos, Ctrl+C, rotação e queda do supervisor. | Fontes distintas, filtros corretos, acompanhamento interrompido sem parar a partida e histórico local do supervisor legível após queda, sem segredos. |
| CA18 (GUI) | Abrir os logs pelos dois painéis, alternar as quatro abas, buscar, filtrar, pausar, copiar uma mensagem e fechar a janela durante a partida. Reabrir o histórico após o encerramento. | Cada painel seleciona a origem correta, a partida continua ao fechar a GUI e o histórico do supervisor permanece acessível. |
| CA19 | Ativar Rede nos dois PCs, consultar pares e estado, iniciar uma partida em A, parar o monitoramento de Rede em A e simular desconexão. | Um processo por PC ativo. A partida continua protegida, B identifica dados indisponíveis e não assume a reserva. |
| CA20 | Consultar estado, jogadores, métricas e histórico de Partida. Simular falha de envio, repetir a publicação e trocar de host com Rede ativa em B. | A pendência bloqueia a troca até a publicação. Só B hospeda após a troca. Rede continua disponível em B. Sem uso ou pendências, o processo de A encerra. |

## 8. Instruções de entrega ao Codex

1. Inspecione o repositório e respeite as instruções locais. Registre premissas e um plano curto. Se não houver configuração real, implemente com dados fictícios e emuladores.
2. Implemente primeiro a máquina de estados, o diário local e os testes de concorrência. Depois integre armazenamento, Docker, rede e comandos. Separe adaptadores externos da lógica de sessão para permitir falhas simuladas.
3. Entregue fontes, Compose, exemplos sem segredos, atalhos Bash e PowerShell, regras do Firebase, instruções de build e testes, README em português e guia de recuperação. Inclua instalação em cada SO, criação do cliente OAuth próprio e autorização individual no rclone, compartilhamento da pasta, cadastro dos dois UIDs, configuração do Tailscale nos dois sentidos e primeira partida.
4. Automatize testes unitários, integração com emulador e testes de arquivos temporários. Forneça roteiro manual reproduzível com dois PCs e mundo descartável. Não use o mundo real para validar falhas.
5. Ao concluir, relacione CA01–CA17 e CA19–CA20 aos testes do MVP e CA18 aos testes da futura GUI e informe o que passou, falhou ou depende dos dois PCs. Não declare integração real com serviços ou plataformas sem executá-la. Não aceite EULA, crie recursos externos ou altere arquivos reais dos jogadores durante o desenvolvimento.

**Definição de pronto** — A implementação deve demonstrar o ciclo completo de troca nos dois sentidos, a recusa de sessão concorrente e a recuperação de envio interrompido. Identificar explicitamente qualquer validação ainda pendente antes do uso com o mundo principal.

## 9. Referências técnicas

- [Firebase REST — escritas condicionais com ETag](https://firebase.google.com/docs/reference/rest/database)
- [Firebase — regras de segurança](https://firebase.google.com/docs/database/security)
- [rclone — Google Drive](https://rclone.org/drive/)
- [Tailscale — servidor privado de jogos](https://tailscale.com/docs/use-cases/personal-or-at-home-use/share-private-game-server)
- [Docker Minecraft Server — documentação da imagem](https://docker-minecraft-server.readthedocs.io/en/latest/)
- [Minecraft — EULA](https://www.minecraft.net/eula)
