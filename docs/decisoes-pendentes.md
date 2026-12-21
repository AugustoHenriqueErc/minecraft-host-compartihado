# Minehost — Decisões pendentes

Use este documento para discutir o que ainda falta definir antes de implementar e distribuir o Minehost. As recomendações são propostas. Ao aprovar uma decisão, registre a escolha e o motivo na [especificação](especificacao-minecraft-host-compartilhado.md), atualize o [guia de uso](guia-minehost.md) se o fluxo mudar e retire a pendência desta lista.

A migração das decisões arquiteturais para ADRs ficará para depois da conclusão da documentação e da especificação do Minehost.

## Por onde começar

1. **D11 — Interface gráfica (em aberto).** A GUI desktop faz parte do MVP, com prioridade no Windows. Quais operações oferecer além dos painéis de Rede e Partida e da consulta aos logs e qual tecnologia usar no Fedora e no Windows? A CLI continuará disponível e deverá funcionar sem abrir ou instalar a interface gráfica. Toda operação da GUI terá equivalente na CLI (RF45).

2. **D26 — Retenção de checkpoints.** Validar a proposta de três checkpoints e 12 GB por mundo, com espaço temporário para rotação e publicação final. Manter os alertas de espaço e a limpeza manual no MVP. Ver [política de armazenamento](armazenamento-e-elegibilidade.md) e [SEC08](riscos-seguranca.md#sec08).
3. **D19 — Aplicação das permissões.** Operadores confiáveis e pasta do Meu Drive definidos. Validar as linhas propostas da [matriz de permissões](matriz-permissoes.md), a saída de proprietários de arquivos, a automação de acessos e a revogação durante uma sessão.

## Revisão incremental de segurança

Consultar o [registro SEC01–SEC12](riscos-seguranca.md) junto às decisões correspondentes. SEC03 fica após o MVP. Para SEC04, descartamos o isolamento adicional do Java e mantemos aviso explícito na CLI, GUI e guia. A D24 foi aprovada para [SEC05](riscos-seguranca.md#sec05). Os ensaios continuam pendentes.

## Antes de implementar o núcleo

| ID | Decisão em aberto | Recomendação e motivo |
|---|---|---|
| D04 | Como autenticar os jogadores no Firebase? | Avaliar e-mail e senha ou login com Google. Testar a renovação e a revogação na CLI e definir como cadastrar os UIDs por grupo. O OAuth do rclone autoriza o Drive e continua independente. |
| D25 | Como implementar a comunicação local entre processos? | Resolver as três pendências abaixo e validar os controles do [SEC06](riscos-seguranca.md#sec06). |

### D25 — Comunicação local entre processos

Já aprovamos o Minehost Client compartilhado, a paridade da GUI com a CLI, o transporte nativo (D25.1) e os contratos gRPC com Protocol Buffers entre cliente e supervisor (D25.2). As alternativas abaixo continuam em discussão.

| ID | Pendência | O que definir |
|---|---|---|
| D25.3 | Autenticação entre processos | Definir como verificar a identidade das partes, autorizar operações e rejeitar credenciais antigas após reinício. Coordenar a proteção dos segredos com a D08. |
| D25.4 | Reconexão e recuperação | Definir como revalidar a sessão, recuperar o estado e retomar eventos sem repetir comandos já aceitos quando a resposta se perder. |
| D25.5 | Canal entre supervisor e JVM Worker | Definir transporte, autenticação e operações permitidas no canal exclusivo do auxiliar. Validar a reassociação após reinício do supervisor conforme D24 e SEC05. |

## Evolução após o MVP

- **D05 — Evolução.** Adicionar versões gradualmente após validação e avaliar prazos por inatividade e progresso com limite absoluto.
- **SEC05 — Proteção avançada.** Avaliar recuperação automática do controle do Java após perda do auxiliar ou de todos os processos de gerenciamento.
- **SEC03 — Dispositivos comprometidos.** Avaliar controles adicionais de detecção e revogação após o MVP.
- **D23 — Custom Runtime (pós-MVP).** Avaliar seleção manual de uma instalação Java externa por caminho local. Definir validação de compatibilidade e avisos sobre atualizações sob responsabilidade do usuário. Manter o modo gerenciado como padrão.
- **D21 — Armazenamento delegado (alternativa B).** Implementar após o MVP a contribuição voluntária de outro membro disponível. Definir o protocolo e os critérios de seleção conforme o [plano de armazenamento](armazenamento-e-elegibilidade.md).
- **D15 — Mods por mundo.** Definir carregadores, compatibilidade de versões, distribuição dos mods para clientes e servidor e recuperação do perfil. Manter o MVP em Java Vanilla.

## Antes do primeiro teste com dois PCs

| ID | Decisão em aberto | Recomendação e motivo |
|---|---|---|
| D07 | Como expor a porta do jogo apenas pelo Tailscale? | Testar a vinculação ao endereço privado e o encaminhamento TCP privado para localhost. Escolher por sistema após verificar entrada pelo Tailscale e bloqueio pela LAN comum. |
| D08 | Onde guardar credenciais e configurações locais? | Avaliar o cofre do sistema e arquivos com acesso restrito. Documentar como renovar o acesso sem apagar uma sessão pendente. Manter segredos fora do perfil compartilhado, dos logs e dos backups. |
| D09 | Qual margem usar na estimativa de crescimento e no primeiro envio de mundos novos? | Medir o espaço necessário para baixar, extrair e preservar a cópia anterior. Definir limites de alerta no PC e no Drive e um procedimento manual de limpeza que preserve a revisão publicada. A exclusão automática está fora do MVP. |
| D10 | Quais parâmetros usar na primeira partida? | Para a Java Edition 26.4, combinar modo, dificuldade e criação ou importação do mundo. Definir memória por PC e antecedência do aviso de encerramento. |

## Antes de distribuir

- **D27 — Instalação e atualização.** Escolher entre binários por plataforma e instaladores. Sugiro validar primeiro se o segundo jogador consegue configurar o ambiente apenas com o guia e o diagnóstico de `minehost doctor`.
- **D28 — Ferramentas de desenvolvimento.** Decidir se a CLI precisa de Cobra, se a configuração local usará TOML ou JSON e se a biblioteca padrão de testes do Go é suficiente. Avaliar Testify, golangci-lint, GitHub Actions e GoReleaser conforme surgirem necessidades de teste e distribuição.
- **D29 — Processo de desenvolvimento.** Escolher entre manter especificação, plano de tarefas e testes no repositório ou adotar Spec Kit. Sugiro começar com os documentos existentes e escrever primeiro os testes de concorrência e recuperação.

## O que já está definido

**D01 — Arquitetura (aprovada).** O Minehost será um monólito modular em Go com arquitetura hexagonal. A separação entre núcleo e adaptadores permite testar as regras de sessão sem depender das integrações externas.

**D02 — Supervisor (aprovada).** Processo nativo independente da CLI, com monitoramento, comandos administrativos e logs locais persistentes. A GUI do MVP incluirá um visualizador de logs.

**D03 — Persistência local (aprovada).** Usar SQLite para o diário, catálogo local de revisões, sessões e eventos de rede e partida desde o MVP. Sem diário paralelo em JSON. A segurança após queda depende da durabilidade das gravações e da recuperação, além da saúde do hardware.

**D22 — Managed Runtime (aprovada).** O Minehost instala e gerencia o Java privado e o JAR oficial no MVP. O perfil do mundo determina a versão principal do Java. Compartilhar instalações compatíveis entre mundos e permitir atualização de manutenção com reversão. Eclipse Temurin é a distribuição preferida, sujeita à validação nos sistemas suportados.

**D06 — Execução nativa (aprovada).** Manter o Minehost em Go e executar o servidor Vanilla em um processo Java separado no Windows e no Fedora. Usar diretórios locais por grupo e mundo. Dispensar Docker, WSL2 e wrappers. A lógica de sessão permanece comum, com diferenças de processos e arquivos tratadas nos adaptadores.

**D05 — Ciclo de vida do servidor (aprovada).** Confirmar prontidão por processo, logs, console e Server List Ping. Validar salvamento e parada por evidências combinadas, com prazos configuráveis por PC. O MVP começa exclusivamente com Minecraft Java Edition 26.4 Vanilla. Validar cada versão antes de ampliar o suporte. Ver RF07, RF09, RF22 e RF41–RF43 na [especificação](especificacao-minecraft-host-compartilhado.md).

**D13 — Vários mundos (aprovada).** Gerenciar vários mundos Java Vanilla com versões próprias e hospedar um por vez. Cada mundo tem perfil, arquivos e histórico isolados.

**D12 — Ciclo de vida (aprovada).** Um processo por PC reúne dois supervisores lógicos. Rede (`n-supervisor`) acompanha a conectividade enquanto o Minehost está em uso. Partida (`s-supervisor`) gerencia a hospedagem local até a publicação ou recuperação segura. A separação permite acompanhar a rede entre partidas e distinguir falhas de conexão de problemas no servidor. Ver [comandos e requisitos](especificacao-minecraft-host-compartilhado.md#administração-local-obrigatória-na-cli).

**D14 — GORM (aprovada).** Usar GORM com SQLite em Go puro para facilitar a distribuição sem CGO. Validar o driver escolhido nos dois sistemas.

**D16 — Checkpoints remotos (aprovada).** Durante a partida, agendar uma cópia a cada 15 minutos no MVP. Separar recuperação e publicação oficial.

**D17 — Grupos independentes (aprovada).** Uma instalação pode participar de vários grupos, com membros, permissões e mundos próprios.

**D18 — Papéis por grupo (aprovada).** O criador é OWNER. ADMIN pode promover membros a ADMIN. Somente OWNER pode remover ou rebaixar administradores. OPERATOR pode hospedar sem administrar. PLAYER joga sem acesso ao Drive. O host é temporário e os papéis valem para todos os mundos do grupo.

**Armazenamento (D19, parte aprovada).** Usar uma pasta privada do Meu Drive por grupo e OAuth individual para hosts confiáveis. Aceitar que os arquivos podem ter proprietários e cotas diferentes. Drive compartilhado institucional dispensável.

**D25 — Minehost Client (parte aprovada).** A GUI e a CLI usam diretamente o mesmo pacote Go e compartilham contratos de comunicação com o supervisor. Isso evita manter duas implementações do protocolo. Toda operação da GUI deve estar disponível pela CLI. Ver RF44, RF45 e CA43.

**D25.1 — Transporte local (alternativa B aprovada).** O Minehost Client se comunica com o supervisor por Unix domain socket no Fedora e named pipe local no Windows. Uma interface comum em Go isola as diferenças entre plataformas e dispensa uma porta TCP administrativa. A autenticação segue na D25.3 e o canal do auxiliar na D25.5.

**D25.2 — Mensagens e contratos (alternativa C aprovada).** Adotar gRPC com Protocol Buffers no MVP para compartilhar contratos tipados, gerar código Go e transmitir eventos continuamente entre o Minehost Client e o supervisor. A prova de conceito nos dois sistemas permanece pendente (RF46 e CA45).

**D24 — Controle do Java (opção B aprovada).** Um auxiliar local mantém o console e os logs do Java com RCON desligado. O MVP adota tolerância intermediária a falhas. A partida continua durante falhas isoladas do supervisor. Se o controle não puder ser recuperado, orientar recuperação assistida e admitir parada controlada em último caso, desde que seja seguro comandar a sessão. O canal entre supervisor e auxiliar segue em aberto na D25.5.

**D20 — Elegibilidade (alternativa A aprovada).** O host usa a própria conta. Exigir papel autorizado, recursos locais e capacidade disponível após cotas global e por grupo, reserva pessoal e uploads pendentes. Ver [política de armazenamento](armazenamento-e-elegibilidade.md).

O MVP prevê um único host autorizado por grupo e por instalação, servidor Java nativo, rede privada via Tailscale, cópias completas versionadas no Google Drive via rclone e cliente OAuth próprio. A especificação usa Firebase Authentication e Realtime Database como base do protocolo de coordenação. Qualquer mudança nessas premissas exige revisar os requisitos e os testes correspondentes.
