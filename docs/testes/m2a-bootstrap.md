# M2A — Cadastro do proprietário e criação de grupos

[Plano da M2A](../plano-implementacao/02-publicacao-remota.md#m2a) · [ADR 004](../adr/004-coordenacao-firebase.md)

As [regras da M2A](../../firebase/m2a/database.rules.json) cobrem apenas o cadastro protegido e a criação de grupos. Ainda bloqueiam convites, reservas e publicação. Usar no emulador até concluir essas etapas. As regras limitadas de [L07](l07-firebase.md) continuam separadas.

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
