# Minehost — Riscos de segurança e recuperação

Registro de decisões de projeto, atualizado em 22/12/2026. Os cenários abaixo orientam a discussão e os testes. Nenhuma vulnerabilidade foi confirmada em uma implementação. P0 indica impacto potencial crítico para o MVP e P1 indica robustez operacional. A coluna de situação registra as decisões de escopo, independentemente da prioridade inicial.

## Como usar este documento

- Para decidir a arquitetura, comece pelo [registro](#registro-incremental). Cada ID leva à análise e aos testes daquele risco.
- Para investigar uma falha durante a partida, consulte o [roteiro de resposta](#resposta-a-incidentes).
- Para acompanhar uma decisão, use as referências D da [lista de decisões](decisoes-pendentes.md). RF, RNF e CA remetem aos requisitos funcionais, requisitos não funcionais e critérios de aceitação da [especificação](especificacao-minecraft-host-compartilhado.md).

**Estado da validação:** todos os ensaios estão pendentes. As propostas e os exemplos de diagnóstico são materiais para discussão. Só os requisitos já incorporados à especificação contam como compromissos do MVP.

## O que proteger e em quem confiar

| Recurso | Autoridade e limite de confiança | Consequência prática |
|---|---|---|
| Reserva de hospedagem | O Firebase registra grupo, mundo, titular, sessão e geração. O SQLite registra o que a instalação tentou fazer. | Um diário local ou um host ausente da rede não autoriza assumir o mundo. Conferir a reserva antes de escrever. |
| Progresso da partida | Durante a sessão, os dados mais recentes podem existir apenas no PC do host. O Drive guarda arquivos e o Firebase identifica a revisão publicada. | Distinguir progresso local, checkpoint verificado e revisão oficial. Um upload isolado não conclui a troca de host. |
| Identidade | Firebase controla papéis, Tailscale controla conectividade e Minecraft autentica jogadores. | Uma autorização em uma camada não comprova as demais. Conferir também o compartilhamento no Drive. |
| PC do host | Os operadores são pessoas de confiança. O Java usa as permissões da conta local. | O Minehost não impede cópias externas feitas por um editor do Drive nem isola arquivos pessoais de processos da mesma conta. |
| Canal administrativo | A CLI e a GUI solicitam operações locais ao supervisor. O jogador remoto só precisa da porta do jogo. | A autorização para jogar nunca deve conceder controle do processo, acesso ao diário ou leitura de credenciais. |

**Regra de recuperação.** Se houver dúvida sobre quem detém a reserva, se o Java ainda está gravando ou se a publicação foi confirmada, preservar os dados e impedir outra hospedagem. Não apagar o diário, substituir o mundo ou liberar a reserva por tempo decorrido.

## Registro incremental

| ID | Cenário e impacto | Situação e vínculo | Evidência esperada |
|---|---|---|---|
| [SEC01](#sec01) | Endereço ausente ou incorreto expõe o jogo na LAN. | P0 · D07.1 aprovada, ensaio pendente | Na inicialização sem endereço privado, recusar exposição ampla. Conferir IPv4 e IPv6, porta real e bloqueio pela LAN nos dois sistemas (CA10). |
| [SEC02](#sec02) | Membro de outro grupo alcança o jogo do grupo ativo. | P0 · Isolamento e permissões definidos | Testar grupos distintos no mesmo PC. Verificar separadamente alcance TCP e admissão pela whitelist. Avaliar portas distintas e políticas Tailscale sem regras amplas conflitantes. |
| [SEC03](#sec03) | Um dispositivo autorizado perdido ou comprometido conserva acesso. | P1 · Fora do MVP por decisão de escopo | Após o MVP, avaliar inventário, revisão de dispositivos, alertas e revogação coordenada. Manter os controles normais de associação e saída de membros (D18 e D19). |
| [SEC04](#sec04) | O Java executado com a conta do host pode alcançar arquivos pessoais. | Isolamento adicional descartado. Risco residual comunicado no MVP (D06, D22, RF38). | Conferir aviso e recomendações nos dois sistemas (CA39). Manter as verificações de origem e integridade já previstas. |
| [SEC05](#sec05) | Acesso indevido ao console administrativo ou perda de controle do Java após falha. | P0 · D24 e D05 aprovadas | Validar reinício, queda inesperada, salvamento e ausência de exposição administrativa (CA16, CA25 e CA40–CA42). Ver análise abaixo. |
| [SEC06](#sec06) | Outro usuário ou dispositivo envia comandos ao supervisor. | P0 · D02, D08 e D25 | Verificar autenticação local, rejeição de conexões externas e de chamadas sem credencial. Não aceitar execução arbitrária de comandos. |
| [SEC07](#sec07) | Uma queda do Tailscale é confundida com fim de sessão. | P1 · D12 aprovada, comportamento de reconexão na D07 | Simular desconexão e retorno com endereço alterado. Preservar reserva e progresso, informar degradação e impedir segunda hospedagem (CA19). |
| [SEC08](#sec08) | Exaustão de memória, disco ou CPU interrompe a partida ou publicação. | P1 · D09, D20 e D26 | Medir o processo inteiro, além do heap. Testar espaço insuficiente e sobreposição de checkpoints (CA24, CA32 e CA35). |
| [SEC09](#sec09) | Restaurar um backup reativa membros ou privilégios antigos. | P0 · D18 e D19 | Restaurar uma revisão anterior à saída de um membro. Aplicar a whitelist atual e validar OP, endereço e porta antes de aceitar conexões. |
| [SEC10](#sec10) | Tokens locais vazam em logs, argumentos, ambiente do Java ou backups. | P0 · D08 aprovada, ensaios pendentes | Usar credenciais fictícias e verificar arquivos exportados, logs, configuração de lançamento e permissões locais (RNF01 e RNF05). |
| [SEC11](#sec11) | Revogação no Firebase deixa acesso externo ativo. | P0 · Remoção assistida e emergência definidas | Conferir Drive, rede e Minecraft separadamente. Mostrar pendências até confirmação e preservar a reserva se o removido for host (RF27 e CA26). |
| [SEC12](#sec12) | Uma cópia adulterada fornece código ou caminhos indevidos. | P0 · D22 aprovada | Rejeitar caminhos inseguros, ignorar scripts e usar somente artefatos oficiais verificados pelo Minehost (CA11, CA34 e CA37). |

<a id="sec01"></a>

## SEC01 — Exposição na rede doméstica

**Cenário.** O Tailscale está desconectado no início da partida ou o endereço gravado pelo host anterior ainda existe na configuração restaurada. Uma configuração genérica pode tornar o jogo acessível por uma interface inesperada.

**D07.1 aprovada, ensaio pendente.** Obter o endereço do dispositivo atual, conferir a porta e gerar a configuração local antes de iniciar o Java. Na vinculação direta, rejeitar endereço ausente, genérico ou pertencente a outro dispositivo. Conferir o endereço efetivo de escuta do processo antes de anunciar a partida. Se a exposição for indevida, interromper a disponibilização, iniciar parada segura e aplicar RF09 se já houver possibilidade de gravação.

**Ensaio.** No Fedora e no Windows, testar o host com rede privada disponível, indisponível e com porta ocupada. Comparar a entrada de um amigo autorizado pelo Tailscale com a tentativa de um segundo PC pela LAN. Registrar endereço e família de IP de cada escuta. Um teste positivo pelo Tailscale sozinho não satisfaz CA10.

<a id="sec02"></a>

## SEC02 — Acesso entre grupos

**Cenário.** Augusto participa dos grupos MPMG e Faculdade. Carlos só participa do MPMG. Ao trocar para Faculdade, o host pode permanecer por engano na rede do MPMG. Uma regra de rede abrangente pode continuar permitindo que Carlos alcance o endereço do jogo.

**Duas verificações independentes.** O Network Supervisor deve diagnosticar a conectividade permitida pela rede. O servidor deve aplicar a whitelist do grupo ativo com autenticação online. Se a porta estiver acessível a Carlos e o Minecraft recusar sua entrada, registrar a proteção da whitelist e a falha de isolamento de rede separadamente.

**D07.2 aprovada.** Exigir uma tailnet por grupo e validar a rede ativa mesmo quando os dois grupos usam a mesma porta (CA74). Revisar também as políticas em cada rede. Os [Grants do Tailscale](https://tailscale.com/docs/reference/syntax/grants) são cumulativos. Uma autorização ampla pode continuar concedendo acesso.

**Ensaio.** Alternar os grupos nos dois sentidos com um participante comum e um exclusivo de cada grupo. Repetir após revogação. Conferir alcance da porta, admissão no jogo, ausência de permissões OP herdadas e acesso ao histórico do grupo correto. Ver CA26 e a [matriz de permissões](matriz-permissoes.md).

<a id="sec03"></a>

## SEC03 — Dispositivo perdido ou comprometido

**Escopo pós-MVP.** Avaliar inventário de dispositivos, detecção de acessos incomuns e revogação coordenada. A saída normal de membros continua no escopo da D19.

**Risco residual.** Perder um notebook com uma sessão autenticada pode expor dados já baixados. Revogar o UID do Minehost não apaga esses dados nem comprova que o Java parou.

**Orientação manual.** A partir de um dispositivo confiável, revisar e revogar acessos nos provedores afetados. Conferir a conta Google, os compartilhamentos diretos, o dispositivo no Tailscale, as permissões Firebase e a whitelist. Se era o host, preservar a reserva até cumprir o protocolo de recuperação. Anotar os serviços ainda sem confirmação.

**Validação futura.** Com contas de teste, remover um dispositivo e verificar cada serviço sem usar o PC removido como única fonte de evidência.

<a id="sec04"></a>

## SEC04 — Aviso ao operador

Não exigir conta dedicada, sandbox ou container para executar o servidor. A execução local mantém o alcance das permissões da conta usada. A confiança nos operadores não elimina esse risco.

Texto sugerido para a primeira configuração de hospedagem na CLI e na GUI, também disponível no diagnóstico:

> O servidor Minecraft roda com as permissões da sua conta e pode acessar arquivos pessoais. Use uma conta comum, sem privilégios de administrador ou root. Mantenha o Java gerenciado e o servidor atualizados. Mantenha credenciais fora da pasta do mundo.

Exibir como orientação, sem exigir aceite adicional. O Minehost deve manter a validação de JARs, excluir binários e segredos dos backups e evitar repassar credenciais ao processo Java. Essas medidas reduzem a exposição, sem isolar processos executados pela mesma conta.

**Ensaio CA39.** Em perfis novos, abrir a configuração de hospedagem pela CLI e pela GUI. Confirmar que o aviso pode ser consultado depois e não pede privilégios elevados. Registrar separadamente a verificação dos artefatos em CA34 e CA37. A exibição do aviso não comprova integridade dos binários.

<a id="sec05"></a>

## SEC05 — Como recuperar o controle do servidor?

A D05 define como confirmar que o servidor salvou. A D24 define como o supervisor envia comandos e recupera esse canal. A porta do jogo e o console administrativo têm finalidades distintas. RNF04 proíbe publicar o console na LAN ou no Tailscale.

| Opção considerada | Vantagem | Limite que precisa ser testado |
|---|---|---|
| Entrada padrão do Java ligada diretamente ao supervisor | Sem porta administrativa e com poucas peças | Um processo novo não recupera automaticamente o canal anterior pelo PID. Reinício planejado e queda inesperada exigem soluções diferentes. |
| **B — Processo auxiliar local do mesmo executável Go (aprovada)** | Mantém o console e os logs enquanto o supervisor reinicia. Permite manter RCON desligado. | Exige um processo adicional, comunicação local restrita e tratamento da perda do próprio auxiliar. |
| RCON restrito ao host | Permite abrir uma nova conexão de controle após o reinício | Só considerar se for possível demonstrar isolamento real em cada versão e sistema, inclusive com o jogo disponível no Tailscale. Conectar a localhost não prova que o servidor escuta apenas localmente. Exige proteção da credencial. |
| Supervisor de Partida em processo próprio | Uma queda do supervisor de Rede não fecha os canais do Java. | Altera D12. A perda do próprio supervisor de Partida ainda pode interromper o console. |

### O que precisa sobreviver a cada falha

| Evento | Resultado esperado | Sinal que impede continuar normalmente |
|---|---|---|
| Fechar CLI ou GUI | Java e supervisores continuam gerenciando a partida. | A captura dos logs ou o controle para junto com a janela. |
| Reinício planejado do supervisor | CA16 preserva o processo Java, a sessão e os jogadores. Confirmar o novo canal antes de aceitar comandos. | Só foi possível localizar o PID. Recusar a troca de controle se não puder ser garantida. |
| Queda inesperada durante checkpoint | Se o Java continuar ativo, confirmar que o salvamento automático voltou. Descartar a captura incerta. | Ausência de confirmação de retomada. Sinalizar recuperação, manter a reserva e considerar CA25 reprovado. |
| Perda do auxiliar | Verificar se o Java ainda existe e se é controlável antes de qualquer retomada. | Processo de identidade incerta ou canal perdido. Não enviar comandos a outro processo. |
| Reinicialização do PC | Conferir diário, arquivos e Firebase antes de recuperar. | Sessão anterior ainda reservada. Nunca iniciar outra partida automaticamente. |

### Ponto crítico dos checkpoints

Se uma estratégia exigir suspender o salvamento automático, a falha mais grave ocorre entre a suspensão e a confirmação da retomada. A aplicação pode continuar exibindo jogadores online mesmo sem gravação normal do progresso.

**Proteção do auxiliar no MVP.** Registrar a intenção antes de suspender o salvamento. Armar um temporizador independente do supervisor e limitar a suspensão à captura local. Quando a captura terminar, falhar ou exceder o prazo, solicitar e confirmar a retomada. Se a proteção for acionada antes do fim da cópia, invalidar a captura. Só compactar e enviar uma cópia isolada e consistente. O auxiliar também pode falhar, portanto o ensaio deve incluir a perda dele.

**D05 aprovada, validação pendente.** Começar pela 26.4. Conferir respostas do console da operação atual, logs de gravação e integridade da cópia. Testar também a confirmação de retomada do salvamento e a rejeição de mensagens de chat. Uma mensagem antiga nos logs ou o envio bem-sucedido de um comando não confirma seu efeito na sessão atual.

### Ensaios pendentes da D24 aprovada

1. Reiniciar o supervisor durante uma partida. Confirmar que o mesmo Java continua ativo, os jogadores permanecem e o novo supervisor consegue solicitar e confirmar um salvamento. Ler logs ou encontrar o PID não basta.
2. Simular queda do supervisor durante a captura. Confirmar que o salvamento automático volta a funcionar se a JVM continua ativa. Se não houver confirmação, registrar falha do ensaio e orientar recuperação. Não publicar captura duvidosa.
3. Testar tentativa de controle por outro usuário local, pela LAN e pelo Tailscale. Verificar que nenhum segredo aparece nos logs ou backups.
4. Simular perda do canal e reutilização do PID. Bloquear comandos sobre processo incerto, preservar a reserva e orientar recuperação. Não iniciar uma segunda JVM nem liberar o mundo por timeout.
5. Simular perda do auxiliar com Java ativo (CA40). Verificar a recuperação assistida e a preservação do diário, dos arquivos e da reserva. Se o salvamento estava suspenso, sinalizar o risco de perda de progresso até confirmar a retomada.

**Decisão aprovada (D24).** O MVP adota tolerância intermediária com RCON desligado. O auxiliar mantém os canais do Java e aceita somente operações previstas do supervisor autenticado. A regra de negócio, a reserva e a publicação continuam sob responsabilidade do supervisor de Partida. A queda isolada do supervisor deve preservar a partida e permitir reassociação autenticada à mesma sessão.

Se a continuidade ficar inviável, a parada controlada é o último recurso e exige controle autorizado da sessão correta e confirmação do salvamento e da parada. Sem canal confiável, manter a reserva e orientar o operador, sem encerrar o Java à força. Avaliar após o MVP a recuperação automática mesmo com perda do auxiliar ou de todos os processos de gerenciamento.

Referências para a prova de conceito — [entrada padrão em Go](https://pkg.go.dev/os/exec#Cmd.StdinPipe) e [controle de acesso a named pipes no Windows](https://learn.microsoft.com/en-us/windows/win32/ipc/named-pipe-security-and-access-rights).

<a id="sec06"></a>

## SEC06 — Controle indevido do supervisor

**Cenário.** Outra conta no PC consegue solicitar uma parada ou ler logs administrativos. Também pode haver uma configuração antiga de comunicação local associada a outra sessão.

**Proteção prevista.** O canal atende apenas clientes locais autenticados. Validar a ação e o vínculo com a sessão atual, mesmo quando a origem é local. Separar consultas de comandos que mudam o mundo. Não oferecer um terminal genérico por meio da API. Uma solicitação inválida não deve alterar o diário, a reserva ou o processo Java.

**D25 aprovada, ensaios pendentes.** A CLI e a GUI usam o Minehost Client, que se comunica com o supervisor por gRPC com Protocol Buffers (D25.2). O supervisor deve autenticar e autorizar as solicitações mesmo quando chegam pelo cliente compartilhado. A D25.1 define Unix domain socket no Fedora e named pipe local no Windows (CA44). Verificar as permissões por usuário e a rejeição de clientes remotos. A D25.3 combina permissões nativas e token temporário por execução do supervisor (RF47). O Worker exige um token independente por sessão e aceita comandos apenas da instância do supervisor com controle vigente (D25.5). Testar troca de autoridade e isolamento das credenciais (CA51 e CA52).

**Risco residual.** Um programa executado pela mesma conta pode obter o token se tiver acesso aos segredos locais. O MVP pressupõe uma conta confiável. A proteção contra comprometimento da própria conta fica para depois do MVP (SEC03).

**Reconexão (D25.4 e D25.5).** Clientes e Worker compartilham o limite de reinícios e a exclusão mútua. Sem interfaces abertas, testar também a queda durante captura e o esgotamento das tentativas (CA53). Uma falha de autenticação ou de comunicação isolada não justifica iniciar outro supervisor. Após reinício, exigir credencial atual e nova verificação de permissões antes de consultar uma operação anterior ou retomar eventos. Testar perda de resposta, troca de instância e reinícios concorrentes (CA47–CA50).

**Ensaio pendente (CA46).** Com credenciais fictícias, testar cliente autorizado, credencial ausente, credencial antiga após reinício e conta local diferente. Verificar rejeição pela LAN e pelo Tailscale. Confirmar que o supervisor continua funcional e que o motivo registrado não inclui a credencial.

<a id="sec07"></a>

## SEC07 — Perda de conectividade

**Cenário.** Carlos deixa de ver o servidor de Augusto. A tela precisa distinguir falha da rede privada, indisponibilidade do Firebase e falha de publicação. Cada serviço pode voltar em um momento diferente.

| Falha isolada | O que ainda pode funcionar | Como reagir |
|---|---|---|
| Tailscale | Java, acesso ao Firebase e checkpoints remotos | Marcar conectividade degradada. Revalidar a rede, o endereço e a escuta antes de anunciar reconexão (RF72). Não trocar para a LAN. |
| Firebase | Servidor ativo e salvamento local | Mostrar estado remoto desconhecido e alertas progressivos desde a última publicação verificada. Impedir nova hospedagem e reconciliar a sessão antes de publicar. Aplicar RF67 e CA71. |
| Drive | Partida e diário local | Informar a hora do último checkpoint verificado. Em parada, preservar a publicação pendente para nova tentativa. |
| Resposta perdida após publicação | O Firebase pode já ter confirmado a revisão | Consultar o histórico pelo ID da sessão antes de reenviar ou tentar liberar a reserva. |

**Ensaio.** Simular as falhas separadamente e restaurar a conexão. Conferir que apenas uma revisão é publicada, que o segundo host permanece bloqueado enquanto necessário e que o endereço antigo não aparece como confirmado. Ver CA04, CA05, CA19 e CA20.

<a id="sec08"></a>

## SEC08 — Memória, CPU, disco e cota

**Cenário.** A geração de terreno coincide com um checkpoint. O host ainda tem espaço para o mundo ativo, mas não para a cópia temporária e a publicação final. Em outro caso, o disco tem espaço e a conta do Drive atingiu a contribuição máxima.

**Sinais a separar.** Medir memória do processo Java e do Minehost, tempo dos ticks, espaço local, tamanho das capturas, saldo efetivo do Drive e horário do último checkpoint verificado. A memória total do processo Java pode ultrapassar o limite do heap.

**Resposta.** Não enfileirar capturas sobrepostas. Preservar espaço para a publicação final e avisar quando um checkpoint atrasar. Se a gravação local falhar, conservar os arquivos e o diário e tratar o salvamento como incerto. Se só o upload falhar após parada confirmada, manter a publicação pendente. Nunca apagar a única cópia válida para abrir espaço.

**Ensaio.** Usar dados descartáveis e limites simulados. Comparar tempos dos ticks com e sem captura e distinguir tempo de captura, compactação e envio. Confirmar os comportamentos de CA22, CA24, CA31, CA32 e CA35. Validar a margem, os limites e a privacidade dos avisos da D09 (CA77–CA80). Testar também a retenção independente de checkpoints e revisões por mundo, inclusive com publicação interrompida e limpeza pendente (D26, CA81–CA82). Ver [política de capacidade](armazenamento-e-elegibilidade.md).

<a id="sec09"></a>

## SEC09 — Restauração de permissões antigas

**Cenário.** Lucas saiu do grupo após a revisão 10. Ao restaurar essa revisão, o progresso do mundo deve voltar, mas Lucas continua sem acesso.

| Conteúdo | Fonte para a restauração |
|---|---|
| Terreno, entidades, inventários e progresso | Revisão ou checkpoint selecionado, validado e compatível com o mundo |
| Membros e whitelist | Grupo atual e identidades Minecraft verificadas |
| Privilégios OP | Política administrativa atual, independente do papel de ADMIN |
| Endereço, porta, memória e caminhos | Configuração da máquina e rede atuais |
| Java e JAR | Perfil compatível e artefatos verificados no PC de destino |
| Tokens e configuração administrativa local | Armazenamento local protegido, fora do arquivo do mundo |

**Resposta e ensaio.** Antes de admitir conexões, recusar uma restauração cruzada ou sem confirmação das permissões atuais. Restaurar uma cópia antiga com membro removido, porta diferente e configurações administrativas obsoletas. Confirmar o progresso dos jogadores autorizados, a ausência de privilégios antigos e a publicação como nova revisão. Preservar o histórico anterior (CA08, CA23 e CA26).

<a id="sec10"></a>

## SEC10 — Credenciais e dados sensíveis

**Cenário.** Um erro de autenticação imprime uma URL autenticada. O jogador copia o diagnóstico da GUI para pedir ajuda ou inclui a configuração do rclone em um backup.

**Proteção.** Manter tokens, credenciais locais, chaves do canal administrativo e eventuais senhas RCON fora de argumentos, perfis e arquivos exportados. Limitar o ambiente herdado pelo Java. Aplicar a remoção de segredos antes de gravar logs, inclusive em erros originados por dependências. A D08 separa segredos persistentes no cofre, OAuth na configuração criptografada do rclone e tokens IPC em arquivos temporários restritos. Um processo com acesso à mesma conta ainda pode alcançar esses segredos (SEC03).

**Cofre indisponível.** Manter o diário e as pendências. Orientar o usuário a recuperar o acesso sem exportar credenciais ou desativar a proteção. Testar bloqueio, renovação e limpeza de tokens nos dois sistemas (CA54–CA56).

**Se houver exposição.** Interromper o compartilhamento do diagnóstico, revogar ou renovar a credencial afetada no provedor e conferir as cópias já distribuídas. Guardar apenas evidências sem segredos. Retomar operações pendentes sem apagar o diário.

**Ensaio.** Usar valores fictícios exclusivos para cada integração. Provocar falhas de autenticação e conferir saída da CLI, mensagens copiadas da GUI, arquivos rotacionados, histórico de eventos e ZIPs. O teste falha se algum marcador secreto aparecer nesses destinos. Ver RNF01, RNF05 e CA17.

<a id="sec11"></a>

## SEC11 — Revogação incompleta

**Cenário.** Um operador deixa de ser membro do Minehost e mantém o cadastro de jogador. Ele deve continuar jogando, mas perde a autorização de hospedar e acessar backups. Uma mudança no Firebase não comprova a remoção de compartilhamentos do Drive.

1. Identificar o grupo, a sessão ativa e quais acessos revogar. Distinguir o UID Firebase do membro e o UUID Minecraft do jogador. Invalidar o vínculo e pedidos pendentes quando um dos cadastros for removido.
2. Validar o papel efetivo no Firebase e registrar o resultado de cada integração separadamente.
3. Conferir pasta e compartilhamentos diretos no Drive, políticas de rede, whitelist e OP conforme o acesso desejado.
4. Mostrar cada verificação como confirmada, pendente ou indisponível. Uma integração inacessível impede declarar revogação completa.
5. Se o membro for o host atual, preservar a reserva. No fluxo normal, recusar a remoção até confirmar a publicação e a liberação da reserva (CA72). Uma revogação externa pode interromper o envio antes disso. Preservar a cópia local e exigir revalidação antes de retomar. OWNER ou ADMIN pode invalidar a sessão conforme D19.1. Em emergência, só o OWNER pode revogar a associação antes da publicação. Verificar o bloqueio da sessão antiga e a auditoria, inclusive após readmissão (RF68.3 e CA72.3).

**Ensaio.** Testar remoção apenas do membro, remoção apenas do jogador e revogação completa como operações distintas, inclusive com o Drive indisponível. Confirmar que outro grupo do mesmo usuário não foi alterado. Conferir propriedade e disponibilidade dos backups antes da saída planejada. Cópias já baixadas podem permanecer em outros computadores. Ver CA26, CA28, CA29, CA64, CA72.1 e CA72.2.

<a id="sec12"></a>

## SEC12 — Extração de cópias e execução de artefatos

**Cenário.** Uma cópia adulterada mistura o mundo com executáveis, scripts, links ou dados incompatíveis com o destino. Um arquivo aceito no Fedora também pode gerar colisão de nomes no Windows.

**Fluxo de validação.** Conferir origem, grupo, mundo, perfil, tamanho e hash esperado. Inspecionar as entradas do arquivo e limitar o tamanho expandido antes e durante a extração. Rejeitar caminhos fora do destino, links e colisões de nomes. Trabalhar em diretório temporário separado. Conferir a estrutura do mundo e a presença de `level.dat` antes de substituir o diretório ativo. Nunca executar scripts ou binários trazidos pela cópia.

**Limite da verificação.** Um hash coincidente comprova que os bytes correspondem à referência usada. Não garante que um mundo esteja jogável, que a referência seja confiável ou que a captura represente um salvamento completo. Manter a cópia anterior até validar a substituição. A política para conteúdo personalizado de datapacks merece validação específica.

**Ensaio.** Usar arquivos de teste com download truncado, conteúdo alterado, nomes incompatíveis e artefatos extras. Simular interrupção na troca de diretório. Confirmar que nenhuma escrita ocorre fora do destino e que o mundo anterior pode ser recuperado (CA03, CA11, CA14, CA34 e CA37).

## Resposta a incidentes

| Sintoma observado | Primeira ação no host | Condição para prosseguir |
|---|---|---|
| O amigo perdeu a conexão | Consultar `minehost status` e `minehost n-supervisor status`. | Confirmar estado remoto e endereço atual. Se a partida continua ativa, reconectar ao mesmo host. |
| O Java aparece ativo, mas não responde ao supervisor | Preservar a sessão e consultar `minehost supervisor health` e os logs de Partida. | Só reassumir controle após validar identidade, canal e reserva. Usar `minehost recover` quando o estado for incerto. |
| Parada confirmada com envio pendente | Corrigir a causa no PC original e usar `minehost retry`. | Confirmar revisão publicada e liberação no Firebase antes da troca. |
| Queda de energia ou suspeita de corrupção | Preservar mundo, diário e arquivos auxiliares. Preferir recuperação no PC original se o armazenamento estiver saudável. | Validar a cópia escolhida. Se o host foi perdido, seguir a recuperação excepcional da seção 5 da especificação. |
| Acesso de um membro removido continua ativo | Conferir o serviço que ainda aceita o acesso e registrar a pendência. | Confirmar os acessos efetivos em cada sistema. Não apagar o histórico nem liberar uma sessão ativa. |

Os comandos são os previstos para a aplicação. O [guia do operador](guia-minehost.md) detalha o fluxo normal e a [especificação](especificacao-minecraft-host-compartilhado.md) rege as condições de recuperação.

## Evidência para revisão

Executar os ensaios com mundo descartável, identidades de teste e cópias separadas. Usar o emulador para as regras Firebase e dois PCs para validar alcance de rede e troca real de host. Registrar cada resultado por plataforma. Uma simulação de rede não comprova que o firewall real está correto.

| Campo | Registrar em cada ensaio |
|---|---|
| Referências | SEC, decisão, requisito e critério de aceitação relacionados |
| Ambiente | Data, versão do Minehost, sistema, Minecraft, Java e modo de rede |
| Preparação | Papel, estado da reserva, revisão inicial e última cópia verificada |
| Observação | Falha simulada, resultado esperado, resultado observado e estado final |
| Evidência | Logs sanitizados, medições e identificadores de teste, sem tokens ou dados pessoais |
| Resultado | Pendente, aprovado, reprovado ou bloqueado, com motivo e próxima ação |

## Como atualizar

Para cada decisão, registrar o escopo e o risco residual aqui, atualizar [decisões pendentes](decisoes-pendentes.md) e refletir os requisitos aprovados na [especificação](especificacao-minecraft-host-compartilhado.md). Atualizar o [guia](guia-minehost.md) quando mudar a experiência do usuário. Distinguir decisão aprovada de controle verificado em teste.
