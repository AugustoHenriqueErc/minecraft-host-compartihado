# ADR 004 — Coordenação compartilhada pelo Firebase

> **Decisão posterior aprovada.** O [ADR 013](013-recuperacao-ultima-partida.md) substitui a restauração seletiva e a retenção de versões antigas pelo objetivo de recuperar apenas a última partida. Os trechos anteriores afetados permanecem como histórico documental. O contrato abaixo atualiza a escrita de hospedagem da C4; não autoriza publicação de regras em ambiente real.

**Decisão aprovada para o MVP** · D04 · L02 · L03.3 · L03.4

## Contexto

Dois hosts podem tentar reservar o grupo ao mesmo tempo. A criação do primeiro mundo também precisa respeitar a autoridade exclusiva para criar o grupo.

## Decisão

Usar Firebase Authentication e Realtime Database via REST. O proprietário cadastra o UID autorizado e publica as regras manualmente uma vez por projeto. Criar o grupo, o único OWNER e o estado inicial livre em uma operação, com geração zero. O assistente de criação do primeiro mundo é opcional.

O Firebase determina a reserva e a revisão oficial. Usar ETag na criação inicial. Nas hospedagens seguintes, aplicar o contrato de geração descrito abaixo. Validar nas regras o papel anterior à escrita, o escopo e a transição. Ao publicar, substituir a referência oficial atual, avançar a geração e liberar a reserva na mesma gravação. Para checkpoints, incluir as pendências de retenção aplicáveis na operação atômica que abrange os registros afetados.

<a id="c4-publicacao"></a>

## Contrato de hospedagem da C4 — ADR 013

A criação do primeiro mundo conserva o PUT condicional com ETag nas gerações 0–3. Depois que `state/worlds` existe, as regras não concedem escrita ao ancestral `state` nem ao catálogo inteiro. A hospedagem usa PATCH atômico com permissões em `phase`, `generation`, `session` e somente no registro do mundo da reserva durante a publicação. Isso impede a exclusão de mundos vizinhos, inclusive por um cliente autorizado que envie caminhos explícitos.

A geração enviada é a geração lida mais um, como número inteiro, sem incremento automático pelo servidor. As regras exigem exatamente esse avanço, limitam o contador aos inteiros seguros do JSON e validam a transição sobre o estado resultante. Dois pedidos baseados na mesma geração não podem vencer. A ETag ainda identifica a leitura usada na elegibilidade, mas não condiciona o PATCH. Esse detalhe substitui a exigência anterior de ETag para toda escrita de sessão: a [API REST](https://firebase.google.com/docs/reference/rest/database#conditional-requests) não oferece If-Match em PATCH.

| Operação | Campos enviados no PATCH relativo a `state` |
|---|---|
| Reservar | `generation`, `phase: PREPARING`, `session` com identidade, mundo, base, operação e horário do servidor |
| Avançar ou cancelar a contagem | `generation` e `phase`; conservar a identidade da reserva |
| Publicar após UPLOADING | `generation`, `phase: FREE`, `session: null`, `worlds/{worldId}` com nome preservado e a nova referência |

O campo legado `history` continua no formato de armazenamento, mas contém apenas a revisão indicada por `head`. A substituta precisa apontar a base em `parent`, a sessão e o autor vigentes, outro objeto e metadados válidos. Head, referência, geração e liberação são indivisíveis. As regras conferem o formato e o vínculo; tamanho real, hash, leitura do objeto e parada segura continuam obrigações do supervisor. O ZIP anterior não é apagado por essa operação.

As transições implementadas são FREE → PREPARING → RUNNING → COUNTDOWN → STOPPING → UPLOADING → FREE, COUNTDOWN → RUNNING, STOPPING/UPLOADING → PUBLISH_PENDING e PUBLISH_PENDING → UPLOADING. Recuperação administrativa e cancelamento de preparação permanecem recusados neste escopo. Não derivar liberação de timeout ou falta de contato.

Uma recusa de geração aparece como erro de permissão no REST. `ClaimHost` relê o estado: se a geração avançou, retorna `ErrStale`; sem evidência de conflito, mantém `ErrDenied`. Falha de comunicação na escrita retorna `ErrUncertain`. O coordenador local deve consultar sessão e operação antes de repetir, mesmo após HTTP 200. Papel revogado é revalidado pelo banco independentemente da geração.

As regras autenticam o UID, não a máquina física. Identificadores de instalação e sessão são públicos para membros autorizados; a disputa entre instalações da mesma conta protege clientes que cumprem o protocolo, sem provar a origem física contra alguém que controle a mesma credencial. O supervisor continua responsável pelo vínculo local. Não ampliar essa garantia por inferência.

O esquema de leitura permanece compatível. Clientes antigos que tentem PUT do estado após a criação são recusados, sem truncar dados. O adaptador de preparação ainda recusa catálogos com vários mundos, como antes; a preservação de um mundo vizinho é testada nas regras com preparação privilegiada do emulador. Não executar migração nem remoção de objetos externos nesta etapa.

## Alternativas e motivos

Criar o grupo implicitamente ao gerar o mundo confundiria permissões de OWNER e ADMIN. Consultar e depois criar um arquivo de bloqueio no Drive deixaria uma janela para duas reservas.

## Consequências

Um conflito exige releitura. Uma resposta perdida exige reconciliação por identidade. O protocolo deve rejeitar escritas diretas indevidas e publicações de sessões antigas. A indisponibilidade do coordenador bloqueia novas reservas.

## Verificação

No emulador, testar concorrência, regras, respostas perdidas e invalidação (L07, CA02, CA07, CA21.2, CA65–CA65.2).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF03, RF27, RF62–RF63 · [Operações atômicas](../especificacao-minecraft-host-compartilhado.md#l034) · [Índice](README.md)
