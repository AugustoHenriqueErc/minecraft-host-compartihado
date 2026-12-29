# M5C — Paridade e validação integrada

[Plano geral](../README.md) · [Marco M5](../05-distribuicao.md) · [Demonstração](../05-distribuicao.md#demonstracao)

**Estado** Não iniciada · **Responsável atual** Vitor · **Inicial** Vitor

**Branch** `feat/paridade` · **Depende de** [M5B](M5B-mundos-armazenamento.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Não executado |
| Windows · Vitor | Não executado |

## Escopo e tarefas

Completar fluxos GUI e equivalentes CLI com M5A e M5B. Conferir D11 e CA43.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF15, RF37, RF44–RF49, RF58–RF62, RF69, RF77–RF81
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA43
- [Riscos](../../riscos-seguranca.md) — SEC04, SEC10

- [ ] Montar uma tabela de operações da GUI com comando ou opção equivalente, papel, entradas, efeito, evento e erro esperado. Incluir administração, recuperação da última partida e limpeza autorizada conforme o [ADR 013](../../adr/013-recuperacao-ultima-partida.md), sem histórico selecionável ou limites de quantidade.
- [ ] Completar lacunas das interfaces com o cliente compartilhado. Repetir convites, permissões e os fluxos de M5A e M5B inteiramente pela GUI e depois pela CLI.
- [ ] Repetir CA86.1 com parada remota, cancelamento e perda de rede. Conferir a CLI sem GUI e as mesmas preferências após edição manual.
- [ ] Criar task test:e2e para cenários automatizados sob demanda. Relacionar os cenários restantes aos roteiros manuais e identificar pendências por sistema.

**Condição de conclusão** — CA43 demonstra resultados equivalentes para sucesso e recusa, com os mesmos efeitos e códigos. A CLI pode manter comandos adicionais de diagnóstico.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M5C | — | — | — | — | Não executado | — |
