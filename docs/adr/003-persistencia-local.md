# ADR 003 — Diário local, preferências e credenciais

**Decisão aprovada para o MVP** · D03 · D08 · D14 · D28.2 · L03.1 · L04.4

## Contexto

O PC pode cair entre o envio de um arquivo e a confirmação remota. A última informação exibida na GUI é insuficiente para decidir se o envio deve ser repetido.

## Decisão

Manter um SQLite por instalação e perfil com GORM e migrações versionadas. Registrar intenção antes do efeito e resultado após confirmação em transações curtas. Nunca esperar rede ou Java dentro delas. Separar estado da operação, etapa, tentativas e último resultado confirmado. Uma pendência bloqueada mantém sua identidade.

Guardar apenas metadados consultados no cache, isolados por projeto, conta, grupo e mundo. Mostrar cobertura e atualização. Usar TOML para preferências, JSON Lines para logs técnicos e os mecanismos da D08 para credenciais. O SQLite guarda referências aos segredos.

## Alternativas e motivos

O catálogo sob demanda permite consultas offline sem sincronizar todos os grupos. Um diário paralelo em JSON acrescentaria outra fonte de recuperação. TOML permite comentários e edição manual.

## Consequências

O catálogo pode ser reconstruído. O diário pendente precisa ser preservado, inclusive os arquivos auxiliares do SQLite. O cache não concede acesso. Em corrupção, bloquear escritas e orientar recuperação. O [ensaio local de M1B](../testes/m1-troca-simulada.md#m1b) cobre o driver em Go puro e as opções da RNF07 no Fedora. Validar no Windows e após queda de VM.

## Verificação

Em M1, reabrir o banco após falhas, distinguir resultado incerto de falha definitiva e testar isolamento do cache (CA21–CA22.1, CA27, CA48.2). Detalhar esquema e caminhos na L11.

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF18–RF19.6, RF56–RF58, RNF07 · [Estados locais](../especificacao-minecraft-host-compartilhado.md#l044) · [Índice](README.md)
