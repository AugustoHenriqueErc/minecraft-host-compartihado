# M1B — Diário e retomada

[Plano geral](../README.md) · [Marco M1](../01-troca-simulada.md) · [Demonstração](../01-troca-simulada.md#demonstracao)

**Estado** Integrada · **Responsável atual** Augusto · **Inicial** Vitor

**Branch** `feat/diario` · **Depende de** [M1A](M1A-reserva.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | [Simulação aprovada](../../testes/m1-troca-simulada.md#m1b) |
| Windows · Vitor | Testes locais aprovados. Roteiro completo pendente |

Integração na `main` em `d6d6a9e`. Ver [validação conjunta no Windows](../01-troca-simulada.md#validacao-conjunta).

## Escopo e tarefas

Diário, arquivos temporários e retomada. Define os registros de intenção e resultado. Integrar com M1A nas duas falhas de M1.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF11, RF18, RF19, RF20, RF23, RF24, RF49
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA14, CA21, CA21.1, CA21.3, CA22, CA22.1, CA27, CA48, CA48.1, CA48.2, CA48.3, CA48.4
- [Riscos](../../riscos-seguranca.md) — SEC08, SEC10

- [x] Detalhar L11 com esquema, migrações, diretórios por sistema, precedência das preferências e reabertura. Criar um SQLite real por instalação em diretórios temporários.
- [x] Persistir intenção antes do efeito, associação entre solicitação e operação, tentativas e evidências de conclusão. Rejeitar reutilização do ID com parâmetros divergentes.
- [x] Simular objetos e falhas antes do envio e após o efeito remoto. Reabrir A com o mesmo banco, mantendo o coordenador e o host B intactos.
- [x] Usar relógio controlável para esperar 5, 15 e 45 segundos. Reiniciar durante a espera, esgotar as tentativas e exigir retomada explícita. Cobrir cache parcial e autenticação indisponível.
- [x] Adicionar tarefas test:unit, test:integration, test:race e coverage conforme a estratégia. Registrar os cenários reproduzíveis em docs/testes/m1-troca-simulada.md.

**Condição de conclusão** — Envio incompleto mantém B bloqueado. Se A perdeu a confirmação e B já reservou, reabrir A conclui apenas seu diário. Nenhum efeito se repete.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M1B | Base `effa8d7` + alterações locais | Fedora 45 · Codex | CA14, CA21, CA22, CA27, CA48 e subitens aplicáveis | B bloqueado antes da publicação. A reconciliou após avanço de B | Aprovado na simulação | [Evidências e limites](../../testes/m1-troca-simulada.md#m1b). Windows, VM e integrações reais pendentes |
