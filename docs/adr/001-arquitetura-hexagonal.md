# ADR 001 — Monólito modular em Go

**Decisão aprovada para o MVP** · D01 · D06 · D13 · D15 · D17

## Contexto

Dois PCs precisam alternar a hospedagem do mesmo mundo com o host anterior desligado. A dupla precisa reproduzir falhas antes de ter uma partida real, contas externas ou uma segunda máquina disponível.

## Decisão

Adotar a [alternativa C de organização do código](../organizacao-do-codigo.md) em um único módulo Go. Cada pacote funcional reúne suas regras, casos de uso e interfaces. Aplicar [injeção manual por construtores](../organizacao-do-codigo.md#dependencias). Os adaptadores externos ficam separados por tecnologia em `internal/adapters/`.

Os adaptadores conectam Firebase, Drive, SQLite, Tailscale e os processos locais. Cada operação identifica o projeto, o grupo e, quando aplicável, o mundo. Uma instalação pode participar de vários grupos. O MVP permite uma hospedagem por instalação e uma por grupo.

Executar o servidor dedicado Java Vanilla 26.4 nativamente no Fedora e no Windows. O monólito modular organiza o código. Os limites de processo protegem a continuidade da partida, conforme o [ADR 002](002-supervisor-e-jvm-worker.md).

## Alternativas e motivos

Separar as camadas globalmente dispersaria as mudanças de uma funcionalidade. Reproduzir todas as camadas dentro de cada pacote aumentaria a estrutura inicial. A alternativa C mantém as regras relacionadas juntas e permite testar cada funcionalidade com integrações simuladas.

Uma coordenação central própria exigiria operar outro serviço. Exigir Docker ou WSL2 acrescentaria uma etapa à instalação. O modelo escolhido permite substituir cada integração em testes e mantém a execução local.

## Consequências

O primeiro marco usa dois hosts simulados com diários reais separados. A dupla precisa testar os adaptadores reais antes de confiar nos resultados da simulação. Mods por mundo (D15) ficam para depois do MVP.

## Verificação

Em M1, disputar a reserva e verificar isolamento e retomada (CA02, CA13, CA21). Em M4, comprovar a troca real nos dois sentidos (CA01). Em M5B, repetir com perfis distintos para concluir a verificação de isolamento entre mundos (CA23).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF03, RF20, RF25, RF32 · [Responsabilidades](../diagramas/responsabilidades.md) · [Índice](README.md)
