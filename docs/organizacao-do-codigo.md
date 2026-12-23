# Minehost — Organização do código

**Alternativa C aprovada para o MVP.** Organizar o núcleo em pacotes funcionais independentes, com adaptadores externos separados. Cada funcionalidade define as interfaces de que precisa, conforme o [ADR 001](adr/001-arquitetura-hexagonal.md).

Os nomes abaixo identificam diretórios de desenvolvimento. A distribuição continua seguindo a [D27](adr/011-distribuicao.md).

## Estrutura do repositório

Usar um único módulo Go na raiz. Organizar o núcleo por funcionalidade e separar integrações por tecnologia. Cada executável monta apenas as dependências que usa. Criar os diretórios quando receberem código ou testes.

```text
.
├── go.mod
├── go.sum
├── Taskfile.yml
├── cmd/
│   ├── minehost/                # CLI com Cobra
│   ├── minehost-gui/            # Entrada Go, ponte Wails e configuração do projeto
│   │   └── frontend/            # SvelteKit estático, package.json e package-lock.json
│   ├── minehost-supervisor/     # Composição dos serviços Rede e Partida
│   └── minehost-worker/         # Entrada do JVM Worker
├── internal/
│   ├── session/                 # Reserva, transições, publicação e recuperação
│   ├── group/                   # Membros, convites, papéis e jogadores
│   ├── world/                   # Perfil, revisões e restauração
│   ├── storage/                 # Capacidade, retenção e limpeza
│   ├── network/                 # Estado e diagnóstico da rede
│   ├── supervisor/              # Ciclo de vida e coordenação dos serviços locais
│   ├── worker/                  # Controle do Java e proteção do salvamento
│   ├── client/                  # API Go compartilhada pela CLI e pela GUI
│   ├── ipc/                     # Transporte, autenticação e código Go gerado
│   ├── config/                  # Preferências locais em TOML
│   └── adapters/                # SQLite, Firebase, rclone, cofre e Tailscale
├── proto/
│   ├── supervisor/v1/           # Contrato entre cliente e supervisor
│   └── worker/v1/               # Contrato restrito entre supervisor e Worker
├── firebase/                    # Regras e configuração do emulador
├── tests/integration/           # Cenários que atravessam pacotes ou processos
├── packaging/                   # Recursos de distribuição por plataforma
└── docs/
```

## Onde implementar uma mudança

Cada pacote funcional reúne suas regras, casos de uso e interfaces de que precisa. Começar com arquivos no mesmo pacote. Extrair um subpacote quando houver uma responsabilidade independente. O [ADR 001](adr/001-arquitetura-hexagonal.md) orienta a separação entre regras e integrações.

- **Reserva de sessão.** Em M1A, colocar as transições em `internal/session/state.go`, o caso de uso em `reserve.go` e a interface do coordenador em `coordinator.go`. O coordenador simulado e o adaptador Firebase de M2A implementam a mesma interface.
- **Publicação.** O pacote `session` coordena a operação. O adaptador rclone verifica o objeto físico. O adaptador Firebase confirma a revisão lógica e a liberação condicional. O adaptador SQLite persiste as etapas locais.
- **Comandos e telas.** Cobra e a ponte Go do Wails chamam `internal/client`. O frontend usa a ponte. O cliente se comunica com o supervisor conforme o [ADR 009](adr/009-comunicacao-entre-processos.md). O supervisor autoriza a operação e chama o caso de uso.
- **Processos.** O supervisor controla Rede e Partida independentemente. O Worker mantém o controle local do Java durante uma queda do supervisor. Compartilhar o contrato de comunicação entre processos e manter cada implementação independente.
- **Plataformas.** Separar implementações específicas com arquivos como `transport_linux.go` e `transport_windows.go` dentro do pacote responsável. Manter regras de negócio comuns aos dois sistemas.

As dependências Go apontam dos adaptadores para as interfaces dos casos de uso. O núcleo desconhece Cobra, Wails, gRPC e os SDKs externos. Converter mensagens de transporte nos limites de cada processo. Manter o build de `./cmd/minehost` independente de npm, Wails e arquivos gerados pelo frontend. Confirmar o layout e a incorporação do frontend no ensaio de Wails.

## Crescimento por entrega

| Marco | Primeiros arquivos e validação |
|---|---|
| M1A | Módulo Go, Taskfile, configuração local, pacote `session`, coordenador simulado e teste de disputa em 100 rodadas. |
| M1B | Adaptador SQLite, diário e testes de retomada com dois diretórios temporários. |
| M2 | Grupos, capacidade, regras Firebase, cofre, adaptadores externos e testes de publicação. |
| M3 | Mundo, rede, contratos, IPC, cliente, CLI, supervisor e Worker. Validar a primeira partida pela CLI. |
| M4 | Ampliar recuperação e restauração. Adicionar Wails e SvelteKit em M4B e repetir a troca entre PCs. |
| M5 | Completar administração, armazenamento, paridade e empacotamento. |

Manter testes unitários em arquivos `*_test.go` ao lado do código e dados de exemplo em `testdata/`. Usar simulações locais ao teste até que vários cenários precisem compartilhá-las. Manter credenciais, mundos reais e dados de execução fora do controle de versão.

A [matriz de entregas](entregas-mvp.md#fluxo-dupla) define a ordem, os responsáveis e os critérios de aceitação. A dupla pode trabalhar no mesmo pacote em entregas sucessivas.

<a id="convencoes"></a>

## Convenções de desenvolvimento aprovadas

Usar inglês nos identificadores do código. Escrever comentários, documentação, textos da GUI, ajuda e mensagens da CLI em português. Preservar os nomes técnicos de comandos, opções e campos ao mencioná-los na interface.

### Go

Organizar os arquivos por responsabilidade dentro de cada pacote. Em `session`, por exemplo, manter a reserva em `reserve.go`, a publicação em `publish.go` e a recuperação em `recovery.go`. Agrupar tipos e funções que participam da mesma operação.

| Elemento | Convenção | Exemplos |
|---|---|---|
| Pacotes | Nomes curtos em minúsculas | `session`, `storage` |
| Arquivos | Minúsculas com palavras separadas por sublinhado | `reserve.go`, `reserve_test.go` |
| Tipos, funções e constantes | PascalCase para exportados e camelCase para internos | `session.State`, `Reserve`, `validateReservation`, `maxRetries` |
| Variáveis e parâmetros | camelCase para nomes locais, preservando siglas | `currentSession`, `groupID`, `serverURL` |
| Interfaces | Nome que expresse o comportamento | `Coordinator` |
| Testes | Prefixo `Test` seguido do comportamento | `TestReserveRejectsSecondHost` |

Evitar redundância com o nome do pacote. Por exemplo, usar `session.State` em vez de `session.SessionState`.

### SvelteKit e TypeScript

Usar PascalCase em componentes e tipos (`ServerStatus.svelte`, `SessionState`) e camelCase em funções e variáveis (`startServer`, `currentWorld`). Usar kebab-case em diretórios e arquivos TypeScript próprios (`server-status/`, `session-client.ts`). Respeitar os nomes especiais do SvelteKit, como `+page.svelte` e `+page.ts`. Concentrar o código compartilhado em `src/lib/` e importá-lo por `$lib`.

### Comentários e documentação

Documentar tipos e funções exportados. Em Go, começar o comentário pelo identificador. Explicar a intenção de escolhas pouco intuitivas e as regras de negócio, concorrência, recuperação e segurança que precisam ser preservadas. Evitar comentários que apenas descrevem a instrução seguinte.

```go
// Publish mantém a reserva até confirmar a publicação para impedir
// que outro host inicie a partida com uma revisão desatualizada.
```

### Commits

Adotar Conventional Commits simplificado, com tipo e escopo em inglês e descrição em português. Usar o escopo para identificar a área afetada. A dupla aplica a convenção sem exigir hooks ou ferramentas de validação.

| Tipo | Exemplo |
|---|---|
| Funcionalidade | `feat(session): implementar reserva exclusiva do grupo` |
| Correção | `fix(worker): recuperar o controle após queda do supervisor` |
| Testes | `test(storage): verificar integridade dos backups` |
| Documentação | `docs(adr): registrar a decisão de persistência local` |
| Refatoração | `refactor(client): simplificar conexão com o supervisor` |
| Manutenção | `chore(repo): atualizar arquivos ignorados pelo Git` |
| Compilação e dependências | `build(gui): configurar compilação do frontend` |
