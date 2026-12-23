# ADR 010 — GUI desktop e CLI independente

**Decisão aprovada para o MVP** · D10 · D11 · D25 · D28.4 · D28.5 · L04.2 · L04.3

## Contexto

O uso cotidiano deve permitir hospedar, administrar e recuperar mundos sem exigir familiaridade com o terminal. A dupla também precisa de diagnóstico detalhado e comandos automatizáveis.

## Decisão

Usar Wails com SvelteKit e TypeScript em modo estático, sem SSR. Adotar Tailwind CSS, shadcn-svelte, Lucide Svelte, LayerChart para gráficos e estado nativo do Svelte. Versionar o `package-lock.json` do npm. A GUI chama o cliente Go diretamente.

Abrir em Início com barra lateral permanente. Exibir a próxima ação possível, distinguindo dados desatualizados, envio pendente e servidor remoto. Oferecer configuração básica e avançada dos mundos. A CLI com Cobra cobre todas as operações gráficas e pode oferecer controles adicionais.

## Alternativas e motivos

Uma GUI mínima exigiria usar o terminal para restauração e administração. A paridade total nos dois sentidos obrigaria a criar telas para todos os controles técnicos. A alternativa escolhida mantém o fluxo cotidiano acessível. A experiência da dupla com desenvolvimento web favorece Wails frente a Fyne.

## Consequências

A CLI deve funcionar sem GUI. A equipe mantém duas apresentações e valida a integração com o WebView em cada plataforma. O resumo operacional deriva dos estados observados e não concede autoridade para hospedar.

## Verificação

Em M4B, verificar rotas e eventos no build local. Em M5C, comparar efeitos e erros com a CLI (CA18–CA18.1, CA34, CA43, CA83–CA87). Em M5D, repetir a navegação no pacote instalado.

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF15–RF15.3, RF44–RF45, RF77–RF81 · [Ensaio do Wails](../decisoes-pendentes.md#ensaio-da-gui-com-wails-d113) · [Índice](README.md)
