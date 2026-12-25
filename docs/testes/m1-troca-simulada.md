# M1 — Troca simulada

[Plano de M1](../plano-implementacao/01-troca-simulada.md) · [Estratégia de testes](README.md)

## Reproduzir M1A

Na raiz, com Go e Task no PATH, executar `task setup`, `task check` e `go build ./...`. Para ver os cenários individualmente e repetir a disputa com o detector de corridas, usar um ambiente com suporte a cgo e compilador C.

```sh
go test -v -count=1 ./tests/integration
go test -race -count=10 ./...
```

Cada execução de CA02 começa com um grupo novo por rodada e uma revisão inicial publicada. Duas instalações independentes leem a mesma geração. A barreira libera as tentativas juntas. Os contadores do servidor simulado distinguem ganhar a reserva de iniciar efetivamente.

| Cenário | Evidência esperada |
|---|---|
| CA02 · TestCA02ExclusiveStart | Em cada uma das 100 rodadas, um início, uma recusa, titular vencedor em RUNNING e revisão anterior preservada |
| TestInstallationRejectsSecondGroup | Mesmo PC disputa grupos do mesmo projeto e de projetos distintos. Apenas um início local, com o outro grupo livre e a revisão preservada |
| CA13 · TestCA13ConcurrentInit | Um único criador. Repetir init preserva a revisão. ID e nome de mundo já usados são recusados |
| CA07 · TestCA07RejectInvalidatedPublisher | Após recuperação simulada e nova reserva, a publicação antiga é recusada e o estado permanece intacto |
| TestLostReservationReplyBlocksLocalStart | Reserva aceita sem resposta mantém PREPARING sem iniciar e bloqueia outro grupo local |
| TestPublishedSessionAllowsNextStart | Publicação confirma a nova revisão e libera o grupo. A revisão anterior é recusada como base |

## Contrato para M1B

- **Reserva.** O par projeto e grupo identifica o coordenador lógico. A solicitação inclui mundo, finalidade, geração lida, revisão base, UID, instalação e sessão. Na criação, a base está vazia. O grupo começa livre na geração zero. Reservar, mudar fase e publicar incrementam a geração a cada escrita. A primeira criação direta percorre PREPARING, UPLOADING e FREE nas gerações 1, 2 e 3.
- **Conflito.** O coordenador em memória serializa as escritas e compara a reserva completa. Uma instalação compartilha um controlador entre grupos. O bloqueio local de M1A existe apenas dentro do processo. A geração não substitui a validação de identidade.
- **Resposta incerta.** O adaptador deve devolver `ErrUncertain` se não puder confirmar o resultado de uma reserva. Verificar a identidade remota antes de retomar. A consulta atual compara a sessão ativa e o head. M1B deve consultar também o histórico quando outra revisão já tiver avançado.
- **Esboço do diário L11.** Persistir antes do efeito a solicitação, operação, parâmetros sem segredos, identidades, revisão base, geração, etapa, tentativa e horário da próxima tentativa. Em transação separada registrar resultado, referência verificada e estado de reconciliação. Após reabertura, conferir o histórico antes de reenviar. Isolar arquivos divergentes e manter o bloqueio em caso de dúvida.
- **Limites da simulação.** Os papéis são dados de teste. A invalidação simula uma recuperação já autorizada. M1B deve exercitar a persistência e o isolamento físico de cópias de CA07. As regras remotas e a verificação real dos objetos dependem de M2.

## Evidência local

Fedora 45 x86_64, Git 2.56.1, Go 1.27.5 e Task 3.55.0, árvore de trabalho de `feat/reserva` sobre `876864f`. Verificações locais aprovadas, incluindo dez execuções com detector de corridas (1.000 rodadas de CA02). Compilação cruzada dos pacotes para Windows amd64 aprovada. Execução nativa no Windows e revisão dos contratos pela dupla pendentes.

<a id="m1b"></a>

## M1B — Persistência e retomada

Na raiz, executar `task setup`, `task check`, `task test:unit`, `task test:integration`, `task test:race` quando suportado e `task coverage`. Para testar o driver em Go puro no Fedora, usar `CGO_ENABLED=0 go test -count=1 ./...` e `CGO_ENABLED=0 go build ./...`. No PowerShell, definir `$env:CGO_ENABLED = '0'` em um terminal separado e executar os mesmos comandos Go. O detector de corridas precisa de cgo habilitado.

Os testes usam um [diário SQLite](../diario-local.md) em diretório temporário por instalação. Para localizar os cenários, executar `go test -count=1 -v ./internal/adapters/sqlite ./tests/integration`.

| Critérios | Evidência local | Limite da prova |
|---|---|---|
| CA14 | Trocar diretórios, reabrir a intenção e identificar a cópia ativa e a anterior | Marcadores fictícios, sem JVM |
| CA21, CA22 | Encerrar subprocesso com transação aberta. Preservar a última gravação confirmada. Recusar banco corrompido e escrita em conexão somente leitura | Reinício abrupto de VM pendente |
| CA21.1, CA48.1 | A perde a confirmação. B reserva ou avança a revisão. Reabrir A conclui o diário sem repetir o envio ou alterar B. Cinco operações distintas permanecem na sessão | Coordenador e Minecraft simulados |
| CA21.3, CA48.2 | Interromper envio, recusar B, reabrir durante cada prazo e verificar os dois lados do vencimento. Após esgotamento, exigir ação manual e reutilizar IDs | Demais etapas externas, cotas e limpeza em M2 e M5 |
| CA22.1 | Separar catálogo parcial, vazio e nunca consultado por conta. Reabrir eventos e preservar operação pendente na atualização | Comparação CLI e GUI posterior |
| CA27 | Driver sem cgo, migração, WAL, integridade e concorrência no Fedora | Execução nativa no Windows pendente |
| CA48 | Repetir a mesma solicitação em oito chamadas concorrentes e após reabertura. Recusar contexto diferente | Reautorização real em M2 e M3 |
| CA48.3, CA48.4 | Persistir a decisão entre cancelamento e gravação. Impedir publicação de captura incerta. Bloquear acesso negado e isolar cópia revogada | Combinar falhas de Java, rede e autenticação reais em M3 e M4 |

**Resultado em Fedora 45 amd64.** Árvore de trabalho de `feat/diario` sobre `effa8d7`. Testes locais, detector de corridas e compilação sem cgo aprovados. A compilação cruzada dos pacotes e do teste de integração para Windows amd64 passou. Registrar a execução nativa separadamente.
