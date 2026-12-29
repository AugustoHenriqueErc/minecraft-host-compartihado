# M4A — Troca e recuperação pela CLI

[Plano geral](../README.md) · [Marco M4](../04-troca-entre-pcs.md) · [Demonstração](../04-troca-entre-pcs.md#demonstracao)

**Estado** Não iniciada · **Responsável atual** Augusto · **Inicial** Augusto

**Branch** `feat/troca-host` · **Depende de** [M3B](../m3/M3B-jvm-worker.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Não executado |
| Windows · Vitor | Não executado |

## Escopo e tarefas

Troca pela CLI, recuperação da última partida e falhas entre PCs (ADR 013). Usar a cota do novo host, preservar os inventários e reaplicar a whitelist atual após restauração. Expor progresso e comandos pelo cliente Go.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF05–RF12, RF20–RF24, RF49, RF80
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA01, CA06, CA08, CA23, CA32.1, CA63, CA86, CA86.1
- [Riscos](../../riscos-seguranca.md) — SEC05, SEC07, SEC09, SEC12

- [ ] Seguir o roteiro da casa e do baú com perfil padrão. Preparar duas instalações e dois jogadores, verificando revisão base e cota de cada novo host.
- [ ] Implementar troca com contagem regressiva, cancelamento pelo host e acompanhamento da publicação. Expor eventos e comandos pelo cliente Go.
- [ ] Interromper envio e confirmação em momentos diferentes. Testar reinício do host antigo após avanço do novo, isolamento de cópia divergente e recuperação assistida autorizada.
- [ ] Recuperar a última partida sob reserva conforme o [ADR 013](../../adr/013-recuperacao-ultima-partida.md), preferindo o salvamento validado no host original ou, se indisponível, o último checkpoint remoto verificado com confirmação de possível perda. Reaplicar a whitelist atual. Registrar em docs/testes/m4-troca-entre-pcs.md a ida e a volta com o PC anterior desligado após publicação.

**Condição de conclusão** — Fedora → Windows → Fedora conserva dimensões, inventários e dois dos três diamantes iniciais após retirar um. O segundo host não assume durante envio pendente.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M4A | — | — | — | — | Não executado | — |
