# M3B — JVM Worker e servidor real

[Plano geral](../README.md) · [Marco M3](../03-partida-real.md) · [Demonstração](../03-partida-real.md#demonstracao)

**Estado** Não iniciada · **Responsável atual** Vitor · **Inicial** Vitor

**Branch** `feat/jvm-worker` · **Depende de** [M3A](M3A-supervisor.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Não executado |
| Windows · Vitor | Não executado |

## Escopo e tarefas

Java gerenciado, Worker, salvamento e recuperação do controle. Integrar com M3A para gerar o mundo, aplicar o perfil e a whitelist do grupo e verificar o espaço após a geração. Testar entrada autorizada e recusa de jogador fora da lista. Publicar a primeira revisão e testar a reabertura.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF02, RF04, RF07–RF10, RF21–RF23, RF32–RF43, RF52–RF55, RF61
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA12, CA24, CA25, CA29, CA35, CA36, CA37, CA38, CA39, CA40, CA41, CA42, CA51, CA52, CA53, CA53.1, CA53.2, CA53.3, CA78
- [Riscos](../../riscos-seguranca.md) — SEC04, SEC05, SEC06, SEC08, SEC12

- [ ] Executar L06 com Vitor em servidor descartável. Restaurar uma captura íntegra, descartar uma interrompida e confirmar retomada do salvamento após queda do supervisor.
- [ ] Executar L09 com Vitor em ambos os sistemas. Recuperar o canal autenticado com um Worker de prova, rejeitar identidade divergente e conferir que nenhuma segunda JVM inicia.
- [ ] Gerenciar Java e JAR oficial verificados, respeitar a decisão do usuário sobre a EULA e iniciar um Worker por sessão. Implementar comandos tipados, evidências de prontidão e limites de reinício.
- [ ] Integrar o Worker ao supervisor. Criar mundo como OWNER ou ADMIN, conferir espaço após geração, aplicar a whitelist e testar entrada permitida e negada pela rede privada.
- [ ] Criar task test:minecraft e docs/testes/m3-partida-real.md. Capturar checkpoint, derrubar o supervisor, recuperar o controle, encerrar com segurança, publicar e reabrir.

**Condição de conclusão** — A partida real mantém uma única JVM durante a recuperação. A cópia válida reabre com o progresso esperado. Salvamento incerto exige recuperação e bloqueia publicação automática.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M3B | — | — | — | — | Não executado | — |
