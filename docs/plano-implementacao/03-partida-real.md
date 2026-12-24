# M3 — Primeira partida real

[Plano geral](README.md) · [Anterior — Publicação remota](02-publicacao-remota.md) · [Próximo — Troca entre PCs](04-troca-entre-pcs.md)

Antes da integração, concluir **L12**. Augusto define comandos, eventos, códigos de erro, cancelamento, repetição segura e compatibilidade do cliente. Vitor define o canal restrito do Worker. Exercitar exemplos de sucesso, falha e repetição em ambos. Para **L13**, Augusto detalha concorrência local, correlação, sigilo e coordenação da limpeza dos logs. Usar protótipos isolados para L10 antes de integrar a rede e L06 e L09 antes de depender do Worker real.

## Entregas

<a id="m3a"></a>

- [M3A · Supervisor, cliente e CLI](m3/M3A-supervisor.md)

<a id="m3b"></a>

- [M3B · JVM Worker e servidor real](m3/M3B-jvm-worker.md)

<a id="demonstracao"></a>

## Demonstração do marco

Pela CLI, criar um mundo descartável em grupo sem mundos como OWNER ou ADMIN. Verificar prontidão e whitelist na rede privada, capturar checkpoint e encerrar com publicação. Recuperar o supervisor sem criar outra JVM.
