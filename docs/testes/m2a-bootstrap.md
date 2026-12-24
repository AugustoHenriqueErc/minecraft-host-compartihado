# M2A — Cadastro do proprietário e criação de grupos

[Plano da M2A](../plano-implementacao/m2/M2A-firebase.md) · [ADR 004](../adr/004-coordenacao-firebase.md)

As [regras da M2A](../../firebase/m2a/database.rules.json) cobrem o cadastro protegido, a criação de grupos, os convites, o cadastro de jogadores, a reserva e a publicação do primeiro mundo. Usar apenas no emulador. A primeira hospedagem após a publicação inicial chega até a reserva em `PREPARING`. As regras limitadas de [L07](l07-firebase.md) continuam separadas.

## Modelo para o console

Com o banco inicialmente bloqueado, conferir o projeto, o e-mail verificado e o UID Firebase da conta Google do proprietário. O primeiro login não cria o cadastro. No console do Realtime Database, criar manualmente apenas o nó ausente `/bootstrap/ownerUid` como texto. O exemplo mostra a estrutura resultante.

```json
{
  "bootstrap": {
    "ownerUid": "UID_FIREBASE_DO_PROPRIETARIO"
  }
}
```

Preservar os dados existentes. Se o UID divergir, interromper a configuração e conferir o projeto e o cadastro no console. A aplicação não precisa de credenciais administrativas. A publicação das regras pelo proprietário também é manual.

Cada grupo novo registra o único OWNER em `ownerUid`, a operação em `creationId` e o estado inicial em `state`. O cliente envia uma gravação condicional com `If-Match: null_etag`. As regras exigem que o grupo esteja ausente mesmo quando um cliente omitir o cabeçalho. Os identificadores de grupo e operação usam de 1 a 128 letras ASCII, dígitos, hífens ou sublinhados.

## Reproduzir CA65

1. Com os [pré-requisitos de L07](l07-firebase.md#reproduzir), executar `task test:bootstrap` na raiz. O [ensaio](../../tests/firebase/bootstrap_test.go) usa Auth e Database locais no projeto descartável `demo-minehost`. O teste prepara o cadastro administrativo com uma identidade privilegiada exclusiva do emulador.
2. Verificar a recusa de criação sem cadastro, troca de titularidade, terceiro sem permissão, membros adicionais, estado inválido e sobrescrita. Na disputa, esperar uma resposta 200 e uma 412. Conferir o vencedor após criar outro grupo independente.
3. Executar `go test -count=1 -run TestGroup ./internal/adapters/firebase`. O [teste de retomada](../../internal/adapters/firebase/groups_test.go) usa transporte HTTP simulado e SQLite temporário. Após perder a confirmação, reabrir o diário e confirmar uma única gravação. Outra operação deve receber conflito.

O assistente, as contas reais e a execução no Windows continuam pendentes.

<a id="convites"></a>

## Convites da M2A

O [ensaio de convites](../../tests/firebase/invitations_test.go) roda junto com `task test:bootstrap`. O teste usa contas fictícias. A preparação privilegiada inclui um ADMIN e simula a remoção do emissor e do convidado. A gestão desses papéis pela aplicação permanece para M5A.

- OWNER e ADMIN emitem em `groups/{groupId}/invitations/{operationId}`. A emissão usa o timestamp do servidor. O Firebase recusa alteração do prazo, sobrescrita do convite e emissão por OPERATOR.
- A conta convidada consulta pelo próprio e-mail verificado. O link permanente identifica o grupo. O login e a consulta preservam o convite. A recusa registra uma decisão definitiva.
- A aceitação grava a decisão e `members/{uid}` em um único PATCH, com papel OPERATOR e referência ao convite. Duas tentativas simultâneas produzem um vencedor. A remoção do emissor preserva o convite e a remoção do convidado não permite reutilizá-lo.
- O prazo é de 604800000 milissegundos. A regra exige que o relógio do servidor esteja estritamente antes do vencimento. O emulador testa um convite vigente e outro já vencido. A igualdade exata no relógio do servidor permanece sem ensaio controlado.

Executar `go test -count=1 -run TestInvitationJournal ./internal/adapters/firebase` para [simular respostas perdidas](../../internal/adapters/firebase/invitations_test.go) nas três operações com SQLite temporário. Cada operação deve produzir uma única escrita. O diário preserva o identificador e o resumo do destino sem guardar o e-mail em texto puro.

Ainda faltam o fluxo pela CLI e GUI, a validação com outro provedor e a execução no Windows.

<a id="jogadores"></a>

## Cadastro de jogadores por grupo

Executar `task test:bootstrap` com os mesmos pré-requisitos de CA65. O [ensaio de RF61 e CA64](../../tests/firebase/players_test.go) usa identidades fictícias e simula um OPERATOR hospedando. O arranjo privilegiado prepara o ADMIN, o OPERATOR e o estado de partida. A remoção de membro também é simulada.

- O UUID canônico em minúsculas identifica o registro em `groups/{groupId}/players/{uuid}`. O nome de perfil para exibição aceita de 1 a 16 letras ASCII, dígitos ou sublinhados. Cada alteração exige outro `operationId`.
- OWNER e ADMIN podem cadastrar, renomear e remover. OPERATOR pode consultar a lista para hospedagem. Uma escrita direta ou conjunta pelo OPERATOR deve falhar.
- Cadastrar o mesmo UUID em dois grupos. Remover um jogador preserva os papéis e o cadastro no outro grupo. Remover um membro preserva o jogador e encerra o acesso daquele membro à lista.
- O cliente confere a operação da versão selecionada e usa o ETag da leitura para gravar. Uma remoção com ETag antigo deve falhar com HTTP 412.

Executar `go test -count=1 -run TestPlayer ./internal/adapters/firebase` para os [testes de retomada](../../internal/adapters/firebase/players_test.go) com SQLite temporário e HTTP simulado. Após resposta perdida, reabrir o diário, confirmar a criação sem reenviar e preservar uma edição concorrente.

Ainda faltam CLI, GUI, aplicação da whitelist pelo servidor, invalidação de vínculos e pedidos do jogo, além da execução no Windows.

<a id="primeira-reserva"></a>

## Reserva do primeiro mundo

Usar apenas grupos descartáveis no emulador. O ensaio de reserva chega a `PREPARING` antes dos passos de publicação. Não publicar as regras em um projeto real.

1. Executar `task test:bootstrap`. O [ensaio de disputa](../../tests/firebase/first_world_test.go) usa um grupo livre por rodada. OWNER e ADMIN leem a geração zero e disputam com o mesmo ETag. Com nomes iguais e depois diferentes, uma escrita recebe HTTP 200 e a outra 412. Conferir o UID, a operação, o nome vencedor, a geração 1 e o horário atribuído pelo servidor.
2. No mesmo ensaio, verificar a recusa de OPERATOR, identidade adulterada, grupo inexistente, estado ausente, geração incorreta, inclusão prematura de mundos e liberação direta.
3. Executar `go test -count=1 -run TestFirstWorld ./internal/adapters/firebase`. Os [testes do adaptador](../../internal/adapters/firebase/first_world_test.go) usam HTTP simulado e SQLite temporário. Após perder a confirmação, reabrir o banco e retomar sem uma segunda escrita. Recusar outro grupo na mesma instalação, operação divergente ou retomada sem diário. Após HTTP 412, reler o vencedor.

O diário mantém a operação de inicialização em `RUNNING`, na etapa `RESERVED`. Esse estado local indica que a operação continua em curso. O servidor Java ainda não foi iniciado. A exclusão local foi testada entre criações do primeiro mundo. A integração com as demais modalidades de hospedagem, a geração interrompida e o Windows permanecem pendentes.

<a id="publicacao-inicial"></a>

## Publicação da primeira revisão

O supervisor deve confirmar a parada segura antes de chamar `ConfirmStopped`. O teste simula essa confirmação e usa uma captura fictícia. O registro da publicação e a associação com a operação de criação ocorrem na mesma transação SQLite. A instalação permanece ocupada até a confirmação da revisão.

1. Executar `task test:bootstrap`. Após cada disputa, o [ensaio de publicação](../../tests/firebase/first_publication_test.go) avança o vencedor para `UPLOADING` com geração 2. O Firebase recusa mudanças na instalação, outro autor, sessão divergente, referência incompleta, revisão adicional e liberação sem histórico.
2. Na cópia de teste, simular a invalidação da reserva durante o envio. Conferir a rejeição de uma publicação antiga tanto com ETag desatualizado como por escrita direta. A recuperação administrativa completa continua pendente.
3. No grupo original, conferir a gravação condicional única de `FREE`, geração 3, sem sessão, com um mundo, um `head` e uma revisão. Tentar repetir o PUT antigo e excluir a revisão. Ambas as escritas devem falhar.
4. Executar `go test -count=1 -run TestInitialPublication ./internal/adapters/firebase`. A [simulação local](../../internal/adapters/firebase/first_publication_test.go) usa SQLite, arquivos temporários, HTTP simulado e ID de arquivo fictício. Interromper as respostas na transição e na publicação. Uma releitura com SHA-256 divergente bloqueia o avanço. Depois da confirmação remota, reabrir o banco, rejeitar o ID de arquivo divergente e concluir as duas operações ao encontrar a referência original. Verificar uma transferência e nenhuma pendência.

O Firebase valida a estrutura e a autoridade da escrita. A releitura dos bytes cabe ao cliente. Estes ensaios não acessam o Drive nem iniciam o Java. Permanecem pendentes L08, a validação integrada com o supervisor e a execução nativa no Windows.

<a id="reserva-hospedagem"></a>

## Reserva para hospedar o mundo publicado

O [ADR 004](../adr/004-coordenacao-firebase.md) prevê disputa com ETag. No emulador local, uma regra experimental que comparava `data.child('worlds').val() == newData.child('worlds').val()` recusou com HTTP 401 tanto a cópia idêntica quanto uma alterada. O ensaio usou um catálogo aninhado e mudou só a fase no primeiro PUT. A comparação integral não serve como prova de preservação.

Esta etapa cobre somente a saída da publicação inicial, com um mundo e uma revisão. As regras restringem a reserva de hospedagem à geração 3 e protegem os campos da revisão individualmente. O cliente recusa catálogos maiores e esquemas desconhecidos. Antes de admitir revisões posteriores, testar a proteção de todas as entradas, inclusive contra exclusão direta. Manter as regras apenas no emulador.

1. Rodar `task test:bootstrap`. O [ensaio de hospedagem](../../tests/firebase/host_world_test.go) usa o resultado da publicação inicial. Uma conta sem associação não lê o estado. Depois de admitida como OPERATOR na preparação do teste, a conta reserva o mundo. Na segunda rodada, ADMIN e OPERATOR disputam a mesma versão. Esperar HTTP 200 e 412, geração 4, fase `PREPARING` e catálogo preservado.
2. Tentar alterar a identidade, omitir a revisão base, modificar ou excluir o histórico, inserir outro mundo e liberar a reserva diretamente. O Firebase deve recusar as escritas.
3. Rodar `go test -count=1 -run TestHost ./internal/adapters/firebase`. A [simulação com SQLite e HTTP local](../../internal/adapters/firebase/host_world_test.go) verifica falta de espaço, versão divergente, confirmação perdida, reabertura do banco, retomada sem repetir o PUT e bloqueio da criação simultânea em outro grupo da instalação.

A elegibilidade é injetada e simulada nos testes. Faltam a verificação integrada do ambiente e do Drive, a abertura do mundo pelo Java, as demais fases, o histórico extensível e a execução nativa no Windows.
