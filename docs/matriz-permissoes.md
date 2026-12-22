# Minehost — Matriz de permissões por grupo

A mesma pessoa pode administrar o grupo MPMG e apenas jogar no grupo Faculdade. Dentro de cada grupo, seu papel vale para todos os mundos. **Host** é quem detém a reserva da sessão. Hospedar não promove o membro nem concede OP no Minecraft.

## Regras aprovadas para o MVP

O criador recebe `OWNER`. No MVP, ele não pode sair do grupo, ser removido ou rebaixado, nem transferir a titularidade. Essa regra vale também para alterações diretas no Firebase. O grupo confia em todos os participantes habilitados a hospedar, pois eles têm acesso aos arquivos locais e aos backups no Drive.

| Ação | OWNER | ADMIN | OPERATOR | PLAYER |
|---|---|---|---|---|
| Jogar em qualquer mundo do grupo | Sim | Sim | Sim | Sim |
| Hospedar com capacidade suficiente e reserva exclusiva | Sim | Sim | Sim | Não |
| Definir cotas da própria conta de hospedagem | Sim | Sim | Sim | Não |
| Alterar a contribuição de outro membro | Não | Não | Não | Não |
| Acessar backups pelo Drive | Sim | Sim | Sim | Não |
| Publicar o progresso da sessão ativa | Se for host | Se for host | Se for host | Não |
| Encerrar a partida local com `minehost stop` | Se for host | Se for host | Se for host | Não |
| Promover outro membro a ADMIN | Sim | Sim | Não | Não |
| Rebaixar ou remover ADMIN | Sim | Não | Não | Não |
| Promover a si mesmo ou liberar uma reserva por mudança de papel | Não | Não | Não | Não |

A [elegibilidade para hospedar](armazenamento-e-elegibilidade.md) é avaliada por mundo. O papel continua válido para o grupo inteiro. Não ter espaço para hospedar não impede jogar.

Mesmo o proprietário deve seguir o protocolo de recuperação quando o host está indisponível. Nenhum papel autoriza iniciar uma segunda sessão para o mesmo grupo.

## Assistente de partida aprovado (D31)

Todo jogador admitido pode abrir o menu e consultar o resumo da partida, inclusive sem conta Minehost. O resumo omite dados pessoais, endereços e acesso aos arquivos.

| Ação | OWNER | ADMIN | OPERATOR | PLAYER |
|---|---|---|---|---|
| Solicitar backup ou se oferecer como próximo host pelo jogo | Vinculado | Vinculado | Vinculado | Não |
| Aprovar ou recusar pedidos pelo jogo | Host vinculado | Host vinculado | Host vinculado | Não |
| Criar checkpoint manual após confirmação | Se for host | Se for host | Se for host | Não |

O host pode decidir pela CLI ou GUI autenticada sem estar no jogo. Aplicar RF09.3–RF09.5 a cada pedido e confirmação.

## Permissões propostas para validação

Estas linhas registram a proposta em discussão. Até a aprovação, negar por padrão as ações administrativas ainda indefinidas. A tabela não dispensa os requisitos de reserva exclusiva, confirmação e validação da [especificação](especificacao-minecraft-host-compartilhado.md).

| Ação | OWNER | ADMIN | OPERATOR | PLAYER |
|---|---|---|---|---|
| Consultar grupo, membros, mundos e host | Sim | Sim | Sim | Sim |
| Consultar histórico público do grupo sem dados de acesso aos arquivos | Sim | Sim | Sim | Sim |
| Editar grupo, convidar e remover jogadores ou operadores | Sim | Sim | Não | Não |
| Atribuir OPERATOR a um jogador | Sim | Sim | Não | Não |
| Excluir grupo | Sim | Não | Não | Não |
| Sair do grupo | Não (decidido) | Sim | Sim | Sim |
| Criar, importar, configurar ou arquivar mundo | Sim | Sim | Não | Não |
| Excluir mundo permanentemente | Sim | Não | Não | Não |
| Solicitar troca de host | Sim | Sim | Sim | Não |
| Solicitar encerramento ao host remoto | Sim | Sim | Não | Não |
| Consultar checkpoints | Sim | Sim | Sim | Não |
| Restaurar revisão ou checkpoint e autorizar recuperação excepcional | Sim | Sim | Não | Não |
| Autorizar limpeza automática dos próprios checkpoints (D26) | Sim | Sim | Sim | Sim |
| Configurar retenção | Sim | Sim | Não | Não |
| Configurar armazenamento ou autorizar exclusão manual de backups | Sim | Não | Não | Não |

## Onde cada permissão é aplicada

| Sistema | Controle | O que verificar |
|---|---|---|
| Firebase | UID e papel por grupo nas regras do banco | Negar operações sem autorização, inclusive por acesso direto e escrita em um nível superior. O cache local não concede acesso. |
| Meu Drive | Pasta privada por grupo, compartilhada com contas individuais de hospedagem | Conferir quem pode editar, quem é dono de cada arquivo e se os outros hosts conseguem baixar as cópias. |
| Tailscale | Acesso dos dispositivos autorizados à porta do jogo | Testar acesso após troca de grupo e revogação. A presença na rede não concede hospedagem. |
| Minecraft | Conta autenticada e whitelist atual do grupo | Conferir a lista também após restaurar um mundo antigo. Gerenciar OP separadamente. |

### Limites da confiança no Meu Drive

Uma pasta do **Meu Drive** compartilhada com editores atende ao MVP se a instituição permitir compartilhar com as contas dos amigos. O Drive compartilhado institucional fica fora do MVP. Cada host autoriza o rclone com sua própria conta. Nunca distribua tokens da conta estudantil.

O papel OWNER do Minehost não transfere a propriedade dos arquivos do Google. Quem envia uma cópia normalmente é seu proprietário e consome a própria cota. Um editor pode alterar arquivos diretamente no Drive, fora das regras do Minehost. Remover uma referência à cópia de outra pessoa não garante que o espaço tenha sido liberado. Preserve uma cópia independente dos mundos importantes.

Consulte as orientações do Google sobre [compartilhamento](https://support.google.com/drive/answer/7166529?hl=pt-BR), [permissões de editores](https://developers.google.com/workspace/drive/api/guides/ref-roles) e [exclusão por proprietário](https://support.google.com/drive/answer/2375102?hl=en).

## Roteiro de conferência de acesso

1. **Entrada.** Confirme grupo, conta Minecraft e dispositivo. Para quem só joga, a autorização na rede e na whitelist dispensa UID Firebase. Para acesso ao Minehost, confira também o convite prévio e o UID vinculado no aceite. Para quem vai hospedar, teste envio e leitura de arquivos descartáveis nos dois sentidos com contas diferentes. PLAYER participa sem rclone.
2. **Mudança de papel.** Reavalie cada sistema separadamente. Ao rebaixar para PLAYER, retire o acesso aos backups e preserve o acesso ao jogo. Para uma promoção, valide o Drive antes de hospedar.
3. **Saída planejada de membros sem papel OWNER.** Se o membro hospeda, conclua a publicação antes da saída. Confira se o grupo continuará tendo acesso aos arquivos dele. Quando necessário, faça cópias verificadas sob uma conta que permanecerá no grupo e reconcilie as referências antes de retirar o acesso.
4. **Revogação.** Confira Firebase, pasta e compartilhamentos diretos, rede, whitelist e OP. Registre verificações incompletas como pendentes. A remoção não apaga cópias já baixadas. Se a saída for emergencial, preserve o bloqueio para recuperação.

O fluxo de emergência, a automação das verificações e a autoridade para recuperação excepcional permanecem em discussão na [D19](decisoes-pendentes.md).
