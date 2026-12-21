# Minehost — Decisões pendentes

Use este documento para discutir o que ainda falta definir antes de implementar e distribuir o Minehost. As recomendações são propostas. Ao aprovar uma decisão, registre a escolha e o motivo na [especificação](especificacao-minecraft-host-compartilhado.md), atualize o [guia de uso](guia-minehost.md) se o fluxo mudar e retire a pendência desta lista.

## Por onde começar

As três primeiras respostas orientam o restante da arquitetura.

1. **Público.** O objetivo é atender aos dois amigos ou facilitar a instalação por grupos independentes? Sugestão inicial para o MVP — atender aos dois amigos e documentar a configuração manual. Uma distribuição pública exigiria decidir como cada grupo provisiona suas próprias credenciais e regras de acesso.
2. **Interface.** A CLI será a única interface ou existe intenção de criar um aplicativo desktop? A CLI já está prevista. Sugiro manter mensagens e interação com o terminal separadas da lógica de sessão para permitir uma interface gráfica futura.
3. **Progresso em risco.** Se o PC do host ficar irrecuperável durante uma partida de quatro horas, é aceitável voltar à última sessão publicada? Hoje a especificação prevê publicação após parada segura. Se a resposta for negativa, definir quanto progresso se admite perder e como obter uma cópia consistente durante a sessão antes de escolher a frequência dos backups. Salvar no disco do host não protege contra a perda desse PC.

## Antes de implementar o núcleo

| ID | Decisão em aberto | Recomendação e motivo |
|---|---|---|
| D01 | Como organizar o código e as dependências? | Confirmar Go, já indicado na especificação, e adotar um monólito modular com arquitetura hexagonal enxuta. Separar as regras de sessão dos adaptadores de Firebase, rclone, Docker e Tailscale para simular falhas nos testes. |
| D02 | A CLI encerra após iniciar o servidor, mantém um supervisor por partida ou usa um serviço permanente? | Começar com CLI sob demanda se bastar publicar no encerramento. O Docker mantém o jogo ativo e o próximo comando detecta falhas. Se houver tarefas periódicas, avaliar um supervisor por partida. |
| D03 | Como persistir o diário local de recuperação? | Comparar SQLite e JSON com substituição atômica. Testar interrupções durante a gravação e a troca de diretórios nos dois sistemas. Preferir JSON se a retomada for confiável com um único registro de sessão. |
| D04 | Como autenticar os jogadores no Firebase? | Avaliar e-mail e senha ou login com Google. Testar a renovação e a revogação na CLI e definir como cadastrar os dois UIDs. O OAuth do rclone autoriza o Drive e continua independente. |
| D05 | Como confirmar que o servidor está pronto e que salvou o mundo ao parar? | Definir os sinais do processo, dos registros e dos comandos administrativos que confirmam cada etapa. Testar inicialização lenta, falha de gravação e tempo limite. Na dúvida, preservar a reserva e os arquivos. |

## Antes do primeiro teste com dois PCs

| ID | Decisão em aberto | Recomendação e motivo |
|---|---|---|
| D06 | Onde executar o Minehost no Windows e guardar o mundo? | Comparar a CLI nativa com a execução dentro do WSL2. Validar acesso aos volumes Linux, caminhos com espaços e recuperação depois de reiniciar o PC. |
| D07 | Como expor a porta do jogo apenas pelo Tailscale? | Testar a vinculação ao endereço privado e o encaminhamento TCP privado para localhost. Escolher por sistema após verificar entrada pelo Tailscale e bloqueio pela LAN comum. |
| D08 | Onde guardar credenciais e configurações locais? | Avaliar o cofre do sistema e arquivos com acesso restrito. Documentar como renovar o acesso sem apagar uma sessão pendente. Manter segredos fora do perfil compartilhado, dos logs e dos backups. |
| D09 | Quando avisar que pode faltar espaço? | Medir o espaço necessário para baixar, extrair e preservar a cópia anterior. Definir limites de alerta no PC e no Drive e um procedimento manual de limpeza que preserve a revisão publicada. A exclusão automática está fora do MVP. |
| D10 | Quais parâmetros usar na primeira partida? | Combinar versão do Minecraft Java, imagem compatível fixada por digest, modo, dificuldade e criação ou importação do mundo. Definir memória por PC e antecedência do aviso de encerramento. |

## Antes de distribuir

- **Instalação e atualização.** Escolher entre binários por plataforma e instaladores. Sugiro validar primeiro se o segundo jogador consegue configurar o ambiente apenas com o guia e o diagnóstico de `minehost doctor`.
- **Ferramentas de desenvolvimento.** Decidir se a CLI precisa de Cobra, se a configuração local usará TOML ou JSON e se a biblioteca padrão de testes do Go é suficiente. Avaliar Testify, golangci-lint, GitHub Actions e GoReleaser conforme surgirem necessidades de teste e distribuição.
- **Processo de desenvolvimento.** Escolher entre manter especificação, plano de tarefas e testes no repositório ou adotar Spec Kit. Sugiro começar com os documentos existentes e escrever primeiro os testes de concorrência e recuperação.

## O que já está definido

O MVP prevê dois operadores, um único host autorizado por vez, Docker Compose, rede privada via Tailscale, cópias completas versionadas no Google Drive via rclone e cliente OAuth próprio. A especificação usa Firebase Authentication e Realtime Database como base do protocolo de coordenação. Qualquer mudança nessas premissas exige revisar os requisitos e os testes correspondentes.
