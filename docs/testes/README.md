# Minehost — Testes e simuladores

**Estratégia aprovada para o MVP (D28.1 e D28.6).** A [matriz de entregas](../entregas-mvp.md) atribui os critérios de aceitação a cada entrega. Este documento define como exercitá-los. Os comandos descrevem o Taskfile a implementar conforme cada marco.

## Organização híbrida

| Categoria | Local | O que verificar |
|---|---|---|
| Unitário | `*_test.go` junto ao código | Regras isoladas com `testing`, casos em tabela e respostas simuladas simples |
| Integração local | `tests/integration/` | Vários componentes, hosts simulados, arquivos temporários e SQLite real |
| Integração externa | `tests/integration/` em suítes separadas | Adaptadores contra emulador Firebase, Drive de teste ou Java com mundo descartável |
| Ponta a ponta | `tests/e2e/` e roteiros nesta pasta | Fluxos da CLI e da GUI, incluindo a troca entre Fedora e Windows |

Manter dados de exemplo junto ao teste em `testdata/` e os compartilhados em `tests/testdata/`. Usar dados fictícios e mundos descartáveis. Criar cada simulador junto ao teste enquanto tiver um único uso. Extrair os reutilizáveis para `internal/testkit/`, sem importar esse pacote no código de produção.

## Ambiente com múltiplos hosts

Desde M1A, criar um ambiente independente por teste com dois ou mais hosts. Cada host tem identidade, configuração, diretório temporário, credenciais fictícias, conectividade e Minecraft próprios. Em M1B, cada um recebe um SQLite real separado. Para simular reinício, recriar os componentes voláteis e reabrir o mesmo diretório e banco. Preservar o estado remoto e os demais hosts.

Os simuladores com estado implementam as interfaces consumidas pelos casos de uso. Adicionar capacidades conforme as entregas precisarem delas.

| Pacote em `internal/testkit/` | Comportamento |
|---|---|
| `coordinator` | Compartilhar grupos, reservas exclusivas, sessões e revisões entre hosts. Repetir os cenários de coordenação no emulador em L07. |
| `storage` | Compartilhar objetos remotos, respeitando permissões e cotas individuais. Interromper transferências e simular corrupção. |
| `minecraft` | Registrar inicializações, salvamentos, paradas e falhas da JVM por host. |
| `network` | Isolar um host ou serviço e restabelecer a comunicação sem reiniciar os outros. |
| `clock` | Avançar o tempo lógico para testar esperas, expirações, agendamentos, contagens regressivas e retenção. |
| `keyring` | Simular credenciais fictícias, expiração e cofre indisponível. |

## Provas de M1

1. **Disputa (CA02).** Sincronizar o início dos hosts por barreira em 100 rodadas independentes. Conferir uma única reserva vencedora e uma única inicialização por rodada. Usar canais ou barreiras para ordenar goroutines, evitando esperas arbitrárias.
2. **Falha antes do efeito.** Interromper o envio de A antes da publicação. Conferir que a revisão oficial permanece intacta, os dados locais persistem e B continua bloqueado.
3. **Falha após o efeito (CA21.1 e CA48).** Confirmar a publicação e a liberação no coordenador, descartar a resposta para A e permitir que B reserve. Reiniciar A e verificar que reconhece a revisão sem duplicá-la nem alterar a reserva de B.
4. **Tentativas (CA21.3).** Avançar o relógio em intervalos sucessivos de 5, 15 e 45 segundos. Verificar os limites antes e depois de cada vencimento. Reiniciar durante uma espera e conferir que o contador persiste e que nenhuma quarta tentativa automática ocorre.

Conforme os componentes forem integrados, testar também disco cheio, hash divergente, perda do Tailscale, falha de autenticação e quedas independentes do supervisor e da JVM. Confrontar os resultados com os [ensaios externos](../decisoes-pendentes.md#ensaios-a-prever-no-plano).

<a id="tarefas"></a>

## Execução local pelo Taskfile

| Comando planejado | Escopo |
|---|---|
| `task test:unit` | Testes unitários |
| `task test:integration` | Integrações locais com simuladores |
| `task test` | Unitários e integrações locais |
| `task check` | Verificação de formatação, análise estática e `task test`, sem modificar fontes |
| `task test:race` | Suíte local com detector de corridas quando disponível |
| `task coverage` | Relatório de cobertura dos testes locais |
| `task test:firebase` | [L07 — Regras e coordenação nos emuladores Firebase](l07-firebase.md) |
| `task test:drive` | Transferências e retomada com conta e pasta de teste autorizadas |
| `task test:rclone` | [Download e verificação do rclone oficial](m2-publicacao-remota.md), sem conta Google |
| `task test:vault` | [Cofre do sistema](m2-publicacao-remota.md) com senha fictícia, removida ao final |
| `task test:minecraft` | Servidor Java com mundo descartável |
| `task test:e2e` | Cenários automatizados de ponta a ponta |

Executar as integrações externas e os testes de ponta a ponta apenas sob demanda. Manter essas suítes fora da execução padrão de `go test ./...`, inclusive com `-race`. A verificação cotidiana deve funcionar sem contas, emuladores ou servidor Minecraft. Registrar como não executado qualquer ensaio sem ambiente disponível.

## Cobertura e roteiros manuais

Acompanhar percentuais sem mínimo global obrigatório. Priorizar exclusividade, concorrência, integridade dos mundos, publicação, recuperação, diário, permissões, operações destrutivas e sigilo das credenciais. Relacionar os cenários aos IDs da [especificação](../especificacao-minecraft-host-compartilhado.md). Uma simulação aprovada deixa pendente a validação real correspondente.

Versionar os roteiros nesta pasta à medida que cada marco se aproximar. Usar `m1-troca-simulada.md`, `m2-publicacao-remota.md`, `m3-partida-real.md`, `m4-troca-entre-pcs.md` e `m5-distribuicao.md`. Para M4, partir do [roteiro da primeira troca](../guia-minehost.md#conferir-o-progresso-na-primeira-troca).

Registrar cada execução por ambiente. Augusto valida no Fedora e Vitor no Windows.

| Commit | Sistema e versão | Responsável | Cenário e IDs | Esperado | Observado | Resultado | Evidências sem segredos e pendências |
|---|---|---|---|---|---|---|---|
| | | | | | | Aprovado, falhou ou não executado | |
