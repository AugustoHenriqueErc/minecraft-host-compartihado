# Minehost — Registros de decisões arquiteturais

Os ADRs registram o contexto, a escolha e as consequências das decisões já aprovadas. A numeração dos arquivos é independente dos IDs D e L. Os registros consolidam decisões relacionadas, inclusive alternativas adiadas. **Aprovação documental não significa validação técnica.**

| Registro | Decisões relacionadas |
|---|---|
| [001 · Monólito modular em Go](001-arquitetura-hexagonal.md) | D01 · D06 · D13 · D15 · D17 |
| [002 · Supervisor e controle do Java](002-supervisor-e-jvm-worker.md) | D02 · D05 · D12 · D22 · D23 · D24 · L04.2 |
| [003 · Diário local, preferências e credenciais](003-persistencia-local.md) | D03 · D08 · D14 · D28.2 · L03.1 · L04.4 |
| [004 · Coordenação compartilhada pelo Firebase](004-coordenacao-firebase.md) | D04 · L02 · L03.3 · L03.4 |
| [005 · Arquivos, checkpoints e retenção no Drive](005-armazenamento-drive.md) | D09 · D16 · D20 · D21 · D26 · D30 · L03.2 |
| [006 · Rede privada por grupo](006-rede-tailscale.md) | D07 · L04.3 |
| [007 · Exclusividade, publicação e recuperação](007-exclusividade-e-recuperacao.md) | L01 · L02 · L03.2–L03.5 · L04.1 · L04.4–L04.5 · D19.1 · D19.4 |
| [008 · Admissão, papéis e autoridade do host](008-identidade-e-permissoes.md) | D04 · D17 · D18 · D19 · D31 · L01 |
| [009 · Cliente Go e canais locais autenticados](009-comunicacao-entre-processos.md) | D08 · D25 · L03.2.4 · L04.2 |
| [010 · GUI desktop e CLI independente](010-interface-desktop.md) | D10 · D11 · D25 · D28.4 · D28.5 · L04.2 · L04.3 |
| [011 · Instalação, atualização e preservação de dados](011-distribuicao.md) | D22 · D27 · D28.6 |
| [012 · Entregas sequenciais e validação cruzada](012-estrategia-de-desenvolvimento.md) | D28.1 · D28.3 · D28.6 · D29 · D29.1 · L05 |

## Como consultar

- Para entender uma troca interrompida, comece pelo ADR 007. Consulte o 003 para o diário local, o 004 para a reserva e o 005 para a cópia remota.
- Para diagnosticar um servidor que continua ativo sem supervisor, use os ADRs 002 e 009 e o [diagrama de responsabilidades](../diagramas/responsabilidades.md).
- Para preparar uma entrega, confira a [especificação e os critérios de aceitação](../especificacao-minecraft-host-compartilhado.md), a [matriz de entregas](../entregas-mvp.md) e os [riscos](../riscos-seguranca.md). Os testes indicados em cada registro são uma seleção.

## Limites da consolidação

As [pendências](../decisoes-pendentes.md) mantêm os ensaios L06–L10 e de Wails. L11–L13 detalham persistência, contratos e operação nas etapas correspondentes. Estes registros preservam a ordem sequencial aprovada para a dupla e remetem à [organização do código aprovada para o MVP](../organizacao-do-codigo.md).

Ao substituir uma decisão, registrar o motivo e vincular o novo ADR ao anterior. Manter os IDs históricos para rastrear impactos na especificação e nos testes.

[013 · Recuperar apenas a última partida](013-recuperacao-ultima-partida.md) substitui os requisitos de histórico e retenção anteriores indicados no registro.
