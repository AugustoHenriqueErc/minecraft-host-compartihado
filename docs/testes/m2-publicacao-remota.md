# M2 — Publicação remota

[Plano de M2](../plano-implementacao/02-publicacao-remota.md) · [Estratégia de testes](README.md) · [Política de armazenamento](../armazenamento-e-elegibilidade.md)

## M2B — Cálculo de capacidade

As regras da D09 e da D20 ficam em `internal/storage/capacity.go`. Elas recebem medidas já obtidas e não consultam disco, Drive ou SQLite. Na raiz, executar o comando abaixo no Fedora ou no Windows.

```sh
go test -count=1 -v ./internal/storage
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA77 | Margem mínima e percentual, arredondamento e exemplo de 18,25 GB locais e 7,5 GB no Drive | O chamador informa as etapas e omite a cópia anterior já contabilizada |
| CA31 | Menor saldo entre cota global, grupo e Drive. Saldo exato, déficit de um byte e saldo desconhecido | Medidas fictícias. Privacidade das cotas e bloqueio antes da reserva dependem da integração |
| CA79 | Cinco estados, com limites de 100% e 120% inclusive | Oscilação ao longo do tempo e reação durante a partida pendentes |

Os pisos de criação da CA78 estão definidos como constantes. A verificação antes da reserva e após a geração do mundo depende da integração.

## M2B — Reservas de bytes

O [diário](../diario-local.md) guarda as cotas e os objetos em `internal/adapters/sqlite/reservation.go`. O saldo é conferido e reservado na mesma transação, antes do envio. A operação correspondente já precisa existir no diário.

```sh
go test -count=1 -v ./internal/adapters/sqlite
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA31 | Vinte reservas simultâneas por duas conexões ao mesmo banco. Só quatro cabem, com o orçamento final preservado. Cotas isoladas por grupo e limite global comum | Uma instalação. A mesma conta usada em outro PC não compartilha as reservas |
| CA32 | Reserva mantida após reabrir o banco, repetição sem novo desconto, confirmação e liberação idempotentes | Interrupção de envio real e `retry` pendentes |
| CA27 | Migração da versão 1 para a 2 preserva a operação. Versão futura recusada | Execução nativa no Windows pendente |

**Regras para a integração.** Manter `RESERVED` enquanto o resultado for incerto, inclusive com objeto incompleto no Drive. Chamar `ReleaseBytes` somente após confirmar que o arquivo não ocupa espaço. Registrar em `ObservedAt` o instante anterior à consulta do Drive. Uma confirmação posterior a ele continua descontada, para não contar com espaço já usado. O Drive pode atualizar a cota com atraso, a verificar no L08.

## M2B — Extração segura

O pacote `internal/adapters/ziparchive` confere tamanho e SHA-256, valida todas as entradas e só depois extrai em uma pasta temporária ao lado do destino. O destino precisa estar ausente e só aparece ao final. As restrições de nomes do Windows valem também no Fedora.

```sh
go test -count=1 -v ./internal/adapters/ziparchive
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA03 | Alteração de cada byte e cópia truncada recusadas. Destino existente preservado e nenhuma sobra após falha | Download real e bloqueio da inicialização dependem da integração |
| CA11 | Travessia, caminhos absolutos, links, nomes reservados e colisões de maiúsculas recusados antes de gravar | Recusa do coordenador para UID sem permissão pertence à M2A |
| RNF02 | Limites de bytes e entradas, CRC, tamanhos falsos e ZIP64 com mais de 65.535 entradas | Arquivo individual acima de 4 GB pendente |

**Regras para a integração.** Passar em `Required` o caminho de `level.dat` conforme a estrutura da captura, ainda a definir em M3B. Trocar a pasta extraída com o mundo ativo somente com registro no diário (CA14). Após uma queda, pastas `.extract-*` podem ser descartadas quando nenhuma extração estiver em curso. A extração aceita arquivos extras, sem permissão de execução. A lista de conteúdo permitido da RNF01 e a identidade do mundo da RF06 continuam pendentes.

## M2B — Identidade do objeto e reenvio

O chamador escolhe o `objectId` e o registra no diário antes do envio. `Upload` recebe esse ID e recusa sobrescrever um objeto existente. A publicação consulta se o objeto está ausente, incompleto ou verificado antes de reenviar.

```sh
go test -count=1 -v ./internal/adapters/filesystem ./tests/integration
```

| Critério | Evidência local | Limite da prova |
|---|---|---|
| CA23.2 | Envio interrompido no meio, troca do objeto, reabertura do banco e resposta perdida. Uma única revisão aponta para o objeto verificado | Coordenador em memória e arquivos locais. Migração entre titulares pendente |
| CA04 | Falha durante o envio preserva a revisão anterior e bloqueia o outro host até a publicação | Corte de rede real no L08 |
| RF73 | ZIP de dados já comprimidos, maior que o conteúdo original, aceito | Tamanho extraído ainda não consta da intenção de publicação |

**Regras para a integração.** Informar ausência somente com confirmação do Drive. Falha de rede ou de acesso deve voltar como erro, sem trocar o objeto. Reservar bytes para o objeto substituto e manter a reserva do descartado até confirmar que ele não ocupa espaço.

Pendentes na M2B: medição real de disco e Drive, reconciliação com objetos enviados por outros PCs, uso das reservas no envio, rclone, cofre do rclone, integração com M2A e L08.
