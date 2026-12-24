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

Pendentes na M2B: medição real de disco e Drive, reservas de bytes no SQLite, rclone, cofre, integração com M2A e L08.
