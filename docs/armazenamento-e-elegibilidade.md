# Armazenamento e elegibilidade para hospedar

## D20 — Alternativa A no MVP

Cada host envia checkpoints e revisões com o próprio OAuth. O Minehost usa a pasta do grupo no Meu Drive e verifica a capacidade da conta que fará o upload. O PC de outro membro pode ficar desligado. Uma conta sem capacidade suficiente continua apta a jogar se estiver autorizada.

O suporte a Drives compartilhados do Google Workspace fica fora do MVP. Uma conta institucional ainda pode usar uma pasta do Meu Drive se as regras da instituição permitirem.

### Limites e privacidade

| Controle | Quem define | Aplicação |
|---|---|---|
| Cota pessoal global | Titular da conta | Soma dos objetos próprios do Minehost em todos os grupos |
| Contribuição por grupo | Titular da conta | Limite da parcela dessa conta destinada ao grupo |
| Reserva pessoal | Titular da conta | Espaço livre que o Minehost deve preservar para outros usos |
| Retenção de checkpoints | Política do grupo (D26) | Quantidade e volume por mundo, independentemente de quem enviou |

As cotas são limites de uso do Minehost. Não reservam espaço físico no Google. Somar as contribuições dos membros não determina quanto o host consegue enviar. Nenhum administrador pode alterar a cota alheia. Manter capacidade total, consumo pessoal e outros grupos privados. O grupo pode ver a elegibilidade para o mundo selecionado e quando foi verificada. Dados antigos ou desconhecidos devem ser sinalizados.

### Como avaliar uma sessão

1. Confirmar grupo, mundo, papel OWNER, ADMIN ou OPERATOR, ausência de pendências e recursos locais para baixar, extrair, executar, compactar e preservar a cópia anterior.
2. Conferir a conta OAuth, acesso à pasta e capacidade atual. Reconciliar os objetos por identificador e proprietário entre Drive e SQLite. Considerar arquivos incompletos que ainda ocupam espaço. Não contar duas vezes objetos já refletidos no saldo do Drive.
3. Calcular os saldos em bytes. Descontar de cada saldo os compromissos ainda não contabilizados no respectivo consumo.

   ```text
   pessoal = limite global − consumo próprio em todos os grupos − reservas globais
   grupo   = limite do grupo − consumo próprio nesse grupo − reservas do grupo
   drive   = livre real − reserva pessoal − uploads ainda não refletidos no Drive
   disponível = máximo(0, mínimo(pessoal, grupo, drive))
   ```

4. Comparar o disponível com a estimativa de uma revisão final e do próximo checkpoint completo, incluindo o espaço temporário antes de qualquer limpeza. Usar a última revisão verificada como referência e exibir a hipótese de crescimento. A margem e o cálculo para mundos novos seguem na D09. Em criação e importação, validar também o tamanho real da primeira publicação antes de enviar.
5. Se a estimativa couber, prosseguir para a reserva exclusiva no Firebase. A elegibilidade pode mudar e não concede a reserva. Se faltar capacidade, a contribuição for zero ou não for possível confirmar o saldo, interromper o início antes de reservar e indicar o motivo. Outro operador pode tentar com a própria conta.

**Exemplo.** Restam 18 GB na cota global, 6 GB na contribuição do grupo e 40 GB livres após a reserva pessoal. Sem uploads pendentes, o limite efetivo é 6 GB. Se a estimativa total for 8 GB, faltam 2 GB na contribuição do grupo. Aumentar a cota global não resolve esse caso.

### Durante a sessão

- Antes de cada upload, revalidar o tamanho real e registrar a reserva de bytes em transação curta no SQLite. Manter espaço estimado para a revisão final ao aceitar um checkpoint. Converter a reserva em consumo após confirmação. Em resultado incerto, reconciliar antes de repetir.
- Se o checkpoint não couber, avisar, registrar o atraso e preservar a última cópia válida. Nunca impedir o salvamento local ou o encerramento do jogo por falta de cota.
- Se a publicação final não couber, manter a cópia local, a reserva do grupo e o diário para `minehost retry`. Não iniciar outra hospedagem nem trocar de conta automaticamente.
- Registrar proprietário, grupo, mundo, objeto, tamanho e estado do envio. Guardar limites e reservas locais por conta, compartilhados pelos supervisores. Alterações no Drive e uploads de outros dispositivos podem mudar o saldo entre verificações. O MVP não promete exclusão mútua de gastos entre instalações.

## D26 — Retenção e limpeza de checkpoints

**MVP aprovado · Alternativa A — Limpeza automática adiada por proprietário**

O grupo mantém por padrão os três checkpoints válidos mais recentes por mundo, somando todos os hosts. A retenção vale para as cópias ativas. Os arquivos pendentes continuam ocupando espaço na conta do proprietário até a confirmação da liberação da cota. Pendências de limpeza de terceiros não bloqueiam a hospedagem.

1. Ao atingir a retenção, preparar e validar a nova cópia local. Se o checkpoint mais antigo for do host atual e houver pelo menos dois válidos, excluir o mais antigo elegível antes do envio, preservando o mais recente. Se a retenção for um ou só restar uma cópia válida, enviar e validar a nova antes de descartar a anterior.
2. Se o mais antigo pertencer a outro host, enviar com a cota do host atual. Só após validar o novo checkpoint, atualizar a lista ativa e registrar a pendência do proprietário no Firebase em uma única transação. Se faltar espaço, adiar o envio e alertar o host.
3. Ao abrir o Minehost, mesmo sem hospedar, ou ao solicitar limpeza, o aplicativo do titular processa as pendências com seu próprio OAuth e consentimento prévio. As credenciais ficam no dispositivo.
4. Antes de qualquer exclusão definitiva, conferir a conta, o identificador do arquivo, o grupo, o mundo e a retenção atual. Confirmar que o arquivo é um checkpoint do Minehost e impedir que seja selecionado para recuperação durante a exclusão. Preservar a revisão publicada, arquivos protegidos e a última cópia válida. Se houver dúvida, suspender a exclusão e reconciliar antes de tentar novamente.

**Exemplo de consumo distribuído.** Dez contas com três arquivos de 3 GB cada ocupam 90 GB no total. São 9 GB ativos e 81 GB pendentes, com 9 GB por conta apenas para checkpoints.

**Pós-MVP aprovado · Alternativa C — Serviço centralizado de limpeza**

O serviço poderá processar pendências com o dispositivo do proprietário desligado, mediante autorização OAuth individual e revogável. Prever proteção das credenciais, auditoria das exclusões e as mesmas verificações de segurança do MVP.

### Exemplo de troca de host

- Exemplo da proposta, contando apenas checkpoints de 3 GB por mundo. Se A possui três e B envia mais dois, A continua usando 9 GB e B usa 6 GB. Se os dois mais antigos de A forem descartáveis, após a exclusão definitiva pelo titular e a atualização da cota, A passa a usar 3 GB. Os [itens na lixeira ainda consomem espaço](https://support.google.com/drive/answer/6374270?hl=pt-BR). A revisão publicada, outras cópias e os arquivos temporários são contabilizados à parte.

### Interface

A [CLI](guia-minehost.md#configurar-o-armazenamento) mostra o limite determinante, saldo, estimativa, déficit e como corrigir a situação. Na GUI do MVP, apresentar um painel pessoal de consumo global e por grupo, discriminar checkpoints e revisões por mundo e indicar quem pode hospedar sem expor as cotas privadas dos demais.

## D21 — Alternativa B após o MVP

Avaliar um provedor voluntário de armazenamento independente do papel de host. Um operador sem cota própria poderia transferir uma cópia pela rede privada ao supervisor de outro membro disponível. O provedor validaria grupo, sessão, limite e integridade antes de enviar com seu próprio OAuth. Os tokens ficariam no PC do titular.

Antes de implementar, definir consentimento e revogação, autenticação entre dispositivos, protocolo separado da administração local, reserva de capacidade, seleção do provedor, retomada após desconexão e responsabilidade pela retenção. Preservar a alternativa A quando o host tiver espaço próprio. Não exigir outro PC online para esse fluxo.
