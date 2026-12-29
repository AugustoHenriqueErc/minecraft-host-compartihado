# Minehost — Como iniciar o servidor e trocar de host

Este guia descreve os comandos previstos na [especificação do Minehost](especificacao-minecraft-host-compartilhado.md). A aplicação está em desenvolvimento; a disponibilidade atual da CLI está descrita em [Comandos de hospedagem](#comandos-de-hospedagem-na-cli-de-desenvolvimento). Os comandos dependem da implementação e disponibilidade do pacote `minehost` nos dois PCs.

Pela interface gráfica, você poderá administrar o grupo, hospedar, ajustar cotas, retomar envios e recuperar a última partida. Ela também orientará a recuperação de sessões órfãs. O terminal oferecerá todas essas operações, diagnósticos mais detalhados e controle avançado dos supervisores. Você poderá usar a CLI sem instalar a interface gráfica.

O **host** é o PC que executa o servidor de Minecraft Java. Durante a partida, o mundo fica salvo nesse PC. Ao encerrar a sessão, o Minehost publica uma cópia verificada no Google Drive. Cada publicação recebe um identificador de revisão.

**Para trocar de host, todos precisam se desconectar e entrar novamente.** Mantenha o host atual ligado até o Minehost confirmar que publicou a revisão e liberou o mundo.

## Por onde começar na interface gráfica?

Ao abrir o Minehost, confira em **Início** o grupo, o mundo selecionado, o host, a rede, a última publicação e os jogadores conectados quando disponíveis. Se outro jogador estiver hospedando e o endereço estiver confirmado, copie-o para usar em **Multiplayer → Conexão direta**. Se houver um envio pendente neste PC, retome a publicação antes de trocar de host.

Use a barra lateral para acompanhar **Partida** e **Rede**, selecionar outro mundo em **Mundos** ou consultar revisões em **Backups**. Em **Grupo**, você encontra **Membros**, **Jogadores** e **Convites**.

## Quem pode hospedar ou jogar?

Seu papel vale para todos os mundos do grupo. O criador (OWNER) e os administradores (ADMIN) podem promover membros a ADMIN. Só o proprietário pode remover ou rebaixar administradores. O operador (OPERATOR) pode hospedar sem administrar o grupo. Hospedar uma partida não muda as permissões. No MVP, o OWNER pode deixar de hospedar, mas não pode sair do grupo nem transferir a titularidade.

Para adicionar um amigo que só quer jogar, o OWNER ou um ADMIN cadastra o perfil Minecraft na lista do grupo e confere o acesso à rede privada. O OPERATOR pode hospedar, mas não pode alterar essa lista. O cadastro prévio do e-mail é necessário apenas para ingressar como membro do Minehost.

Se você só joga, pode entrar sem instalar o Minehost ou fazer login no Firebase. Você precisa de acesso à rede privada, autorização na lista do servidor e Minecraft Java na versão do mundo. Peça o endereço ao host e entre por **Multijogador → Conexão direta**. Pode pular a configuração do servidor Java, do rclone e do Drive.

## Arquivar ou excluir um mundo

Em **Mundos**, OWNER e ADMIN podem arquivar um mundo fora de uso. Ele sai da lista padrão e não pode ser hospedado até ser desarquivado. A última cópia oficial e o último checkpoint válido continuam protegidos conforme o ADR 013.

**A exclusão de um grupo ou mundo é permanente após a confirmação do OWNER.** Confira o nome e os mundos afetados antes de confirmar. O grupo precisa estar livre, sem publicação ou recuperação pendente. A exclusão do cadastro não apaga automaticamente arquivos no Drive.

Em **Backups**, só o OWNER pode autorizar a exclusão manual de uma cópia elegível. O titular do arquivo precisa consentir com a limpeza. A revisão atual, a última cópia válida de cada tipo e arquivos protegidos ou em uso continuam preservados.

Os membros podem consultar o consumo total por mundo. Suas cotas e seus logs locais permanecem privados. Somente OWNER e ADMIN consultam o histórico de ações administrativas.

## Instalar ou usar o modo portátil

Na seção **Releases** do repositório no GitHub, baixe o pacote do Minehost para seu sistema e arquitetura. Os arquivos identificados como **Source code** contêm o código-fonte. Extraia o pacote do aplicativo e abra o Minehost. Na primeira execução, escolha **Instalar neste computador** ou **Executar em modo portátil**. Você pode lembrar essa escolha. O Minehost localiza o supervisor e o JVM Worker no pacote. Não é preciso instalar cada componente separadamente.

Ao instalar, revise as opções antes de confirmar. Por padrão, o Minehost oferece uma entrada no menu de aplicativos para a GUI, o comando `minehost` no terminal e a abertura de links `minehost://`. Marque o atalho na área de trabalho se quiser e se o ambiente permitir. As escolhas valem para seu usuário. Mesmo sem registrar o protocolo, você pode colar convites na GUI ou na CLI.

O modo portátil não cria atalhos nem altera automaticamente o PATH ou a abertura de links. Use uma pasta onde você possa gravar. A GUI e a CLI salvam as preferências do seu perfil em um `config.toml` dentro da pasta extraída. Ao lado dele, a pasta `userdata/` guarda o diário SQLite, os mundos, as capturas, os envios pendentes, o Java gerenciado, os logs e o cache.

Se preferir o terminal, execute o binário da CLI do pacote com `minehost install` ou `minehost uninstall`. A instalação exclusiva da CLI dispensa a interface gráfica.

### Passar do modo portátil para o instalado

Escolha **Instalação limpa** para começar com um perfil novo e manter os dados na pasta portátil. Para continuar com suas preferências e mundos, escolha **Migração assistida**. Encerre a partida, resolva os envios pendentes e confira as pastas de origem e destino. Mantenha a pasta original até abrir a nova instalação e verificar seus dados.

## Atualizar o Minehost

1. Se estiver hospedando, encerre a partida e aguarde a publicação e a liberação do mundo. Resolva envios pendentes no PC original antes de atualizar.
2. Escolha a versão em **Releases** no GitHub. Versões marcadas como **Pre-release** são experimentais. Baixe o pacote manualmente e extraia em uma pasta separada.
3. **Se instalou o Minehost**, abra o aplicativo novo ou execute `minehost install` usando o executável do novo pacote. Confira as duas versões e a pasta de destino antes de confirmar. Para testar sem substituir a instalação, escolha **Executar em modo portátil**.
4. **Se usa o modo portátil**, com o aplicativo fechado, substitua apenas os executáveis e recursos distribuídos. Preserve o `config.toml` e a pasta `userdata/` inteira. Copiar a pasta para outro computador não transfere o login nem o controle da sessão.

O instalador mantém uma versão anterior até verificar a inicialização da nova. Se a atualização falhar, use a reversão quando o assistente confirmar a compatibilidade dos dados. Caso contrário, preserve os arquivos e siga a recuperação assistida. Se fizer a troca manual no modo portátil, guarde você mesmo os executáveis anteriores até confirmar a atualização.

## Desinstalar o Minehost

Encerre a hospedagem e conclua os envios pendentes. Abra a desinstalação na interface gráfica ou execute `minehost uninstall`. Por padrão, o assistente remove os executáveis, os atalhos e integrações do Minehost e o cache.

Se quiser, selecione também configurações, Java gerenciado, logs e histórico local, credenciais locais ou mundos e backups locais. **Confira os dados selecionados antes da confirmação adicional.** Desinstalar não remove arquivos do Drive, grupos, membros ou históricos do Firebase e mantém o Tailscale instalado.

## Primeira configuração para hospedagem

> **Antes de hospedar** — O servidor Minecraft roda com as permissões da sua conta e pode acessar arquivos pessoais. Use uma conta comum, sem privilégios de administrador ou root. Mantenha o Java gerenciado e o servidor atualizados. Importe apenas mundos de confiança e mantenha credenciais fora da pasta do mundo.

O aviso está previsto na configuração inicial e no diagnóstico da GUI e da CLI (`minehost doctor`). Consulte o [registro de riscos](riscos-seguranca.md) para entender os limites da execução local.

### Preparar o projeto uma vez por proprietário

1. Crie um projeto Firebase para os grupos que você administra como OWNER. Habilite apenas o login com Google no Firebase Authentication e crie o Realtime Database em modo bloqueado.
2. Abra o assistente da GUI ou execute `minehost setup` na CLI. Selecione o projeto, entre com Google e confira o e-mail e o UID exibidos.
3. No console do Firebase, publique as regras fornecidas e registre o UID da sua conta em `/bootstrap/ownerUid` usando o modelo do assistente. Volte ao Minehost e verifique o acesso. Se já houver outro UID, confira o projeto antes de continuar. Não substitua o cadastro.
4. No Google Cloud, habilite a Google Drive API no projeto do proprietário, configure a tela de consentimento e crie um cliente OAuth 2.0 do tipo **Aplicativo para computador**. Para uso pessoal, publique o aplicativo OAuth em **In production** antes de autorizar as contas no rclone. Confira os escopos solicitados e as [orientações do rclone](https://rclone.org/drive/) sobre verificação. O Google pode exibir um aviso de aplicativo não verificado.

### Preparar cada grupo

1. No projeto já configurado, crie o grupo pelo Minehost. Você será o OWNER. Para criar outro grupo, reutilize o projeto e as regras. Cada grupo começa livre e sem mundos. O assistente oferece criar o primeiro mundo, convidar membros, configurar a rede ou deixar para depois. Você pode convidar um amigo e promovê-lo a ADMIN para que ele crie o primeiro mundo após preparar o PC.
2. Em **Meu Drive**, crie uma pasta privada exclusiva do grupo, compartilhe com os operadores autorizados como editores e guarde o ID que aparece depois de `/folders/` no endereço da pasta.
3. Reserve uma rede Tailscale distinta para o grupo. O administrador da rede convida os participantes e restringe o acesso aos PCs autorizados e à porta do jogo. Confira a configuração com o assistente e teste com outro PC. O convite do Minehost não inclui o convite da rede.
4. Como OWNER ou ADMIN, cadastre o e-mail Google de cada convidado e compartilhe manualmente o link permanente do grupo pelo canal de sua preferência. O Minehost não envia e-mails. Cada grupo exige seu próprio convite.

O convite individual vale **sete dias** desde a emissão. Se o convidado recusar ou o prazo acabar, emita outro convite para a mesma conta. Reenviar o link antigo, por si só, não reinicia o prazo. Se o administrador que convidou sair ou perder o papel, o convite continua válido até o vencimento.

O MVP aceita apenas uma pasta compartilhada do Meu Drive. Se a conta for institucional, confira as regras de compartilhamento da instituição. Use apenas hosts de confiança, pois editores podem modificar backups diretamente. Cada host deve conferir a própria cota e testar se os demais conseguem baixar um arquivo enviado por ele. O envio de um novo checkpoint por outro host não libera espaço na sua conta. Com sua autorização, ao abrir o Minehost, o aplicativo verifica e exclui automaticamente suas cópias substituídas que já não estejam protegidas, em uso ou vinculadas a pendências, mesmo se você só for jogar. Você também pode solicitar a limpeza. Só conte com o espaço após a atualização da cota.

Consulte a [matriz de permissões e o roteiro de revogação](matriz-permissoes.md) antes de mudar o acesso de um membro.

### Preparar cada PC

1. No Fedora ou Windows, use o Minehost nativo. No MVP, use Minecraft Java Edition 26.4 Vanilla no servidor e nos clientes. Outras versões serão adicionadas após validação. O Minehost prepara o Java compatível e o [JAR oficial do servidor](https://www.minecraft.net/en-us/download/server). O servidor roda em processo separado, sem Docker ou WSL2. Não é preciso instalar Go para usar o executável do Minehost.
2. Se a janela não abrir, execute `minehost doctor` no terminal e confira o WebView. Siga as instruções para instalar o que faltar e repita o diagnóstico. Entre no Tailscale com sua conta. Restrinja as conexões do Tailscale aos PCs do grupo ativo pela porta TCP do jogo (padrão `25565`). Não abra essa porta no roteador.
3. Durante a configuração pela GUI ou por `minehost setup`, o Minehost baixa e verifica sua própria cópia do rclone. Você pode manter qualquer instalação que já utilize para outros fins. Use o assistente para configurar o Drive com o rclone gerenciado e sua configuração criptografada exclusiva. Configure uma conexão Google Drive por grupo. Preencha `client_id` e `client_secret` com os dados do mesmo cliente OAuth próprio nos dois PCs. Em `root_folder_id`, informe o ID da pasta compartilhada. Cada participante que hospeda deve autorizar sua própria conta no navegador. Não copie o arquivo de configuração de um PC para o outro, pois ele contém tokens pessoais.
4. No terminal do Fedora ou no PowerShell do Windows, execute os comandos abaixo. No PC do proprietário, selecione o grupo criado. Para entrar pelo Minehost, peça o cadastro prévio do e-mail da sua conta Google. Nos demais PCs, abra o link permanente `minehost://` do grupo. Se o aplicativo de mensagens não permitir clicar ou o sistema não abrir o Minehost, copie o link e cole-o na configuração pela interface gráfica ou pelo terminal. Confira o projeto e o grupo com quem enviou o convite antes de entrar. O mesmo link serve para todos os participantes. O Firebase verifica a permissão de cada conta. Entre com a conta Google convidada, confira o grupo e escolha **Aceitar** para ingressar como OPERATOR. Um OWNER ou ADMIN poderá promover você depois. Para hospedar, leia e aceite a EULA do Minecraft.

```sh
minehost setup
minehost doctor
```

Resolva as falhas indicadas pelo diagnóstico antes de continuar. Com os dois PCs ligados, teste a conexão entre eles. Para hospedar sozinho depois, o outro PC pode ficar desligado.

### Se o cofre de credenciais estiver bloqueado

O Minehost usa o Gerenciador de Credenciais no Windows e o chaveiro da sua conta no Fedora. A senha da configuração do rclone e o token de renovação do Firebase ficam nesse cofre. Cada host configura o acesso no próprio PC.

Consulte `minehost doctor` ou o diagnóstico da GUI. Desbloqueie o cofre na conta que iniciou a hospedagem e renove a autorização indicada, se necessário. Preserve a pasta de dados e o diário. Se o servidor já parou e há um envio pendente, execute `minehost retry` no PC original. Aguarde a confirmação da publicação e da liberação da reserva antes de trocar de host.

## Gerenciar o Java do servidor

Na primeira preparação de um mundo, cada PC que vai hospedar precisa de internet e espaço para baixar os componentes ausentes. Acompanhe o progresso na GUI. Mundos compatíveis reutilizam a mesma instalação. O Minehost mantém o Java do servidor separado do Launcher e do Java do sistema. Atualizar o Java do computador não troca a versão usada pelo Minehost.

O MVP usa exclusivamente o modo gerenciado. Na GUI, consulte **Ambientes Java** para ver as versões e os mundos associados. Na CLI, use os comandos abaixo. O identificador `java-21` é um exemplo.

| Comando | Finalidade |
|---|---|
| `minehost runtime list` | Listar instalações gerenciadas. |
| `minehost runtime install java-21` | Preparar a versão antecipadamente. |
| `minehost runtime verify` | Conferir as instalações locais. |
| `minehost runtime update java-21` | Aplicar uma atualização de manutenção da mesma versão principal. |
| `minehost runtime rollback java-21` | Reativar a versão anterior preservada. |
| `minehost runtime cleanup` | Limpar instalações sem uso ou dependências. |

Encerre a partida antes de atualizar ou reverter o Java em uso. A reversão do Java não restaura os arquivos do mundo. A seleção manual de Java externo está prevista para avaliação após o MVP.

## Como planejar a saída de um membro?

1. Se o membro estiver hospedando, aguarde a publicação final e a liberação do mundo. Invalidar uma sessão em recuperação não remove o membro.
2. Confira os arquivos que precisam continuar disponíveis em cada mundo. Com a autorização do titular da conta de destino, acompanhe a migração e a verificação das cópias. Os originais permanecem com o antigo titular. Mesmo que o arquivo mude, a revisão mantém o ID, o autor e a data de publicação. Reenviar a mesma revisão após uma falha também não cria outra publicação.
3. Se faltar espaço, aguarde a liberação de cota ou ajuste os limites pessoais, preservando as cópias protegidas. Confira o novo espaço necessário antes de retomar.
4. Se a pessoa continuar jogando, preserve o cadastro de jogador e o acesso à rede. Se também sair do jogo, remova o cadastro para que o host atualize a whitelist e peça ao administrador para retirar o acesso ao Tailscale. Confira OP separadamente.
5. Retire manualmente o acesso à pasta e aos arquivos compartilhados diretamente no Drive. Confira as pendências por serviço mesmo depois da remoção no Firebase. Cópias já baixadas podem continuar no PC da pessoa.

## E se o host perder a confiança do grupo?

Só o OWNER pode solicitar a remoção emergencial de outro host. Confira o grupo, o host e a sessão antes de confirmar. Você pode perder o progresso ainda não publicado e o acesso a backups que estavam na conta dele.

Após a confirmação no Firebase, a sessão antiga fica impedida de publicar. Confira os acessos no Drive, no Tailscale e no Minecraft. **O mundo continua bloqueado.** A remoção não desliga o servidor no outro PC. Para recuperar a partida, o OWNER ou um ADMIN ativo precisa confirmar que o servidor parou, verificar uma cópia e aceitar o risco de perda de progresso.

## Login e saída da conta

No diagnóstico do Firebase, confira a conexão, o login da conta e a autorização em cada grupo. Se aparecer `OFFLINE`, verifique a conexão. Para `REAUTH_REQUIRED`, entre novamente com a mesma conta. Se apenas um grupo mostrar `ACCESS_DENIED`, confira o acesso com o responsável pelo grupo. Em `PENDING_INVITE`, aceite o convite para ingressar. Mesmo com `AUTHORIZED`, as ações disponíveis dependem do seu papel.

O Minehost mantém o login após reiniciar o computador. A CLI e a GUI compartilham a sessão da conta em cada projeto Firebase. Fechar a janela mantém a sessão. Sair da conta neste PC desconecta os grupos daquele projeto que usam essa conta, preservando a participação nos grupos e as autorizações do Drive e do Tailscale.

Se estiver hospedando, escolha cancelar ou encerrar a partida e sair. Se a publicação falhar, corrija o problema e use `minehost retry` no PC original. Aguarde a confirmação da publicação e da liberação da reserva antes de sair ou remover o host pelo fluxo normal.

Sem conexão, a GUI e a CLI podem mostrar os dados que você já consultou neste PC. Confira a hora da última atualização. Uma consulta parcial pode omitir mundos ou operações, e um mundo nunca consultado aparece sem dados locais. Mesmo que a última consulta tenha mostrado o grupo livre, aguarde a confirmação online antes de iniciar uma partida.

No diagnóstico de conectividade, confira quais ações continuam disponíveis e a última verificação do Tailscale, do Firebase e do Google Drive. Se apenas o Tailscale cair, o acesso dos jogadores pela rede privada fica indisponível, mas o host ainda pode publicar o mundo. Se apenas o Drive cair, a partida pode continuar com salvamento local seguro. Após encerrar, aguarde a publicação e a liberação do mundo antes de trocar de host.

Se o Firebase ficar indisponível, acompanhe os avisos de espaço, salvamento e tempo desde o último checkpoint remoto confirmado. Uma cópia local ainda não está disponível para outro host. Se o Minehost pedir nova autenticação, use a mesma conta Google no mesmo projeto. Não apague os dados locais nem inicie outra hospedagem.

## Selecionar um grupo

Use `minehost setup` para cadastrar cada grupo. Consulte `minehost group list` e execute `minehost group select ID` com o identificador desejado. Depois escolha um mundo desse grupo. Por exemplo, selecione MPMG para jogar no criativo e Faculdade para jogar no hardcore. Encerre a sessão e resolva envios pendentes antes de trocar de grupo.

Antes de hospedar ou entrar no jogo, selecione também a rede correspondente no Tailscale. A troca pode interromper outras conexões privadas. Confira a rede ativa em `minehost doctor`.

Ao remover um membro, revise as permissões no Firebase, no Drive, no Tailscale e na lista de jogadores do servidor.

## Configurar o armazenamento

Na GUI ou em `minehost doctor`, confira a conexão com o Drive, a autorização da conta pelo rclone, o acesso à pasta do grupo e o espaço para a operação. Se a pasta estiver em `READ_ONLY`, você pode baixar arquivos acessíveis, mas precisa de permissão de escrita para hospedar. Se apenas um arquivo falhar em uma migração, confira o compartilhamento dele com o titular antes de tentar novamente.

Cada host usa a própria conta. Depois de selecionar o grupo, ajuste os valores abaixo à sua capacidade. Os números são exemplos.

```sh
minehost storage quota set 150GB
minehost storage quota set 40GB --group ID
minehost storage reserve set 20GB
minehost storage status
```

Substitua `ID` pelo grupo. O exemplo limita o Minehost a 150 GB no total, dos quais até 40 GB podem ser usados pelo grupo, e preserva 20 GB livres para uso pessoal.

Após selecionar um mundo, consulte `minehost storage usage --world ID` com o identificador do mundo. Use `minehost doctor` para verificar se pode hospedar. Se faltar espaço, confira qual limite foi atingido antes de alterá-lo. Outra pessoa com capacidade pode iniciar quando o grupo estiver livre. Se já houver uma publicação pendente, resolva-a no host original com `minehost retry` antes de trocar.

O MVP preserva **a cópia oficial atual e o último checkpoint remoto válido da sessão pertinente**, conforme o [ADR 013](adr/013-recuperacao-ultima-partida.md). A cópia anterior permanece protegida até verificar e confirmar a substituta. Arquivos antigos podem continuar ocupando espaço até a limpeza autorizada. Não há escolha de versões históricas, comando `minehost history` ou limites configuráveis de quantidade de cópias no MVP.

Veja o [cálculo da capacidade e exemplos](armazenamento-e-elegibilidade.md).

## Criar cada mundo uma única vez

No PC que vai criar o mundo, o OWNER ou ADMIN seleciona o grupo existente, executa `minehost init --new` e escolhe Sobrevivência (padrão), Criativo, Hardcore ou Aventura. Confira o nome, a versão 26.4, o modo e a dificuldade. Deixe a seed em branco para gerar uma aleatória. Confira os jogadores autorizados. No editor avançado, ajuste limite de jogadores, PvP, estruturas, proteção do spawn e regras disponíveis.

Você pode ajustar preferências, caminhos, memória e prazos pela GUI, pela CLI ou editando o `config.toml` da sua instalação e do seu perfil de usuário. Não inclua senhas ou tokens nesse arquivo. O rclone usa uma configuração criptografada separada.

Em cada PC, escolha um [perfil de memória](especificacao-minecraft-host-compartilhado.md#primeira-partida-e-configurações-d10) que deixe espaço para jogar e hospedar ao mesmo tempo. A escolha vale para todos os mundos daquele computador.

Execute `minehost status` e confira se existe uma revisão publicada e o estado é `FREE` (livre). Se outro PC reservar o grupo primeiro, aguarde a liberação e confira a lista de mundos antes de tentar novamente. Se a inicialização falhar, siga a orientação de retomada no PC que a iniciou. Se o grupo aparecer sem estado válido, use a recuperação assistida e preserve os dados e o diário. **O segundo PC nunca precisa executar `init` para receber o mundo.**

## Alternar entre mundos

Cada mundo tem um nome para exibição e um ID permanente. Se o nome mudar, use o mesmo ID para selecionar o mundo e consultar a publicação atual. Confira também o grupo, pois grupos diferentes podem ter mundos com o mesmo nome. Por exemplo, configure `criativo_amigos_MPMG` em modo criativo e `hardcore_amigos_faculdade` com hardcore ativado. No MVP, ambos usam a versão 26.4.

1. Encerre a partida com `minehost stop` no host e aguarde a publicação. Se houver envio pendente, resolva-o antes da troca.
2. Execute `minehost world list` e confira o nome, o ID e a versão do mundo desejado.
3. Use `minehost world select ID`, substituindo `ID` pelo identificador listado. Confira a seleção nos dois PCs e abra a versão correta do jogo.

## Iniciar uma partida

No PC que vai hospedar, execute `minehost status`.

- Se aparecer `FREE` com revisão publicada e sem pendências locais, execute `minehost start`.
- Se aparecer `RUNNING`, já existe um servidor ativo. Use `minehost join` para obter o endereço.
- Se o estado estiver indisponível ou houver pendências, consulte a seção de falhas antes de continuar.

O comando `start` reserva o mundo, baixa e verifica a revisão publicada e inicia o servidor. Aguarde a confirmação de que está pronto e copie o endereço do Tailscale para os jogadores. Após troca de host, confira o endereço atual. Se a rede cair, aguarde a revalidação automática. Se o IP mudar e o servidor continuar no anterior, siga a orientação de encerramento seguro antes de reiniciar.

Nos dois PCs, inclusive no host, abra o Minecraft Java na versão escolhida. Vá a **Multijogador → Conexão direta** e informe o endereço exibido, incluindo a porta. Por exemplo, `100.80.12.34:25565`. Use o endereço real mostrado pelo Minehost.

## Usar o assistente de partida

Digite `!mh` no chat ou use `/trigger minehost` para abrir o menu sem publicar uma mensagem. Todos veem o que você escreve com `!mh`. Só você recebe o menu e as respostas. Use `!mh status` para conferir o último backup verificado e a próxima tentativa. O Minehost avisa o grupo sobre backups, falhas e encerramento.

Para pedir um backup ou se oferecer como próximo host, você precisa ser OWNER, ADMIN ou OPERATOR e vincular sua conta uma vez por grupo.

1. Digite `!mh vincular` e clique em **Vincular**. Mantenha o código privado.
2. No Minehost, selecione o grupo, execute `minehost link` e informe o código em até cinco minutos. Confira o perfil antes de confirmar.
3. Confira a conta na mensagem privada do jogo e confirme apenas se for a sua. Para trocar de perfil, use `minehost unlink` e repita o vínculo.

Use `!mh backup` ou `!mh troca` e confirme o pedido no menu. O host tem dois minutos para decidir pelo jogo, pela GUI ou pela CLI com `minehost requests list` e `minehost requests approve ID` ou `minehost requests deny ID`. A aprovação da troca inicia o encerramento e desconecta todos. Siga os passos abaixo a partir da verificação da publicação no PC A. O PC B ainda precisa iniciar a próxima sessão.

## Encerrar uma partida em outro PC

Como OWNER ou ADMIN, use **Partida** ou `minehost stop --remote`. Confira o grupo, o mundo e o host antes de confirmar. A contagem começa sem exigir aprovação no outro PC. O host ainda pode cancelá-la antes da gravação final. Para pedir uma troca pelo jogo, continue usando `!mh troca`, que depende do aceite do host.

Se o supervisor não responder, consulte o estado da partida. Aguarde a confirmação da publicação e da liberação antes de hospedar em outro PC.

## Acompanhar checkpoints

O Minehost verifica o disco a cada 30 segundos e o Drive a cada 5 minutos. Se você estiver hospedando e jogando com o perfil vinculado, receberá avisos preventivos privados no chat. Se os checkpoints forem suspensos, todos verão o aviso. Consulte `minehost doctor` para identificar o limite e o espaço necessário.

Ao encerrar a partida, o host publica uma revisão oficial para o próximo host baixar. Ela ocupa espaço além dos checkpoints. Se faltar cota para publicar, preserve os arquivos e a reserva, corrija o saldo e execute `minehost retry` no PC original.

A cada 15 minutos de partida, o host tenta salvar uma cópia de recuperação no Drive. Confira em `minehost status` o horário da última captura remota verificada. Uma conexão lenta ou falta de espaço pode aumentar o intervalo entre cópias válidas. O grupo mantém como referência de recuperação o último checkpoint remoto válido da sessão pertinente. Cópias antigas de outros hosts podem continuar ocupando espaço nas contas deles até a próxima limpeza.

Mesmo em Hardcore, o OWNER ou ADMIN pode recuperar a última partida a partir da cópia verificada aplicável. O Minehost pede uma confirmação adicional porque a restauração pode desfazer mortes. O grupo decide quando usar esse recurso.

Se o PC cair, prefira executar `minehost recover` no host original. Prefira o salvamento local quando identidade e integridade puderem ser verificadas. Se o host original estiver inacessível, a recuperação assistida usa o último checkpoint remoto verificado e exige confirmação da possível perda de progresso posterior. Um checkpoint não libera o servidor para outro host. Para uma troca planejada, aprove a troca pelo assistente ou use `minehost stop`.

## Trocar o host do PC A para o PC B

| Passo | Quem executa | Ação |
|---|---|---|
| 1 | Ambos | Combinem a troca e saiam da partida. Fechar o cliente do Minecraft mantém o servidor ativo. |
| 2 | PC A, host atual | Execute `minehost stop`. A contagem no chat começa por padrão em 60 segundos. O host pode escolher entre 15 segundos e 5 minutos e cancelar antes da gravação final. Aguarde o salvamento, o encerramento do servidor, o envio e a verificação da cópia. |
| 3 | PC A | Espere a confirmação de que é seguro desligar. Execute `minehost status` e informe ao amigo o identificador da revisão publicada. Agora o PC A pode ser desligado. |
| 4 | PC B, novo host | Execute `minehost status`. Confira se o estado é `FREE` e a revisão é a mesma informada pelo PC A. Se houver divergência, interrompa a troca e confira `minehost history`. |
| 5 | PC B | Confira a elegibilidade com `minehost doctor`, execute `minehost start` e aguarde a confirmação de que o servidor está pronto. |
| 6 | Quem for jogar | Execute `minehost join` e use o endereço do novo host em **Conexão direta**. |

Para devolver a hospedagem ao PC A, repita os passos invertendo os papéis. Se ninguém for continuar jogando, basta concluir os passos 1 a 3. Na próxima partida, qualquer um dos PCs pode iniciar o servidor.

## Acompanhar a rede e a partida

Em qualquer PC, execute `minehost n-supervisor start` para acompanhar a rede entre partidas. Consulte a conexão com `minehost n-supervisor status`, liste os participantes com `minehost n-supervisor peers` e acompanhe os eventos com `minehost n-supervisor logs -f`. Para parar o monitoramento, use `minehost n-supervisor stop`. Isso mantém o Tailscale e o servidor em execução.

No host, `minehost start` ativa o supervisor de Partida. Use `minehost s-supervisor status`, `minehost s-supervisor players`, `minehost s-supervisor metrics` e `minehost s-supervisor history` para consultar a sessão, os jogadores, os recursos e as revisões. Use `minehost s-supervisor logs -f` para acompanhar eventos como a verificação do mundo e a publicação. Encerre a hospedagem com `minehost stop`.

### Diagnóstico do processo local

Em **Início**, confira o resumo do funcionamento deste PC. Abra o diagnóstico gráfico ou use `minehost doctor` para consultar separadamente o supervisor, o JVM Worker e o Minecraft. Se a interface perder contato com o supervisor, o jogo pode continuar ativo. Confira quais informações estão desatualizadas e aguarde a sincronização antes de tentar iniciar outra partida.

O diagnóstico mostra separadamente o estado do Minecraft e o salvamento. Durante um checkpoint, `READY` com `FLUSHING` indica que o servidor continua pronto enquanto grava o mundo. Se o salvamento automático foi suspenso, aguarde `ENABLED` para confirmar a retomada. Em `RESUMING`, o Minehost ainda aguarda essa confirmação.

No diagnóstico do JVM Worker, confira também a condição de segurança. `DETACHED` indica que o Worker perdeu contato com o supervisor. Durante `REATTACHING`, ele valida a reconexão. Mesmo que volte a `ATTACHED`, confira se o salvamento foi confirmado. Se a segurança aparecer como `CRITICAL`, peça aos jogadores que pausem as atividades e siga a recuperação assistida no PC original.

Use `minehost supervisor status` para identificar o processo, `minehost supervisor health` para diagnosticar falhas e `minehost supervisor metrics` para consultar o consumo de recursos.

- Acompanhe o supervisor com `minehost supervisor logs --tail 50 -f` ou o Minecraft com `minehost logs -f`. Ctrl+C fecha apenas a visualização.
- Consulte avisos e erros recentes com `minehost supervisor logs --since 30m --level warn`. O histórico do supervisor fica no PC que hospedou a partida.
- Para reiniciar apenas o supervisor, use `minehost supervisor restart`. Se a reassociação for recusada, consulte o diagnóstico antes de tentar recuperar a sessão.

Na interface gráfica do MVP, abra **Rede** para ver quem está acessível e **Partida** para ver quem hospeda e qual revisão está publicada. Em cada painel, **Ver logs** abre a aba correspondente. Use **Todos** para correlacionar eventos e **Minecraft** para ler as mensagens do jogo. Você poderá pesquisar, filtrar por gravidade, pausar a rolagem e copiar erros.

## Se algo der errado

### Comandos de hospedagem na CLI de desenvolvimento

A CLI atual oferece os comandos abaixo quando o supervisor tem um controlador de partida integrado. O executável de desenvolvimento ainda pode responder `NOT_READY`, pois a composição com Worker, rede e Drive reais permanece pendente. Os exemplos simplificados das demais seções descrevem o fluxo planejado do produto.

```text
minehost start --base REVISAO --request-id PEDIDO --dir DIRETORIO --project PROJETO --group GRUPO --world MUNDO
minehost stop SESSAO --request-id PEDIDO --dir DIRETORIO --project PROJETO --group GRUPO --world MUNDO
minehost operation PEDIDO --request --dir DIRETORIO --project PROJETO --group GRUPO --world MUNDO
minehost operation OPERACAO --dir DIRETORIO --project PROJETO --group GRUPO --world MUNDO
```

Use a revisão publicada mostrada por `status` para iniciar. Use a sessão retornada pelo início para parar. Projeto, grupo e mundo são explícitos nesses comandos; a seleção local não os substitui. `--request-id` é opcional: quando omitido, a CLI gera e exibe o identificador antes do envio. Guarde esse ID. Após uma resposta incerta, consulte o pedido e reutilize o mesmo ID e parâmetros; um novo ID representa outro pedido.

A conclusão da operação de parada não confirma a publicação. Consulte também a operação indicada na linha **Publicação**. `operation` retorna código zero quando conseguiu consultar o registro, mesmo que ele esteja pendente ou bloqueado; confira o estado mostrado. Argumentos inválidos retornam código 2 e falhas de acesso ou comunicação retornam 1. Fechar a CLI não cancela uma ação já aceita pelo supervisor.

### Como interpretar uma operação pendente

A **etapa** mostra o trabalho em curso, como enviar um ZIP. O **estado** indica o que o Minehost está fazendo e se precisa da sua intervenção.

| Estado | Como agir |
|---|---|
| `PENDING` ou `RUNNING` | A operação está na fila ou em execução. Acompanhe o andamento sem repetir o pedido. |
| `WAITING_RETRY` | Aguarde a próxima tentativa automática no horário indicado. |
| `RECONCILING` | O Minehost verifica se a etapa já foi concluída. Aguarde antes de tentar novamente. |
| `BLOCKED` | Confira o motivo e corrija a causa. Se o mundo foi salvo e apenas a publicação ficou pendente, retome pela GUI ou com `minehost retry` no PC original. |
| `CANCELLING` ou `CANCELLED` | No primeiro caso, aguarde a confirmação. No segundo, o cancelamento terminou. Se cancelou a contagem, a partida continua reservada ao mesmo host. |
| `COMPLETED` | Confira qual operação terminou. Mesmo após o encerramento do Java, aguarde a publicação e a liberação antes de trocar de host. |
| `FAILED` | A operação terminou com falha. Consulte o diagnóstico. Se houver dúvida sobre o salvamento, preserve os arquivos e use `minehost recover` no PC original. |

### Conexão e recuperação do supervisor

Os prazos de inicialização, comandos, salvamento, captura e parada são configuráveis por PC. Se o prazo expirar, consulte o diagnóstico antes de tentar novamente. Aguarde a confirmação de que a partida está disponível antes de compartilhar o endereço.

Se a CLI ou GUI mostrar `UNKNOWN`, ela perdeu a confirmação do estado atual do supervisor. Confira o último estado conhecido e o horário da comunicação, quando disponíveis. O supervisor pode continuar ativo. Se aparecer `RECOVERING`, o supervisor está reconstruindo o estado local e verificando se pode reassumir a partida. Aguarde a sincronização antes de solicitar outra alteração. Se a resposta de um comando se perder, consulte a solicitação com `minehost operation PEDIDO --request` e o mesmo contexto antes de repeti-lo. Fechar a janela ou interromper o acompanhamento não cancela uma operação já aceita.

Se a comunicação com o Drive ou o Firebase falhar durante a publicação, o Minehost verifica o que já foi concluído antes de tentar novamente. São até três novas tentativas, com esperas de **5, 15 e 45 segundos**. Se o problema persistir, a conexão continuará sendo monitorada. No PC original, corrija a causa e retome a publicação pela GUI ou com `minehost retry`. Aguarde a confirmação da liberação do mundo antes de trocar de host.

Após uma queda confirmada, o JVM Worker pode reiniciar o supervisor mesmo com a GUI e a CLI fechadas. O limite de três tentativas em cinco minutos vale para todos os clientes e o Worker juntos. Enquanto o supervisor estiver indisponível, os checkpoints ficam suspensos. Se as tentativas falharem, consulte `minehost doctor` no PC original. Uma parada intencional será respeitada.

Se apenas o supervisor cair, o auxiliar local mantém o servidor e os jogadores conectados. Ao reabrir o Minehost, consulte `minehost status` e confirme que o supervisor recuperou o controle da mesma partida.

Se o auxiliar falhar ou o controle continuar indisponível, avise os jogadores para pausarem as atividades. O salvamento automático pode estar suspenso. Consulte `minehost doctor` no PC original e siga a recuperação assistida. Não force o encerramento do Java, não libere a reserva nem inicie outra partida. Se não for possível continuar, use a parada controlada como último recurso quando o Minehost confirmar o controle da sessão. Aguarde a confirmação do salvamento e da publicação antes de trocar de host.

Após uma queda, preserve a pasta de dados local, inclusive `minehost.db` e arquivos auxiliares. O SQLite guarda o diário e os eventos. Os arquivos do mundo ficam separados. Se houver erro de disco ou corrupção, interrompa as tentativas de hospedagem nessa máquina. Não apague o banco para remover uma pendência.

A referência remota passa a indicar somente a última publicação. Se a resposta da sua publicação se perder, o Minehost pode reconhecê-la enquanto ela continuar atual. Se outro host já tiver avançado o mundo, o progresso antigo será isolado, sem substituir a partida atual e sem afirmar que foi publicado. Os arquivos anteriores não são removidos por essa mudança. O ciclo remoto foi preparado para ensaio local; a integração completa com o supervisor e os testes em duas máquinas continuam necessários. Uma pendência de primeira criação (`PUBLISH_FIRST`) ainda não possui o mesmo encerramento assistido: preserve seus dados e não apague o diário para desbloqueá-la.

Se uma publicação aparecer isolada com `DIVERGENT`, use `minehost acknowledge-isolation ID --dir DIRETÓRIO --project PROJETO --group GRUPO --world MUNDO` para consultar o contexto. Digitar `reconhecer` encerra somente aquela pendência local; Enter cancela. Isso não confirma a publicação nem modifica a partida atual. Os arquivos isolados são preservados. O comando exige a mesma conta e instalação, acesso ativo ao grupo e parada segura registrada. Se a resposta se perder, repita o mesmo comando e ID. Uma nova hospedagem ainda depende da disponibilidade do grupo e das demais verificações. O comando requer um supervisor com controlador de partida integrado; o executável de desenvolvimento ainda pode responder `NOT_READY`.

| Situação | Como prosseguir |
|---|---|
| Encerramento programado (`COUNTDOWN`) | Acompanhe o tempo restante pela GUI, CLI ou pelos avisos no jogo. Só o host pode cancelar até começar a gravação final. Se a contagem zerar, aguarde a confirmação da publicação e da liberação antes de hospedar. |
| Preparando, encerrando ou enviando (`PREPARING`, `STOPPING`, `UPLOADING`) | Aguarde e consulte `minehost status` novamente. O mundo ainda está reservado. |
| Publicação pendente (`PUBLISH_PENDING`) | O mundo foi salvo e continua reservado. Nos demais PCs, aguarde o host. No PC original, corrija a conexão, o espaço, a cota ou a autorização conforme o diagnóstico. Execute `minehost retry` para retomar a mesma publicação sem reiniciar o Java nem repetir o encerramento. Aguarde a confirmação da liberação do mundo antes da troca. |
| O ZIP aparece no Drive, mas a publicação está pendente | Sem acesso ao Firebase, a pendência pode aparecer apenas no PC original. Após reconectar, se ainda estiver pendente, use `minehost retry`. O Minehost confere se a revisão já foi publicada antes de repetir o envio. Se outra sessão tiver substituído a revisão de origem, preserve os dados isolados e siga a recuperação assistida. |
| Falha ao baixar ou validar o mundo | Execute `minehost doctor`. Preserve os dados locais e corrija a falha antes de tentar iniciar novamente. Não execute `init`. |
| Não foi possível consultar o Firebase | Verifique a conexão e a autenticação. Aguarde até conseguir confirmar o estado remoto. Não inicie uma cópia local manualmente. |
| Modo degradado com salvamento ativo confirmado | A partida pode continuar enquanto o supervisor se reconecta. Confira os avisos sobre checkpoints suspensos. O modo degradado é local e a reserva permanece ativa. |
| O PC do host caiu ou aparece `RECOVERY` | No PC original, execute `minehost recover` e siga a validação guiada. O servidor não reinicia automaticamente após uma queda. |
| O PC original ficou inacessível | Somente OWNER ou ADMIN pode invalidar a sessão. Registre como confirmou a parada do servidor antigo, confira a cópia disponível e confirme o risco de perda. O progresso após a última publicação pode ser perdido. Se houver dúvida, mantenha a sessão bloqueada. |

### Conferir o progresso na primeira troca

Antes de usar o mundo principal, faça uma partida com um mundo descartável. No PC A, construa uma casa, coloque um item em um baú e deixe outro no inventário de cada jogador. Troque para o PC B e confira a casa, o baú e os inventários. Altere o conteúdo do baú, devolva a hospedagem ao PC A e confirme que a alteração voltou com o mundo.
