# L11 — Diário de operações de M1B

[ADR 003](adr/003-persistencia-local.md) · [Roteiro de M1](testes/m1-troca-simulada.md#m1b)

## Dados e migrações

O adaptador recebe o diretório de dados de uma instalação e abre `minehost.db` pelo GORM com o driver Go puro da D14. A versão 1 usa SQL transacional pela conexão do GORM e registra `PRAGMA user_version`. A versão 2 acrescenta cotas e reservas de bytes da M2B e preserva os registros da versão 1. A versão 3 registra sondagens de pasta e a versão 4 guarda a seleção local por projeto e UID. Depois de migrado, o banco não abre em um Minehost anterior. Versões desconhecidas bloqueiam a abertura. Adicionar migrações incrementais para novos esquemas. Preservar o banco, WAL e demais arquivos auxiliares na recuperação.

| Tabela | Conteúdo |
|---|---|
| `operations` | Chave da operação, intenção imutável e progresso em JSON, versão para rejeitar atualizações concorrentes obsoletas |
| `requests` | ID da solicitação associado a uma operação por chave estrangeira. Uma nova solicitação de retomada pode apontar para a mesma publicação |
| `session_events` | Histórico de estado e etapa por operação com origem e hora UTC |
| `network_events` | Eventos de disponibilidade por projeto, conta e grupo, mesmo sem partida |
| `catalog` | Última leitura por projeto, conta, grupo e mundo com hora, cobertura parcial e revisões. A ausência de consulta difere de uma lista vazia |
| `selections` | Grupo e mundo selecionados no perfil da instalação. O pedido e a escolha são gravados na mesma transação. Trocar de grupo limpa o mundo. A seleção não concede acesso. |
| `account_quotas` | Limite global e reserva pessoal por conta do Drive |
| `group_quotas` | Contribuição da conta por projeto e grupo |
| `storage_objects` | Bytes, mundo, operação e situação de cada objeto da conta. `RESERVED` antes do envio, `STORED` após a verificação remota e `RELEASED` após confirmar que não ocupa espaço |

A intenção guarda o contexto da sessão e, para publicação, a revisão, o objeto, tamanho e hash esperados. O progresso separa estado, etapa, último efeito confirmado, motivo, tentativas e prazo. Após um envio incompleto, registra também o objeto substituto e os descartados, sem alterar a intenção nem a revisão. Não gravar segredos. Uma conexão por banco serializa o acesso. Validar WAL, synchronous FULL, chaves estrangeiras, integridade e referências ao abrir. Falha de abertura ou escrita impede prosseguir com o efeito dependente.

## Resolução prevista por instalação

M1B usa diretórios temporários explícitos. Para a integração com o instalador, os padrões propostos por perfil são os seguintes.

| Ambiente | Dados | Preferências |
|---|---|---|
| Fedora | `$XDG_DATA_HOME/minehost` ou `~/.local/share/minehost` | `$XDG_CONFIG_HOME/minehost/config.toml` ou `~/.config/minehost/config.toml` |
| Windows | `%LOCALAPPDATA%\Minehost\userdata` | `%LOCALAPPDATA%\Minehost\config.toml` |
| Portátil | `userdata/` ao lado dos executáveis | `config.toml` na pasta extraída |

Resolver primeiro o modo portátil ou a instalação selecionada e o perfil. Na instalação personalizada, respeitar o diretório configurado para os dados. Aplicar valores padrão e depois o único TOML daquele contexto. CLI e GUI editam o mesmo arquivo. Nunca alternar de modo por falha de leitura. A implementação da resolução no aplicativo e as migrações de instalação serão verificadas em M3 e M5D.

## Retomada

1. Descobrir IDs pendentes com `PendingIDs`. Antes de escrever no mundo, conferir arquivos, identidade e controle do Java, autorização e reserva. O supervisor real entra em M3.
2. Registrar intenção antes de iniciar o efeito. A rede e a JVM ficam fora das transações. Confirmar a parada segura e criar a intenção da publicação em uma única transação. Uma captura incerta permanece bloqueada.
3. Retomar a publicação com o mesmo ID. Consultar primeiro a revisão e a sessão no histórico, mesmo com uma nova reserva. Se confirmada, concluir somente o diário. Se ausente, conferir reserva completa e base antes de transferir e publicar. Isolar a cópia quando a sessão tiver sido invalidada.
4. Reutilizar objetos verificados. Se o objeto estiver ausente, enviar com o mesmo ID. Se estiver comprovadamente incompleto, registrar outro ID antes do reenvio e preservar o anterior para a limpeza. Depois da etapa de publicação, bloquear em vez de substituir. Esperar 5, 15 e 45 segundos nas falhas transitórias, mantendo o prazo e a contagem no banco. Após o limite, exigir ação explícita. O contrato exige uma retomada por vez no controlador da instalação.
5. Ao integrar o supervisor, distinguir a confirmação de publicação da operação local de início e liberar o bloqueio local apenas após reconciliação. A autorização de quem chama o diário é responsabilidade do serviço. O catálogo local não autoriza uma partida.

A simulação utiliza arquivos pequenos, papéis fictícios e um coordenador em memória. Ainda dependem dos adaptadores reais a revalidação da identidade, a detecção de objetos incompletos no Drive e as provas de salvamento do Java.

## Aceite local de início e parada na M3A

O supervisor serializa o aceite por instalação. Após reautorizar o usuário, consulta a associação persistida por `request_id` ou a operação por `operation_id`. Confere UID, instalação, projeto, grupo e mundo antes de devolver dados. Nas repetições, compara também o tipo de comando e a revisão base ou sessão alvo. IDs de sessão gerados na preparação de um início não são recriados durante a repetição.

Para pedidos novos, `BeginCommand` confere se já existe um início ou parada não terminal da instalação e grava a intenção, o vínculo e o evento na mesma transação. O bloqueio de comandos não altera o registro genérico de operações independentes. O esquema existente atende a esta etapa. O [roteiro da M3A](testes/m3a-supervisor.md) distingue o aceite local da execução e da reconciliação dos efeitos.
