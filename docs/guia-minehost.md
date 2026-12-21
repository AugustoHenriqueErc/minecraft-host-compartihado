# Minehost — Como iniciar o servidor e trocar de host

Este guia descreve os comandos previstos na [especificação do Minehost](especificacao-minecraft-host-compartilhado.md). A aplicação ainda está em fase de planejamento. Os comandos dependem da implementação e instalação do `minehost` nos dois PCs.

O **host** é o PC que executa o servidor de Minecraft Java. Durante a partida, o mundo fica salvo nesse PC. Ao encerrar a sessão, o Minehost publica uma cópia verificada no Google Drive. Cada publicação recebe um identificador de revisão.

**Para trocar de host, todos precisam se desconectar e entrar novamente.** Mantenha o host atual ligado até o Minehost confirmar que publicou a revisão e liberou o mundo.

## Primeira configuração

### Preparar o grupo uma vez

Um dos jogadores prepara os serviços que os dois PCs vão usar.

1. Crie uma pasta privada no Google Drive, compartilhe com a conta do outro jogador como editor e guarde o ID que aparece depois de `/folders/` no endereço da pasta.
2. No Google Cloud, habilite a Google Drive API no projeto do grupo, configure a tela de consentimento e crie um cliente OAuth 2.0 do tipo **Aplicativo para computador**. Use o plano gratuito Standard Tier.
3. Configure o Firebase Authentication e o Realtime Database para o grupo. Autorize nas regras do banco apenas os dois identificadores de usuário (UIDs) do Firebase. O banco controla qual PC pode hospedar.

### Preparar cada PC

1. No Fedora, instale o Docker Engine e o Compose v2. No Windows, configure o Docker Desktop com WSL2 e contêineres Linux. Inicie o Docker.
2. Instale o rclone e o Tailscale. Conecte os dois PCs à mesma rede privada do Tailscale e permita conexões nos dois sentidos pela porta TCP do jogo (padrão `25565`). Não abra essa porta no roteador.
3. Execute `rclone config` e configure uma conexão Google Drive. Preencha `client_id` e `client_secret` com os dados do mesmo cliente OAuth próprio nos dois PCs. Em `root_folder_id`, informe o ID da pasta compartilhada. Cada jogador deve autorizar sua própria conta no navegador. Não copie o arquivo de configuração de um PC para o outro, pois ele contém tokens pessoais.
4. No terminal do Fedora ou no PowerShell do Windows, execute os comandos abaixo. No primeiro PC, escolha criar o grupo. No segundo, entre no grupo existente. Cada jogador usa sua conta do Firebase e precisa ler e aceitar a EULA do Minecraft para hospedar.

```sh
minehost setup
minehost doctor
```

Resolva as falhas indicadas pelo diagnóstico antes de continuar. Com os dois PCs ligados, teste a conexão entre eles. Para hospedar sozinho depois, o outro PC pode ficar desligado.

## Criar ou importar o mundo uma única vez

No primeiro PC, defina a versão exata do Minecraft Java, os nomes dos jogadores autorizados, o nome do mundo, o modo de jogo e a dificuldade. Ajuste a memória em cada máquina conforme os recursos disponíveis.

Escolha **apenas uma** das opções abaixo.

- Para criar um mundo novo, execute `minehost init --new`.
- Para importar um servidor Java Vanilla compatível, encerre o servidor antigo, preserve uma cópia dos dados e execute `minehost init --from "./meu-servidor"`. Substitua o caminho pela pasta do servidor. A importação direta de mundos single-player fica fora do MVP.

Execute `minehost status` e confira se existe uma revisão publicada e o estado é `FREE` (livre). Se a inicialização falhar, siga a orientação de retomada no primeiro PC. **O segundo PC nunca precisa executar `init` para receber o mundo.**

## Iniciar uma partida

No PC que vai hospedar, execute `minehost status`.

- Se aparecer `FREE` com revisão publicada e sem pendências locais, execute `minehost start`.
- Se aparecer `RUNNING`, já existe um servidor ativo. Use `minehost join` para obter o endereço.
- Se o estado estiver indisponível ou houver pendências, consulte a seção de falhas antes de continuar.

O comando `start` reserva o mundo, baixa e verifica a revisão publicada e inicia o servidor. Aguarde a confirmação de que está pronto e o endereço do Tailscale.

Nos dois PCs, inclusive no host, abra o Minecraft Java na versão escolhida. Vá a **Multijogador → Conexão direta** e informe o endereço exibido, incluindo a porta. Por exemplo, `100.80.12.34:25565`. Use o endereço real mostrado pelo Minehost.

## Trocar o host do PC A para o PC B

| Passo | Quem executa | Ação |
|---|---|---|
| 1 | Ambos | Combinem a troca e saiam da partida. Fechar o cliente do Minecraft mantém o servidor ativo. |
| 2 | PC A, host atual | Execute `minehost stop`. Aguarde o salvamento, o encerramento do servidor, o envio e a verificação da cópia. |
| 3 | PC A | Espere a confirmação de que é seguro desligar. Execute `minehost status` e informe ao amigo o identificador da revisão publicada. Agora o PC A pode ser desligado. |
| 4 | PC B, novo host | Execute `minehost status`. Confira se o estado é `FREE` e a revisão é a mesma informada pelo PC A. Se houver divergência, interrompa a troca e confira `minehost history`. |
| 5 | PC B | Execute `minehost start` e aguarde a confirmação de que o servidor está pronto. |
| 6 | Quem for jogar | Execute `minehost join` e use o endereço do novo host em **Conexão direta**. |

Para devolver a hospedagem ao PC A, repita os passos invertendo os papéis. Se ninguém for continuar jogando, basta concluir os passos 1 a 3. Na próxima partida, qualquer um dos PCs pode iniciar o servidor.

## Acompanhar a rede e a partida

Em qualquer PC, execute `minehost n-supervisor start` para acompanhar a rede entre partidas. Consulte a conexão com `minehost n-supervisor status`, liste os participantes com `minehost n-supervisor peers` e acompanhe os eventos com `minehost n-supervisor logs -f`. Para parar o monitoramento, use `minehost n-supervisor stop`. Isso mantém o Tailscale e o servidor em execução.

No host, `minehost start` ativa o supervisor de Partida. Use `minehost s-supervisor status`, `minehost s-supervisor players`, `minehost s-supervisor metrics` e `minehost s-supervisor history` para consultar a sessão, os jogadores, os recursos e as revisões. Use `minehost s-supervisor logs -f` para acompanhar eventos como a verificação do mundo e a publicação. Encerre a hospedagem com `minehost stop`.

### Diagnóstico do processo local

Use `minehost supervisor status` para identificar o processo, `minehost supervisor health` para diagnosticar falhas e `minehost supervisor metrics` para consultar o consumo de recursos.

- Acompanhe o supervisor com `minehost supervisor logs --tail 50 -f` ou o Minecraft com `minehost logs -f`. Ctrl+C fecha apenas a visualização.
- Consulte avisos e erros recentes com `minehost supervisor logs --since 30m --level warn`. O histórico do supervisor fica no PC que hospedou a partida.
- Para reiniciar apenas o supervisor, use `minehost supervisor restart`. Se a reassociação for recusada, consulte o diagnóstico antes de tentar recuperar a sessão.

Na futura interface gráfica, abra **Rede** para ver quem está acessível e **Partida** para ver quem hospeda e qual revisão está publicada. Em cada painel, **Ver logs** abre a aba correspondente. Use **Todos** para correlacionar eventos e **Minecraft** para ler as mensagens do jogo. Você poderá pesquisar, filtrar por gravidade, pausar a rolagem e copiar erros.

## Se algo der errado

| Situação | Como prosseguir |
|---|---|
| Preparando, encerrando ou enviando (`PREPARING`, `STOPPING`, `UPLOADING`) | Aguarde e consulte `minehost status` novamente. O mundo ainda está reservado. |
| Envio pendente após `stop` | No host original, corrija a conexão, o espaço, a cota ou a autorização conforme o diagnóstico. Execute `minehost retry` e aguarde a publicação antes da troca. |
| Falha ao baixar ou validar o mundo | Execute `minehost doctor`. Preserve os dados locais e corrija a falha antes de tentar iniciar novamente. Não execute `init`. |
| Não foi possível consultar o Firebase | Verifique a conexão e a autenticação. Aguarde até conseguir confirmar o estado remoto. Não inicie uma cópia local manualmente. |
| O PC do host caiu ou aparece `RECOVERY` | No PC original, execute `minehost recover` e siga a validação guiada. O servidor não reinicia automaticamente após uma queda. |
| O PC original ficou inacessível | Só use a recuperação excepcional no outro PC se puder confirmar que o servidor antigo parou. O progresso após a última publicação pode ser perdido. Se houver dúvida, mantenha a sessão bloqueada. |

### Conferir o progresso na primeira troca

Antes de usar o mundo principal, faça uma partida com um mundo descartável. No PC A, construa uma casa, coloque um item em um baú e deixe outro no inventário de cada jogador. Troque para o PC B e confira a casa, o baú e os inventários. Altere o conteúdo do baú, devolva a hospedagem ao PC A e confirme que a alteração voltou com o mundo.
