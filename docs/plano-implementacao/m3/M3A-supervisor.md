# M3A — Supervisor, cliente e CLI

[Plano geral](../README.md) · [Marco M3](../03-partida-real.md) · [Demonstração](../03-partida-real.md#demonstracao)

**Estado** Em andamento · **Responsável atual** Augusto · **Inicial** Augusto

**Branch** `feat/supervisor` (base local `9b12e33` de `feat/acesso-pasta-drive`) · **Depende de** [M2B](../m2/M2B-drive.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Contrato e fluxo de estado validados localmente. IPC pendente |
| Windows · Vitor | Não executado |

## Escopo e tarefas

Supervisor, cliente Go, CLI com Cobra (D28.4), Tailscale e diagnóstico. Expor pela CLI a configuração de M2, inclusive colagem do convite. Permitir criar e selecionar mundo por ID com perfil padrão. Verificar elegibilidade e espaço antes da reserva. Testar a parada e a publicação de M2 com o Worker simulado até a integração em M3B.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF05, RF13–RF19, RF30, RF44–RF51, RF57–RF58, RF62, RF65–RF72
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA09, CA10, CA16, CA19, CA20, CA44, CA45, CA46, CA47, CA49, CA50, CA50.1, CA56, CA73, CA74, CA75, CA76, CA76.1
- [Riscos](../../riscos-seguranca.md) — SEC01, SEC02, SEC06, SEC07, SEC10

- [x] Preparar a [proposta inicial de L12](../../testes/m3a-supervisor.md) para o cliente e testar a retomada em memória do estado da instância.
- [ ] Completar L12 com adaptadores, mapeamento de erros, repetição após reautorização, compatibilidade e canal separado do Worker com Vitor. Detalhar concorrência e logs em L13.
- [ ] Executar L10 com Augusto e a dupla em dois PCs. Testar acesso pela tailnet do grupo, isolamento da LAN e de outro grupo, perda e retorno da rede.
- [ ] Implementar canais locais autenticados, identidade da instância, reconexão, retomada de eventos e deduplicação. Manter Rede e Partida independentes no supervisor.
- [ ] Conectar login, cofre, convites por colagem, seleção por ID, perfil padrão e elegibilidade. Expor pelo cliente Go e pela CLI Cobra com ajuda em português e validação antes do envio.
- [ ] Implementar diagnóstico e logs JSON Lines protegidos. Validar filtros, rotação, leitura após queda e limpeza com duas CLIs abertas. Manter diário e auditoria intactos.
- [ ] Usar Worker simulado para iniciar, parar, publicar e recuperar o controle. Introduzir task dev, task build e build da CLI sem Wails ou npm.

**Condição de conclusão** — A CLI coordena uma sessão simulada pelos canais locais. Perda de contato produz UNKNOWN e reconciliação. Fechar a interface preserva a sessão.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M3A · L12 inicial | Base `9b12e33` + alterações locais | Fedora 45 · Codex | RF44, RF46, RF50, RF51.1 e CA49 parciais | Estado inicial e eventos em sequência, retomada na mesma instância, sincronização após lacuna e troca de instância, cancelamento independente | Aprovado em memória | Buf 1.50.0 build, lint e format. `go fmt ./...`, `task check`, `go test -race ./...`, 20 repetições do pacote supervisor com detector de corrida, `go build ./...` e compilação do teste para Windows amd64 aprovados. Pendentes execução nativa Windows, IPC, integração e L08 de M2B |
