# Minehost — Decisões pendentes

Use este documento para discutir o que ainda falta definir antes de implementar e distribuir o Minehost. As recomendações são propostas. Ao aprovar uma decisão, registre a escolha e o motivo na [especificação](especificacao-minecraft-host-compartilhado.md), atualize o [guia de uso](guia-minehost.md) se o fluxo mudar e retire a pendência desta lista.

A D29 orienta a preparação do plano de implementação. As lacunas abaixo acompanham as discussões e os ensaios necessários para o MVP.

## Por onde começar

O [plano de implementação](plano-implementacao/README.md) organiza a [estratégia de entregas](entregas-mvp.md) conforme D29 e D29.1. Registrar aqui os resultados dos ensaios e detalhamentos pendentes.

## Lacunas para o plano de implementação

Todos os itens começam em aberto. Ao avançar, registre na linha o estado, a conclusão e o link para a decisão ou evidência. Preserve o ID. Use os estados **Aberta**, **Em discussão**, **Em validação** e **Resolvida**.

### Antes de elaborar o plano geral

| ID | Estado | Questão | Quando considerar resolvida |
|---|---|---|---|
| L01 | Resolvida | Quem pode intervir e como preservar cópias durante a saída? | [D19 aprovada](matriz-permissoes.md). OWNER ou ADMIN recupera sessões. Só OWNER remove o host em emergência. Migrar cópias na saída planejada e verificar acessos externos separadamente (SEC11). |
| L02 | Resolvida | Como criar o primeiro mundo sem contornar a RF63? | [Alternativa C aprovada](especificacao-minecraft-host-compartilhado.md#l02). Grupo criado com OWNER e estado livre em uma operação. Assistente opcional e reserva exclusiva para cada criação (RF03, RF63, CA65–CA65.2). |
| L03 | Resolvida | Como manter os dados consistentes entre Firebase, Drive e SQLite? | [Fontes oficiais](especificacao-minecraft-host-compartilhado.md#l033), [atomicidade por serviço](especificacao-minecraft-host-compartilhado.md#l034) e [retomada limitada](especificacao-minecraft-host-compartilhado.md#l035) aprovadas. Ensaios pendentes em L07 e L08. |
| L04 | Resolvida | Quais falhas alteram a reserva compartilhada e quais afetam apenas o PC? | [Estados das operações](especificacao-minecraft-host-compartilhado.md#l044) e [transições entre componentes](especificacao-minecraft-host-compartilhado.md#l045) definidos. Validar com CA48.2–CA48.4 e ensaios L06–L10. |
| L05 | Resolvida | Quais entregas dependem umas das outras e como validar cada etapa? | [Estratégia híbrida, desenvolvimento sequencial e matriz de aceitação](entregas-mvp.md) aprovadas. Primeiro marco com troca simulada. Ensaios L06–L10 ainda pendentes. |

### Ensaios a prever no plano

Incluir os ensaios na fase inicial e registrar o resultado antes de depender da solução testada. Se um ensaio falhar, reavaliar a decisão afetada e atualizar o plano.

| ID | Estado | Evidência esperada |
|---|---|---|
| L06 | Aberta | Em mundo descartável na versão 26.4, restaurar uma captura válida e demonstrar que uma captura interrompida é descartada e que o salvamento volta após queda do supervisor (D05, RF22, SEC05). |
| L07 | Resolvida | [Ensaio local no Fedora](testes/l07-firebase.md) com criação concorrente do grupo e primeiro mundo, reserva exclusiva, publicação, resposta perdida e invalidação. A validação completa de CA65–CA65.2 continua na M2A. |
| L08 | Aberta | Interromper o envio ao Drive e a confirmação no Firebase em momentos distintos. Retomar sem duplicar revisões ou checkpoints nem excluir a última cópia válida (RF12, CA21.1–CA21.3, CA23.2, CA24.1, CA82). |
| L09 | Aberta | No Fedora e no Windows, recuperar o canal autenticado com o Worker após queda do supervisor sem iniciar outra JVM. Verificar o bloqueio quando a identidade divergir (RF52–RF55, SEC06). |
| L10 | Aberta | Com dois PCs, confirmar acesso pela rede do grupo, isolamento da LAN e de outro grupo e comportamento durante queda e retorno do Tailscale (D07, SEC01, SEC02, SEC07). |

### Ensaio da GUI com Wails (D11.3)

1. No Windows e no Fedora, testar os estados de Início previstos na CA18, abrir Partida pela barra lateral, filtrar e copiar logs durante a chegada de eventos, pausar a rolagem e retomar sem perder a seleção.
2. Iniciar pela GUI, fechá-la, consultar pela CLI e reabrir a GUI durante a sessão. Conferir uma recusa de permissão nas duas interfaces e executar a CLI em instalação sem GUI (CA18, CA34, CA43).
3. No aplicativo empacotado, abrir e recarregar uma rota interna, conferir scripts e estilos locais e testar uma chamada ao Go e a recepção de eventos sem o servidor de desenvolvimento.
4. Registrar por sistema as dependências de instalação, as etapas de empacotamento (D27), as ferramentas de build (D28) e as falhas observadas.

### Detalhamento na fase correspondente

| ID | Estado | Resultado esperado antes de implementar o componente |
|---|---|---|
| L11 | Em validação | [Diário local e esquema v1](diario-local.md) exercitados no Fedora. Validar Windows, reinício de VM e resolução de diretórios na instalação. |
| L12 | Aberta | Comunicação — detalhar mensagens Protobuf, catálogo de códigos e mapeamento dos [erros aprovados](organizacao-do-codigo.md#erros), cancelamento, repetição segura de comandos e compatibilidade entre versões dos componentes (RF44–RF55). |
| L13 | Aberta | Operação — definir concorrência entre tarefas locais, coordenação da limpeza entre processos conforme a [política de logs aprovada](organizacao-do-codigo.md#logs), correlação das operações e testes de falha sem exposição de credenciais (SEC10). |

## Revisão incremental de segurança

Consultar o [registro SEC01–SEC12](riscos-seguranca.md) junto às decisões correspondentes. SEC03 fica após o MVP. Para SEC04, descartamos o isolamento adicional do Java e mantemos aviso explícito na CLI, GUI e guia. A D24 foi aprovada para [SEC05](riscos-seguranca.md#sec05). Os ensaios continuam pendentes.

## Evolução após o MVP

- **D27.4 — Provisionamento completo (C).** Avaliar a instalação automática das dependências de sistema, incluindo Tailscale e WebView, com autorização para alterações administrativas quando necessária. Preservar o login pessoal e o aceite explícito da EULA.

- **D28.6 — GoReleaser (opcional).** Avaliar a automação de pacotes, checksums e publicação de versões quando o fluxo local com Taskfile estiver validado nas duas plataformas.

- **D28.1 — Testify (alternativa B opcional).** Avaliar a adoção depois do MVP se verificações repetitivas dificultarem a leitura ou o diagnóstico dos testes. Comparar os mesmos cenários com e sem Testify.

- **D10 — Editor completo e importação.** Avaliar edição completa de propriedades e importação de mundos externos por diretório ou ZIP, incluindo mundos de jogador único.
- **D09 — Margem adaptativa.** Avaliar o histórico de crescimento de cada mundo para ajustar as estimativas.

- **D07 — Endereço fixo por grupo (alternativa C).** Avaliar um endereço que acompanhe as trocas de host e permita manter uma única entrada no Minecraft. Ver [estudo de viabilidade](rede-tailscale.md).
- **D07 — Rede.** Avaliar encaminhamento TCP privado com Tailscale Serve e administração automatizada pela API do Tailscale. Manter a configuração manual assistida no MVP.

- **D04 — Evolução dos convites.** Avaliar a validade configurável pelo administrador (alternativa C) e o envio automático por e-mail.

- **D04 — Provisionamento automatizado (alternativa D).** Avaliar configuração automática do Firebase, publicação das regras e cadastro inicial do proprietário com privilégios administrativos temporários e recuperação de falhas parciais.

- **D04 — Página web de ingresso (alternativa B).** Avaliar uma página HTTPS para abrir o Minehost ou orientar a instalação.

- **D18 — Transferência assistida do grupo.** Avaliar a sucessão do OWNER com verificação dos acessos ao Firebase, OAuth, armazenamento, rede e revisão publicada antes da saída do responsável anterior.
- **D19.3 — Remoção automática completa (alternativa C).** Após o MVP, avaliar a revogação automática também no Drive e no Tailscale, com verificação por serviço e retomada de falhas parciais.

- **D19 — Drive compartilhado institucional (baixa prioridade).** Avaliar suporte ao Google Workspace com administrador designado, propriedade organizacional e regras próprias de capacidade e retenção.
- **D08 — Banco de segredos.** Avaliar um banco criptografado separado do diário operacional para ambientes sem cofre disponível. Estudar proteção e recuperação da chave mestra e impacto no reinício sem intervenção.

- **D25.5 — Recuperação pelo sistema operacional (alternativa C).** Avaliar systemd no Fedora e serviços ou tarefas do Windows para recuperar o supervisor mesmo sem cliente ou Worker ativo. Evitar concorrência com o mecanismo do MVP.
- **D25.5 — Autenticação avançada.** Avaliar credencial de recuperação por sessão e token rotativo por conexão do supervisor.
- **D05 — Evolução.** Adicionar versões gradualmente após validação e avaliar prazos por inatividade e progresso com limite absoluto.
- **SEC05 — Proteção avançada.** Avaliar recuperação automática do controle do Java após perda do auxiliar ou de todos os processos de gerenciamento.
- **SEC03 — Dispositivos comprometidos.** Avaliar controles adicionais de detecção e revogação após o MVP.
- **D23 — Custom Runtime (pós-MVP).** Avaliar seleção manual de uma instalação Java externa por caminho local. Definir validação de compatibilidade e avisos sobre atualizações sob responsabilidade do usuário. Manter o modo gerenciado como padrão.
- **D21 — Armazenamento delegado (alternativa B).** Implementar após o MVP a contribuição voluntária de outro membro disponível. Definir o protocolo e os critérios de seleção conforme o [plano de armazenamento](armazenamento-e-elegibilidade.md).
- **D15 — Mods por mundo.** Definir carregadores, compatibilidade de versões, distribuição dos mods para clientes e servidor e recuperação do perfil. Manter o MVP em Java Vanilla.

## O que já está definido

**D27 concluída — Preservação dos dados (D27.6).** Oferecer instalação limpa ou migração assistida (C), manter uma versão anterior para reversão compatível (B) e permitir desinstalação seletiva com preservação dos dados pessoais por padrão. Ver RF56.7–RF56.9 e CA43.5–CA43.7.

**D27.5 — GitHub Releases e atualização pelo pacote novo (C aprovada).** A dupla publica manualmente os pacotes da mesma versão. O usuário baixa o pacote e confirma a atualização pelo instalador integrado. O aplicativo não consulta nem baixa novas versões automaticamente. Ver RF56.5–RF56.6 e CA43.4.

**D27.4 — Dependências híbridas (B aprovada).** Gerenciar Java, JAR oficial e rclone privado. Detectar Tailscale e WebView e orientar a instalação pelo usuário. Ver RF02.1–RF02.2 e CA37.1–CA37.2.

**D27.3 — Instalação personalizável por usuário (B aprovada).** Menu de aplicativos, CLI no terminal e protocolo de convites vêm selecionados quando aplicáveis. O atalho na área de trabalho é opcional e vem desmarcado. O modo portátil preserva as integrações existentes. Ver RF01.2 e CA43.3.

**D27.2 — Dados portáteis (C aprovada).** Separar `userdata/` e `config.toml` dos arquivos substituíveis. Bloquear atualizações durante hospedagem ou publicação pendente e impedir que a cópia da pasta transfira o controle da sessão. Detalhar o vínculo ao PC e o isolamento por perfil na L11. Ver RF56.3–RF56.4 e CA43.2.

**D27.1 — Instalação integrada (C.2 aprovada).** Um pacote por plataforma permite instalar pelo próprio Minehost ou executar diretamente. GUI e CLI compartilham o módulo Go. No modo portátil, o `config.toml` acompanha a pasta extraída. Ver RF01.1, RF56.2 e CA43.1.

**D28.6 — Taskfile (B aprovada).** Centralizar as tarefas locais em `Taskfile.yml` para a dupla usar os mesmos comandos no Fedora e no Windows. Ver [compilação e validação por plataforma](entregas-mvp.md#d286). A D27 define como entregar os pacotes ao usuário.

**D28.5 — SvelteKit com TypeScript (aprovada).** Gerar a interface estática do Wails com `@sveltejs/adapter-static` e renderização no cliente. A navegação por telas e o layout compartilhado atendem à D11.2. Validar o empacotamento no ensaio D11.3.

**D28.5.1–D28.5.4 — Frontend aprovado.** Tailwind CSS, shadcn-svelte, Lucide Svelte, LayerChart, estado nativo do Svelte e npm com `package-lock.json` versionado. Ver [entrega M4B](entregas-mvp.md#fluxo-dupla).

**D28.4 — CLI com Cobra (B aprovada).** Organizar comandos, subcomandos, opções e ajuda em português com Cobra a partir de M3A. Preservar o Minehost Client compartilhado com a GUI (RF44–RF45).

**D28.3 — Verificações locais e validação cruzada (aprovada).** Seguir o [fluxo da dupla](entregas-mvp.md#fluxo-dupla) sem pull requests nem GitHub Actions. Augusto testa no Fedora e Vitor no Windows. Quem recebe a entrega pode corrigir incompatibilidades em commit separado.

**D28.2 — Configuração local (B aprovada).** Usar um único `config.toml` por instalação e perfil do sistema. O formato facilita a edição manual com comentários e seções. GUI e CLI compartilham as preferências. Detalhar caminhos e precedência na L11. Ver RF56.1.

**D28.1 — Testes em Go (A aprovada).** Usar a biblioteca padrão com `testing`, adaptadores simulados próprios e relógio controlável no MVP. Ver [cenários de M1](entregas-mvp.md#d281) e [organização dos testes e simuladores](testes/README.md).

**L05.1–L05.5 — [Estratégia de entregas aprovada](entregas-mvp.md).** Desenvolvimento híbrido incremental (C), com cinco marcos, responsáveis por funcionalidade, contratos compartilhados e validação por ambiente. A aprovação define a cobertura esperada. Os resultados serão registrados durante a implementação.

**L04.5 — Transições e recuperação aprovadas.** Preservar a reserva durante falhas locais. A gravação incerta exige recuperação assistida. Somente uma publicação confirmada, o cancelamento seguro da preparação ou a invalidação excepcional auditada podem liberar o grupo (RF19.6).

**L04.4 — Operações locais (B aprovada).** Nove estados independentes da etapa. Reconciliar efeitos incertos, preservar a identidade da operação bloqueada e distinguir cancelamento solicitado de cancelamento confirmado (RF19.4–RF19.5).

**L04.2.4 — Minecraft (B aprovada).** Seis estados de execução e seis condições independentes de salvamento. A observação inconclusiva do Java não comprova queda. Ver RF07.1, RF22.1 e CA53.3.

**L04.3.3 — Google Drive (aprovada).** Avaliar conectividade, autorização da conta pelo rclone, acesso à pasta por grupo e capacidade por operação conforme D09. Verificar cada arquivo nas transferências e migrações (RF74.1–RF74.2 e CA79.1).

**L04.3.2 — Firebase (B aprovada).** Diagnosticar separadamente conectividade, autenticação por projeto e conta e autorização por grupo. A permissão para uma ação depende do papel do membro. Ver RF65.1 e CA69.1.

**L04.3.1 — Conectividade por serviço (C aprovada).** A CLI e a GUI apresentam um resumo derivado das verificações independentes de Tailscale, Firebase e Drive. Indicar ações disponíveis, bloqueios e orientações para cada falha. Ver RF72.1 e CA76.1.

**L04.2.3 e L04.2.3.1 — JVM Worker (aprovadas).** Sete estados de ciclo de vida e quatro condições de segurança independentes (C). A reassociação não elimina alertas de salvamento por si só. Ver RF52.1–RF52.2 e CA53.2.

**L04.2.2 — Supervisor (aprovada).** Sete estados locais. A CLI e a GUI usam `UNKNOWN` quando não conseguem confirmar o estado atual (B), evitando reinícios indevidos. Ver RF51.1–RF51.2 e CA50.1.

**L04.2.1 — Estados independentes com resumo operacional (C aprovada).** A GUI resume a condição local e o diagnóstico detalha supervisor, JVM Worker e Minecraft. O resumo é calculado a partir das observações disponíveis. Ver [RF15.3 e CA18.1](especificacao-minecraft-host-compartilhado.md).

**L04.1.3 — Recuperação conforme a gravidade (B aprovada).** O modo degradado é local. Preservar a fase compartilhada durante a reassociação segura. Exigir `RECOVERY` diante de falha crítica de salvamento, parada duvidosa ou divergência de identidade (RF55.1 e CA53.1).

**L04.1.2 — Publicação pendente (B aprovada).** Após parada segura, usar `PUBLISH_PENDING` quando for necessária intervenção para publicar. Manter a reserva e reconciliar antes de retomar (RF11.1–RF11.2 e CA32.1).

**L04.1.1 — Contagem compartilhada (B aprovada).** Durante `COUNTDOWN`, apenas o host pode cancelar e voltar a `RUNNING`. A gravação final inicia `STOPPING`. A reserva permanece nos dois casos. Ver [RF80.1 e CA86.1](especificacao-minecraft-host-compartilhado.md).

**L03.5 — [Recuperação automática limitada](especificacao-minecraft-host-compartilhado.md#l035) (B aprovada).** Reconciliar antes de repetir efeitos. Para falhas transitórias, aguardar 5, 15 e 45 segundos entre tentativas. Após o limite, preservar a pendência e continuar monitorando a conexão (CA21.3).

**L03.4 — [Atomicidade por serviço com reconciliação](especificacao-minecraft-host-compartilhado.md#l034) (B aprovada).** O SQLite registra intenção e resultado em transações curtas. O Drive guarda os arquivos verificados e o Firebase confirma conjuntamente as alterações de cada operação. Validar no emulador conforme CA21.2.

**L03.3 — [Fontes oficiais e reconciliação pelo diário](especificacao-minecraft-host-compartilhado.md#l033) (B aprovada).** Conferir a pendência local contra a publicação atual e a reserva do Firebase conforme o ADR 013 e verificar o arquivo no Drive antes de retomar. Isolar progresso divergente sem sobrescrever a revisão oficial (RF19.3 e CA21.1).

**L03.2.4 — Operações independentes vinculadas à sessão (B aprovada).** Inicialização, cada checkpoint, encerramento e publicação têm identidades e estados próprios. O diário registra as etapas de cada operação para retomar apenas o trabalho pendente (RF19.1–RF19.2, RF49.1 e CA48.1).

**L03.2.3 — Identidade dos checkpoints (aprovada).** Cada captura tem um `checkpointId` ligado à sessão e à revisão de origem. Reenvios e migrações preservam essa identidade e seguem as mesmas verificações físicas das revisões (RF23–RF23.2, CA24.1).

**L03.2.2 — Revisão e arquivo independentes (B aprovada).** Manter o ID da revisão em reenvios e migrações. Cada novo objeto recebe ID próprio. Só a cópia verificada pode ser vinculada ao histórico (RF20.2, CA23.2).

**L03.2.1 — Identificação híbrida (D aprovada).** UUIDv7 para grupos, mundos, revisões e checkpoints. Os nomes facilitam a seleção e os IDs mantêm o histórico estável após renomeações. Preservar os identificadores externos e o ID aleatório de sessão. Ver RF20.1 e CA23.1.

**L03.1.1 — Cache sob demanda (B aprovada).** O SQLite mantém os metadados consultados para leitura offline, com horário e indicação de cobertura parcial. Ver [RF18.1](especificacao-minecraft-host-compartilhado.md#l031) e CA22.1. A L03.5 define a reconciliação de publicações com resposta incerta. O ensaio L08 permanece pendente.

**D11.1 — Escopo da GUI (alternativa B aprovada).** Uso cotidiano, administração e recuperação guiada sem terminal. A CLI independente oferece diagnóstico mais detalhado e controle avançado dos supervisores. Ver [D11.1 e RF45](especificacao-minecraft-host-compartilhado.md#d111).

**D11.2 — Navegação (alternativa C aprovada).** O modelo híbrido combina o painel Início com uma barra lateral permanente. Ver [RF15.1 e RF15.2](especificacao-minecraft-host-compartilhado.md#d112) e CA18.

**D11.3 — Wails (alternativa A aprovada).** A [D11](especificacao-minecraft-host-compartilhado.md#d113) está concluída. A GUI combina interface web com o cliente Go compartilhado. A validação no Windows e no Fedora continua pendente.

**D29 — Documentação arquitetural e detalhamento incremental (alternativa B aprovada).** Manter a especificação, o plano e os testes no repositório. Antes de elaborar o plano geral, consolidar as responsabilidades dos componentes, os modelos conceituais e as regras que devem valer mesmo em caso de falha. Os [12 registros de decisões arquiteturais](adr/README.md) consolidam o contexto, as alternativas e as consequências das escolhas aprovadas. Preparar o plano por etapas, com dependências, riscos e critérios de aceitação. Detalhar contratos, esquemas físicos e interfaces concretas no início de cada etapa, incorporando os resultados dos ensaios. Assim podemos revisar detalhes técnicos sem perder o histórico das escolhas arquiteturais.

**D29.1 — Desenvolvimento sequencial com responsáveis predefinidos (B aprovada).** Uma funcionalidade por vez permite que cada entrega parta da última versão integrada. Os responsáveis podem trocar de tarefa e assumir entregas consecutivas conforme a disponibilidade.

1. **Antes do plano e do convite ao Vitor**, concluir a especificação e resolver as questões em aberto deste documento. Para L06–L10, definir os ensaios e os critérios de sucesso. Para L11–L13, delimitar o que será detalhado em cada etapa, conforme a D29.
2. **No plano**, registrar ordem, ID, responsável inicial e atual, branch, dependências, contratos compartilhados e critérios de aceitação. Acompanhar a validação de cada sistema separadamente.
3. **Durante o desenvolvimento**, quem conclui a funcionalidade integra a branch na `main` local, testa o resultado e publica diretamente em `origin/main`. Seguir a D28.3 para a passagem da entrega.

**D01 — Arquitetura (aprovada).** O Minehost será um monólito modular em Go com arquitetura hexagonal. A separação entre núcleo e adaptadores permite testar as regras de sessão sem depender das integrações externas.

**D02 — Supervisor (aprovada).** Processo nativo independente da CLI, com monitoramento, comandos administrativos e logs locais persistentes. A GUI do MVP incluirá um visualizador de logs.

**D03 — Persistência local (aprovada).** Usar SQLite para o diário, catálogo local de revisões, sessões e eventos de rede e partida desde o MVP. Sem diário paralelo em JSON. A segurança após queda depende da durabilidade das gravações e da recuperação, além da saúde do hardware.

**D22 — Managed Runtime (aprovada).** O Minehost instala e gerencia o Java privado e o JAR oficial no MVP. O perfil do mundo determina a versão principal do Java. Compartilhar instalações compatíveis entre mundos e permitir atualização de manutenção com reversão. Eclipse Temurin é a distribuição preferida, sujeita à validação nos sistemas suportados.

**D06 — Execução nativa (aprovada).** Manter o Minehost em Go e executar o servidor Vanilla em um processo Java separado no Windows e no Fedora. Usar diretórios locais por grupo e mundo. Dispensar Docker, WSL2 e wrappers. A lógica de sessão permanece comum, com diferenças de processos e arquivos tratadas nos adaptadores.

**D05 — Ciclo de vida do servidor (aprovada).** Confirmar prontidão por processo, logs, console e Server List Ping. Validar salvamento e parada por evidências combinadas, com prazos configuráveis por PC. O MVP começa exclusivamente com Minecraft Java Edition 26.4 Vanilla. Validar cada versão antes de ampliar o suporte. Ver RF07, RF09, RF22 e RF41–RF43 na [especificação](especificacao-minecraft-host-compartilhado.md).

**D04 — Configuração inicial (alternativa E aprovada).** Um projeto Firebase por proprietário atende a vários grupos isolados. O assistente da CLI e da GUI orienta o login Google, exibe o UID e fornece os modelos de configuração. O proprietário publica as regras e registra seu UID manualmente no console uma vez por projeto. Depois cria grupos no Minehost sem repetir o provisionamento. Ver RF62, RF63, CA65 e CA66.

**D04 — Autenticação e admissão (aprovadas).** Login no Minehost exclusivamente com Google. Para ingressar em um grupo existente, exigir convite prévio por e-mail verificado e vincular o UID do Firebase no aceite (alternativa B). Quem só joga pode ser autorizado sem instalar o Minehost ou criar conta no Firebase (modelo 2). A D18 separa o cadastro de jogadores da associação ao Minehost. Ver RF60, CA29 e CA59.

**D04 — Sessões Firebase (aprovada).** O supervisor mantém o login por projeto e conta até logout ou invalidação. Renova preventivamente e em resposta a falhas recuperáveis. A saída assistida e a remoção normal do host aguardam publicação e liberação confirmadas. Sem acesso remoto, a continuidade local depende dos recursos e da integridade da partida, sem prazo fixo. Ver RF65–RF68 e CA69–CA72.

**D04 — Convites individuais (aprovada).** OWNER e ADMIN cadastram o e-mail e compartilham manualmente o link permanente. Cada convite vale sete dias e exige aceite explícito como OPERATOR. A saída ou o rebaixamento do emissor mantém o prazo original. Após recusa ou expiração, emitir novo convite. A promoção a ADMIN ocorre separadamente após o ingresso. Ver RF60, RF64 e CA67–CA68.

**D04 — Ingresso por link (aprovado).** Alternativa C no MVP. Cada grupo tem um link permanente e reutilizável `minehost://` para abrir o aplicativo ou colar na GUI ou CLI. O Firebase verifica a autorização de cada conta, independentemente de quem compartilhou o link. Ver RF59 e CA58.

**D30 — OAuth do Drive (aprovada).** Publicar o aplicativo OAuth do proprietário em produção para uso pessoal, evitando a expiração semanal das autorizações do Drive em modo de teste. Conferir os requisitos de verificação dos escopos utilizados. Manter a autorização individual pelo rclone separada do login Firebase.

**D10 — Primeira partida (aprovada).** Criar apenas mundos novos na versão 26.4. Oferecer editor básico e avançado e perfis Sobrevivência, Criativo, Hardcore e Aventura. Permitir restauração em Hardcore com confirmação adicional (B). Usar um perfil de memória predefinido por PC, considerando jogo e servidor na mesma máquina. Adotar contagem regressiva configurável (C). A D10.5 permite reduzir a distância de visão por PC e mantém a distância de simulação compartilhada por mundo. Ver [RF77–RF81 e CA83–CA87](especificacao-minecraft-host-compartilhado.md).

**D09 — Capacidade e alertas (aprovada).** Estimar crescimento com margem percentual e piso, calcular o pico local por etapa e preservar no Drive espaço para o próximo checkpoint e a publicação final. Revalidar mundos novos após geração. Monitorar durante a partida e avisar pelo chat. Validar os parâmetros iniciais da [política de capacidade](armazenamento-e-elegibilidade.md) com mundos reais (RF73–RF75 e CA77–CA80).

**D07 — Rede (aprovada).** Vincular o Java ao IP Tailscale do host (A). Usar uma tailnet por grupo (C) para separar participantes sem depender de portas diferentes. Configuração manual assistida (B), recuperação automática em modo degradado (C) e estados de rede independentes da partida. Para entrar na partida, adotar a alternativa B no MVP. Exibir o IP Tailscale e a porta do host atual na CLI e na GUI, com opção de copiar na GUI. A validação com redes pessoais distintas continua pendente. Ver RF69–RF72 e CA73–CA76.

**D08 — Credenciais e configurações locais (alternativa E aprovada).** Usar o cofre da conta do sistema operacional para segredos persistentes e arquivos temporários restritos ao usuário para tokens IPC. A separação mantém o diário e o controle local disponíveis quando o cofre está bloqueado. Sem senha mestra própria no MVP. A D04 define o login com Google. A D28.2 define o formato das preferências locais. Ver RF56–RF58, CA54–CA56 e [SEC10](riscos-seguranca.md#sec10).

**D13 — Vários mundos (aprovada).** Gerenciar vários mundos Java Vanilla com versões próprias e hospedar um por vez. Cada mundo tem perfil, arquivos e histórico isolados.

**D12 — Ciclo de vida (aprovada).** Um processo por PC reúne dois supervisores lógicos. Rede (`n-supervisor`) acompanha a conectividade enquanto o Minehost está em uso. Partida (`s-supervisor`) gerencia a hospedagem local até a publicação ou recuperação segura. A separação permite acompanhar a rede entre partidas e distinguir falhas de conexão de problemas no servidor. Ver [comandos e requisitos](especificacao-minecraft-host-compartilhado.md#administração-local-obrigatória-na-cli).

**D14 — GORM (aprovada).** Usar GORM com SQLite em Go puro para facilitar a distribuição sem CGO. Validar o driver escolhido nos dois sistemas.

**D16 — Checkpoints remotos (aprovada).** Durante a partida, agendar uma cópia a cada 15 minutos no MVP. Separar recuperação e publicação oficial.

**D17 — Grupos independentes (aprovada).** Uma instalação pode participar de vários grupos, com membros, permissões e mundos próprios.

**D18 — Papéis por grupo (aprovada).** O criador é OWNER e permanece no grupo durante toda a existência dele no MVP. Não há transferência de titularidade. ADMIN pode promover membros a ADMIN. Somente OWNER pode remover ou rebaixar administradores. OPERATOR pode hospedar sem administrar. Na alternativa B, o grupo mantém membros por UID Firebase (OWNER, ADMIN ou OPERATOR) e jogadores por UUID Minecraft. Apenas OWNER e ADMIN gerenciam jogadores. Quem só joga dispensa conta no Minehost e acesso ao Drive. Ver RF26, RF61 e CA64. O host é temporário e os papéis valem para todos os mundos do grupo.

**D19.4 — Remoção emergencial (B aprovada).** Só o OWNER pode remover outro host antes da publicação final por perda de confiança. A reserva fica bloqueada até a recuperação pela D19.1. Ver RF68.3 e CA72.3.

**D19.1 a D19.3 — [Decisões aprovadas](matriz-permissoes.md#d19).** Recuperação excepcional por OWNER ou ADMIN (B), migração assistida (B), espera por espaço ou ajuste de retenção pelo OWNER (B1 + B2) e remoção assistida (B). Ver RF68.1, RF68.2 e seção 5.

**D19.5 a D19.9 — Administração e visibilidade aprovadas.** Exclusão definitiva de grupos e mundos pelo OWNER após confirmação (A), arquivamento reversível de mundos, parada remota controlada por OWNER ou ADMIN (C), autorização manual de exclusão de backups pelo OWNER (B) e visibilidade por papel. Ver RF82–RF86 e CA88–CA91.

**Armazenamento (D19, aprovado).** Usar uma pasta privada do Meu Drive por grupo e OAuth individual para hosts confiáveis. Aceitar que os arquivos podem ter proprietários e cotas diferentes. Drive compartilhado institucional fora do MVP.

**D25 — Minehost Client (aprovada).** A GUI e a CLI usam diretamente o mesmo pacote Go e compartilham contratos de comunicação com o supervisor. Isso evita manter duas implementações do protocolo. Toda operação da GUI deve estar disponível pela CLI. Ver RF44, RF45 e CA43.

**D25.1 — Transporte local (alternativa B aprovada).** O Minehost Client se comunica com o supervisor por Unix domain socket no Fedora e named pipe local no Windows. Uma interface comum em Go isola as diferenças entre plataformas e dispensa uma porta TCP administrativa. A D25.3 define a autenticação. A D25.5 define o canal do auxiliar.

**D25.2 — Mensagens e contratos (alternativa C aprovada).** Adotar gRPC com Protocol Buffers no MVP para compartilhar contratos tipados, gerar código Go e transmitir eventos continuamente entre o Minehost Client e o supervisor. A prova de conceito nos dois sistemas permanece pendente (RF46 e CA45).

**D25.3 — Autenticação local (alternativa C aprovada).** Combinar permissões nativas por usuário e token temporário para restringir o acesso ao supervisor e invalidar credenciais antigas a cada reinício. Autorizar cada operação separadamente. A D08 define como proteger e disponibilizar o token ao cliente. O canal do JVM Worker permanece na D25.5. Ver RF47 e CA46.

**D25.4 — Reconexão e recuperação (aprovada).** Reconectar com espera exponencial e variação aleatória. Correlacionar solicitações e operações persistidas para evitar efeitos duplicados. Sincronizar o estado inicial e acompanhar eventos com histórico seletivo e buffer circular. Após reinício, reautenticar e sincronizar novamente. Clientes e Worker devem compartilhar o limite para restringir o reinício automático após queda confirmada a três tentativas em cinco minutos. Ver RF48–RF51 e CA47–CA50.

**D25.5 — Canal do JVM Worker (aprovada).** Um Worker por sessão usa gRPC e Protobuf em IPC nativo dedicado, token independente por sessão e operações tipadas. A reassociação exige validação completa e controle exclusivo. Em modo degradado, o Worker protege o salvamento e pode reiniciar o supervisor mesmo sem interfaces abertas (alternativa B do MVP). Isso reduz o período sem checkpoints sem transferir a gestão do mundo ao Worker. Ver RF51–RF55, CA50–CA53 e [SEC06](riscos-seguranca.md#sec06). Ensaios pendentes.

**D26 — Retenção configurável por mundo (decisão substituída).** O [ADR 013](adr/013-recuperacao-ultima-partida.md) retirou os limites configuráveis e os padrões de três checkpoints e duas revisões. Preservar a cópia oficial atual e o último checkpoint remoto válido, com substituição verificada e limpeza autorizada adiada por titular. CA81 permanece histórico; aplicar CA82 à proteção na substituição e limpeza. Ver [política de armazenamento](armazenamento-e-elegibilidade.md).

**D31 — Assistente de partida (aprovada).** No MVP, combinar avisos, atalhos públicos `!mh` e menu privado clicável (alternativa C) para consultar a partida e solicitar backup ou troca de host sem sair do jogo. Vincular UUID Minecraft e UID Firebase por grupo para pedidos e aprovações. Preservar a decisão do host e a exclusividade da sessão. Administração completa pelo chat fica fora do MVP. Ver RF09–RF09.5 e CA60–CA63. Validar os fluxos no Vanilla 26.4 antes da entrega.

**D24 — Controle do Java (opção B aprovada).** Um auxiliar local mantém o console e os logs do Java com RCON desligado. O MVP adota tolerância intermediária a falhas. A partida continua durante falhas isoladas do supervisor. Se o controle não puder ser recuperado, orientar recuperação assistida e admitir parada controlada em último caso, desde que seja seguro comandar a sessão. A D25.5 especifica o canal e o modo degradado.

**D20 — Elegibilidade (alternativa A aprovada).** O host usa a própria conta. Exigir papel autorizado, recursos locais e capacidade disponível após cotas global e por grupo, reserva pessoal e uploads pendentes. Ver [política de armazenamento](armazenamento-e-elegibilidade.md).

O MVP prevê um único host autorizado por grupo e por instalação, servidor Java nativo, rede privada via Tailscale, cópias completas versionadas no Google Drive via rclone e cliente OAuth próprio. A especificação usa Firebase Authentication e Realtime Database como base do protocolo de coordenação. Qualquer mudança nessas premissas exige revisar os requisitos e os testes correspondentes.
