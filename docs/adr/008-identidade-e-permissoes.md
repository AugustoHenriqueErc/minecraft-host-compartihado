# ADR 008 — Admissão, papéis e autoridade do host

**Decisão aprovada para o MVP** · D04 · D17 · D18 · D19 · D31 · L01

## Contexto

Uma pessoa pode apenas jogar, hospedar ou administrar grupos distintos. A posse do link de ingresso e o nome exibido pelo jogo são insuficientes para identificar um membro autorizado.

## Decisão

Entrar no Minehost com Google pelo Firebase. O link permanente `minehost://` indica o destino. O convite individual para e-mail verificado vale sete dias. O aceite vincula atomicamente o UID como OPERATOR e consome o convite. Distinguir autenticação da conta, associação no grupo e permissão para a ação.

OWNER, ADMIN e OPERATOR podem hospedar se elegíveis. Jogadores precisam de rede e whitelist, sem exigir conta Minehost. Pedidos privilegiados pelo jogo exigem vínculo confirmado entre perfil Minecraft e UID por grupo. O host decide pedidos de backup e troca. OWNER e ADMIN podem iniciar parada remota controlada sem aceite adicional do host, que ainda pode cancelar a contagem.

## Alternativas e motivos

Exigir uma conta do Minehost para jogar obrigaria convidados a entrar no grupo de operadores. Convite permanente com autoridade embutida impediria revogação individual segura. A separação permite retirar um operador e manter seu acesso ao jogo.

## Consequências

O OWNER não pode sair ou transferir a titularidade no MVP. A saída planejada exige preservar as cópias necessárias e aguardar a publicação do host. Só o OWNER pode remover outro host em emergência. Aplicar a recuperação do [ADR 007](007-exclusividade-e-recuperacao.md) separadamente.

Verificar permissões externas mesmo após a remoção no Firebase. Drive e Tailscale exigem ações assistidas. Uma cópia já baixada pode permanecer com o antigo membro.

## Verificação

Testar convite adulterado, recusa por papel, remoção parcial, vínculo de jogador e parada remota (CA28–CA29, CA57–CA64, CA67–CA68, CA72–CA72.3, CA89).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF09.3–RF09.5, RF26–RF27, RF59–RF68.3, RF82–RF86 · [Matriz de permissões](../matriz-permissoes.md) · [Índice](README.md)
