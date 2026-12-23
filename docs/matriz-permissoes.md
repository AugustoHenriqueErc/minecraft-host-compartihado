# Minehost — Matriz de permissões por grupo

A mesma pessoa pode administrar o grupo MPMG e apenas jogar no grupo Faculdade. Dentro de cada grupo, seu papel vale para todos os mundos. **Host** é quem detém a reserva da sessão. Hospedar não promove o membro nem concede OP no Minecraft.

## Dois cadastros por grupo

- **Membros do Minehost** têm UID Firebase e um dos três papéis abaixo. O papel permite operações na aplicação.
- **Jogadores do Minecraft** entram pela whitelist do grupo, identificados pelo UUID do perfil, com acesso autorizado pela rede privada. Podem jogar em todos os mundos do grupo sem UID Firebase. Essa autorização é necessária inclusive para o OWNER jogar.

O vínculo opcional entre os cadastros permite identificar o membro no assistente de partida (D31). Cada cadastro mantém permissões próprias.

## Regras aprovadas para o MVP

Somente o UID registrado pelo proprietário no console do Firebase pode criar grupos naquele projeto. O criador recebe `OWNER` em cada grupo. Os demais membros precisam de autorização específica em cada grupo. No MVP, ele não pode sair do grupo, ser removido ou rebaixado, nem transferir a titularidade. Essa regra vale também para alterações diretas no Firebase. O grupo confia em todos os participantes habilitados a hospedar, pois eles têm acesso aos arquivos locais e aos backups no Drive.

| Ação | OWNER | ADMIN | OPERATOR |
|---|---|---|---|
| Cadastrar, alterar ou remover jogadores do grupo | Sim | Sim | Não |
| Hospedar com capacidade suficiente e reserva exclusiva | Sim | Sim | Sim |
| Configurar retenção de checkpoints e revisões por mundo (D26) | Sim | Não | Não |
| Autorizar limpeza dos próprios arquivos elegíveis (D26) | Sim | Sim | Sim |
| Definir cotas da própria conta de hospedagem | Sim | Sim | Sim |
| Alterar a contribuição de outro membro | Não | Não | Não |
| Acessar backups pelo Drive | Sim | Sim | Sim |
| Publicar o progresso da sessão ativa | Se for host | Se for host | Se for host |
| Restaurar revisão ou checkpoint com reserva exclusiva | Sim | Sim | Não |
| Remover o host em emergência sem liberar a reserva (D19.4) | Sim | Não | Não |
| Invalidar sessão em recuperação excepcional (D19.1) | Sim | Sim | Não |
| Encerrar a partida local com `minehost stop` | Se for host | Se for host | Se for host |
| Convidar e remover operadores | Sim | Sim | Não |
| Convidar diretamente como ADMIN ou OWNER | Não | Não | Não |
| Promover outro membro a ADMIN | Sim | Sim | Não |
| Rebaixar ou remover ADMIN | Sim | Não | Não |
| Promover a si mesmo ou liberar uma reserva por mudança de papel | Não | Não | Não |

A [elegibilidade para hospedar](armazenamento-e-elegibilidade.md) é avaliada por mundo. O papel continua válido para o grupo inteiro. Não ter espaço para hospedar não impede jogar.

Mesmo o proprietário deve seguir o protocolo de recuperação quando o host está indisponível. Nenhum papel autoriza iniciar uma segunda sessão para o mesmo grupo.

## Assistente de partida aprovado (D31)

Todo jogador admitido pode abrir o menu e consultar o resumo da partida, inclusive sem conta Minehost. O resumo omite dados pessoais, endereços e acesso aos arquivos.

| Ação | OWNER | ADMIN | OPERATOR |
|---|---|---|---|
| Solicitar backup ou se oferecer como próximo host pelo jogo | Vinculado | Vinculado | Vinculado |
| Aprovar ou recusar pedidos pelo jogo | Host vinculado | Host vinculado | Host vinculado |
| Criar checkpoint manual após confirmação | Se for host | Se for host | Se for host |

O host pode decidir pela CLI ou GUI autenticada sem estar no jogo. Aplicar RF09.3–RF09.5 a cada pedido e confirmação.

## Administração e visibilidade aprovadas (D19.5–D19.9)

| Ação | OWNER | ADMIN | OPERATOR |
|---|---|---|---|
| Consultar grupo, membros, papéis, host e partida | Sim | Sim | Sim |
| Consultar mundos, configurações compartilhadas, revisões, checkpoints e consumo agregado por mundo | Sim | Sim | Sim |
| Consultar histórico de ações administrativas | Sim | Sim | Não |
| Consultar cotas, consumo pessoal, credenciais ou logs locais de terceiros | Não | Não | Não |
| Editar nome, descrição e configurações gerais do grupo | Sim | Sim | Não |
| Alterar a pasta de armazenamento do grupo | Sim | Não | Não |
| Excluir definitivamente o grupo ou um mundo após confirmação | Sim | Não | Não |
| Sair voluntariamente do grupo | Não | Sim | Sim |
| Criar, configurar, arquivar ou desarquivar mundo | Sim | Sim | Não |
| Solicitar troca de host | Sim | Sim | Sim |
| Solicitar encerramento remoto da partida | Sim | Sim | Não |
| Autorizar exclusão manual de backup elegível | Sim | Não | Não |

**D19.5 e D19.6 — Exclusão permanente (A).** Para simplificar o ciclo de vida, a exclusão confirmada é imediata, sem lixeira ou prazo de recuperação. Exigir grupo livre e ausência de publicação ou recuperação pendente. Se a intenção for apenas retirar um mundo de uso, arquivá-lo. A exclusão do cadastro no Minehost e a limpeza dos arquivos de cada titular no Drive são operações distintas.

**D19.7 — Encerramento remoto (alternativa C aprovada).** OWNER e ADMIN podem iniciar a parada controlada da sessão remota mesmo quando o host está ausente. O supervisor do host valida a solicitação e inicia automaticamente a parada controlada sem aguardar o aceite do host (RF84). O host mantém a opção de cancelar a contagem conforme RF80. A troca de host pelo jogo continua sujeita à aprovação da D31.

**D19.8 — Exclusão manual de backups (B).** A autorização do OWNER identifica a cópia. O titular do arquivo mantém o controle sobre a execução da limpeza. Aplicar as [proteções da D26](armazenamento-e-elegibilidade.md), inclusive quando o OWNER for também o titular.

**D19.9 — Visibilidade.** Para facilitar a escolha do host sem expor a conta dos membros, mostrar elegibilidade e data da verificação junto dos totais do mundo. Restringir a auditoria administrativa a OWNER e ADMIN. A visualização pelo jogo continua limitada ao resumo da D31.

<a id="d19"></a>

## D19 — Recuperação e saída de membros (decisões aprovadas)

### D19.1 — Recuperação excepcional (B)

Permitir que OWNER ou ADMIN ativo intervenha individualmente, inclusive se o host for o OWNER. Exigir apenas o OWNER deixaria a dupla sem saída se ele perdesse acesso. Exigir duas aprovações teria o mesmo problema. Um OPERATOR pode relatar a falha e recuperar a própria sessão com controle validado.

1. Priorizar a retomada no PC original. Se o host recuperar acesso e ainda detiver a reserva, retomar o envio normal.
2. Se a retomada for inviável, exigir confirmação de que o Java antigo parou. Registrar como isso foi confirmado. Ausência na rede e perda de login são inconclusivas. Em dúvida, manter o bloqueio.
3. Mostrar a última revisão verificada, os checkpoints disponíveis e o progresso em risco. Exigir aceite explícito da perda possível. Se nenhuma cópia for verificável, manter o bloqueio e buscar os dados originais.
4. Conferir no Firebase papel, sessão, geração e revisão base na mesma operação condicional que invalida a sessão e registra autor, motivo e horário. Recusar se o host já publicou ou a reserva mudou. Preservar o histórico e a revisão oficial. Isolar dados divergentes quando o PC antigo voltar.
5. Para voltar a um checkpoint, usar a restauração normal com reserva exclusiva e nova publicação. Invalidar a sessão não remove o membro nem transfere a titularidade. A RF68 continua exigindo publicação final para remover o host pelo fluxo normal. A exceção por perda de confiança segue a D19.4.

### D19.2 — Migração assistida na saída planejada (B)

Proteger em cada mundo a revisão atual, as cópias dentro da retenção, a última válida de cada tipo e os arquivos protegidos ou em uso. Considerar todos os mundos do grupo, mesmo quando quem sai não é o último host.

1. Listar os arquivos do titular que sai e identificar quais cópias protegidas dependem dele. Se já existir outra cópia verificada e acessível sob uma conta que fica, reutilizá-la.
2. Com consentimento e espaço na conta de destino, copiar o que faltar. Conferir tamanho, integridade e leitura remota com a conta que fica. Atualizar as referências sem criar nova revisão nem alterar a autoria da partida.
3. Revalidar inventário, retenção e reserva antes da saída. Se faltar espaço, a cópia falhar ou surgir nova dependência, manter a saída planejada pendente e indicar o motivo. Não excluir automaticamente os originais. Para excedentes, manter metadados e indicar disponibilidade conforme D26.
4. Em revogação externa, registrar o que ficou inacessível. Bloquear o início do mundo cuja revisão atual não possa ser validada. Nunca promover um checkpoint silenciosamente.

**D19.2.1 — Espaço insuficiente (B1 + B2).** Aguardar espaço ou permitir que apenas o OWNER ajuste explicitamente a retenção por mundo dentro da D26. Manter pelo menos uma revisão oficial e um checkpoint quando existentes. Recalcular o inventário e o déficit antes de retomar. A redução não autoriza apagar originais nem ignorar proteções ou consentimento.

### D19.3 — Remoção assistida no MVP (B)

Aplicar automaticamente no Firebase as alterações autorizadas, invalidando vínculo e pedidos pendentes. Se o jogador também for removido, sincronizar automaticamente a whitelist pelo host. Para quem continua jogando, preservar cadastro e acesso ao jogo. Conferir OP separadamente. Orientar o administrador na retirada manual do acesso ao Tailscale quando aplicável (D07). Para o Drive, orientar o compartilhamento e a revogação manuais pelo responsável da pasta. Testar leitura e envio com as contas disponíveis e indicar o que exige conferência humana, inclusive acessos diretos a arquivos. Adiar alterações automáticas de permissões do Drive.

Mostrar por serviço o resultado, a data e a origem da verificação (teste ou confirmação manual). Distinguir acesso confirmado, acesso negado e resultado inconclusivo. Uma falha de rede não comprova revogação. Manter pendências externas visíveis após a remoção no Firebase. Aplicar o roteiro abaixo conforme a pessoa vá continuar jogando ou sair por completo.

### D19.4 — Remoção emergencial do host (B)

Somente o OWNER pode remover um host ADMIN ou OPERATOR por perda de confiança antes da publicação final. Confirmar explicitamente o risco de perda de progresso. Revogar imediatamente a associação no Firebase e bloquear a publicação da sessão antiga, preservando a reserva em RECOVERY e a auditoria (RF68.3). Orientar a retirada dos acessos externos pela D19.3. Registrar cópias inacessíveis sem aguardar a migração planejada.

A revogação não comprova que o Java parou. O grupo permanece bloqueado até que o OWNER ou um ADMIN ativo cumpra a D19.1. Sem confirmação de parada ou cópia verificada, manter o bloqueio.

**Ensaios propostos para L01 e SEC11**

- Disputar a remoção emergencial com a publicação final e testar a readmissão do antigo host (CA72.3).

- Simular perda de acesso do OWNER, tentativa por OPERATOR e intervenção por ADMIN. Repetir com Java ainda ativo e com publicação concorrente. Verificar a rejeição de uma publicação tardia da sessão invalidada.
- Retirar um membro com arquivos em dois mundos. Interromper a cópia no segundo, retomar sem duplicar a primeira e conferir a leitura após a retirada do acesso.
- Remover a associação no Firebase mantendo um compartilhamento direto no Drive. Conferir a pendência e preservar a whitelist quando a pessoa continuar apenas como jogador.

## Onde cada permissão é aplicada

| Sistema | Controle | O que verificar |
|---|---|---|
| Firebase | UID e papel por grupo nas regras do banco | Negar operações sem autorização, inclusive por acesso direto e escrita em um nível superior. O cache local não concede acesso. |
| Meu Drive | Pasta privada por grupo, compartilhada com contas individuais de hospedagem | Conferir quem pode editar, quem é dono de cada arquivo e se os outros hosts conseguem baixar as cópias. |
| Tailscale | Tailnet exclusiva por grupo e acesso dos dispositivos autorizados à porta do jogo | Testar acesso após troca de grupo e revogação. A presença na rede não concede hospedagem. |
| Minecraft | Conta autenticada e whitelist atual do grupo | Conferir a lista também após restaurar um mundo antigo. Gerenciar OP separadamente. |

### Limites da confiança no Meu Drive

Uma pasta do **Meu Drive** compartilhada com editores atende ao MVP se a instituição permitir compartilhar com as contas dos amigos. O Drive compartilhado institucional fica fora do MVP. Cada host autoriza o rclone com sua própria conta. Nunca distribua tokens da conta estudantil.

O papel OWNER do Minehost não transfere a propriedade dos arquivos do Google. Quem envia uma cópia normalmente é seu proprietário e consome a própria cota. Um editor pode alterar arquivos diretamente no Drive, fora das regras do Minehost. Remover uma referência à cópia de outra pessoa não garante que o espaço tenha sido liberado. Preserve uma cópia independente dos mundos importantes.

Consulte as orientações do Google sobre [compartilhamento](https://support.google.com/drive/answer/7166529?hl=pt-BR), [permissões de editores](https://developers.google.com/workspace/drive/api/guides/ref-roles) e [exclusão por proprietário](https://support.google.com/drive/answer/2375102?hl=en).

## Roteiro de conferência de acesso

1. **Entrada.** Confirme grupo, conta Minecraft e dispositivo. Para quem só joga, a autorização na rede e na whitelist dispensa UID Firebase. Para acesso ao Minehost, confira também o convite prévio e o UID vinculado no aceite. Para quem vai hospedar, teste envio e leitura de arquivos descartáveis nos dois sentidos com contas diferentes. Quem só joga dispensa rclone.
2. **Mudança de papel.** Reavalie cada sistema separadamente. Se um operador passar a apenas jogar, remova sua associação ao Minehost, invalide o vínculo e retire o acesso aos backups. Preserve o cadastro de jogador e o acesso à porta do jogo. Para uma promoção, valide o Drive antes de hospedar.
3. **Saída planejada de membros sem papel OWNER.** Se o membro hospeda, adie a remoção até confirmar a publicação final e a liberação da reserva. Confira a reserva novamente ao efetivar a remoção. Confira se o grupo continuará tendo acesso aos arquivos dele. Aplique a migração da D19.2 antes de retirar o acesso.
4. **Revogação.** Confira Firebase, pasta e compartilhamentos diretos, rede, whitelist e OP. Registre verificações incompletas como pendentes. A remoção não apaga cópias já baixadas. Se o acesso for revogado externamente durante a hospedagem, preserve a reserva para recuperação.

5. **Emergência.** Aplicar D19.4 e conferir os acessos externos. A autorização para recuperar uma sessão pela D19.1 não concede permissão para remover o host.
