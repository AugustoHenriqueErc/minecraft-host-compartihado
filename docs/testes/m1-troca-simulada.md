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
| TestInstallationRejectsSecondGroup | Mesmo PC disputa grupos de projetos distintos. Apenas um início local |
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
