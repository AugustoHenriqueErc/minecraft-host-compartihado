# ADR 005 — Arquivos, checkpoints e retenção no Drive

> **Decisão posterior aprovada.** O [ADR 013](013-recuperacao-ultima-partida.md) substitui a restauração seletiva e a retenção de versões antigas pelo objetivo de recuperar apenas a última partida. Os trechos anteriores afetados permanecem como histórico documental. O novo contrato técnico ainda está pendente.

**Decisão aprovada para o MVP** · D09 · D16 · D20 · D21 · D26 · D30 · L03.2

## Contexto

Os hosts alternam entre contas com cotas e arquivos próprios. Uma transferência interrompida ou uma mudança de titular não deve alterar a identidade do progresso publicado.

## Decisão

Usar uma pasta privada do Meu Drive por grupo, rclone gerenciado e um cliente OAuth do proprietário com autorização individual. O host contribui com sua própria conta. Verificar capacidade local e remota antes de hospedar e reservar espaço para a publicação final.

Cada revisão e checkpoint tem UUIDv7 estável. Cada novo objeto recebe UUID independente e o Drive atribui o ID físico do arquivo. Conferir tamanho e SHA-256 por leitura remota antes de vincular a cópia. Agendar checkpoints a cada 15 minutos sem avançar a revisão oficial. O OWNER define retenção por mundo, inicialmente três checkpoints e duas revisões.

## Alternativas e motivos

Reutilizar um único ID para a revisão e o ZIP dificultaria substituir um envio incompleto. Armazenamento delegado (D21) e limpeza centralizada aumentariam a dependência de outras contas disponíveis e ficam após o MVP.

## Consequências

A limpeza depende do consentimento e da conta do titular. O espaço pode continuar ocupado. Revalidar proteções antes de apagar. Migrar uma cópia preserva autoria e identidade. Restaurar publica outra revisão. Acesso de editor fora do Minehost continua sendo um risco de confiança.

## Verificação

Interromper envio e publicação separadamente (L08). Conferir identidade, migração, ausência de duplicação e retenção segura (CA23.2, CA24.1, CA30, CA72.1, CA81–CA82).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF10–RF12, RF20.2, RF23–RF24, RF73–RF76 · [Política de armazenamento](../armazenamento-e-elegibilidade.md) · [Índice](README.md)
