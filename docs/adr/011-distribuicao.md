# ADR 011 — Instalação, atualização e preservação de dados

**Decisão aprovada para o MVP** · D22 · D27 · D28.6

## Contexto

A dupla quer distribuir versões testadas nas duas plataformas sem operar um serviço de atualização. O diretório extraído pode conter o único progresso ainda não publicado.

## Decisão

Gerar pacotes nativos com Taskfile a partir do mesmo commit e publicar manualmente no GitHub Releases. O usuário baixa a nova versão. GUI e CLI compartilham a instalação por usuário, com integrações opcionais, ou executam em modo portátil. Preservar `config.toml` e `userdata/`. A instalação limpa preserva a origem. A migração assistida valida a cópia antes de concluir.

Gerenciar Java, JAR oficial e rclone privado. Orientar a instalação de Tailscale e WebView. Preservar o aceite pessoal da EULA e as autorizações de cada conta.

## Alternativas e motivos

Instaladores separados duplicariam o fluxo de configuração. Download automático de versões exigiria comunicação adicional com o canal de distribuição. O pacote novo conduz a atualização local. O provisionamento completo dos componentes do sistema e GoReleaser ficam para avaliação futura.

## Consequências

Bloquear atualização e desinstalação durante hospedagem ou publicação pendente. Manter uma versão anterior e só oferecer reversão com dados compatíveis. Na desinstalação, preservar dados pessoais por padrão e exigir confirmação adicional para apagá-los. Preservar Drive, Firebase e Tailscale externo. Copiar a pasta não transfere a autoridade sobre a sessão.

## Verificação

Validar dependências, instalação limpa, migração interrompida, atualização offline, reversão e desinstalação em M5D (CA37.1–CA37.2, CA43.1–CA43.7, CA58).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF01.1–RF02.2, RF56.1–RF56.9 · [Guia de instalação](../guia-minehost.md#instalar-ou-usar-o-modo-portátil) · [Índice](README.md)
