# ADR 004 — Coordenação compartilhada pelo Firebase

> **Decisão posterior aprovada.** O [ADR 013](013-recuperacao-ultima-partida.md) substitui a restauração seletiva e a retenção de versões antigas pelo objetivo de recuperar apenas a última partida. Os trechos anteriores afetados permanecem como histórico documental. O novo contrato técnico ainda está pendente.

**Decisão aprovada para o MVP** · D04 · L02 · L03.3 · L03.4

## Contexto

Dois hosts podem tentar reservar o grupo ao mesmo tempo. A criação do primeiro mundo também precisa respeitar a autoridade exclusiva para criar o grupo.

## Decisão

Usar Firebase Authentication e Realtime Database via REST. O proprietário cadastra o UID autorizado e publica as regras manualmente uma vez por projeto. Criar o grupo, o único OWNER e o estado inicial livre em uma operação, com geração zero. O assistente de criação do primeiro mundo é opcional.

O Firebase determina a reserva e a revisão oficial. Disputar a reserva por gravação condicional com ETag. Validar nas regras o papel anterior à escrita, o escopo e a transição. Ao publicar, registrar histórico, avançar a revisão oficial e a geração e liberar a reserva na mesma gravação. Para checkpoints, incluir as pendências de retenção aplicáveis na operação atômica que abrange os registros afetados.

## Alternativas e motivos

Criar o grupo implicitamente ao gerar o mundo confundiria permissões de OWNER e ADMIN. Consultar e depois criar um arquivo de bloqueio no Drive deixaria uma janela para duas reservas.

## Consequências

Um conflito exige releitura. Uma resposta perdida exige reconciliação por identidade. O protocolo deve rejeitar escritas diretas indevidas e publicações de sessões antigas. A indisponibilidade do coordenador bloqueia novas reservas.

## Verificação

No emulador, testar concorrência, regras, respostas perdidas e invalidação (L07, CA02, CA07, CA21.2, CA65–CA65.2).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF03, RF27, RF62–RF63 · [Operações atômicas](../especificacao-minecraft-host-compartilhado.md#l034) · [Índice](README.md)
