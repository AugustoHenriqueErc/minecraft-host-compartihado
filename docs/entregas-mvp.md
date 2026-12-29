# Minehost — Estratégia de entregas do MVP (L05 aprovada)

> **Decisão posterior aprovada.** O [ADR 013](adr/013-recuperacao-ultima-partida.md) substitui a restauração seletiva e a retenção de versões antigas pelo objetivo de recuperar apenas a última partida. Os trechos anteriores afetados permanecem como histórico documental. O contrato de hospedagem C4 está no [ADR 004](adr/004-coordenacao-firebase.md#c4-publicacao). Os critérios de reconciliação devem considerar isolamento após avanço por outra sessão, conforme ADR 013. A integração completa e a validação real permanecem pendentes.

## L05.1 — Desenvolvimento híbrido incremental (C)

Construir uma base mínima testável e integrar cedo a troca de host. Depois entregar funcionalidades completas, incluindo diagnóstico, recuperação e testes. A primeira integração deve descobrir erros de concorrência e retomada antes de depender de contas reais, Minecraft ou dois PCs. Esta decisão orienta o plano geral da D29. Os critérios vêm da [especificação](especificacao-minecraft-host-compartilhado.md) e os riscos do [registro de segurança](riscos-seguranca.md).

## L05.2 — Ordem e dependências

| Marco | Depende de | Demonstração necessária para concluir |
|---|---|---|
| M1 — Troca simulada | Contrato de sessão, esquema inicial do diário (L11) e serialização local (L13) | Dois hosts simulados usam SQLite separado, arquivos temporários e adaptadores simulados para coordenador, armazenamento e Minecraft. Demonstrar a disputa e as duas falhas descritas abaixo. |
| M2 — Publicação remota | M1, L07 em M2A e L08 em M2B | Criar grupo, aceitar convite com outra conta e confirmar acesso separado ao Drive. Com arquivos de teste, reservar no Firebase, enviar ao Drive, verificar e publicar. O segundo host lê a revisão. Recuperar uma interrupção sem duplicar a publicação. |
| M3 — Primeira partida real | M1, M2, L06, L09, L10 e contrato local L12 | Pela CLI, criar um mundo descartável em grupo sem mundos como OWNER ou ADMIN. Verificar prontidão e whitelist na rede privada, capturar checkpoint e encerrar com publicação. Recuperar o supervisor sem criar outra JVM. |
| M4 — Troca real | M3 e ensaio de Wails antes de M4B (D11.3) | Executar a troca nos dois sentidos entre Fedora e Windows. Alternar CLI e GUI, interromper o envio, retomar e comparar mundo e inventários. |
| M5 — MVP distribuível | M4, funcionalidades restantes, D27 e tarefas de empacotamento da D28.6 | Validar instalação limpa, administração, recuperação da última partida, limpeza autorizada e paridade. Executar a CLI sem GUI e repetir a troca com os artefatos de distribuição. |

**Prova de M1.** Disputar a reserva em 100 rodadas com início sincronizado. Em cada uma, só um host vence e inicia o servidor simulado. Interromper um envio antes da publicação e confirmar que B permanece bloqueado. Em outro teste, perder a resposta depois da publicação de A. B pode reservar após a liberação confirmada no coordenador. Ao reiniciar, A reconhece a publicação sem repetir efeitos nem alterar a reserva de B.

<a id="d281"></a>

**Testes em Go (D28.1).** Usar `testing` e adaptadores simulados próprios desde a primeira integração. Aplicar a [estratégia de testes e simuladores](testes/README.md).

- **M1A.** Simular dois hosts com uma barreira de início em cada uma das 100 rodadas da CA02. Conferir o vencedor, a reserva e a ausência de uma segunda inicialização.
- **M1B.** Usar um SQLite real por instalação em diretórios temporários. Reabrir o diário após falha simulada e verificar que o host antigo não duplica a publicação nem altera a reserva atual (CA21.1 e CA48).
- **Integração.** Controlar o relógio nos testes das esperas de 5, 15 e 45 segundos (CA21.3). Reutilizar os cenários de coordenação contra o emulador Firebase na L07.

Incluir os [ensaios L06–L10 e Wails](decisoes-pendentes.md#ensaios-a-prever-no-plano) na sequência de trabalho desde M1, antes das entregas que dependem dos resultados. Augusto conduz L07, L08 e L10, Vitor conduz L06, L09 e Wails. A dupla executa os cenários de dois PCs. Registrar resultado antes de depender da solução e revisar a decisão afetada em caso de falha. A simulação cobre a lógica de M1. A validação real de cada integração continua pendente até o ensaio correspondente.

<a id="fluxo-dupla"></a>

## L05.3 — Desenvolvimento sequencial e validação cruzada (D28.3 e D29.1)

Aplicar as [convenções de código e commits](organizacao-do-codigo.md#convencoes) desde M1A. Seguir a ordem da tabela, com **uma funcionalidade em desenvolvimento por vez**. O responsável inicial é uma previsão. Augusto e Vitor podem assumir a entrega um do outro ou concluir várias seguidas, sem alternância obrigatória. Atualizar o responsável no plano antes de começar para evitar trabalho duplicado. Se a troca ocorrer no meio da entrega, compartilhar a branch com os commits existentes e indicar o que falta. Quem concluir assume os testes e o merge.

1. Atualizar a `main` local com `git pull --ff-only origin main`. Criar a branch temporária indicada ou continuar a branch recebida.
2. Implementar a funcionalidade e testar no próprio ambiente. Para código Go, usar `go fmt ./...`, `go vet ./...` e `go test ./...`. Incluir a compilação e os testes específicos da entrega. Executar `go test -race ./...` quando o ambiente permitir.
3. O autor atualiza a `main`, integra a branch localmente com `git merge --no-ff NOME_DA_BRANCH`, resolve conflitos e valida o resultado integrado antes de executar `git push origin main`. Se o remoto avançar, incorporar as mudanças, testar novamente e repetir o push sem forçar. Encerrar a branch após o push bem-sucedido. Revisão pela dupla é opcional. O MVP dispensa pull requests e GitHub Actions.
4. Registrar junto à entrega o commit publicado, testes realizados, resultado por sistema e pendências. Augusto valida no Fedora e Vitor no Windows, independentemente de quem escreveu a funcionalidade. Ao receber a vez, atualizar a `main` e testar as entregas ainda pendentes no próprio sistema.
5. Quem encontrar um problema de compatibilidade pode corrigi-lo em commit separado e repetir os testes. Discutir alterações arquiteturais em dupla. Resolver falhas que bloqueiam a próxima funcionalidade antes de prosseguir. Se o mesmo autor continuar, manter a validação do outro sistema pendente até que ela ocorra. Um push bem-sucedido indica integração, sem comprovar compatibilidade nos dois ambientes.

| ID e branch | Responsável inicial | Entrega e integração |
|---|---|---|
| M1A · `feat/reserva` | Augusto | Máquina de estados, exclusividade e coordenador simulado. Define o contrato de reserva e publicação usado por M1B. |
| M1B · `feat/diario` | Vitor | Diário, arquivos temporários e retomada. Define os registros de intenção e resultado. Integrar com M1A nas duas falhas de M1. |
| M2A · `feat/firebase` | Augusto | Autenticação com cofre, criação do grupo, emissão e aceite explícito de convite como OPERATOR, cadastro separado de jogadores por OWNER ou ADMIN e regras de reserva e publicação. Testar permissões e disputa no emulador com armazenamento simulado. |
| M2B · `feat/drive` | Vitor | Download e verificação do rclone privado, integração com o cofre de M2A, acesso à pasta, cotas, espaço, integridade e retomada. Integrar com M2A e publicar a referência somente após verificar o objeto. Proteger a última cópia válida. |
| M3A · `feat/supervisor` | Augusto | Supervisor, cliente Go, CLI com Cobra (D28.4), Tailscale e diagnóstico. Expor pela CLI a configuração de M2, inclusive colagem do convite. Permitir criar e selecionar mundo por ID com perfil padrão. Verificar elegibilidade e espaço antes da reserva. Testar a parada e a publicação de M2 com o Worker simulado até a integração em M3B. |
| M3B · `feat/jvm-worker` | Vitor | Java gerenciado, Worker, salvamento e recuperação do controle. Integrar com M3A para gerar o mundo, aplicar o perfil e a whitelist do grupo e verificar o espaço após a geração. Testar entrada autorizada e recusa de jogador fora da lista. Publicar a primeira revisão e testar a reabertura. |
| M4A · `feat/troca-host` | Augusto | Troca pela CLI, recuperação da última partida e falhas entre PCs (ADR 013). Usar a cota do novo host, preservar os inventários e reaplicar a whitelist atual após restauração. Expor progresso e comandos pelo cliente Go. |
| M4B · `feat/gui-partida` | Vitor | Usar o grupo e o mundo preparados pela CLI. Implementar Início, Rede, Partida, logs e acompanhamento de operações em SvelteKit com TypeScript no Wails (D28.5). Usar o mesmo cliente de M4A. Aplicar D28.5.1–D28.5.4 e validar a instalação com `npm ci` nas duas plataformas. |
| M5A · `feat/administracao` | Augusto | Completar a gestão de convites, jogadores e papéis de M2A. Integrar auditoria administrativa, assistente de partida, remoção e encerramento remoto. Integrar com os controles do Worker e testar escritas diretas. |
| M5B · `feat/mundos-armazenamento` | Vitor | Completar perfis de mundo e gestão de cotas. Implementar proteção da cópia oficial atual e do último checkpoint válido, migração e limpeza autorizada conforme o ADR 013. Integrar com as permissões de M5A e o armazenamento de M2B. |
| M5C · `feat/paridade` | Vitor | Completar fluxos GUI e equivalentes CLI com M5A e M5B. Conferir D11 e CA43. |
| M5D · `feat/distribuicao` | Augusto | Após M5C, preparar os pacotes por plataforma e validar a instalação integrada e o modo portátil. Integrar protocolo de convite, guia e validação final. |

**Contratos compartilhados.** Antes de M1, Augusto define projeto, grupo, mundo, sessão, geração, revisão base e resultados de conflito ou resposta incerta. Vitor define como persistir esses IDs, solicitação, operação, etapa e tentativa (L11). Antes de M1A, Augusto define a serialização local mínima de L13. Antes de M2, Vitor define a referência do objeto verificado, incluindo tamanho e hash. Antes de M3, Augusto define comandos, eventos, erros e compatibilidade do cliente e Vitor define o canal do Worker (L12). Augusto detalha concorrência, correlação de eventos e sigilo dos logs (L13) antes de integrar o supervisor. A dupla valida os contratos com exemplos de sucesso, falha e repetição segura.

Em M5D, validar a D27 pelo guia e por `minehost doctor`, incluindo migração, atualização interrompida e desinstalação seletiva. Desde M1, aplicar a D28.1 aos testes em Go e a D28.2 ao `config.toml`. Verificar a leitura de arquivos com seções e comentários em diretórios temporários. Em M3A, testar a ajuda em português, as opções compartilhadas e a recusa de argumentos inválidos antes de acionar o supervisor. Em M3A, verificar a leitura das preferências pela CLI após edição manual. Em M4B, comparar o resultado com a GUI. Conferir as escolhas com o ensaio de Wails e validar a D27 na instalação em Fedora e Windows em M5D. Manter colagem manual dos convites e CLI independente.

<a id="d286"></a>

### Automação local e validação por plataforma (D28.6)

Introduzir as tarefas no `Taskfile.yml` conforme a funcionalidade correspondente estiver disponível. Os comandos abaixo e as [tarefas de testes e cobertura](testes/README.md#tarefas) são a interface planejada para o MVP.

| Entrega | Tarefas locais |
|---|---|
| M1 | `task setup` prepara o ambiente. `task fmt` aplica a formatação. `task lint` verifica formatação e executa `go vet`. `task test` executa os testes locais. `task check` reúne as verificações sem alterar os fontes. |
| M3A e M4B | `task dev` inicia o desenvolvimento local. `task build` compila os componentes. Manter uma tarefa independente para compilar a CLI sem Wails ou npm. |
| M5D | `task package` prepara os artefatos da D27 sem publicá-los nem incluir o `config.toml` pessoal ou o `userdata/` da instalação de desenvolvimento. `task clean` remove apenas saídas geradas pelo build, preservando configurações, credenciais, diário e mundos. |

Para o ensaio de distribuição, usar compilação nativa do mesmo commit nos dois sistemas. Augusto conduz a validação no Fedora e Vitor no Windows. Registrar commit, plataforma, artefatos e resultados. Se uma correção mudar o commit, repetir a validação dos pacotes da versão nos dois sistemas.

**Publicação manual no GitHub Releases (D27.5).** Criar um rascunho com a tag do commit testado, notas da versão e limitações conhecidas. Anexar os pacotes gerados por `task package` para Fedora e Windows. Conferir versão, sistema e arquitetura dos arquivos, marcar pré-lançamento quando experimental e publicar pela interface do GitHub. Testar a atualização a partir do pacote novo em M5D (CA43.4).

## L05.4 — Cobertura planejada

Cada linha indica quem conduz a verificação. CA81 conserva a atribuição histórica, mas seus limites configuráveis foram retirados do MVP pelo ADR 013; CA82 passa a verificar substituição segura e limpeza de cópias desprotegidas. Os IDs indicam responsabilidade, não testes já executados. Nos cenários que atravessam marcos, automatizar primeiro as regras isoladas e concluir a verificação após integrar todas as dependências. SEC03 permanece após o MVP.

- Em M2A, verificar convites e cadastro nas regras do Firebase. Repetir pela CLI em M3 e concluir os cenários de remoção, mudança de papel e GUI em M5A–M5C.
- Em M2B, testar os cálculos de capacidade com arquivos de teste. Em M3B, validar o tamanho real da primeira publicação. Em M4A, alternar o titular da cota. Completar a gestão e a limpeza em M5B.
- Em M4, demonstrar CA01 com o perfil padrão. Concluir CA23 com os perfis de M5B, CA63 com o assistente de M5A e CA86.1 com encerramento remoto e paridade em M5C.

| Entrega | Critérios principais | Riscos acompanhados |
|---|---|---|
| M1A | CA02, CA07, CA13 | SEC02, SEC11 |
| M1B | CA14, CA21, CA21.1, CA21.3, CA22, CA22.1, CA27, CA48, CA48.1, CA48.2, CA48.3, CA48.4 | SEC08, SEC10 |
| M2A | CA05, CA21.2, CA26, CA28, CA57, CA59, CA64, CA65, CA65.1, CA65.2, CA66, CA67, CA68, CA69, CA69.1, CA70, CA71 | SEC02, SEC10, SEC11 |
| M2B | CA03, CA04, CA11, CA15, CA23.2, CA24.1, CA30, CA31, CA32, CA33, CA37.1, CA54, CA55, CA77, CA79, CA79.1 | SEC08, SEC10, SEC12 |
| M3A | CA09, CA10, CA16, CA19, CA20, CA44, CA45, CA46, CA47, CA49, CA50, CA50.1, CA56, CA73, CA74, CA75, CA76, CA76.1 | SEC01, SEC02, SEC06, SEC07, SEC10 |
| M3B | CA12, CA24, CA25, CA29, CA35, CA36, CA37, CA38, CA39, CA40, CA41, CA42, CA51, CA52, CA53, CA53.1, CA53.2, CA53.3, CA78 | SEC04, SEC05, SEC06, SEC08, SEC12 |
| M4A | CA01, CA06, CA08, CA23, CA32.1, CA63, CA86, CA86.1 | SEC05, SEC07, SEC09, SEC12 |
| M4B | CA17, CA18, CA18.1, CA34 | SEC06, SEC10 |
| M5A | CA60, CA61, CA62, CA72, CA72.2, CA72.3, CA89, CA91 | SEC02, SEC05, SEC09, SEC11 |
| M5B | CA23.1, CA32a, CA72.1, CA80, CA81, CA82, CA83, CA84, CA85, CA87, CA88, CA90 | SEC08, SEC09, SEC11, SEC12 |
| M5C | CA43 | SEC04, SEC10 |
| M5D | CA37.2, CA43.1, CA43.2, CA43.3, CA43.4, CA43.5, CA43.6, CA43.7, CA58 | SEC04, SEC10, SEC11 |

| Ambiente | Verificação e evidência |
|---|---|
| Automatizado, um PC | Testes unitários e integração com SQLite, pastas temporárias, relógio e adaptadores simulados. Registrar rodadas, IDs e efeitos após falhas (M1, CA02, CA21, CA48). |
| Automatizado, emulador Firebase | Executar L07, disputas, permissões, invalidação e escritas diretas. Guardar resultados das regras e do estado final (CA21.2, CA28, CA65.1, CA72.3). |
| Fedora e Windows, por plataforma | Testar instalação, IPC, cofre, JVM e Wails em cada sistema. Automatizar falhas reproduzíveis e conferir manualmente interface, diagnóstico e recuperação com mundo descartável (L06, L09, CA34, CA43, CA53). |
| Integrações reais | Validar envio, leitura e migração com contas de teste autorizadas. Interromper Drive e Firebase separadamente e registrar a revisão antes e depois (L08, CA04, CA30, CA72.1). |
| Dois PCs, manual | Repetir o roteiro da [primeira troca](guia-minehost.md#conferir-o-progresso-na-primeira-troca), com os papéis invertidos. Testar isolamento da LAN e de outro grupo, perda da rede, concorrência e retomada (L10, CA01, CA10, CA32.1, CA74, CA89). |

## L05.5 — Conclusão de cada marco

Registrar no repositório a versão testada, o ambiente, os IDs dos critérios, o resultado observado, evidências sem segredos e pendências. Distinguir aprovado, falhou e não executado. Se um ensaio invalidar o contrato previsto, corrigir a decisão e repetir o cenário antes de depender dela.

Concluir o marco quando a dupla demonstrar o resultado da L05.2 no ambiente indicado e registrar os testes correspondentes. Um critério que depende de outra entrega permanece pendente até o teste integrado. Para concluir o MVP, conferir todos os IDs, demonstrar a troca nos dois sentidos, a recusa de concorrência e a recuperação de envio interrompido. Usar mundos descartáveis nos testes de falha. Não declarar o mundo principal pronto para uso com validações críticas pendentes.
