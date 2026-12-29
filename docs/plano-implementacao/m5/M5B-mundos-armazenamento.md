# M5B — Mundos, cotas e retenção

[Plano geral](../README.md) · [Marco M5](../05-distribuicao.md) · [Demonstração](../05-distribuicao.md#demonstracao)

**Estado** Não iniciada · **Responsável atual** Vitor · **Inicial** Vitor

**Branch** `feat/mundos-armazenamento` · **Depende de** [M5A](M5A-administracao.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Não executado |
| Windows · Vitor | Não executado |

## Escopo e tarefas

Completar perfis de mundo e gestão de cotas. Implementar proteção da cópia oficial atual e do último checkpoint válido, migração e limpeza autorizada conforme o ADR 013. Integrar com as permissões de M5A e o armazenamento de M2B.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF04, RF12, RF20, RF23, RF29–RF31, RF68, RF73–RF81
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA23.1, CA32a, CA72.1, CA80, CA81, CA82, CA83, CA84, CA85, CA87, CA88, CA90
- [Riscos](../../riscos-seguranca.md) — SEC08, SEC09, SEC11, SEC12

- [ ] Completar perfis básicos e avançados, confirmação de Hardcore, memória e visão locais. Repetir CA23 em dois mundos e rejeitar restauração cruzada.
- [ ] Implementar alertas de capacidade e suspensão de checkpoints. Revalidar cota antes dos efeitos e testar a alternância de titular com o PC anterior desligado.
- [ ] Preservar a cópia oficial atual e o último checkpoint válido; migrar objetos após verificação e retomar limpeza autorizada. Repetir CA23.2 e CA82 com falha de substituição e proteção concorrente. CA81 permanece como referência da decisão substituída pelo [ADR 013](../../adr/013-recuperacao-ultima-partida.md); não implementar limites configuráveis de quantidade.
- [ ] Testar arquivamento, reativação e exclusão permanente após confirmação. Somente OWNER autoriza exclusão manual de backups. Cancelar se a cópia voltar a ser protegida.

**Condição de conclusão** — A migração válida mantém a revisão lógica. Hash divergente conserva a referência anterior. Limpeza e cancelamento preservam as cópias protegidas e o saldo só muda após confirmação.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M5B | — | — | — | — | Não executado | — |
