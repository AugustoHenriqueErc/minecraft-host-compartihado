# Trabalhar no Minehost

Estas instruções valem para todo o repositório. Responda em português. Respeite o escopo solicitado e preserve alterações existentes da dupla.

## Antes de editar

1. Confira `git status --short --branch`. Identifique a entrega solicitada no [plano](docs/plano-implementacao/README.md) e leia o arquivo da entrega e a página do marco. Para trabalho documental, consulte apenas as fontes pertinentes.
2. Confira os IDs na [especificação](docs/especificacao-minecraft-host-compartilhado.md), na [matriz L05](docs/entregas-mvp.md) e nos [ADRs](docs/adr/README.md). O plano organiza a execução. A especificação define o comportamento e a matriz atribui critérios e responsáveis.
3. Apresente um plano curto para mudanças de implementação. Registre premissas e sinalize conflitos que alterem uma decisão aprovada. Detalhe L11–L13 na etapa correspondente. Um ensaio pendente deve aparecer como pendente.

## Implementação

- Siga as [convenções](docs/organizacao-do-codigo.md). Identificadores em inglês, comentários, documentação e interface em português. Arquivos por responsabilidade, pacotes funcionais independentes e adaptadores externos separados.
- Use um módulo Go. Defina interfaces no consumidor e injete implementações por construtores. Mantenha Firebase, SQLite, gRPC, Cobra e Wails fora das regras de negócio. CLI e GUI usam o mesmo cliente Go. Preserve o build independente da CLI.
- Preserve o isolamento por projeto e grupo, uma hospedagem por instalação e uma por grupo. Valide identidade, papel e reserva nas fronteiras responsáveis. Não confie apenas nas verificações da interface.
- Registre a intenção no diário antes dos efeitos. Reconcilie respostas perdidas antes de repetir uma operação. Nunca libere uma reserva por timeout, saída do cliente ou perda de rede. Proteja a última cópia válida.
- Mantenha erros reconhecíveis em Go e códigos estáveis para as interfaces. Redija logs sem segredos. O diário SQLite, a auditoria e os logs técnicos têm finalidades distintas.

## Validação

- Confira os arquivos existentes antes de executar comandos. Enquanto o repositório tiver apenas documentação, confira links, âncoras, IDs e `git diff --check`. Confira também arquivos novos, que o diff padrão omite.
- Com o módulo Go disponível, use `go fmt ./...`, `go vet ./...` e `go test ./...` no desenvolvimento. Execute `go test -race ./...` quando suportado. Use `task check` quando implementado e compile os componentes alterados. Em M4B, execute `npm ci` no frontend com o lockfile versionado.
- Siga a [estratégia de testes](docs/testes/README.md). Prefira testes reproduzíveis com relógio controlável e diretórios temporários. Execute integrações externas apenas quando solicitadas e com recursos de teste autorizados. Sem ambiente real, use simuladores e registre a limitação.
- Não aceite a EULA pelo usuário, crie recursos externos por conta própria ou altere mundos reais. Não versione credenciais, links autenticados, bancos locais, backups ou dados pessoais.
- Registre o que foi executado, resultados, commit testado quando disponível e pendências por plataforma. Não declare o segundo sistema validado por inferência. Ao mudar comportamento aprovado, mantenha especificação, guia, ADRs e testes pertinentes sincronizados.

## Entrega

Registre o andamento somente no arquivo da entrega em `docs/plano-implementacao/mN/`. Atualize ali o responsável atual, a branch, o estado, as tarefas, os commits e a validação por sistema. Preserve o histórico e o responsável inicial nas transferências. Reserve o índice geral e as páginas dos marcos para mudanças de estrutura, dependências ou instruções comuns. Atualize os roteiros de teste e demais documentos técnicos pertinentes quando o trabalho exigir.

Siga o [fluxo sequencial](docs/entregas-mvp.md#fluxo-dupla). Preserve a branch recebida em uma passagem de trabalho. Use Conventional Commits com descrição em português. Não abra PRs nem configure GitHub Actions. Execute commit, merge, push ou publicação apenas quando o pedido abranger essas ações. Ao integrar, atualize a main por fast-forward, use merge local com `--no-ff`, valide a integração e nunca force o push.
