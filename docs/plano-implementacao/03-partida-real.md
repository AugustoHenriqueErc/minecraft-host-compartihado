# M3 — Primeira partida real

[Plano geral](README.md) · [Anterior — Publicação remota](02-publicacao-remota.md) · [Próximo — Troca entre PCs](04-troca-entre-pcs.md)

Antes da integração, concluir **L12**. Augusto define comandos, eventos, códigos de erro, cancelamento, repetição segura e compatibilidade do cliente. Vitor define o canal restrito do Worker. Exercitar exemplos de sucesso, falha e repetição em ambos. Para **L13**, Augusto detalha concorrência local, correlação, sigilo e coordenação da limpeza dos logs. Usar protótipos isolados para L10 antes de integrar a rede e L06 e L09 antes de depender do Worker real.

<a id="m3a"></a>

## M3A — Supervisor, cliente e CLI

**Responsável inicial** Augusto · **Branch** `feat/supervisor` · **Depende de** M2B

Supervisor, cliente Go, CLI com Cobra (D28.4), Tailscale e diagnóstico. Expor pela CLI a configuração de M2, inclusive colagem do convite. Permitir criar e selecionar mundo por ID com perfil padrão. Verificar elegibilidade e espaço antes da reserva. Testar a parada e a publicação de M2 com o Worker simulado até a integração em M3B.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF05, RF13–RF19, RF30, RF44–RF51, RF57–RF58, RF62, RF65–RF72
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA09, CA10, CA16, CA19, CA20, CA44, CA45, CA46, CA47, CA49, CA50, CA50.1, CA56, CA73, CA74, CA75, CA76, CA76.1
- [Riscos](../riscos-seguranca.md) — SEC01, SEC02, SEC06, SEC07, SEC10

- [ ] Executar L10 com Augusto e a dupla em dois PCs. Testar acesso pela tailnet do grupo, isolamento da LAN e de outro grupo, perda e retorno da rede.
- [ ] Implementar canais locais autenticados, identidade da instância, reconexão, retomada de eventos e deduplicação. Manter Rede e Partida independentes no supervisor.
- [ ] Conectar login, cofre, convites por colagem, seleção por ID, perfil padrão e elegibilidade. Expor pelo cliente Go e pela CLI Cobra com ajuda em português e validação antes do envio.
- [ ] Implementar diagnóstico e logs JSON Lines protegidos. Validar filtros, rotação, leitura após queda e limpeza com duas CLIs abertas. Manter diário e auditoria intactos.
- [ ] Usar Worker simulado para iniciar, parar, publicar e recuperar o controle. Introduzir task dev, task build e build da CLI sem Wails ou npm.

**Condição de conclusão** — A CLI coordena uma sessão simulada pelos canais locais. Perda de contato produz UNKNOWN e reconciliação. Fechar a interface preserva a sessão.

<a id="m3b"></a>

## M3B — JVM Worker e servidor real

**Responsável inicial** Vitor · **Branch** `feat/jvm-worker` · **Depende de** M3A

Java gerenciado, Worker, salvamento e recuperação do controle. Integrar com M3A para gerar o mundo, aplicar o perfil e a whitelist do grupo e verificar o espaço após a geração. Testar entrada autorizada e recusa de jogador fora da lista. Publicar a primeira revisão e testar a reabertura.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF02, RF04, RF07–RF10, RF21–RF23, RF32–RF43, RF52–RF55, RF61
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA12, CA24, CA25, CA29, CA35, CA36, CA37, CA38, CA39, CA40, CA41, CA42, CA51, CA52, CA53, CA53.1, CA53.2, CA53.3, CA78
- [Riscos](../riscos-seguranca.md) — SEC04, SEC05, SEC06, SEC08, SEC12

- [ ] Executar L06 com Vitor em servidor descartável. Restaurar uma captura íntegra, descartar uma interrompida e confirmar retomada do salvamento após queda do supervisor.
- [ ] Executar L09 com Vitor em ambos os sistemas. Recuperar o canal autenticado com um Worker de prova, rejeitar identidade divergente e conferir que nenhuma segunda JVM inicia.
- [ ] Gerenciar Java e JAR oficial verificados, respeitar a decisão do usuário sobre a EULA e iniciar um Worker por sessão. Implementar comandos tipados, evidências de prontidão e limites de reinício.
- [ ] Integrar o Worker ao supervisor. Criar mundo como OWNER ou ADMIN, conferir espaço após geração, aplicar a whitelist e testar entrada permitida e negada pela rede privada.
- [ ] Criar task test:minecraft e docs/testes/m3-partida-real.md. Capturar checkpoint, derrubar o supervisor, recuperar o controle, encerrar com segurança, publicar e reabrir.

**Condição de conclusão** — A partida real mantém uma única JVM durante a recuperação. A cópia válida reabre com o progresso esperado. Salvamento incerto exige recuperação e bloqueia publicação automática.

## Demonstração do marco

Pela CLI, criar um mundo descartável em grupo sem mundos como OWNER ou ADMIN. Verificar prontidão e whitelist na rede privada, capturar checkpoint e encerrar com publicação. Recuperar o supervisor sem criar outra JVM.

## Registro de execução

Adicionar uma linha por execução e sistema. Atualizar o [acompanhamento geral](README.md) e vincular o roteiro correspondente.

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M3A | — | — | — | — | Não executado | — |
| M3B | — | — | — | — | Não executado | — |
