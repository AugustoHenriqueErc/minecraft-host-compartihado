# M3A — Contrato local do supervisor

[Entrega](../plano-implementacao/m3/M3A-supervisor.md) · [ADR 009](../adr/009-comunicacao-entre-processos.md) · [Protobuf](../../proto/supervisor/v1/supervisor.proto)

## L12 — Proposta inicial do canal do cliente

O contrato `minehost.v1` separa o estado da instância local das operações por mundo. O canal do Worker será independente. As chamadas abaixo descrevem o comportamento esperado na integração. A prova atual exercita o fluxo de estado em Go, sem abrir um canal IPC.

| Chamada | Comportamento esperado |
|---|---|
| `GetStatus` | Ler estado e cursor da mesma instância. A consulta não inicia uma partida. |
| `WatchStatus` | Entregar a sincronização inicial e as mudanças na mesma assinatura. Cancelar a assinatura encerra apenas o acompanhamento. |
| `Start` | Solicitar hospedagem de mundo existente com projeto, grupo, mundo, revisão base e `request_id`. Validar a revisão, elegibilidade e autorização antes de reservar. |
| `Stop` | Exigir o mesmo contexto de mundo e a sessão alvo. Uma solicitação antiga não pode parar uma nova sessão. |
| `GetOperation` | Consultar por um único identificador de solicitação ou operação, após conferir solicitante e contexto. |

Autenticar cada chamada e abertura de fluxo com a credencial vigente da instância no transporte local protegido. Validar o usuário do sistema e reautorizar cada ação no grupo. Não incluir credenciais nos dados de negócio, erros ou registros. Após troca de instância, obter a credencial atual antes de abrir outra assinatura.

### Sequência e sincronização

O supervisor começa em `STARTING` com sequência zero. O [histórico circular](../../internal/supervisor/status.go) pertence à instância inteira e contém apenas mudanças do ciclo local. Nenhum evento contém dados de grupos. O cursor reúne o identificador da instância e a última sequência aplicada pelo cliente.

- Sem cursor, com outra instância, com sequência futura ou com lacuna maior que a capacidade, substituir a observação por um estado completo.
- Se o cursor já estiver atualizado ao conectar, confirmar o estado completo uma vez. Durante a assinatura, aguardar a mudança seguinte sem repetir o estado.
- Com lacuna coberta, aplicar os eventos após o cursor em ordem. Com capacidade dois e sequência atual dois, o cursor zero recebe um e dois. Se a sequência atual avançar para três antes da leitura, o mesmo cursor zero exige sincronização completa.
- O cliente só alcançou a posição anunciada quando a sequência aplicada atingir `latest_sequence`. Perda de contato implica `UNKNOWN` no cliente, com os últimos dados e horário conhecidos. Bloquear ações de alteração até sincronizar e validar a recuperação da sessão. A perda de contato, por si só, não autoriza reinício.

### Aceite, repetição e cancelamento

Antes do envio, gerar um `request_id` por intenção lógica. No supervisor, registrar em uma transação SQLite o vínculo com `operation_id`, identidade autenticada, ação, projeto, grupo, mundo e revisão base ou sessão. Só então iniciar os efeitos. Reautorizar antes de devolver o resultado anterior. Repetir uma parada com a mesma sessão e os mesmos parâmetros devolve a operação original. Trocar a sessão usando o mesmo pedido gera conflito.

Se a resposta se perder ou o prazo expirar, consultar pelo `request_id` antes de reenviar. Só reenviar após ausência confirmada, preservando o identificador. Cancelar a espera ou fechar a CLI não cancela uma operação aceita nem libera reserva. Após resultado incerto, reconciliar pelo diário conforme RF19.

### Erros e compatibilidade

Proposta de códigos para os primeiros casos de L12. O adaptador deve traduzir causas reconhecidas para `Failure` com mensagem e ação em português, sem copiar o erro bruto. Usar detalhes de status gRPC para recusas antes do aceite e `Operation.failure` para falhas da operação registrada.

| Condição | Categoria e código | Ação | Nova tentativa |
|---|---|---|---|
| Referência de mundo incompleta | `VALIDATION / INVALID_WORLD` | Corrigir os identificadores | Não |
| `session.ErrBusy` | `CONFLICT / SESSION_ALREADY_ACTIVE` | Consultar a partida ativa | Não |
| Mesmo pedido com parâmetros divergentes | `CONFLICT / REQUEST_MISMATCH` | Conferir a operação original | Não |
| Credencial local rejeitada | `AUTHENTICATION / INSTANCE_UNAUTHORIZED` | Conferir a instância e renovar a credencial | Não repetir com a mesma credencial |
| `session.ErrDenied` | `PERMISSION / OPERATION_DENIED` | Conferir o papel no grupo | Não |
| `session.ErrUncertain` | `NETWORK / RESULT_UNCERTAIN` | Consultar e reconciliar antes de repetir | Somente a consulta |
| Causa desconhecida | `INTERNAL / INTERNAL_ERROR` | Consultar o diagnóstico local | Não |

Manter os números dos campos e dos valores publicados. Reservar nomes e números removidos. Adicionar campos opcionais sem mudar o sentido dos antigos. Estados desconhecidos não habilitam comandos. Mudanças incompatíveis exigem outra versão do pacote e validação com cliente anterior.

## Como verificar

Na raiz, executar `go test -race -count=20 ./internal/supervisor`. Os [testes](../../internal/supervisor/status_test.go) cobrem troca de instância, lacuna no limite, consumidor lento, sequência futura, cancelamento e duas assinaturas independentes.

Para validar o esquema com Buf 1.50.0, executar em `proto/`

```sh
npx --yes @bufbuild/buf@1.50.0 build
npx --yes @bufbuild/buf@1.50.0 lint
npx --yes @bufbuild/buf@1.50.0 format --diff --exit-code
```

A validação do esquema não comprova compatibilidade entre binários. Ainda é preciso gerar os adaptadores, exercitar o transporte autenticado nos dois sistemas, conectar o diário, verificar os códigos e repetir os exemplos com um cliente v1 anterior.
