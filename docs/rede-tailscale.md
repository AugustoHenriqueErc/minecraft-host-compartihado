# D07 — Endereço de jogo durante a troca de host

**MVP — Alternativa B aprovada.** Após cada troca de host, a CLI e a GUI exibem o IP Tailscale e a porta do host atual assim que a partida estiver pronta. O host pode copiar o endereço na GUI e compartilhá-lo com os jogadores.

**Pós-MVP — Endereço fixo por grupo.** A meta da alternativa C é permitir que um jogador sem Minehost salve uma única entrada no Minecraft. O nome deve funcionar quando o PC anterior estiver desligado. A troca continua exigindo desconexão e nova entrada. O link permanente `minehost://` identifica o grupo na aplicação e não resolve o endereço do servidor Java.

## Preparação da rede

O MVP prevê uma tailnet distinta por grupo, com administração manual assistida e IP direto. O [cliente comum do Tailscale](https://tailscale.com/docs/features/client/fast-user-switching) usa uma rede por vez. A seleção do grupo no Minehost precisa ser conferida contra a rede ativa. Registrar a identidade da rede esperada durante a configuração e validar em Fedora e Windows como recuperá-la sem privilégios administrativos. A faixa do IP sozinha não identifica a rede.

Antes do teste com dois grupos, verificar se os responsáveis conseguem disponibilizar duas redes independentes e convidar os participantes no plano escolhido. Uma possibilidade a testar é cada amigo administrar uma rede pessoal e convidar o outro. O responsável pela rede pode ser diferente do OWNER do Minehost. A [gestão de várias redes na mesma organização](https://tailscale.com/docs/features/multiple-tailnets) está em alpha privado e exige contrato comercial. Não presumir essa funcionalidade no MVP.

## Alternativas para o endereço

| Caminho | Como o jogador se conecta | Impacto na troca |
|---|---|---|
| B · IP atual | O host copia o endereço confirmado e o envia aos amigos. | Funciona com IP direto. O jogador precisa escolher o host correto. |
| MagicDNS por PC | O jogador salva uma entrada por computador. | O nome identifica o dispositivo. O [MagicDNS não aceita registros arbitrários](https://tailscale.com/docs/reference/dns-in-tailscale) para atualizar um alias do grupo. |
| C · Tailscale Services | O jogador salva o nome do serviço. | O [fluxo documentado](https://tailscale.com/docs/features/tailscale-services) exige hosts com tags, aprovação e anúncio via Serve. Avaliar com o Serve após o MVP. |
| C · DNS administrado pelo grupo | Um registro aponta para o IP Tailscale do host confirmado. | Mantém IP direto, mas requer DNS disponível sem o host anterior, atualização autorizada, tratamento de cache e cuidado com a exposição de metadados. |

## Critérios para avaliar a alternativa C após o MVP

1. Testar Fedora → Windows e Windows → Fedora, desligando o host anterior após a publicação confirmada. Usar um jogador sem Minehost e a mesma entrada salva no Minecraft 26.4.
2. Só atualizar o destino após reserva válida e prontidão (RF07). Recusar atualização de sessão antiga. O mecanismo de descoberta nunca decide quem pode hospedar.
3. Medir tempo de atualização e testar cache antigo, dois anúncios concorrentes e indisponibilidade da descoberta. Não direcionar jogadores para outro grupo. Manter a consulta do endereço confirmado como alternativa.
4. Conferir bloqueio pela LAN e pela rede de outro grupo, sem portas públicas. Se for preciso manter outro servidor ligado, distribuir credenciais administrativas ou usar Serve, adiar C.

Os testes com redes e computadores reais ainda estão pendentes.
