# L07 — Reserva e publicação no Realtime Database

[Entrega M2A](../plano-implementacao/02-publicacao-remota.md#m2a) · [ADR 004](../adr/004-coordenacao-firebase.md) · [Código do ensaio](../../tests/firebase/reserve_test.go)

**Escopo de laboratório.** As [regras de L07](../../firebase/l07/database.rules.json) existem apenas para o emulador. Elas limitam o cenário a um mundo `w` e às revisões `r1` e `r2`. Nunca publicar essas regras em um projeto real.

## Reproduzir

Na raiz do repositório, com Go, Task, Java, Node.js e npm disponíveis, executar o comando abaixo. O primeiro uso precisa de acesso à internet para baixar o Firebase CLI e o emulador. Fechar eventuais emuladores nas mesmas portas antes de começar.

```sh
task test:firebase
```

O Taskfile usa o Firebase CLI 14.27.0 via npx, inicia o projeto descartável `demo-minehost`, executa os testes Go com a tag `firebase` e encerra os emuladores. O teste exige Auth em `127.0.0.1:9099` e Realtime Database em `127.0.0.1:9000`. Os endereços são fixos e o cliente local recusa redirecionamentos. Não configurar contas Google, chaves administrativas ou um projeto pessoal.

As identidades fictícias usam o provedor Google simulado pelo Auth Emulator. O arranjo privilegiado local prepara o UID do proprietário, atribui papéis de teste e injeta a recuperação já autorizada. As tentativas em disputa, leituras e publicações usam os tokens dos participantes. A execução comum de `task check` permanece independente dos emuladores.

## Resultados esperados

| Prova | Observação |
|---|---|
| Bootstrap e grupo | Recusar troca de UID por cliente e criação por terceiro. Duas criações com `If-Match: null_etag` deixam um único grupo livre na geração zero. |
| Admissão | Recusar leitura de não membro, promoção direta pelo OPERATOR e criação do primeiro mundo por OPERATOR. Recusar reserva sem grupo ou estado. |
| Primeiro mundo | Disputar como OWNER e ADMIN com nomes iguais e depois distintos. Reler a sessão, conferir UID, identificador e geração. Recusar troca de sessão e avanço pelo perdedor. |
| Reserva de hospedagem | Em 100 grupos isolados, dois participantes tentam gravar sobre o mesmo ETag com início sincronizado. Esperar um HTTP 200 e um 412 por rodada. Só o vencedor avança até UPLOADING. |
| Histórico | Recusar publicação pelo perdedor, remoção ou alteração da revisão anterior e hash em formato inválido. |
| 50 invalidações | Injetar recuperação com avanço de geração. Recusar escrita com ETag antigo e sem condição. Reservar com o outro host e conferir que o anterior não altera a nova reserva nem a revisão. |
| 50 respostas ignoradas | Descartar a resposta do PUT. Reler a sessão no histórico, conferir duas revisões, o novo head, o vínculo com a sessão vencedora e a liberação. Rejeitar repetição com o ETag antigo. |

Na primeira execução, a criação condicional retornou HTTP 401. O ensaio passou depois de autorizar a leitura do caminho do grupo ao UID verificado do bootstrap quando o grupo ainda não existe ou pertence a ele. Preservar a verificação do proprietário ao generalizar o modelo. A [documentação REST do Firebase](https://firebase.google.com/docs/database/rest/save-data) descreve a escrita condicional e o conflito de ETag.

## Registro e limites

Fedora 45 amd64, Node.js 22.23.4, OpenJDK 25 e emulador RTDB 4.11.2. Base `d6d6a9e` com alterações locais em `feat/firebase`. A disputa, as recusas e a releitura foram exercitadas em loopback. A confirmação perdida foi simulada descartando a resposta no cliente. Não houve interrupção da rede física.

Este ensaio cobre o mecanismo de L07. Permanecem em M2A a integração com o núcleo e o diário de M1B, a autorização real de recuperação e sua auditoria, identidades persistentes, convite, jogadores e o modelo de vários mundos e histórico extensível. O tamanho e o hash são metadados fictícios. A referência física e a conferência de bytes do Drive precisam ser validadas com Vitor antes de depender delas. A validação Windows continua pendente.
