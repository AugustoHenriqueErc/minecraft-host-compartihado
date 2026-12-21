# Minehost — Riscos de segurança e recuperação

Registro de decisões de projeto, atualizado em 21/12/2026. Os cenários abaixo orientam a discussão e os testes. Nenhuma vulnerabilidade foi confirmada em uma implementação. P0 indica impacto potencial crítico para o MVP e P1 indica robustez operacional. A coluna de situação registra as decisões de escopo, independentemente da prioridade inicial.

## Registro incremental

| ID | Cenário e impacto | Situação e vínculo | Evidência esperada |
|---|---|---|---|
| SEC01 | Endereço ausente ou incorreto expõe o jogo na LAN. | P0 · D07 aberta | Na inicialização sem endereço privado, recusar exposição ampla. Conferir IPv4 e IPv6, porta real e bloqueio pela LAN nos dois sistemas (CA10). |
| SEC02 | Membro de outro grupo alcança o jogo do grupo ativo. | P0 · D07 e D19 abertas | Testar grupos distintos no mesmo PC. Verificar separadamente alcance TCP e admissão pela whitelist. Avaliar portas distintas e políticas Tailscale sem regras amplas conflitantes. |
| SEC03 | Um dispositivo autorizado perdido ou comprometido conserva acesso. | P1 · Fora do MVP por decisão de escopo | Após o MVP, avaliar inventário, revisão de dispositivos, alertas e revogação coordenada. Manter os controles normais de associação e saída de membros (D18 e D19). |
| SEC04 | O Java executado com a conta do host pode alcançar arquivos pessoais. | Isolamento adicional descartado. Risco residual comunicado no MVP (D06, D22, RF38). | Conferir aviso e recomendações nos dois sistemas (CA39). Manter as verificações de origem e integridade já previstas. |
| SEC05 | Acesso indevido ao console administrativo ou perda de controle do Java após falha. | P0 · D24 aberta, relacionada à D05 | Validar reinício, queda inesperada, salvamento e ausência de exposição administrativa (CA16 e CA25). Ver análise abaixo. |
| SEC06 | Outro usuário ou dispositivo envia comandos ao supervisor. | P0 · D02 e D08 | Verificar autenticação local, rejeição de conexões externas e de chamadas sem credencial. Não aceitar execução arbitrária de comandos. |
| SEC07 | Uma queda do Tailscale é confundida com fim de sessão. | P1 · D12 aprovada, comportamento de reconexão na D07 | Simular desconexão e retorno com endereço alterado. Preservar reserva e progresso, informar degradação e impedir segunda hospedagem (CA19). |
| SEC08 | Exaustão de memória, disco ou CPU interrompe a partida ou publicação. | P1 · D09 e D20 | Medir o processo inteiro, além do heap. Testar espaço insuficiente e sobreposição de checkpoints (CA24, CA32 e CA35). |
| SEC09 | Restaurar um backup reativa membros ou privilégios antigos. | P0 · D18 e D19 | Restaurar uma revisão anterior à saída de um membro. Aplicar a whitelist atual e validar OP, endereço e porta antes de aceitar conexões. |
| SEC10 | Tokens locais vazam em logs, argumentos, ambiente do Java ou backups. | P0 · D08 aberta | Usar credenciais fictícias e verificar arquivos exportados, logs, configuração de lançamento e permissões locais (RNF01 e RNF05). |
| SEC11 | Revogação no Firebase deixa acesso externo ativo. | P0 · D19 aberta | Conferir Drive, rede e Minecraft separadamente. Mostrar pendências até confirmação e preservar a reserva se o removido for host (RF27 e CA26). |
| SEC12 | Um mundo importado fornece código ou caminhos indevidos. | P0 · D22 aprovada | Rejeitar caminhos inseguros, ignorar scripts e usar somente artefatos oficiais verificados pelo Minehost (CA11, CA34 e CA37). |

## SEC04 — Aviso ao operador

Não exigir conta dedicada, sandbox ou container para executar o servidor. A execução local mantém o alcance das permissões da conta usada. A confiança nos operadores não elimina esse risco.

Texto sugerido para a primeira configuração de hospedagem na CLI e na GUI, também disponível no diagnóstico:

> O servidor Minecraft roda com as permissões da sua conta e pode acessar arquivos pessoais. Use uma conta comum, sem privilégios de administrador ou root. Mantenha o Java gerenciado e o servidor atualizados. Importe apenas mundos de confiança e mantenha credenciais fora da pasta do mundo.

Exibir como orientação, sem exigir aceite adicional. O Minehost deve manter a validação de JARs, excluir binários e segredos dos backups e evitar repassar credenciais ao processo Java. Essas medidas reduzem a exposição, sem isolar processos executados pela mesma conta.

## SEC05 — Como recuperar o controle do servidor?

A D05 define como confirmar que o servidor salvou. A D24 define como o supervisor envia comandos e recupera esse canal. A porta do jogo e o console administrativo têm finalidades distintas. RNF04 proíbe publicar o console na LAN ou no Tailscale.

| Opção em avaliação | Vantagem | Limite que precisa ser testado |
|---|---|---|
| Entrada padrão do Java ligada diretamente ao supervisor | Sem porta administrativa e com poucas peças | Um processo novo não recupera automaticamente o canal anterior pelo PID. Reinício planejado e queda inesperada exigem soluções diferentes. |
| Processo local auxiliar do mesmo executável Go | Mantém o console e os logs enquanto o supervisor reinicia. Permite manter RCON desligado. | Exige um processo adicional, comunicação local restrita e tratamento da perda do próprio auxiliar. Altera o desenho de processos da D02 se aprovada. |
| RCON restrito ao host | Permite abrir uma nova conexão de controle após o reinício | Só considerar se for possível demonstrar isolamento real em cada versão e sistema, inclusive com o jogo disponível no Tailscale. Conectar a localhost não prova que o servidor escuta apenas localmente. Exige proteção da credencial. |

### Critérios para fechar a D24

1. Reiniciar o supervisor durante uma partida. Confirmar que o mesmo Java continua ativo, os jogadores permanecem e o novo supervisor consegue solicitar e confirmar um salvamento. Ler logs ou encontrar o PID não basta.
2. Simular queda do supervisor durante a captura. Confirmar que o salvamento automático volta a funcionar ou que a falha é detectada e o operador recebe instruções de recuperação. Não publicar captura duvidosa.
3. Testar tentativa de controle por outro usuário local, pela LAN e pelo Tailscale. Verificar que nenhum segredo aparece nos logs ou backups.
4. Simular perda do canal e reutilização do PID. Bloquear comandos sobre processo incerto, preservar a reserva e orientar recuperação. Não iniciar uma segunda JVM nem liberar o mundo por timeout.

**Recomendação para avaliação:** se CA16 continuar obrigatório, testar primeiro o auxiliar local com RCON desligado. O auxiliar mantém os canais do Java e aceita somente operações previstas do supervisor autenticado. A regra de negócio, a reserva e a publicação continuam sob responsabilidade do supervisor de Partida. Fechar a CLI ou a GUI não participa desse ciclo.

Referências para a prova de conceito — [entrada padrão em Go](https://pkg.go.dev/os/exec#Cmd.StdinPipe) e [controle de acesso a named pipes no Windows](https://learn.microsoft.com/en-us/windows/win32/ipc/named-pipe-security-and-access-rights).

## Como atualizar

Para cada decisão, registrar o escopo e o risco residual aqui, atualizar [decisões pendentes](decisoes-pendentes.md) e refletir os requisitos aprovados na [especificação](especificacao-minecraft-host-compartilhado.md). Atualizar o [guia](guia-minehost.md) quando mudar a experiência do usuário. Distinguir decisão aprovada de controle verificado em teste.
