# Minehost — Responsabilidades no MVP

O diagrama mostra uma partida no PC do host. CLI e GUI incorporam o mesmo cliente. Rede e Partida têm ciclos independentes dentro de um único supervisor. O JVM Worker e o servidor Java são processos separados.

![Responsabilidades dos processos e serviços do Minehost](arquitetura.svg)

A seta tracejada representa a recuperação após queda confirmada. O Worker pode iniciar o supervisor, mas só devolve o controle após a validação da sessão. O limite conjunto com os clientes é de três tentativas em cinco minutos.

## O que continua funcionando durante uma falha

| Evento | Comportamento |
|---|---|
| CLI e GUI fechadas | O supervisor mantém as tarefas ativas. O Worker continua gerenciando o Java. |
| Supervisor indisponível | O Worker protege o salvamento local. Agendamento de checkpoints e publicação aguardam recuperação. |
| Tailscale indisponível | Rede sinaliza a perda de conectividade. Partida mantém a reserva. |
| Worker indisponível | O supervisor preserva os arquivos e a reserva e orienta recuperação assistida. |
| Troca de host | O próximo PC só assume após publicação verificada e liberação da reserva. |

[Diagrama em Mermaid](arquitetura.mmd) · [Especificação](../especificacao-minecraft-host-compartilhado.md)
