# ADR 002 — Supervisor e controle do Java

**Decisão aprovada para o MVP** · D02 · D05 · D12 · D22 · D23 · D24 · L04.2

## Contexto

Fechar a janela ou perder o supervisor durante uma captura pode deixar o Java ativo. É preciso manter o controle do salvamento, identificar a JVM correta e evitar uma segunda instância.

## Decisão

Um supervisor local reúne Rede e Partida, com ciclos independentes. O mesmo executável Go inicia um JVM Worker por sessão. O Worker mantém o console e os logs do Java, com RCON desligado. Usar Java privado gerenciado e JAR oficial verificado. A prontidão exige processo ativo, conclusão nos logs, resposta administrativa e Server List Ping.

Acompanhar separadamente supervisor, vínculo do Worker, segurança, Minecraft e salvamento. Se o supervisor cair, o Worker invalida capturas incompletas, verifica a retomada do salvamento e mantém as proteções locais. Clientes e Worker compartilham até três tentativas automáticas de reinício em cinco minutos após queda confirmada.

## Alternativas e motivos

Ligar o console diretamente ao supervisor dificultaria recuperar o controle após sua queda. O Worker reduz esse risco. Seleção de Java externo (D23) e recuperação automática após perda do próprio Worker ficam fora do MVP.

## Consequências

A reassociação exige validação da instância, do Java, do diário e da reserva. Sem controle seguro, preservar os dados e orientar recuperação assistida. O Worker não publica no Drive nem libera a reserva. A comunicação local está no [ADR 009](009-comunicacao-entre-processos.md).

## Verificação

Nos ensaios L06 e L09, interromper uma captura, recuperar o supervisor mantendo a mesma JVM e recusar identidade divergente (CA40–CA42, CA50–CA53.3).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF07, RF33–RF43, RF51–RF55.1 · [Riscos SEC04–SEC06](../riscos-seguranca.md) · [Índice](README.md)
