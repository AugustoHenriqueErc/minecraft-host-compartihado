# Minehost

Hospedagem alternada de um mundo Minecraft Java Edition entre computadores Fedora e Windows.

**M2A em desenvolvimento.** O núcleo Go testa reservas simuladas e retomada com SQLite. O [ensaio L07](docs/testes/l07-firebase.md) verifica a disputa separadamente nos emuladores Firebase. O aplicativo, a integração com Minecraft e os instaladores ainda estão previstos para os próximos marcos.

[Plano de implementação](docs/plano-implementacao/README.md) · [Especificação](docs/especificacao-minecraft-host-compartilhado.md) · [Guia de uso previsto](docs/guia-minehost.md)

## Como a troca deve funcionar

1. Augusto hospeda no Fedora, constrói uma casa e deixa três diamantes no baú.
2. Ao encerrar, o Minehost salva o mundo, envia a cópia ao Drive e confirma a publicação no Firebase. Augusto espera **Publicado e liberado** antes de desligar o computador.
3. Vitor assume no Windows, retira um diamante e publica a sessão. Na próxima partida no Fedora, o baú tem dois diamantes e cada jogador conserva seu inventário.

O grupo só pode ter uma hospedagem ativa. Uma queda de rede pode deixar o host anterior gravando o mundo. Se houver dúvida, a reserva permanece protegida até a reconciliação ou recuperação assistida.

## Arquitetura prevista

| Componente | Responsabilidade |
|---|---|
| CLI em Go com Cobra e GUI com Wails, SvelteKit e TypeScript | Usar o mesmo cliente Go para comandar e acompanhar operações |
| Supervisor | Coordenar rede, sessão, checkpoints e publicação mesmo com as interfaces fechadas |
| JVM Worker | Controlar o servidor dedicado Minecraft Java Vanilla 26.4 e proteger o salvamento |
| SQLite e TOML | Manter o diário local de recuperação e as preferências da instalação |
| Firebase e Google Drive via rclone | Coordenar acesso, reservas e revisões e armazenar as cópias verificadas |
| Tailscale | Restringir o acesso à rede privada do grupo |

Consulte o [diagrama de responsabilidades](docs/diagramas/responsabilidades.md) e os [12 registros de decisões arquiteturais](docs/adr/README.md).

## Começar a desenvolver

Comece pela [preparação](docs/plano-implementacao/00-preparacao.md). A primeira entrega testa a disputa entre dois hosts simulados, sem contas externas, servidor Minecraft ou segundo PC. Use Go 1.25 ou superior e Task v3. A primeira execução baixa os módulos Go.

```sh
task setup
task check
go build ./...
```

Para formatar, use `task fmt`. Consulte o [roteiro reproduzível de M1](docs/testes/m1-troca-simulada.md) para testar a concorrência. Para executar o ensaio opcional do Firebase com Node.js, npm e Java, use `task test:firebase`. O teste usa contas fictícias e serviços locais. As demais tarefas do Taskfile serão introduzidas por etapa.

A dupla trabalha em uma entrega por vez. Augusto valida no Fedora e Vitor no Windows. Quem termina a entrega testa, integra localmente e envia a atualização da main. Consulte o [fluxo de trabalho](docs/entregas-mvp.md#fluxo-dupla) e as [instruções para agentes](AGENTS.md).

## Documentação

| Objetivo | Referência |
|---|---|
| Entender escopo e aceitação | [Requisitos e critérios](docs/especificacao-minecraft-host-compartilhado.md) · [Matriz de entregas](docs/entregas-mvp.md) |
| Implementar e validar | [Organização do código](docs/organizacao-do-codigo.md) · [Testes e simuladores](docs/testes/README.md) · [Ensaios pendentes](docs/decisoes-pendentes.md) |
| Consultar regras de operação | [Permissões](docs/matriz-permissoes.md) · [Armazenamento](docs/armazenamento-e-elegibilidade.md) · [Rede](docs/rede-tailscale.md) |
| Investigar riscos | [Riscos de segurança](docs/riscos-seguranca.md) · [Recuperação e publicação](docs/adr/007-exclusividade-e-recuperacao.md) |

Use mundos descartáveis nos testes. Preserve credenciais e dados pessoais fora do repositório. O uso do mundo principal depende da validação da troca e da recuperação nos dois sistemas.
