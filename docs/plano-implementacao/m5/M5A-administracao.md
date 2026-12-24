# M5A — Administração e assistente

[Plano geral](../README.md) · [Marco M5](../05-distribuicao.md) · [Demonstração](../05-distribuicao.md#demonstracao)

**Estado** Não iniciada · **Responsável atual** Augusto · **Inicial** Augusto

**Branch** `feat/administracao` · **Depende de** [M4B](../m4/M4B-gui-partida.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Não executado |
| Windows · Vitor | Não executado |

## Escopo e tarefas

Completar a gestão de convites, jogadores e papéis de M2A. Integrar auditoria administrativa, assistente de partida, remoção e encerramento remoto. Integrar com os controles do Worker e testar escritas diretas.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF09, RF26–RF28, RF59–RF68, RF80
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA60, CA61, CA62, CA72, CA72.2, CA72.3, CA89, CA91
- [Riscos](../../riscos-seguranca.md) — SEC02, SEC05, SEC09, SEC11

- [ ] Completar convites, papéis, jogadores e auditoria. Repetir os cenários de M2A com remoção, rebaixamento, expiração e tentativas diretas no Firebase.
- [ ] Implementar pareamento do jogador, menu e pedidos de checkpoint e troca. Testar mensagens forjadas, concorrência, expiração, recusa e aprovação duplicada. Repetir CA63.
- [ ] Permitir solicitação de encerramento remoto por OWNER e ADMIN. Revalidar papel e sessão na execução automática pelo supervisor, sem aceite do host. Testar duplicação e perda do supervisor.
- [ ] Distinguir remoção de membro e de jogador. Testar remoção emergencial pelo OWNER durante publicação, bloqueio da reserva, readmissão e orientação sobre acessos externos.

**Condição de conclusão** — Cada papel só produz efeitos autorizados. A sessão revogada não publica nem libera a reserva. A auditoria respeita o grupo e não expõe dados privados.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M5A | — | — | — | — | Não executado | — |
