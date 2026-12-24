# M1 — Troca simulada

[Plano geral](README.md) · [Anterior — Preparação](00-preparacao.md) · [Próximo — Publicação remota](02-publicacao-remota.md)

Usar a [preparação](00-preparacao.md) e os [cenários controlados](../testes/README.md). A disputa pode ser testada em memória em M1A. O marco só fecha com a reabertura dos dois bancos independentes em M1B.

## Entregas

<a id="m1a"></a>

- [M1A · Reserva exclusiva](m1/M1A-reserva.md)

<a id="m1b"></a>

- [M1B · Diário e retomada](m1/M1B-diario.md)

<a id="demonstracao"></a>

## Demonstração do marco

Dois hosts simulados usam SQLite separado, arquivos temporários e adaptadores simulados para coordenador, armazenamento e Minecraft. Demonstrar a disputa e as duas falhas do [roteiro de M1](../testes/m1-troca-simulada.md).

<a id="validacao-conjunta"></a>

## Validação conjunta

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M1A e M1B | `4583ab9` | Windows · dupla, versões a registrar | CA02, CA07, CA13, CA14, CA21, CA22, CA27, CA48 e subitens cobertos pelos testes | `go test ./...` aprovado em `session`, `config`, `sqlite` e `tests/integration` | Aprovado nos testes locais | Pendentes versões do ambiente, build sem cgo, detector de corridas e reinício de VM |
