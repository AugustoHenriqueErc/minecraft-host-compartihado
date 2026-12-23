# ADR 009 — Cliente Go e canais locais autenticados

**Decisão aprovada para o MVP** · D08 · D25 · L03.2.4 · L04.2

## Contexto

CLI e GUI precisam acompanhar as mesmas operações, inclusive após reinício do supervisor. Apenas o controlador validado da sessão pode enviar comandos ao Worker.

## Decisão

Compartilhar o Minehost Client entre as interfaces. Usar gRPC e Protocol Buffers sobre Unix domain socket no Fedora e named pipe restrito ao PC no Windows. Combinar permissões por usuário com token temporário da instância. Reservar ao Worker um canal separado com credencial por sessão e comandos tipados.

Associar cada solicitação com efeitos à operação persistida. Repetições equivalentes devem retornar o resultado conhecido após reautorização. Recusar parâmetros divergentes. Na troca de instância, reautenticar e sincronizar o estado completo. Na mesma instância, retomar eventos apenas se houver cobertura da lacuna.

## Alternativas e motivos

Encadear a GUI à CLI exigiria interpretar saída de terminal. Expor uma porta administrativa TCP ou um console genérico ampliaria o acesso aos processos. Os dois canais limitam o conjunto de comandos de cada cliente.

## Consequências

Os contratos precisam de compatibilidade entre versões e testes em ambos os sistemas. A perda do canal gera observação incerta. Somente uma queda confirmada autoriza a recuperação automática do supervisor. Detalhar mensagens e códigos na L12 conforme o [modelo híbrido de erros](../organizacao-do-codigo.md#erros).

## Verificação

Em L09, testar tokens de outra sessão, cliente antigo, perda de eventos e tentativas simultâneas de reinício (CA44–CA53, CA56).

[Especificação](../especificacao-minecraft-host-compartilhado.md) · RF44–RF55.1, RF57 · [Riscos SEC05, SEC06 e SEC10](../riscos-seguranca.md) · [Índice](README.md)
