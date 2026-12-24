# M2B — Objetos, elegibilidade e publicação

[Plano geral](../README.md) · [Marco M2](../02-publicacao-remota.md) · [Demonstração](../02-publicacao-remota.md#demonstracao)

**Estado** Em andamento · **Responsável atual** Augusto · **Inicial** Vitor

**Branch** `feat/drive` · **Tarefa atual** `feat/cota-publicacao-inicial` · **Depende de** [M2A](M2A-firebase.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Testes locais aprovados. [Capacidade, reservas, extração, reenvio, rclone privado, configuração criptografada, espaço do disco e objetos pelo rclone](../../testes/m2-publicacao-remota.md) testados em Linux. Drive e L08 pendentes |
| Windows · Vitor | Testes locais, rclone oficial e cofre nativo aprovados em `7668342`. Espaço do disco integrado em `40217e8`, com o valor medido a registrar. Objetos pelo rclone pendentes |

## Escopo e tarefas

Download e verificação do rclone privado, integração com o cofre de M2A, acesso à pasta, cotas, espaço, integridade e retomada. Integrar com M2A e publicar a referência somente após verificar o objeto. Proteger a última cópia válida.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF06, RF10–RF12, RF20, RF23, RF29–RF31, RF56–RF58, RF73–RF74
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA03, CA04, CA11, CA15, CA23.2, CA24.1, CA30, CA31, CA32, CA33, CA37.1, CA54, CA55, CA77, CA79, CA79.1
- [Riscos](../../riscos-seguranca.md) — SEC08, SEC10, SEC12

- [x] Implementar e testar o adaptador local de objetos, a verificação de integridade e os limites iniciais de capacidade.
- [ ] Preparar rclone privado verificado e integrar o cofre. Validar acesso à pasta de cada conta separadamente do aceite no Firebase. Criar task test:drive para recursos autorizados.
- [ ] Executar L08 com Augusto em arquivos descartáveis. Interromper o Drive antes do envio completo e o Firebase após a gravação. Registrar a referência e o histórico antes e depois da retomada.
- [x] Consultar o saldo livre pelo rclone e testar a leitura no cálculo do SQLite com respostas simuladas.
- [x] Testar com rclone simulado a conferência do ID configurado e a escrita, releitura e remoção de um objeto descartável.
- [x] Registrar a prova por projeto, grupo, conta e pasta no diário e reconciliar a limpeza após interrupção com rclone simulado.
- [x] Revalidar o saldo e reservar bytes na primeira publicação, confirmando o consumo após releitura verificada.
- [ ] Implementar cálculo de espaço, cota pessoal, reservas de bytes e verificação da cópia por releitura, tamanho e SHA-256. Separar revisão lógica e objeto físico.
- [ ] Integrar envio, publicação condicional, leitura pelo segundo host e recuperação pelo diário. Simular disco cheio, objeto corrompido e autorização revogada. Proteger a última cópia válida.
- [ ] Registrar a prova em docs/testes/m2-publicacao-remota.md. Retestar migração e retenção completas em M5B, inclusive CA23.2 e CA82.

**Condição de conclusão** — O segundo host obtém os mesmos bytes da revisão confirmada. A retomada não duplica revisão nem checkpoint e a reserva só é liberada após confirmação válida.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M2B · Base local | `21b4a16` e `2cf1f92` integrados em `a45e4fb` e `6e17277` | Fedora 45 · Codex sobre `6e17277` com alterações locais da M2A | CA31 parcial | Leitura, corrupção, cancelamento, isolamento de caminhos, limites de capacidade e autorização de exclusão | Aprovado localmente | [Testes do adaptador](../../../internal/adapters/filesystem/object_test.go) em `task check` e `go test -race ./...`. Drive, L08, publicação remota e execução no Windows pendentes |
| M2B · Capacidade | Base `4583ab9` + alterações em `vitorB` | Linux amd64 em nuvem · Claude Code | CA31, CA77 e CA79 (parciais) | Menor saldo, margens, exemplo da D09 e cinco estados conferidos com medidas fictícias | Aprovado em teste unitário | [Evidências e limites](../../testes/m2-publicacao-remota.md). Fedora, Windows e integrações pendentes |
| M2B · Reservas | Base `4583ab9` + alterações em `vitorB` | Linux amd64 em nuvem · Claude Code | CA27, CA31 e CA32 (parciais) | Quatro de vinte disputas aceitas sem exceder o saldo, reabertura, repetição e migração do diário para a versão 2 | Aprovado com SQLite real | [Evidências e limites](../../testes/m2-publicacao-remota.md#m2b--reservas-de-bytes). Fedora, Windows, Drive e L08 pendentes |
| M2B · Extração | Base `4583ab9` + alterações em `vitorB` | Linux amd64 em nuvem · Claude Code | CA03 e CA11 (parciais), RNF02 | Cópias adulteradas, caminhos inseguros, colisões e excesso de conteúdo recusados sem deixar arquivos | Aprovado em arquivos temporários | [Evidências e limites](../../testes/m2-publicacao-remota.md#m2b--extração-segura). Fedora, Windows, download e troca do mundo ativo pendentes |
| M2B · Base local | `4583ab9` | Windows · dupla, versões a registrar | CA31 parcial | Quatro testes de `internal/adapters/filesystem` com `Acesso negado` ao sincronizar a pasta | Falhou | Correção em `vitorB`, com a sincronização da pasta omitida no Windows. Reteste aprovado em `a463653`, na linha abaixo |
| M2B · Base, capacidade, reservas e extração | `a463653` | Windows · dupla, versões a registrar | CA03, CA11, CA27, CA31, CA32 e CA77 (parciais) | `go test ./...` aprovado, conforme informado pela dupla | Aprovado nos testes locais | Saída e versões a anexar. Drive e L08 pendentes |
| M2B · Identidade e reenvio | Base `a463653` + alterações em `vitorB` | Linux amd64 em nuvem · Claude Code | CA04 e CA23.2 (parciais), RF20.2 | Objeto incompleto substituído sem mudar a revisão, ID preservado após queda e ZIP maior que o conteúdo aceito | Aprovado na simulação | [Evidências e limites](../../testes/m2-publicacao-remota.md#m2b--identidade-do-objeto-e-reenvio). Windows aprovado em `0a18cd5`, conforme informado pela dupla. Fedora, Drive e L08 pendentes |
| M2B · rclone privado | Base `72d4b66` + alterações em `feat/rclone-privado` | Linux amd64 em nuvem · Claude Code | CA37.1 (parcial), RF02.1 | Download oficial, retomada, recusa de pacote adulterado e uso sem rede | Aprovado, inclusive com o pacote oficial | [Evidências e limites](../../testes/m2-publicacao-remota.md#m2b--rclone-privado). Windows aprovado em `63b470e`, conforme informado pela dupla. Fedora e Drive pendentes |
| M2B · Configuração do rclone | Base `6348e03` + alterações em `feat/rclone-cofre` | Linux amd64 em nuvem · Claude Code | CA54 e CA55 (parciais), RF56 | Configuração criptografada mantida pelo rclone oficial e preservada quando o cofre falha | Aprovado com cofre simulado e rclone oficial | [Evidências e limites](../../testes/m2-publicacao-remota.md#m2b--configuração-criptografada-do-rclone). Windows aprovado em `7668342`, inclusive o cofre nativo, conforme informado pela dupla. Fedora e Drive pendentes |
| M2B · Espaço do disco | Base `8c70f33` + alterações em `feat/espaco-disco` | Linux amd64 em nuvem · Claude Code | CA77, CA78 e CA79 (parciais) | Medição igual à do sistema, pasta futura, link e volume compartilhado em btrfs | Aprovado em ext4 real e exemplo de btrfs | [Evidências e limites](../../testes/m2-publicacao-remota.md#m2b--espaço-livre-do-disco). Fedora, Windows e supervisor pendentes |
| M2B · Objetos pelo rclone | Base `40217e8` + alterações em `feat/rclone-objetos` | Linux amd64 em nuvem · Claude Code | CA03 e CA04 (parciais), RNF03 | Envio, releitura, download, exclusão e interrupção com o rclone oficial em pasta local | Aprovado sem Google Drive | [Evidências e limites](../../testes/m2-publicacao-remota.md#m2b--objetos-pelo-rclone). Fedora, Windows, Drive e L08 pendentes |
| M2B · Saldo do Drive | `5d6444c` integrado em `bbc1912` | Fedora 45 · Augusto | CA31 parcial, RF30 | Com 80 bytes livres e reserva pessoal de 10, o SQLite limitou o envio a 70. Saldo zero reconhecido. Leitura ausente, inválida ou cancelada manteve o saldo desconhecido | Aprovado com rclone simulado e SQLite real | [Teste](../../../internal/adapters/rclone/capacity_test.go), `go fmt ./...`, `task check`, `go build ./...` e `go test -race ./...`. Windows e Drive real não executados. Próximo passo é validar o acesso por conta à pasta do grupo. L08 pendente |
| M2B · Acesso à pasta | `b4dac9d` integrado em `f90ab29` | Fedora 45 · Augusto | RF01, RF28, CA30 e CA79.1 parciais | Remoto e ID conferidos antes da escrita. Configuração institucional explícita recusada. Prova relida e removida. Colisão preservada e falhas de comando inconclusivas | Aprovado com rclone simulado | [Testes](../../../internal/adapters/rclone/access_test.go), `go fmt ./...`, `task check`, `go build ./...` e `go test -race ./...`. Windows e Drive real não executados. Pendem permissões e tipo real da pasta, vínculo com a conta, diário e limpeza após interrupção, teste entre contas e L08 |
| M2B · Retomada da prova | `3d2ab9f` integrado em `da369cd` | Fedora 45 · Augusto | RF01, RF19 e CA79.1 parciais | Diário v3 reaberto após falhas de listagem, envio, leitura e exclusão. Limpeza sem reenvio, arquivo divergente preservado e contas isoladas. A limpeza exige nova prova para confirmar acesso atual | Aprovado com SQLite real e rclone simulado | [Testes](../../../internal/adapters/rclone/access_test.go), `go fmt ./...`, `task check`, `go build ./...` e `go test -race ./...`. Windows, Drive entre contas e L08 não executados. Pendentes vínculo da conta, permissões reais e execução serial pelo supervisor |
| M2B · Cota da primeira publicação | Base `da369cd` + alterações em `feat/cota-publicacao-inicial` | Fedora 45 · Augusto | RF31, CA04, CA31 e CA32 parciais | Déficit de um byte e troca de conta impediram o envio. Saldo exato aceito. Divergência manteve a reserva. Retomada confirmou o consumo sem novo envio | Aprovado com SQLite real, arquivos locais, saldo e Firebase simulados | [Publicação](../../../internal/adapters/firebase/first_publication_test.go) e [reservas](../../../internal/adapters/sqlite/reservation_test.go). `go fmt ./...`, `task check`, `go build ./...` e `go test -race ./...` aprovados. Windows, Drive real e L08 não executados. Pendem vínculo da conta ao remoto e demais fluxos de envio |
