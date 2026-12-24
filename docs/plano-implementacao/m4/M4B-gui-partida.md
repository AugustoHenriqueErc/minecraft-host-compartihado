# M4B — GUI de partida

[Plano geral](../README.md) · [Marco M4](../04-troca-entre-pcs.md) · [Demonstração](../04-troca-entre-pcs.md#demonstracao)

**Estado** Não iniciada · **Responsável atual** Vitor · **Inicial** Vitor

**Branch** `feat/gui-partida` · **Depende de** [M4A](M4A-troca-host.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Não executado |
| Windows · Vitor | Não executado |

## Escopo e tarefas

Usar o grupo e o mundo preparados pela CLI. Implementar Início, Rede, Partida, logs e acompanhamento de operações em SvelteKit com TypeScript no Wails (D28.5). Usar o mesmo cliente de M4A. Aplicar D28.5.1–D28.5.4 e validar a instalação com `npm ci` nas duas plataformas.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF14–RF17, RF37, RF44–RF49, RF58, RF71–RF72
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA17, CA18, CA18.1, CA34
- [Riscos](../../riscos-seguranca.md) — SEC06, SEC10

- [ ] Validar o protótipo de Wails indicado no início do marco. Integrar frontend estático SvelteKit com TypeScript, dependências da D28.5 e package-lock.json. Rodar npm ci nos dois sistemas.
- [ ] Ligar a ponte Go ao mesmo cliente da CLI. Mostrar os estados de Início, Rede, Partida, operações em curso e dados desatualizados. Usar inicialmente o grupo preparado pela CLI.
- [ ] Implementar abas de logs, filtros, pausa, cópia e histórico após queda. Comparar códigos de erro e ações sugeridas nas duas interfaces.
- [ ] Completar o ensaio D11.3 com dados reais de teste. Alternar CLI e GUI durante a troca, fechar e reabrir a janela e repetir o teste da CLI sem GUI. Registrar dependências de empacotamento.

**Condição de conclusão** — A troca funciona nos dois sentidos usando as duas interfaces. O pacote de prova carrega rotas e eventos sem servidor de desenvolvimento. A partida continua com a GUI fechada.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M4B | — | — | — | — | Não executado | — |
