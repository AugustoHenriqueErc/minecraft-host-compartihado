# M4 — Troca entre PCs

[Plano geral](README.md) · [Anterior — Primeira partida real](03-partida-real.md) · [Próximo — Distribuição do MVP](05-distribuicao.md)

Começar pela [troca manual](../guia-minehost.md#conferir-o-progresso-na-primeira-troca). Entre M4A e a implementação de M4B, Vitor executa a prova de Wails em Fedora e Windows com uma rota estática, chamada Go e eventos simulados. Recarregar o pacote de prova sem servidor de desenvolvimento. Completar os fluxos integrados em M4B e repetir com o instalador em M5D.

<a id="m4a"></a>

## M4A — Troca e recuperação pela CLI

**Responsável inicial** Augusto · **Branch** `feat/troca-host` · **Depende de** M3B

Troca pela CLI, recuperação, restauração e falhas entre PCs. Usar a cota do novo host, preservar os inventários e reaplicar a whitelist atual após restauração. Expor progresso e comandos pelo cliente Go.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF05–RF12, RF20–RF24, RF49, RF80
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA01, CA06, CA08, CA23, CA32.1, CA63, CA86, CA86.1
- [Riscos](../riscos-seguranca.md) — SEC05, SEC07, SEC09, SEC12

- [ ] Seguir o roteiro da casa e do baú com perfil padrão. Preparar duas instalações e dois jogadores, verificando revisão base e cota de cada novo host.
- [ ] Implementar troca com contagem regressiva, cancelamento pelo host e acompanhamento da publicação. Expor eventos e comandos pelo cliente Go.
- [ ] Interromper envio e confirmação em momentos diferentes. Testar reinício do host antigo após avanço do novo, isolamento de cópia divergente e recuperação assistida autorizada.
- [ ] Restaurar cópia em nova revisão sob reserva. Reaplicar a whitelist atual. Registrar em docs/testes/m4-troca-entre-pcs.md a ida e a volta com o PC anterior desligado após publicação.

**Condição de conclusão** — Fedora → Windows → Fedora conserva dimensões, inventários e dois dos três diamantes iniciais após retirar um. O segundo host não assume durante envio pendente.

<a id="m4b"></a>

## M4B — GUI de partida

**Responsável inicial** Vitor · **Branch** `feat/gui-partida` · **Depende de** M4A

Usar o grupo e o mundo preparados pela CLI. Implementar Início, Rede, Partida, logs e acompanhamento de operações em SvelteKit com TypeScript no Wails (D28.5). Usar o mesmo cliente de M4A. Aplicar D28.5.1–D28.5.4 e validar a instalação com `npm ci` nas duas plataformas.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF14–RF17, RF37, RF44–RF49, RF58, RF71–RF72
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA17, CA18, CA18.1, CA34
- [Riscos](../riscos-seguranca.md) — SEC06, SEC10

- [ ] Validar o protótipo de Wails indicado no início do marco. Integrar frontend estático SvelteKit com TypeScript, dependências da D28.5 e package-lock.json. Rodar npm ci nos dois sistemas.
- [ ] Ligar a ponte Go ao mesmo cliente da CLI. Mostrar os estados de Início, Rede, Partida, operações em curso e dados desatualizados. Usar inicialmente o grupo preparado pela CLI.
- [ ] Implementar abas de logs, filtros, pausa, cópia e histórico após queda. Comparar códigos de erro e ações sugeridas nas duas interfaces.
- [ ] Completar o ensaio D11.3 com dados reais de teste. Alternar CLI e GUI durante a troca, fechar e reabrir a janela e repetir o teste da CLI sem GUI. Registrar dependências de empacotamento.

**Condição de conclusão** — A troca funciona nos dois sentidos usando as duas interfaces. O pacote de prova carrega rotas e eventos sem servidor de desenvolvimento. A partida continua com a GUI fechada.

## Demonstração do marco

Executar a troca nos dois sentidos entre Fedora e Windows. Alternar CLI e GUI, interromper o envio, retomar e comparar mundo e inventários.

## Registro de execução

Adicionar uma linha por execução e sistema. Atualizar o [acompanhamento geral](README.md) e vincular o roteiro correspondente.

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M4A | — | — | — | — | Não executado | — |
| M4B | — | — | — | — | Não executado | — |
