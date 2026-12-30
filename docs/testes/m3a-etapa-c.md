# M3A — Etapa C no emulador

> **Decisão posterior aprovada.** O [ADR 013](../adr/013-recuperacao-ultima-partida.md) substitui a restauração seletiva e a retenção de versões antigas pelo objetivo de recuperar apenas a última partida. Os trechos anteriores afetados permanecem como histórico documental. O contrato remoto de hospedagem da C4 está no [ADR 004](../adr/004-coordenacao-firebase.md#c4-publicacao). Integração do ciclo no supervisor, recuperação administrativa e ensaios reais continuam pendentes.

[Entrega](../plano-implementacao/m3/M3A-supervisor.md) · [Contrato local](m3a-supervisor.md) · [Regras M2A](../../firebase/m2a/database.rules.json) · [Especificação](../especificacao-minecraft-host-compartilhado.md) · [Matriz L05](../entregas-mvp.md)

A C4 aplica o ADR 013 e revisa a condição de concorrência do ADR 004 para as hospedagens seguintes à criação inicial. A etapa usa exclusivamente Auth e Realtime Database locais de `demo-minehost`, identidades fictícias, SQLite temporário, objetos descartáveis e Worker simulado. A recusa no banco bloqueado verifica o tratamento do erro. Uma lista local vazia não exercita a leitura de um grupo autorizado.

## Operações e fronteiras

Os caminhos abaixo são relativos a `groups/{groupId}`, salvo os iniciados por barra. O supervisor obtém projeto e UID da sessão. A seleção pertence ao SQLite por projeto e UID. O Firebase decide a autorização remota. A tabela distingue o que as regras permitem do que ainda precisa de contrato.

| Operação | Leitura | Escrita e autorização | Limite atual |
|---|---|---|---|
| Identidade e grupo | GET `/bootstrap/ownerUid` e grupo pelo proprietário cadastrado | PUT condicional do grupo ausente com proprietário, identificador de criação e estado livre, geração zero | Cadastro protegido externo. Sem escrita do cadastro pelo cliente ou leitura geral de `/groups` |
| Papel e descoberta | GET `members/{uid}/role` e, se ausente, `ownerUid` para confirmar proprietário | Seleção local após revalidação | Só IDs conhecidos. Definir descoberta por UID sem expor outros grupos, inclusive após revogação |
| Convites | GET por ID ou consulta por e-mail verificado da conta | OWNER ou ADMIN emite por PUT. Destinatário decide por PATCH no grupo. Aceite grava decisão e membro OPERATOR juntos. Recusa grava só decisão | Validade de sete dias pelo servidor. Sem gestão completa de papéis ou remoção. O teste de revogação usa preparação privilegiada do emulador |
| Jogadores | GET `players` ou UUID com versão | OWNER ou ADMIN usa PUT condicional por UUID, inclusive valor nulo na remoção | Whitelist separada de membro. Testar remoção diretamente, pois a validação do registro não protege exclusões |
| Catálogo | GET `state/worlds`, `{id}/head` e a referência atual da revisão | OWNER ou ADMIN cria. Publicação altera catálogo sob reserva | Criação e preparação pelo adaptador limitadas ao primeiro mundo. Regras preservam mundos vizinhos. Histórico permanente saiu do escopo pelo ADR 013 |
| Hospedagem | GET `state` com ETag, papel, base e dados para elegibilidade | OWNER, ADMIN ou OPERATOR elegível reserva por PATCH com geração esperada. Titular conduz as fases | Regras admitem o ciclo C4. O adaptador de preparação chega a PREPARING; integrar a execução no controlador. Espaço, objeto, rede e exclusividade local são verificados pelo supervisor |
| Parada e publicação | Reler sessão, geração, base e publicação atual antes de retomar | Distinguir solicitação administrativa da execução pelo titular. Publicar referência atual, head, geração e liberação atomicamente | Regras e reconciliação com SQLite exercitadas na C4. Faltam integração da execução, pedido direcionado à sessão e encerramento de primeira criação antiga |
| Rede e recuperação | Consultar endereço da sessão atual, pendência e evidência do Worker | Vincular endereço e disponibilidade ao host atual. Preservar reserva ao perder rede ou controle | Definir dados remotos mínimos e invalidar endereço antigo. Diagnóstico local, credenciais e logs ficam fora do banco |

## Pontos da revisão inicial (referência anterior à C4)

1. **Autorização.** As linhas 12–24 concedem ao proprietário leitura do grupo e aos papéis habilitados leitura de todo o estado. Não colocar segredos nesses nós. Conferir o papel anterior à escrita e, após reservar, exigir o vínculo com a sessão vigente. UID autenticado não comprova qual máquina está escrevendo. IDs de instalação e sessão legíveis não são segredos. Documentar a garantia possível para duas instalações da mesma conta e discutir com a dupla qualquer mudança de confiança necessária.
2. **Consistência.** As linhas 23–24 fixam CREATE nas gerações 0–3 e HOST em 3–4. O [adaptador de hospedagem](../../internal/adapters/firebase/host_world.go) também exige 3 e 4. As linhas 72–81 restringem o head existente e vinculam a chave de revisão ao head. Definir validação para acrescentar exatamente uma revisão, manter as anteriores imutáveis e proteger mundos não envolvidos, inclusive contra exclusão. Validar dois ciclos completos antes de ampliar o catálogo.
3. **Concorrência.** Manter leitura e gravação condicional no mesmo escopo. ETag protege clientes cooperantes. As regras precisam rejeitar transições indevidas também em escritas diretas. Separar conflito de versão, permissão negada e resposta perdida. Revalidar papel mesmo se a mudança em `members` não alterar a ETag de `state`. Definir a unidade atômica para alterações que abrangem nós irmãos, sem conceder escrita geral no grupo.
4. **Recuperação.** Seguir o [ADR 007](../adr/007-exclusividade-e-recuperacao.md). Prever FREE → PREPARING → RUNNING → COUNTDOWN → STOPPING → UPLOADING → FREE. Só o host cancela a contagem. Desfazer preparação apenas após confirmar titularidade, ausência de escrita e de publicação pendente. Salvamento seguro com publicação bloqueada exige PUBLISH_PENDING quando houver necessidade de intervenção. Salvamento incerto exige RECOVERY. Sem coordenação, preservar diário, reserva e última cópia válida. Reconciliar por sessão e revisão mesmo se o head avançou. Isolar divergência.
5. **Dependências.** Delimitar com M2A a descoberta, a administração de membros e a invalidação emergencial de RF68.3. Preservar interfaces futuras de checkpoints e retenção conforme RF23.1 e [ADR 004](../adr/004-coordenacao-firebase.md). Não antecipar a implementação dessas entregas nem considerar a proposta suficiente para publicação real.

## Revisão de L12 e L13

**L12 · Augusto e Vitor.** O [Protobuf v1](../../proto/supervisor/v1/supervisor.proto) já descreve consultas, seleção, decisão de convite e comandos Start, Stop e GetOperation. Fechar a tradução de erros antes e depois do aceite, a consulta por pedido após desconexão e a compatibilidade com cliente anterior. Definir chamadas ausentes para login no assistente, criação de grupo e mundo, emissão e jogadores. Augusto valida o cliente e Vitor o canal separado do Worker com autenticação, identidade da execução e retomada. Perda do canal produz UNKNOWN até verificação. Não iniciar outro processo para resolver dúvida.

**L13 · Augusto.** Definir a ordem de aquisição da exclusividade local e da reserva remota. Serializar pedidos concorrentes de início, parada, retomada e publicação sem bloquear consultas nem o monitor de rede. Persistir intenção e vínculo entre pedido e operação antes dos efeitos. Correlacionar instância, pedido, operação e sessão em logs JSON Lines protegidos. Excluir tokens, e-mails, links autenticados e corpos de respostas. Coordenar rotação e limpeza com escritores ativos. Limpeza técnica deve preservar auditoria e diário.

## Ordem de ensaio proposta

Usar `task test:firebase` para a referência L07, `task test:bootstrap` para as regras M2A e `task test:l08:local` para retomada. São suítes distintas. Acrescentar os casos abaixo em rodadas futuras. Para cada recusa, comparar estado, histórico e efeitos antes e depois. Para cada disputa, registrar vencedores e contagem de efeitos sem dados pessoais.

| Rodada | Caso positivo | Caso negativo ou falha injetada e resultado esperado |
|---|---|---|
| 1 · Identidade e isolamento | Criar grupo uma vez, selecionar e reabrir com a mesma conta | Provedor incorreto, e-mail não verificado, outro projeto, grupo ou UID e papel revogado não obtêm dados protegidos. Sem promoção própria |
| 2 · Convites e jogadores | Emitir, aceitar ou recusar, atualizar e remover jogador com ETag atual | E-mail divergente, vencimento no limite, aceite parcial, decisão dupla, escrita por operador e ETag antiga não sobrescrevem o vencedor |
| 3 · Reserva | Dois hosts disputam a mesma base. Um vence. Dois grupos disputam uma instalação. Uma partida local começa | Remover papel entre GET e PUT, usar base antiga, alterar outro mundo ou pular fase sem ETag. Nenhuma transição indevida. Repetir com mesmo UID em duas máquinas |
| 4 · Ciclo | Executar dois ciclos por REST, cancelar contagem pelo host, publicar e conferir referência atual e geração | Parada de sessão antiga, publicação por terceiro, exclusão de mundo vizinho e objeto divergente não alteram o head nem liberam a reserva |
| 5 · Falhas | Cortar resposta após reserva e publicação. Reabrir SQLite e reconhecer efeito único, inclusive com head posterior | Queda do Worker, rede ausente, renovação negada ou sessão invalidada preservam dados. Simular esperas de 5, 15 e 45 segundos com relógio controlado, manter contador após reinício e exigir retomada explícita ao esgotar tentativas transitórias |
| 6 · L12 | Repetir pedido idêntico após reautorização e recuperar a mesma operação. Ressincronizar cursor após reinício | Parâmetros trocados geram REQUEST_MISMATCH. Revogação impede devolver resultado protegido. Resposta incerta exige consulta. Cancelar observação não libera sessão. Cliente antigo não habilita ação em estado desconhecido |
| 7 · L13 | Duas CLIs acompanham operação durante rotação e limpeza, com correlação após reinício | Corrida entre início, parada e reconexão não duplica efeito. Simular queda durante escrita e verificar ausência de segredos, preservação do diário e da auditoria |

A dupla deve revisar a matriz de transições, os exemplos de L12 e a serialização de L13 antes da integração. Separar evidências por sistema. Renovação prolongada com Google real e inspeção no console continuam ensaios externos independentes. Aprovação no emulador não autoriza publicação.

## C1 — Identidade e isolamento

Executar `task test:bootstrap` com os emuladores descartáveis. Conferir três resultados em conjunto.

1. `TestBootstrap` disputa a criação do grupo e rejeita substituição do proprietário. `TestBootstrapIdentity` cria dois grupos do mesmo proprietário. O operador lê o estado do grupo em que participa e o próprio vínculo. O outro grupo e o vínculo de terceiro devem permanecer inacessíveis.
2. No primeiro grupo, atribuir o mesmo papel de operador às identidades fictícias com e-mail não verificado e com provedor diferente do Google. Exigir HTTP 401 ou 403 na leitura protegida para ambas, para acesso anônimo e para usuário sem vínculo. Tentar promover o operador a ADMIN por PUT e alterar o proprietário por PATCH. Exigir recusa e ETag inalterada no grupo.
3. `TestBootstrapCLI` reabre o SQLite e o canal. Alterar apenas o projeto, depois apenas o UID no catálogo local. Em ambos os casos, exigir `NO_SELECTION` e lista de grupos conhecidos vazia. Restaurar a conta original, confirmar a revisão e revogar o papel no emulador. Exigir `OPERATION_DENIED`.

A troca de projeto verifica a separação local de seleções. O ensaio usa um único projeto emulado e não testa aceitação de tokens entre projetos reais. O acesso privilegiado de preparação fica restrito ao emulador.

## C2 — Convites e jogadores

Executar `task test:bootstrap` e repetir no Fedora com `GOFLAGS=-race task test:bootstrap`. Usar as regras M2A sem alterações e somente os emuladores descartáveis.

- Em `TestBootstrapInvitations`, disputar o mesmo convite com dois aceites e, em outro convite, com aceite e recusa. Exigir um único sucesso por disputa. No segundo caso, reler a decisão e o vínculo. O aceite deve criar OPERATOR para o UID e convite corretos. A recusa deve deixar o UID sem vínculo.
- Usar a hora de emissão devolvida pelo banco menos sete dias para preparar um convite vencido. Recusar ambas as decisões sem criar vínculo ou consumir o convite. A regra de RF64 usa comparação estrita `now < issuedAt + 604800000`. O tempo avança entre chamadas, portanto o teste não garante igualdade no milissegundo exato.
- Em `TestBootstrapPlayers`, OWNER e ADMIN editam o mesmo UUID com a mesma ETag. Exigir HTTP 200 e 412, um de cada, e conferir nome e operação vencedores após tentar excluir com a versão antiga. Remover com a versão atual e verificar que o papel do host e o cadastro do outro grupo permanecem intactos.
- Revogar o ADMIN pelo acesso de preparação após a leitura. Mesmo com a ETag atual do jogador, exigir recusa na alteração e remoção e conferir a versão pelo OWNER. A preparação não valida um fluxo administrativo de revogação.

## C3 — Reserva e concorrência

Executar `task test:bootstrap` e repetir com `GOFLAGS=-race task test:bootstrap` no Fedora. Em `TestBootstrapFirstWorld`, partir da primeira publicação confirmada e preparar um segundo mundo diretamente no emulador. O contrato M2A ainda não oferece criação normal desse segundo mundo.

1. Ler `state` como OPERATOR e remover o papel em `members`. Mesmo com ETag atual, o PUT deve ser recusado. Restabelecer o papel apenas para os próximos casos.
2. Sem enviar ETag, tentar usar uma base divergente, pular para RUNNING, mudar a geração indevidamente, adulterar histórico ou modificar nome e head do mundo vizinho. Exigir recusa e conferir que a versão de `state` permaneceu igual.
3. Disputar a mesma base com dois IDs de instalação, sessão e operação. Em um grupo usar o mesmo UID nas duas tentativas. No outro, usar ADMIN e OPERATOR distintos. Exigir um HTTP 200 e um 412. Reler PREPARING na geração 4 e conferir o titular, a instalação, a sessão, a operação, o mundo, a base e o catálogo inteiro.
4. Repetir a escrita perdedora sem ETag e tentar repor o estado livre anterior. Ambas devem falhar sem alterar a ETag vencedora. A disputa usa requisições locais concorrentes, sem comprovar identidade física de máquinas.

Para a exclusividade local, executar `go test -race -count=100 -run '^TestInstallationRejectsSecondGroup$' ./tests/integration`. Com coordenador e servidor simulados, dois grupos do mesmo projeto e depois projetos diferentes disputam uma instalação em cenários independentes. Exigir exatamente um início, sessão vencedora em RUNNING e grupo perdedor em FREE na geração 3 com a revisão inicial. A fase RUNNING deste ensaio pertence ao simulador. A cobertura remota termina em PREPARING.

<a id="transicoes"></a>

## Matriz de transições do grupo

Proposta para C3–C5 baseada em [L03.3](../especificacao-minecraft-host-compartilhado.md#l033), [L04.5](../especificacao-minecraft-host-compartilhado.md#l045) e nos ADRs [007](../adr/007-exclusividade-e-recuperacao.md) e [008](../adr/008-identidade-e-permissoes.md). A matriz descreve o comportamento a testar. O esquema M2A atual só cobre a criação inicial e a primeira reserva de hospedagem.

### Como validar cada linha

- A criação inicializa `generation = 0`. Para **cada alteração de estado** abaixo, exigir a geração atual `g` e gravar exatamente `g + 1`, inclusive ao cancelar ou retomar. Sem alteração confirmada, não avançar o contador local por suposição.
- Antes do efeito, persistir a intenção no diário. Na criação, usar PUT com ETag. Na hospedagem C4, usar PATCH dos campos permitidos, com geração lida + 1 validada nas regras. Em recusa, reler e distinguir conflito de geração de perda de autorização. Em resposta incerta, reconciliar a operação antes de repetir. Escritas que também atingem associação ou auditoria precisam de uma unidade condicional comum ainda a definir.
- Exigir projeto, grupo, autenticação Google verificada e papel vigente antes da gravação. **Titular** significa o supervisor da instalação original com UID autorizado para a finalidade, sessão, operação, mundo, finalidade e base correspondentes à reserva. O banco confere dados e identidade autenticada. O supervisor confere processo, instalação local, elegibilidade, salvamento e objetos. O Worker não escreve no banco.
- A remoção emergencial em RECOVERY mantém a fase e também incrementa a geração. A coluna de efeitos lista as demais mudanças permitidas. Preservar por padrão a identidade da reserva, os outros mundos e a referência atual. As intervenções em RECOVERY da matriz permanecem planejadas, sem permissão nas regras C4. Recusar transições ausentes da matriz neste escopo.

| Origem → destino | Autor e condição | Efeito adicional permitido | Caso que deve falhar |
|---|---|---|---|
| Ausente → FREE | OWNER cadastrado, grupo inexistente | Criar grupo, proprietário único, identificação da criação e estado vazio | Recriar grupo ou incluir membros iniciais |
| FREE → PREPARING | OWNER ou ADMIN para criar, nome e ID disponíveis. Para hospedar, OWNER, ADMIN ou OPERATOR elegível com mundo ativo e base atual | Reservar o grupo com UID, instalação, sessão nova, operação, mundo, finalidade, horário e base quando existente | Segunda reserva para outro mundo do grupo ou revisão antiga |
| PREPARING → FREE | Titular confirma que Java não iniciou, não houve possibilidade de escrita nem publicação pendente | Remover somente a reserva | Desfazer após possível escrita ou antes de identificar o vencedor |
| PREPARING → RUNNING | Titular em hospedagem, com processo, logs, consulta administrativa e ping confirmados conforme RF07 | Associar o endereço confirmado à sessão | Considerar apenas o processo ativo como prova de prontidão |
| PREPARING → UPLOADING | Titular em criação, com servidor parado e cópia segura. Restauração segue RF12 com reserva própria | Iniciar publicação da mesma operação | Hospedagem comum pular a partida e a parada |
| RUNNING → COUNTDOWN | Titular inicia parada local ou executa pedido remoto autorizado de OWNER ou ADMIN para a sessão atual, sem exigir aceite adicional | Registrar contagem e indicação de troca de host | Pedido remoto antigo alcançar outra sessão |
| COUNTDOWN → RUNNING | Somente o host, se o cancelamento vencer antes da gravação final | Encerrar contagem e descartar preferência de troca | Solicitante remoto cancelar em nome do host |
| COUNTDOWN → STOPPING | Titular serializa o início da gravação final com o cancelamento | Encerrar janela de cancelamento | Cancelar depois de iniciada a gravação |
| STOPPING → UPLOADING | Titular confirma parada e salvamento final seguros | Iniciar envio e verificação | Prosseguir com integridade incerta |
| STOPPING → PUBLISH_PENDING | Titular confirma cópia final segura e impedimento imediato ao envio | Sinalizar necessidade de intervenção sem expor cota pessoal | Tratar queda do Java como simples falta de cota |
| UPLOADING → PUBLISH_PENDING | Titular esgotou tentativas ou identificou impedimento que exige intervenção | Manter objeto e operação para retomada | Liberar grupo ao esgotar tentativas |
| PUBLISH_PENDING → UPLOADING | Titular reconciliou histórico, corrigiu a causa e recebeu solicitação explícita no PC original | Retomar a mesma operação | Criar outro envio se a revisão já foi publicada |
| UPLOADING → FREE | Titular verificou identidade, leitura, tamanhos e hash do objeto e revalidou a base | Substituir a referência atual, avançar head e remover reserva no mesmo PATCH. Na criação inicial, inserir o mundo no PUT com ETag | Publicar parcialmente, conservar referências antigas extras ou alterar outro mundo |
| Fase reservada distinta de RECOVERY → RECOVERY | Titular confirma queda, controle divergente ou dúvida sobre gravação após possíveis escritas | Preservar bloqueio e evidências para recuperação assistida | Inferir queda apenas pela perda do canal |
| RECOVERY → UPLOADING | Titular original ainda autorizado valida processo encerrado, diário, arquivos, cópia final segura e mesma reserva | Retomar publicação assistida sem substituir a sessão | Retomar sessão invalidada mesmo após readmissão |
| Fase reservada → RECOVERY por RF68.3 | Somente OWNER, alvo ADMIN ou OPERATOR hospedando, sessão atual e risco confirmado | Revogar membro, invalidar vínculo e pedidos, bloquear sessão e auditar atomicamente, inclusive se já em RECOVERY | Alterar apenas a associação ou liberar o grupo |
| Reserva irrecuperável → FREE por D19.1 | OWNER ou ADMIN ativo confirma inviabilidade da retomada, parada anterior, cópia verificada e aceite da perda potencial | Invalidar sessão e auditar autor, motivo, confirmação, horário e sessão anterior atomicamente. Preservar associação vigente e head | Liberar sem prova de parada ou restaurar sem nova reserva |

### Eventos que não autorizam uma transição por si só

A perda de rede, o fechamento da CLI, a expiração do token, a ausência de ping e a queda do supervisor com Java saudável mantêm a reserva. Sem acesso ao Firebase, registrar a situação localmente e permitir parada local segura. Ao voltar, verificar a publicação atual antes de comunicar uma pendência. Se revisão, sessão, base e objeto corresponderem, concluir apenas o diário. Depois de outra publicação, isolar sem afirmar confirmação. Checkpoints seguem RF23.1 fora de `state` e não liberam o grupo.

### Exemplo reproduzível para o emulador

Partir de FREE na geração 3 com revisão A. Os números abaixo são resultados esperados deste exemplo, sem fixar gerações nas regras.

| Ensaio | Sequência esperada | Verificação final |
|---|---|---|
| Primeira hospedagem | PREPARING 4 → RUNNING 5 → COUNTDOWN 6 → RUNNING 7 → COUNTDOWN 8 → STOPPING 9 → UPLOADING 10 → FREE 11 | Cancelar uma vez e publicar B uma vez. Trocar a referência A por B, sem apagar o arquivo anterior |
| Segunda hospedagem | PREPARING 12 → RUNNING 13 → COUNTDOWN 14 → STOPPING 15 → PUBLISH_PENDING 16 → UPLOADING 17 → FREE 18 | Corrigir impedimento, retomar e publicar C. Manter somente C como referência atual |
| Escrita atrasada | Reapresentar a publicação da primeira sessão após C | Recusa, FREE 18 e head C. Após nova reserva na geração 19, reconciliar B isolando seus dados sem alterar C ou a reserva |

Antes de implementar, acordar o formato do pedido remoto, os campos da contagem, a unidade atômica das duas intervenções administrativas e a prova de invalidação após readmissão. A restauração está indicada como dependência de RF12 e RF78. O ensaio acima usa apenas hospedagem simulada.

## C4 — Investigação anterior ao ADR 013

A implementação experimental permitiu duas hospedagens sucessivas no emulador, passando por RUNNING, COUNTDOWN, STOPPING, UPLOADING, PUBLISH_PENDING e FREE. Ao testar uma segunda publicação que omitia a revisão inicial, o banco aceitou o PUT e perdeu aquela entrada do histórico. O teste negativo falhou. Uma tentativa de exigir a contagem de revisões usou `numChildren()` e o emulador recusou carregar a regra porque esse método não existe no contexto das regras. As alterações experimentais foram revertidas. Naquela rodada, C4 permaneceu pendente, sem aprovação dos dois ciclos.

O contrato investigado gravava o estado inteiro e o histórico no mesmo PUT condicional. A validação de cada revisão existente não é executada para filhos removidos. Naquele escopo, a próxima proposta precisaria preservar todas as revisões anteriores contra estados maliciosos. O ADR 013 substituiu essa exigência pela referência atual, mantendo a proteção de mundos vizinhos. A unidade atômica da publicação, o avanço do head e a liberação da reserva devem continuar juntos, conforme D04 e RF19.3. Considerar separar histórico imutável e ponteiro atual, com escrita condicional no ancestral comum, e comprovar a segurança de cada caminho direto no emulador antes de alterar os adaptadores. Não publicar a regra experimental.

## C4 — Reconciliação após o ADR 013

Usar a última publicação oficial como evidência remota. O diário conserva a operação local e seus identificadores. O contrato abaixo reaproveita `Publisher.Resume`. O ensaio original C4 exercita leituras por um adaptador de teste. O ensaio do controlador descrito abaixo usa o adaptador Firebase de execução, ainda com Worker e objetos simulados.

| Observação remota | Resultado local |
|---|---|
| A publicação atual corresponde à revisão, sessão e objeto da operação | Concluir a operação no diário sem novo envio |
| A reserva original permanece válida e a base não mudou | Reconciliar o objeto e retomar a mesma publicação |
| Outra sessão avançou a publicação ou invalidou a reserva | Preservar e isolar os dados locais. Recusar reenvio e liberação da reserva atual. Não afirmar que a operação antiga foi confirmada |
| Consulta remota sem resultado conclusivo | Manter a pendência e suspender os efeitos |

A terceira linha altera a garantia anterior de concluir automaticamente uma publicação antiga pelo histórico. O caso exige resolução local da pendência isolada, sem interferir na sessão remota. O controlador deixa essa operação em `Blocked / DIVERGENT` até o reconhecimento explícito descrito abaixo. O campo legado `history` passa a conter só a publicação atual, conforme o ADR 004.

O ensaio C4 simula a publicação A sem confirmação local, o avanço para B por outro host e o retorno do host de A. Exigir que B continue oficial, nenhum upload de A seja repetido, nenhuma reserva de B seja liberada e os dados locais de A sejam preservados. Esse contrato não introduz um histórico permanente de versões.

O cenário acima está coberto por `TestLatestPublicationIsolatesUnconfirmedPredecessor` em `tests/integration/journal_test.go`. Executar `go test -race -run '^TestLatestPublicationIsolatesUnconfirmedPredecessor$' ./tests/integration`. O coordenador é simulado e a consulta expõe somente a revisão atual. O teste não implementa o novo esquema Firebase nem remove o bloqueio local DIVERGENT.

Após isolar, reabrir o SQLite e tentar retomada automática e manual. Ambas devem retornar ErrTransition sem mudar a versão da operação, o arquivo isolado ou o estado remoto. Esse bloqueio não equivale a uma conclusão de publicação nem libera automaticamente a instalação.

### Reconhecimento explícito da pendência local

`TestAcknowledgeIsolation` cobre o encerramento após parada segura, publicação de B e nova reserva de B. Recusar falta de confirmação, conta diferente, instalação diferente, acesso revogado e operação ainda não isolada. Pelo cliente Go e gRPC, reconhecer em estado `DEGRADED`: exigir `FAILED / ISOLATION_ACKNOWLEDGED`, sem upload, escrita remota, exclusão ou mudança da reserva de B. Repetir sem alterar a versão do diário e reabrir o SQLite mantendo o resultado. Após B liberar o grupo, a mesma instância de A deve poder hospedar novamente. Reconhecer A novamente não deve liberar o vínculo da nova sessão.

`TestIsolationConfirmation` verifica confirmação, cancelamento e fim da entrada pela CLI. `TestAcknowledgeIsolationRequiresBlockedPublication` recusa outros estados, etapas, razões e intenções. Executar `go test -race -run 'Test(AcknowledgeIsolation|IsolationConfirmation|LatestPublication)' ./internal/session ./cmd/minehost ./tests/integration`. São testes locais com simuladores; não aprovam regras Firebase nem o ciclo completo C4.

### Ensaio C4 reproduzível

Executar `task test:bootstrap`; para detector de corrida, `GOFLAGS=-race task test:bootstrap`. O teste `TestBootstrapC4` usa exclusivamente o projeto `demo-minehost`, Auth e Realtime Database locais e identidades fictícias. Para repetir também a primeira publicação interrompida, executar o comando abaixo a partir da raiz:

```sh
npx --yes firebase-tools@14.27.0 emulators:exec --config firebase/m2a/firebase.json --project demo-minehost --only auth,database 'go test -count=1 -tags=firebase,bootstrap -run "^(TestBootstrap|TestL08Local)" -v ./tests/firebase'
```

**Hipótese.** Restringir a escrita aos campos da sessão e ao mundo reservado permite substituir a referência atual sem dar permissão de remover outros mundos. A geração validada pelo servidor preserva a exclusividade mesmo sem If-Match no PATCH.

**Procedimento e critério.** Preparar um mundo publicado e um vizinho por acesso privilegiado somente no emulador. Disputar a reserva com duas instalações do mesmo UID e exigir um vencedor. Executar os ciclos até FREE 11 e FREE 18; verificar nome, base, sessão, objeto e geração. Recusar escritas parciais, geração antiga/fracionária, troca da identidade, PUT do ancestral, DELETE dos registros, publicação por terceiro ou após revogação e alterações/exclusão do vizinho. Uma cópia da sessão invalidada é preparada em RECOVERY; a publicação atrasada continua recusada mesmo com geração atualizada. Esse preparo não valida a recuperação administrativa real.

A confirmação de A é ignorada localmente. Com SQLite reaberto, o publicador conclui o diário enquanto A permanece atual; após B e uma nova reserva, isola A e preserva os bytes, o estado remoto e o bloqueio após outro reinício. A indisponibilidade de consulta é simulada antes da retomada; nenhum upload nem nova publicação pode ocorrer nesses casos. `TestPublicationRejectsDifferentObject` acrescenta recusa de referência com objeto diferente.

O ensaio do adaptador `ClaimHost` parte da referência posterior à segunda hospedagem, corta a resposta HTTP do PATCH aceito e impede temporariamente a releitura. Reabrir o SQLite e restaurar a consulta deve recuperar a reserva na geração 19 com uma única escrita. A elegibilidade e o Worker são simulados; não há JVM nem transferência Drive nessa C4.

**Limites.** O coordenador de publicação usado pelo teste não é o adaptador de execução do supervisor. A criação inicial antiga (`PUBLISH_FIRST`) conserva a pendência se sua referência já sumiu; seu encerramento assistido está pendente. Checkpoints, cancelamento de preparação, intervenções administrativas, empacotamento e execução Windows continuam fora deste ensaio. Registrar resultados e commit somente na [entrega M3A](../plano-implementacao/m3/M3A-supervisor.md).


### Controlador com o adaptador Firebase

`TestBootstrapController`, incluído no mesmo comando bootstrap, injeta `firebase.Match` e `firebase.Authority` no controlador existente. O teste usa SQLite reaberto, Auth e banco emulados. Também executa a CLI compilada pelo IPC, com o supervisor composto no processo de teste. Não executa o binário do supervisor nem o Worker real.

**Hipótese e critério.** O contrato C4 suporta início, parada e publicação pelo controlador sem duplicar efeitos após perda de resposta. Executar duas partidas cortando a resposta da reserva e da publicação depois de o banco aceitá-las. Exigir releitura da reserva antes de iniciar o Worker, parada em STOPPING, publicação atômica e diário em espera quando sua resposta se perde. Reabrir SQLite, avançar o relógio ao prazo persistido e retomar somente a consulta. A conclusão não pode repetir PATCH, parada ou upload. Executar mais duas partidas sem cortes na mesma instância, comprovando a liberação do vínculo local. Recusar sessão errada na parada e novos comandos após revogação.

O adaptador recebe a conta e a instalação da composição local, e usa o contexto de vida do supervisor para seus efeitos. A sessão do START, já persistida antes da reserva, é usada como chave estável em `operationId`. As transições conferem a reserva completa e a base, e usam a geração seguinte. Uma transição já observada na geração seguinte é reconciliada sem escrita. Criação e recuperação administrativa não são oferecidas por esse adaptador.

`PublicationObjects.VerifiedWorld` é a fronteira para obter os metadados físicos: sua implementação deve conferir objeto, tamanho, hash, conteúdo descompactado e perfil contra a captura registrada. O Firebase confere forma, vínculo e geração, não os bytes no Drive. O ensaio usa `PublicationStorage` com ZIPs reais e armazenamento local descartável. O Worker gera `level.dat` fictício e fornece um perfil local de teste; tamanho, hash e conteúdo ZIP são conferidos antes da publicação. `TestMatchPublicationMetadata` recusa arquivo, objeto, caminho, tamanho, hash, perfil e nome divergentes antes do PATCH. Também verifica a confirmação perdida, a consulta da referência atual e a recusa de uma publicação atrasada.

**Limites.** A composição no executável, a composição autorizada com Drive, Worker real, rede, checkpoints e retomada de START/STOP interrompidos antes da confirmação da parada permanecem pendentes. Nenhuma regra remota é publicada por este ensaio. Registrar os resultados somente na entrega M3A.


### Captura final e objetos verificados

A interface Go interna `Worker.Stop` recebe o ID da operação STOP e retorna sem erro somente após parada segura. O controlador então chama `FinalCaptures.Capture` com o ID da publicação para obter `session.Capture`: tamanho compactado, tamanho descompactado, SHA-256, hash do perfil e conta Drive fornecida pela composição local. O controlador recusa metadados incompletos antes de avançar para UPLOADING e registra esses valores na intenção PUBLISH junto da confirmação da parada. Isso não altera o protocolo gRPC público nem define o futuro canal do processo Worker.

Executar `go test -race -run '^TestFinalCaptureRequiresSafeStop$' ./tests/integration` para conferir as fronteiras. Parada incerta impede captura; falha de captura ou metadados inválidos preservam STOP em execução e a reserva em STOPPING, sem PUBLISH ou upload. Reabrir o diário e repetir o pedido não repete efeitos. O ciclo válido confirma STOP e PUBLISH distintos. A retomada assistida de uma parada interrompida antes de `ConfirmStop` continua pendente.

`PublicationStorage` implementa os objetos do publicador e o fornecedor de metadados de `firebase.Match`. Reutiliza `Complete`, `Read`, `Upload` e `DriveSpace`, disponíveis no adaptador rclone. Antes do upload, valida a captura e reserva os bytes no SQLite. Antes de publicar, relê e confere o objeto, verifica todo o ZIP, confirma os bytes como consumo e persiste FileID no diário. Na retomada, mudança da identidade física bloqueia a publicação. A implementação não depende de um cache de metadados em memória e não remove objetos.

`ziparchive.Captures` recebe uma raiz privada, contexto de conta/mundo e o perfil local com caminhos permitidos e limites. Lê somente `ID.zip`, confere tamanho, hash, nomes, tipos, limites, arquivos obrigatórios e CRC. O produtor precisa fechar e sincronizar o ZIP final antes de confirmar a parada. O isolamento cria `ID.isolated.zip` sem substituir arquivo existente e depois remove apenas o nome original; interrupção entre essas etapas preserva a mesma captura pelos dois nomes. Sistemas sem suporte a hard links recusam o isolamento e preservam a origem.

Executar `go test -race -run 'TestCaptures|TestPublicationStorage' ./internal/adapters/ziparchive ./tests/integration`. Exigir recusa antes do envio para cota ausente, ZIP inseguro e conta divergente; confirmação de upload perdido sem novo envio após reabrir SQLite; preservação do objeto parcial e sua reserva quando um novo objeto o substitui; recusa de FileID trocado; e confirmação de publicação perdida mesmo sem a captura local, quando a referência atual já comprova o efeito. O ensaio no emulador acima exercita também esta composição. Não valida autenticação Drive real, Minecraft nem execução Windows nativa.

Intenções antigas sem conta Drive, perfil ou tamanho descompactado permanecem bloqueadas para envio. `TestPublicationStorage/legacy` exige recusa antes de qualquer upload. Não inventar esses metadados nem alterar silenciosamente a intenção existente; uma referência atual que comprove a publicação pode concluir somente o diário pelo fluxo normal.
