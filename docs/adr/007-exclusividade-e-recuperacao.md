# ADR 007 — Exclusividade, publicação e recuperação

> **Decisão posterior aprovada.** O [ADR 013](013-recuperacao-ultima-partida.md) substitui a restauração seletiva e a retenção de versões antigas pelo objetivo de recuperar apenas a última partida. Os trechos anteriores afetados permanecem como histórico documental. O novo contrato técnico ainda está pendente.

**Decisão aprovada para o MVP** · L01 · L02 · L03.2–L03.5 · L04.1 · L04.4–L04.5 · D19.1 · D19.4

## Contexto

Um PC sem rede ainda pode estar gravando o mundo. Uma resposta perdida também pode ocultar uma publicação que já liberou a reserva. Repetir a operação sem verificar o resultado pode duplicar ou substituir progresso.

## Decisão

Reservar o grupo antes de preparar qualquer mundo. No fluxo normal, seguir `FREE → PREPARING → RUNNING → COUNTDOWN → STOPPING → UPLOADING → FREE`. Só o host cancela a contagem antes da gravação final. Uma publicação após parada segura que requer intervenção fica em `PUBLISH_PENDING`. Saída inesperada ou salvamento incerto exige `RECOVERY`. Sem acesso ao Firebase, preservar o diário e reconciliar ao voltar.

Confirmar efeitos por serviço. Conferir revisão e sessão no histórico antes de repetir uma escrita. Falhas transitórias de comunicação admitem três novas tentativas após esperas de 5, 15 e 45 segundos. Preservar o contador após reinício. Se o limite se esgotar, exigir retomada explícita. Uma publicação já confirmada encerra a pendência local mesmo quando outro host já avançou o mundo.

## Alternativas e motivos

Liberar por tempo ou falta de resposta permitiria duas partidas simultâneas. Escolher o ZIP mais recente por data ignoraria a autoridade da reserva. O diário permite comparar as evidências antes de retomar.

## Consequências

A preparação pode ser desfeita condicionalmente antes de iniciar o Java se não houve escrita ou publicação pendente. Na troca normal, só a publicação verificada libera o grupo. Se a retomada no PC original for inviável, OWNER ou ADMIN ativo pode invalidar a sessão em operação auditada após confirmar a parada anterior, verificar uma cópia e aceitar a possível perda de progresso.

A remoção emergencial pelo OWNER preserva o bloqueio. Se a parada não puder ser comprovada, o grupo pode permanecer indisponível. Isolar os dados divergentes de um PC antigo.

## Verificação

Simular confirmação tardia, queda durante cancelamento e publicação por host revogado. Testar também falha de escrita combinada com perda de autenticação (CA06, CA21.1–CA21.3, CA32.1, CA48.3–CA48.4, CA72.3, CA86.1).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF11–RF13, RF19, RF68.3, RF80 · [Transições e falhas](../especificacao-minecraft-host-compartilhado.md#l045) · [Índice](README.md)
