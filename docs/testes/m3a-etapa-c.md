# M3A — Proposta da Etapa C no emulador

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
