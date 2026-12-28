# ADR 013 — Recuperar apenas a última partida

**Decisão de produto aprovada em 26/12/2026** · Integração completa e validação real pendentes

## Decisão

O Minehost permite continuar o mundo a partir do progresso mais recente recuperável. O MVP deixa de oferecer escolha de versões históricas para restauração e deixa de exigir um catálogo permanente de revisões antigas.

Após encerramento normal, a fonte é a última cópia oficial publicada. Após queda, preferir o salvamento do host original quando sua identidade e integridade puderem ser verificadas. Se ele estiver inacessível, oferecer recuperação do último checkpoint remoto verificado com confirmação da possível perda de progresso posterior. Horário de arquivo sozinho não estabelece autoridade sobre o mundo.

Manter uma cópia oficial atual e o último checkpoint remoto válido da sessão pertinente. Durante a substituição, preservar a cópia anterior até verificar o novo objeto e confirmar a publicação. A limpeza continua dependente da conta, do consentimento do titular e da ausência de pendências. Nenhum arquivo real será excluído como efeito desta decisão documental.

## Controle da publicação

Preservar IDs de sessão, instalação, operação, objeto, revisão base e geração. Esses identificadores continuam necessários para exclusividade, repetição segura e isolamento de progresso divergente. Uma publicação antiga não pode substituir a base atual.

A ausência de uma operação no registro atual não prova que ela nunca foi publicada. O contrato da C4 mantém apenas a referência atual no campo legado `history`, substituída atomicamente conforme o [ADR 004](004-coordenacao-firebase.md#c4-publicacao). Consultar a publicação atual e comparar revisão, sessão, base e objeto com a intenção do diário. Se corresponder, concluir apenas o diário. Se a reserva original e a base ainda forem válidas, reconciliar o objeto antes de retomar. Se outra sessão avançou a base ou invalidou a reserva, isolar a publicação local sem afirmar sucesso. Uma consulta inconclusiva mantém a pendência, sem efeitos. Não manter comprovantes ou histórico permanente adicionais nesta etapa.

Isso substitui, para hospedagens, a conclusão automática pelo histórico após avanço de outra sessão em RF19.3, L03.3, L03.4 e CA21.1. O reconhecimento local abaixo encerra o impedimento isolado. A primeira criação (`PUBLISH_FIRST`) tem um fluxo distinto: se sua confirmação só for buscada depois que outra hospedagem substituiu a referência, ela conserva a pendência e não repete a criação. O encerramento assistido dessa pendência inicial ainda precisa de integração; não aplicar a ação destinada a `PUBLISH` a ela.

Para uma operação já bloqueada em `DIVERGENT` após isolamento bem-sucedido, permitir reconhecimento explícito da pendência local pelo mesmo usuário e instalação, com papel ativo no grupo e evidência da parada segura. Encerrar como `FAILED`, resultado `ISOLATION_ACKNOWLEDGED`, mantendo a razão, a intenção e os arquivos isolados. Isso não confirma nem cancela uma publicação remota, não libera reservas e não autoriza limpeza. Repetir pelo mesmo ID é inócuo. O encerramento retira somente esse impedimento local; uma nova hospedagem continua sujeita às verificações normais. Esta resolução local não substitui a integração do contrato remoto C4 ao controlador.

## Substituição das decisões anteriores

Esta decisão prevalece sobre RF12, RF76 e RF78 quanto à seleção de versões antigas e à retenção configurável de múltiplas revisões e checkpoints. Prevalece sobre a exigência de histórico permanente dos ADRs 004, 005 e 007 e da D26. Os trechos anteriores são mantidos como registro da decisão substituída até a implementação do novo contrato.

RF19.3, RF11, L03.3 e L03.4 precisam de adaptação técnica preservando seus objetivos de reconciliação, atomicidade e proteção da última cópia válida. RF85 continua subordinada à proteção da cópia atual e das pendências. Os comandos de histórico e restauração seletiva saem do escopo do MVP. Diagnóstico de uma operação pendente continua necessário.

## Verificação necessária

- Continuar a última partida após publicação normal e após troca de host.
- Recuperar o último checkpoint autorizado quando o host original estiver indisponível.
- Preservar a cópia anterior em falha de upload, verificação ou confirmação.
- Reconciliar uma publicação sem resposta após outra sessão ter avançado o mundo.
- Recusar escrita de sessão antiga e limpeza de objeto ainda usado ou pendente.

A aprovação de produto não aprova novas regras Firebase. As regras e os adaptadores devem passar pelos testes locais antes de qualquer ensaio externo.
