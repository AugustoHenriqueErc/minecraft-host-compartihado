# M3A — Proposta da Etapa C no emulador

> **Decisão posterior aprovada.** O [ADR 013](../adr/013-recuperacao-ultima-partida.md) substitui a restauração seletiva e a retenção de versões antigas pelo objetivo de recuperar apenas a última partida. Os trechos anteriores afetados permanecem como histórico documental. O novo contrato técnico ainda está pendente.

[Entrega](../plano-implementacao/m3/M3A-supervisor.md) · [Contrato local](m3a-supervisor.md) · [Regras M2A](../../firebase/m2a/database.rules.json) · [Especificação](../especificacao-minecraft-host-compartilhado.md) · [Matriz L05](../entregas-mvp.md)

Esta proposta não altera o contrato aprovado. A etapa usa exclusivamente Auth e Realtime Database locais de `demo-minehost`, identidades fictícias, SQLite temporário, objetos descartáveis e Worker simulado. A recusa no banco bloqueado verifica o tratamento do erro. Uma lista local vazia não exercita a leitura de um grupo autorizado.

## Operações e fronteiras

Os caminhos abaixo são relativos a `groups/{groupId}`, salvo os iniciados por barra. O supervisor obtém projeto e UID da sessão. A seleção pertence ao SQLite por projeto e UID. O Firebase decide a autorização remota. A tabela distingue o que as regras permitem do que ainda precisa de contrato.

| Operação | Leitura | Escrita e autorização | Limite atual |
|---|---|---|---|
| Identidade e grupo | GET `/bootstrap/ownerUid` e grupo pelo proprietário cadastrado | PUT condicional do grupo ausente com proprietário, identificador de criação e estado livre, geração zero | Cadastro protegido externo. Sem escrita do cadastro pelo cliente ou leitura geral de `/groups` |
| Papel e descoberta | GET `members/{uid}/role` e, se ausente, `ownerUid` para confirmar proprietário | Seleção local após revalidação | Só IDs conhecidos. Definir descoberta por UID sem expor outros grupos, inclusive após revogação |
| Convites | GET por ID ou consulta por e-mail verificado da conta | OWNER ou ADMIN emite por PUT. Destinatário decide por PATCH no grupo. Aceite grava decisão e membro OPERATOR juntos. Recusa grava só decisão | Validade de sete dias pelo servidor. Sem gestão completa de papéis ou remoção. O teste de revogação usa preparação privilegiada do emulador |
| Jogadores | GET `players` ou UUID com versão | OWNER ou ADMIN usa PUT condicional por UUID, inclusive valor nulo na remoção | Whitelist separada de membro. Testar remoção diretamente, pois a validação do registro não protege exclusões |
| Catálogo | GET `state/worlds`, `{id}/head` sob esse catálogo e histórico da revisão | OWNER ou ADMIN cria. Publicação altera catálogo sob reserva | Primeiro mundo apenas. Faltam criação adicional, perfil padrão com modo e versão e preservação de várias revisões |
| Hospedagem | GET `state` com ETag, papel, base e dados para elegibilidade | OWNER, ADMIN ou OPERATOR elegível reserva por PUT com `If-Match`. Titular conduz as fases | Só chega a PREPARING para HOST. Espaço, acesso ao objeto, rede e exclusividade da instalação exigem verificações locais |
| Parada e publicação | Reler sessão, geração, base e histórico antes de retomar | Distinguir solicitação administrativa da execução pelo titular. Publicar histórico, head, geração e liberação atomicamente | Faltam pedido direcionado à sessão, fases de parada, publicação após HOST e reconciliação completa |
| Rede e recuperação | Consultar endereço da sessão atual, pendência e evidência do Worker | Vincular endereço e disponibilidade ao host atual. Preservar reserva ao perder rede ou controle | Definir dados remotos mínimos e invalidar endereço antigo. Diagnóstico local, credenciais e logs ficam fora do banco |

## Pontos que exigem decisão antes de editar regras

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
| 4 · Ciclo | Executar dois ciclos com Worker simulado, cancelar contagem pelo host, publicar e conferir histórico e geração | Parada de sessão antiga, publicação por terceiro, exclusão de histórico e objeto divergente não alteram o head nem liberam a reserva |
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
- Antes do efeito, persistir a intenção no diário. Ler o estado com ETag e aplicar PUT com `If-Match` no mesmo caminho. Em HTTP 412, reler e identificar o vencedor. Em resposta incerta, reconciliar a operação antes de repetir. Escritas que também atingem associação ou auditoria precisam de uma unidade condicional comum ainda a definir.
- Exigir projeto, grupo, autenticação Google verificada e papel vigente antes da gravação. **Titular** significa o supervisor da instalação original com UID autorizado para a finalidade, sessão, operação, mundo, finalidade e base correspondentes à reserva. O banco confere dados e identidade autenticada. O supervisor confere processo, instalação local, elegibilidade, salvamento e objetos. O Worker não escreve no banco.
- A remoção emergencial em RECOVERY mantém a fase e também incrementa a geração. A coluna de efeitos lista as demais mudanças permitidas. Preservar por padrão a identidade da reserva, os outros mundos, o histórico e o head. Recusar transições ausentes da matriz neste escopo.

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
| UPLOADING → FREE | Titular verificou identidade, leitura, tamanhos e hash do objeto e revalidou a base | Acrescentar uma revisão, avançar head e remover reserva no mesmo PUT. Na criação, inserir o mundo junto | Publicar parcialmente, substituir histórico ou alterar outro mundo |
| Fase reservada distinta de RECOVERY → RECOVERY | Titular confirma queda, controle divergente ou dúvida sobre gravação após possíveis escritas | Preservar bloqueio e evidências para recuperação assistida | Inferir queda apenas pela perda do canal |
| RECOVERY → UPLOADING | Titular original ainda autorizado valida processo encerrado, diário, arquivos, cópia final segura e mesma reserva | Retomar publicação assistida sem substituir a sessão | Retomar sessão invalidada mesmo após readmissão |
| Fase reservada → RECOVERY por RF68.3 | Somente OWNER, alvo ADMIN ou OPERATOR hospedando, sessão atual e risco confirmado | Revogar membro, invalidar vínculo e pedidos, bloquear sessão e auditar atomicamente, inclusive se já em RECOVERY | Alterar apenas a associação ou liberar o grupo |
| Reserva irrecuperável → FREE por D19.1 | OWNER ou ADMIN ativo confirma inviabilidade da retomada, parada anterior, cópia verificada e aceite da perda potencial | Invalidar sessão e auditar autor, motivo, confirmação, horário e sessão anterior atomicamente. Preservar associação vigente e head | Liberar sem prova de parada ou restaurar sem nova reserva |

### Eventos que não autorizam uma transição por si só

A perda de rede, o fechamento da CLI, a expiração do token, a ausência de ping e a queda do supervisor com Java saudável mantêm a reserva. Sem acesso ao Firebase, registrar a situação localmente e permitir parada local segura. Ao voltar, verificar o histórico antes de comunicar uma pendência. Se a revisão e a sessão já constarem no histórico, concluir apenas o diário, mesmo com head posterior. Checkpoints seguem RF23.1 fora de `state` e não liberam o grupo.

### Exemplo reproduzível para o emulador

Partir de FREE na geração 3 com revisão A. Os números abaixo são resultados esperados deste exemplo, sem fixar gerações nas regras.

| Ensaio | Sequência esperada | Verificação final |
|---|---|---|
| Primeira hospedagem | PREPARING 4 → RUNNING 5 → COUNTDOWN 6 → RUNNING 7 → COUNTDOWN 8 → STOPPING 9 → UPLOADING 10 → FREE 11 | Cancelar uma vez, publicar B uma vez e preservar A |
| Segunda hospedagem | PREPARING 12 → RUNNING 13 → COUNTDOWN 14 → STOPPING 15 → PUBLISH_PENDING 16 → UPLOADING 17 → FREE 18 | Corrigir impedimento, retomar, perder a resposta final e reconhecer C sem repetir a escrita. Histórico A, B, C |
| Escrita atrasada | Reapresentar a publicação da primeira sessão após C | Recusa, FREE 18 e head C. A reconciliação local de B encontra a publicação no histórico |

Antes de implementar, acordar o formato do pedido remoto, os campos da contagem, a unidade atômica das duas intervenções administrativas e a prova de invalidação após readmissão. A restauração está indicada como dependência de RF12 e RF78. O ensaio acima usa apenas hospedagem simulada.

## C4 — Resultado da investigação

A implementação experimental permitiu duas hospedagens sucessivas no emulador, passando por RUNNING, COUNTDOWN, STOPPING, UPLOADING, PUBLISH_PENDING e FREE. Ao testar uma segunda publicação que omitia a revisão inicial, o banco aceitou o PUT e perdeu aquela entrada do histórico. O teste negativo falhou. Uma tentativa de exigir a contagem de revisões usou `numChildren()` e o emulador recusou carregar a regra porque esse método não existe no contexto das regras. As alterações experimentais foram revertidas. Portanto, C4 permanece **pendente**, sem aprovação dos dois ciclos.

O contrato atual grava o estado inteiro e o histórico no mesmo PUT condicional. A validação de cada revisão existente não é executada para filhos removidos. A próxima proposta precisa demonstrar uma forma de preservar todas as revisões anteriores mesmo quando um cliente autorizado envia um estado malicioso. A unidade atômica da publicação, o avanço do head e a liberação da reserva devem continuar juntos, conforme D04 e RF19.3. Considerar separar histórico imutável e ponteiro atual, com escrita condicional no ancestral comum, e comprovar a segurança de cada caminho direto no emulador antes de alterar os adaptadores. Não publicar a regra experimental.

## C4 — Reconciliação proposta após o ADR 013

Usar a última publicação oficial como evidência remota. O diário conserva a operação local e seus identificadores. A proposta abaixo reaproveita o isolamento já previsto em `Publisher.Resume`, mas ainda precisa ser aplicada aos adaptadores e validada no emulador.

| Observação remota | Resultado local proposto |
|---|---|
| A publicação atual corresponde à revisão, sessão e objeto da operação | Concluir a operação no diário sem novo envio |
| A reserva original permanece válida e a base não mudou | Reconciliar o objeto e retomar a mesma publicação |
| Outra sessão avançou a publicação ou invalidou a reserva | Preservar e isolar os dados locais. Recusar reenvio e liberação da reserva atual. Não afirmar que a operação antiga foi confirmada |
| Consulta remota sem resultado conclusivo | Manter a pendência e suspender os efeitos |

A terceira linha altera a garantia anterior de concluir automaticamente uma publicação antiga pelo histórico. O caso exige resolução local da pendência isolada, sem interferir na sessão remota. O controlador deixa essa operação em `Blocked / DIVERGENT` até o reconhecimento explícito descrito abaixo. A substituição da consulta histórica nos adaptadores continua dependente da validação C4.

O próximo teste deve simular a publicação A sem resposta, o avanço para B por outro host e o retorno do host de A. Exigir que B continue oficial, nenhum upload de A seja repetido, nenhuma reserva de B seja liberada e os dados locais de A sejam preservados. A proposta permanece técnica e pendente de validação, sem introduzir um histórico permanente de versões.

O cenário acima está coberto por `TestLatestPublicationIsolatesUnconfirmedPredecessor` em `tests/integration/journal_test.go`. Executar `go test -race -run '^TestLatestPublicationIsolatesUnconfirmedPredecessor$' ./tests/integration`. O coordenador é simulado e a consulta expõe somente a revisão atual. O teste não implementa o novo esquema Firebase nem remove o bloqueio local DIVERGENT.

Após isolar, reabrir o SQLite e tentar retomada automática e manual. Ambas devem retornar ErrTransition sem mudar a versão da operação, o arquivo isolado ou o estado remoto. Esse bloqueio não equivale a uma conclusão de publicação nem libera automaticamente a instalação.

### Reconhecimento explícito da pendência local

`TestAcknowledgeIsolation` cobre o encerramento após parada segura, publicação de B e nova reserva de B. Recusar falta de confirmação, conta diferente, instalação diferente, acesso revogado e operação ainda não isolada. Pelo cliente Go e gRPC, reconhecer em estado `DEGRADED`: exigir `FAILED / ISOLATION_ACKNOWLEDGED`, sem upload, escrita remota, exclusão ou mudança da reserva de B. Repetir sem alterar a versão do diário e reabrir o SQLite mantendo o resultado. Após B liberar o grupo, a mesma instância de A deve poder hospedar novamente. Reconhecer A novamente não deve liberar o vínculo da nova sessão.

`TestIsolationConfirmation` verifica confirmação, cancelamento e fim da entrada pela CLI. `TestAcknowledgeIsolationRequiresBlockedPublication` recusa outros estados, etapas, razões e intenções. Executar `go test -race -run 'Test(AcknowledgeIsolation|IsolationConfirmation|LatestPublication)' ./internal/session ./cmd/minehost ./tests/integration`. São testes locais com simuladores; não aprovam regras Firebase nem o ciclo completo C4.
