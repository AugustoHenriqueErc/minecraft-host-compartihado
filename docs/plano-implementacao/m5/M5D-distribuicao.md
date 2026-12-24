# M5D — Instalação, atualização e distribuição

[Plano geral](../README.md) · [Marco M5](../05-distribuicao.md) · [Demonstração](../05-distribuicao.md#demonstracao)

**Estado** Não iniciada · **Responsável atual** Augusto · **Inicial** Augusto

**Branch** `feat/distribuicao` · **Depende de** [M5C](M5C-paridade.md)

| Ambiente | Validação |
|---|---|
| Fedora · Augusto | Não executado |
| Windows · Vitor | Não executado |

## Escopo e tarefas

Após M5C, preparar os pacotes por plataforma e validar a instalação integrada e o modo portátil. Integrar protocolo de convite, guia e validação final.

- [Requisitos principais](../../especificacao-minecraft-host-compartilhado.md) — RF01.1, RF56–RF58, RF60, RF62
- [Critérios sob responsabilidade da entrega](../../entregas-mvp.md) — CA37.2, CA43.1, CA43.2, CA43.3, CA43.4, CA43.5, CA43.6, CA43.7, CA58
- [Riscos](../../riscos-seguranca.md) — SEC04, SEC10, SEC11

- [ ] Implementar task package e task clean. Produzir pacote integrado por plataforma a partir do mesmo commit. Inspecionar conteúdo e excluir dados de desenvolvimento, credenciais e configurações pessoais.
- [ ] Testar instalação limpa, execução portátil, migração assistida e diagnóstico sem WebView ou Tailscale. Repetir o ensaio Wails no pacote final e testar convite pelo sistema e por colagem.
- [ ] Aplicar atualização manual pelo novo pacote. Bloquear durante partida ou publicação pendente. Interromper a atualização e comprovar reversão com a versão anterior preservada até confirmar a nova inicialização.
- [ ] Testar desinstalação seletiva com dados descartáveis. Confirmar preservação padrão e ausência de mudanças nos serviços externos.
- [ ] Atualizar README, guia de instalação e recuperação, exemplos e docs/testes/m5-distribuicao.md. Executar a troca com artefatos finais e revisar todos os critérios por plataforma.
- [ ] Preparar rascunho de GitHub Release com tag do commit validado, pacotes, notas e limitações. Separar publicação manual da geração local e registrar a autorização de publicação.

**Condição de conclusão** — Os dois pacotes do mesmo commit passam pela instalação, troca, recuperação de envio e reversão. Se houver correção, revalidar ambos. Manter explícitas as limitações antes de qualquer uso do mundo principal.

## Registro de execução

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M5D | — | — | — | — | Não executado | — |
