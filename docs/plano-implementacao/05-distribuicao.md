# M5 — Distribuição do MVP

[Plano geral](README.md) · [Anterior — Troca entre PCs](04-troca-entre-pcs.md)

Integrar as funções administrativas com a sessão já exercitada entre PCs. Reabrir os cenários parciais dos marcos anteriores. Conferir a [matriz de permissões](../matriz-permissoes.md), a [política de armazenamento](../armazenamento-e-elegibilidade.md) e a [distribuição](../adr/011-distribuicao.md).

<a id="m5a"></a>

## M5A — Administração e assistente

**Responsável inicial** Augusto · **Branch** `feat/administracao` · **Depende de** M4B

Completar a gestão de convites, jogadores e papéis de M2A. Integrar auditoria administrativa, assistente de partida, remoção e encerramento remoto. Integrar com os controles do Worker e testar escritas diretas.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF09, RF26–RF28, RF59–RF68, RF80
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA60, CA61, CA62, CA72, CA72.2, CA72.3, CA89, CA91
- [Riscos](../riscos-seguranca.md) — SEC02, SEC05, SEC09, SEC11

- [ ] Completar convites, papéis, jogadores e auditoria. Repetir os cenários de M2A com remoção, rebaixamento, expiração e tentativas diretas no Firebase.
- [ ] Implementar pareamento do jogador, menu e pedidos de checkpoint e troca. Testar mensagens forjadas, concorrência, expiração, recusa e aprovação duplicada. Repetir CA63.
- [ ] Permitir solicitação de encerramento remoto por OWNER e ADMIN. Revalidar papel e sessão na execução automática pelo supervisor, sem aceite do host. Testar duplicação e perda do supervisor.
- [ ] Distinguir remoção de membro e de jogador. Testar remoção emergencial pelo OWNER durante publicação, bloqueio da reserva, readmissão e orientação sobre acessos externos.

**Condição de conclusão** — Cada papel só produz efeitos autorizados. A sessão revogada não publica nem libera a reserva. A auditoria respeita o grupo e não expõe dados privados.

<a id="m5b"></a>

## M5B — Mundos, cotas e retenção

**Responsável inicial** Vitor · **Branch** `feat/mundos-armazenamento` · **Depende de** M5A

Completar perfis de mundo e gestão de cotas. Implementar administração da retenção, migração e limpeza. Integrar com as permissões de M5A e o armazenamento de M2B.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF04, RF12, RF20, RF23, RF29–RF31, RF68, RF73–RF81
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA23.1, CA32a, CA72.1, CA80, CA81, CA82, CA83, CA84, CA85, CA87, CA88, CA90
- [Riscos](../riscos-seguranca.md) — SEC08, SEC09, SEC11, SEC12

- [ ] Completar perfis básicos e avançados, confirmação de Hardcore, memória e visão locais. Repetir CA23 em dois mundos e rejeitar restauração cruzada.
- [ ] Implementar alertas de capacidade e suspensão de checkpoints. Revalidar cota antes dos efeitos e testar a alternância de titular com o PC anterior desligado.
- [ ] Aplicar retenção por mundo, migrar objetos após verificação e retomar limpeza autorizada. Repetir CA23.2 e CA82 com falha de publicação e alteração dos limites.
- [ ] Testar arquivamento, reativação e exclusão permanente após confirmação. Somente OWNER autoriza exclusão manual de backups. Cancelar se a cópia voltar a ser protegida.

**Condição de conclusão** — A migração válida mantém a revisão lógica. Hash divergente conserva a referência anterior. Limpeza e cancelamento preservam as cópias protegidas e o saldo só muda após confirmação.

<a id="m5c"></a>

## M5C — Paridade e validação integrada

**Responsável inicial** Vitor · **Branch** `feat/paridade` · **Depende de** M5B

Completar fluxos GUI e equivalentes CLI com M5A e M5B. Conferir D11 e CA43.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF15, RF37, RF44–RF49, RF58–RF62, RF69, RF77–RF81
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA43
- [Riscos](../riscos-seguranca.md) — SEC04, SEC10

- [ ] Montar uma tabela de operações da GUI com comando ou opção equivalente, papel, entradas, efeito, evento e erro esperado. Incluir administração, restauração, retenção e recuperação.
- [ ] Completar lacunas das interfaces com o cliente compartilhado. Repetir convites, permissões e os fluxos de M5A e M5B inteiramente pela GUI e depois pela CLI.
- [ ] Repetir CA86.1 com parada remota, cancelamento e perda de rede. Conferir a CLI sem GUI e as mesmas preferências após edição manual.
- [ ] Criar task test:e2e para cenários automatizados sob demanda. Relacionar os cenários restantes aos roteiros manuais e identificar pendências por sistema.

**Condição de conclusão** — CA43 demonstra resultados equivalentes para sucesso e recusa, com os mesmos efeitos e códigos. A CLI pode manter comandos adicionais de diagnóstico.

<a id="m5d"></a>

## M5D — Instalação, atualização e distribuição

**Responsável inicial** Augusto · **Branch** `feat/distribuicao` · **Depende de** M5C

Após M5C, preparar os pacotes por plataforma e validar a instalação integrada e o modo portátil. Integrar protocolo de convite, guia e validação final.

- [Requisitos principais](../especificacao-minecraft-host-compartilhado.md) — RF01.1, RF56–RF58, RF60, RF62
- [Critérios sob responsabilidade da entrega](../entregas-mvp.md) — CA37.2, CA43.1, CA43.2, CA43.3, CA43.4, CA43.5, CA43.6, CA43.7, CA58
- [Riscos](../riscos-seguranca.md) — SEC04, SEC10, SEC11

- [ ] Implementar task package e task clean. Produzir pacote integrado por plataforma a partir do mesmo commit. Inspecionar conteúdo e excluir dados de desenvolvimento, credenciais e configurações pessoais.
- [ ] Testar instalação limpa, execução portátil, migração assistida e diagnóstico sem WebView ou Tailscale. Repetir o ensaio Wails no pacote final e testar convite pelo sistema e por colagem.
- [ ] Aplicar atualização manual pelo novo pacote. Bloquear durante partida ou publicação pendente. Interromper a atualização e comprovar reversão com a versão anterior preservada até confirmar a nova inicialização.
- [ ] Testar desinstalação seletiva com dados descartáveis. Confirmar preservação padrão e ausência de mudanças nos serviços externos.
- [ ] Atualizar README, guia de instalação e recuperação, exemplos e docs/testes/m5-distribuicao.md. Executar a troca com artefatos finais e revisar todos os critérios por plataforma.
- [ ] Preparar rascunho de GitHub Release com tag do commit validado, pacotes, notas e limitações. Separar publicação manual da geração local e registrar a autorização de publicação.

**Condição de conclusão** — Os dois pacotes do mesmo commit passam pela instalação, troca, recuperação de envio e reversão. Se houver correção, revalidar ambos. Manter explícitas as limitações antes de qualquer uso do mundo principal.

## Demonstração do marco

Validar instalação limpa, administração, restauração, retenção, recuperação e paridade. Executar a CLI sem GUI e repetir a troca com os artefatos de distribuição.

## Registro de execução

Adicionar uma linha por execução e sistema. Atualizar o [acompanhamento geral](README.md) e vincular o roteiro correspondente.

| Entrega | Commit | Sistema e responsável | IDs | Resultado observado | Situação | Evidências e pendências |
|---|---|---|---|---|---|---|
| M5A | — | — | — | — | Não executado | — |
| M5B | — | — | — | — | Não executado | — |
| M5C | — | — | — | — | Não executado | — |
| M5D | — | — | — | — | Não executado | — |
