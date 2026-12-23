# ADR 006 — Rede privada por grupo

**Decisão aprovada para o MVP** · D07 · L04.3

## Contexto

Um PC pode pertencer a vários grupos. O servidor deve aceitar participantes do grupo em uso sem expor a porta à LAN nem depender do endereço do host anterior.

## Decisão

Usar uma tailnet por grupo e vincular o Java diretamente ao IP Tailscale confirmado do host. Configurar a rede de forma assistida. Verificar rede esperada, endereço, porta, escutas e resposta do jogo antes de divulgar o endereço.

Avaliar Tailscale, Firebase e Drive separadamente. A queda da rede privada retira o anúncio do endereço. Preservar Java, salvamento e reserva, mantendo checkpoints quando seguros e autorizados.

## Alternativas e motivos

Um endereço fixo do grupo facilitaria a troca, mas exigiria outra forma de anúncio e administração. Encaminhamento com Serve, DNS administrado e automação pela API ficam para avaliação futura.

## Consequências

O jogador precisa usar o endereço do host atual. Ao reconectar, revalidar a escuta. Se o novo IP exigir reinício, fazer uma parada controlada antes de hospedar novamente. A disponibilidade de um serviço não comprova acesso aos demais.

## Verificação

Com dois PCs, testar os dois sentidos, LAN, outro grupo e retorno com IP diferente (L10, CA10, CA73–CA76.1).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF69–RF72.1, RNF04 · [Estudo de rede](../rede-tailscale.md) · [Índice](README.md)
