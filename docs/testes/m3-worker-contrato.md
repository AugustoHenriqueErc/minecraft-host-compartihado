# M3 — Proposta do contrato restrito do Worker

[Entrega M3A](../plano-implementacao/m3/M3A-supervisor.md) · [Entrega M3B](../plano-implementacao/m3/M3B-jvm-worker.md) · [Contrato do cliente](m3a-supervisor.md) · [ADR 002](../adr/002-supervisor-e-jvm-worker.md) · [ADR 009](../adr/009-comunicacao-entre-processos.md)

Este documento prepara a revisão conjunta de L12. Os requisitos RF07, RF09, RF22 e RF52–RF55.1 já estão aprovados. Os nomes de mensagens, o vínculo exclusivo e a persistência abaixo são uma proposta técnica para Vitor definir o canal do Worker. Não constituem protocolo publicado, implementação ou aprovação de L06/L09. Os resultados de cada execução ficam nos arquivos das entregas.

## Responsabilidades e ligação com o código atual

O supervisor autoriza o usuário, confere elegibilidade e reserva, prepara o diretório, agenda capturas, copia, compacta, verifica e publica. O Worker mantém o processo Java correto, seu console e suas proteções de salvamento. Não recebe credenciais Firebase/Drive, não consulta serviços remotos, não publica e não libera reservas. CLI e GUI usam somente a API do supervisor.

A interface Go [`supervisor.Worker`](../../internal/supervisor/controller.go) é uma fronteira de composição interna, não o futuro serviço gRPC. `Start` confirma prontidão por retorno sem erro; `Stop` recebe o ID da operação STOP e confirma somente salvamento e saída seguros. O controlador chama separadamente `FinalCaptures.Capture`, com o ID da publicação, para obter [`session.Capture`](../../internal/session/capture.go). Os simuladores podem implementar as duas interfaces, mas os efeitos são chamados em ordem e pertencem a responsabilidades distintas.

Na composição real, injetar o cliente do processo Worker e o serviço local de captura separadamente no controlador. O RPC de parada devolve evidência de salvamento e saída do Java; somente depois o serviço de captura copia, compacta e verifica os arquivos. Perfil e conta Drive vêm da composição local. Não colocar compactação, upload ou conta Drive no contrato do processo Worker. A confirmação de START exige as quatro evidências de RF07; retorno de um comando ou PID existente não basta. As interfaces expressam essa obrigação, mas ainda não coletam evidências de um processo real.

`TestFinalCaptureRequiresSafeStop` exercita SQLite real e Worker/coordenador simulados: a intenção STOP e o ID da publicação existem antes do efeito; uma parada incerta não chama a captura; falha na captura ou metadados inválidos impedem upload e publicação e preservam a reserva em STOPPING. O ciclo válido publica uma vez. Reabrir o SQLite e repetir o pedido preserva ID, versão e efeitos. Esse teste não recupera automaticamente STOP interrompido nem valida a consistência de um mundo Minecraft real.

## Identidade e transporte

Usar gRPC/Protobuf em canal nativo dedicado, separado de `minehost.v1`, conforme RF52. O token de 256 bits pertence à sessão e fica em arquivo privado separado do token do supervisor, fora de mundos, argumentos, logs e exportações. O reinício do supervisor preserva o token do Worker; o encerramento definitivo da sessão invalida-o. Recusar token do cliente, de outra sessão e acesso remoto antes de ler dados da partida.

Mensagens propostas para um futuro pacote `minehost.worker.v1`:

| Mensagem | Campos e validação |
|---|---|
| `SessionIdentity` | `project_id`, `group_id`, `world_id`, `installation_id`, `session_id`, `base_revision_id`, `profile_hash`. Comparação integral com a sessão preparada localmente; não aceitar mudança de contexto numa chamada. |
| `ProcessIdentity` | `worker_instance_id`, PID e identidade de criação do Worker; PID e identidade de criação do Java quando existente. PID isolado não identifica uma execução. A representação nativa precisa ser validada separadamente nos dois sistemas em L09. |
| `ControlBinding` | `supervisor_instance_id` e `control_generation`, atribuída pelo Worker ao conceder controle. Essa geração é local e distinta da geração da reserva Firebase. |
| `CommandContext` | Identidade da sessão, vínculo vigente e `operation_id` já persistido pelo supervisor. A revisão da reserva é verificada pelo supervisor antes do efeito correspondente. Não enviar token como campo de negócio. |
| `WorkerSnapshot` | Identidades, vínculo, versão do protocolo, cursor de eventos, ciclo do Worker, segurança, ciclo do Minecraft, condição de salvamento e operação local pendente. Cada dimensão mantém os estados aprovados na especificação. |
| `WorkerOperation` | ID, tipo, estado, etapa, parâmetros imutáveis e resultado/evidências ou falha estruturada. Resposta incerta não equivale a operação ausente ou falha terminal. |

Zero/ausente não representa confirmação: PID ausente antes do início é diferente de processo encerrado; horário ausente é diferente de evidência observada. Estados e versões desconhecidos permitem somente o diagnóstico que possa ser interpretado com segurança. O modelo continua confiando na conta local do sistema, conforme ADR 009; os IDs não são segredos nem prova de autorização remota.

## Chamadas mínimas propostas

| RPC | Condição e efeito |
|---|---|
| `Inspect` | Autenticar a sessão e devolver o snapshot. Permitido sem vínculo de controle, inclusive com Firebase indisponível. Não reassocia, inicia ou encerra processos. |
| `Attach` | Comparar identidades, versão, operação pendente e vínculo esperado. Conceder controle exclusivo somente após as verificações abaixo; repetir o mesmo aceite devolve o vínculo vigente. |
| `GetOperation` | Consultar o ID no contexto da sessão. Disponível para diagnóstico autenticado, sem disparar novamente o efeito. |
| `Start` | Exigir vínculo vigente, preparação local e intenção persistida. Iniciar no máximo uma JVM; devolver operação acompanhável, sem afirmar prontidão antecipada. Não aceitar linha de comando, caminho arbitrário ou variáveis de ambiente vindos da CLI. |
| `Stop` | Exigir vínculo vigente e processo/sessão correspondentes. Solicitar gravação final, conferir evidências e encerrar normalmente. Retornar resultado seguro somente após persistência; não criar o ZIP nem comunicar publicação. |
| `PrepareCheckpoint` | Registrar intenção, armar proteção independente antes de suspender salvamento e confirmar gravação/estabilidade. Devolver autorização temporária para copiar somente aquela captura. |
| `FinishCheckpoint` | Receber o resultado da cópia isolada, reativar e confirmar salvamento. Só concluir a captura se a cópia e a retomada forem válidas. Não aceitar um booleano do cliente como prova de consistência do Minecraft. |
| `CancelCheckpoint` | Invalidar a tentativa e retomar o salvamento; repetir não reabre a captura. Cancelar espera gRPC não substitui esta chamada. |
| `Watch` | Snapshot inicial e eventos ordenados da instância do Worker. Após lacuna, instância diferente ou cursor futuro, sincronizar snapshot. Desconexão torna a observação incerta, sem produzir CRASHED. |

Os nomes não congelam números de campos. Avisos e assistente da RF53 precisam de mensagens tipadas próprias na etapa correspondente; não abrir um RPC genérico de console para antecipá-los. A contagem e seu cancelamento permanecem no supervisor; `Stop` inicia somente depois da decisão durável de entrar na gravação final.

## Reassociação exclusiva

1. O novo supervisor abre o diário em `RECOVERING`, autentica `Inspect` e compara sessão, mundo, instalação, perfil, instância do Worker, execução do Java, salvamento e operação pendente. Confere a reserva remota atual antes de solicitar controle; a leitura inconclusiva limita-o ao diagnóstico.
2. Uma conexão encerrada não comprova que o supervisor anterior morreu. O mecanismo local deve confirmar a identidade e o encerramento da instância anterior e a exclusividade da nova. Se isso não puder ser demonstrado, não transferir controle. O formato dessa prova e o tratamento do processo antigo ainda vivo são pontos de L09, não um campo `confirmed=true` fornecido pela interface.
3. O Worker compara o vínculo esperado com o atual e serializa a transferência com os comandos. Persiste o novo vínculo antes de confirmá-lo. Dois candidatos para o mesmo vínculo anterior não podem vencer. Na repetição após resposta perdida, o mesmo candidato recebe o mesmo vínculo, sem incrementar outra vez.
4. Toda alteração exige a instância e a geração locais atuais. Uma conexão antiga autenticada continua incapaz de comandar após a transferência. Revalidar o vínculo no despacho de comandos enfileirados; a troca de controle não cancela à força um salvamento já iniciado nem autoriza executá-lo duas vezes.
5. A troca de supervisor preserva o ID da operação e seus parâmetros de negócio. O vínculo de controle não participa da igualdade desses parâmetros: uma nova instância validada deve consultar/reconciliar a operação antiga. A mesma operação com outra ação, sessão, base ou parâmetros gera conflito.

Uma reassociação recusada devolve o Worker saudável a `DETACHED`, mantendo as proteções e o Java. Uma aceita não apaga condição `CRITICAL`. Nenhuma dessas ações libera a reserva. A concessão de controle não substitui as verificações de autorização e reserva feitas pelo supervisor em cada ação.

## Persistência e respostas perdidas — L11/L12

Seguir o [ADR 003](../adr/003-persistencia-local.md): um SQLite por instalação/perfil, sem diário paralelo em JSON. Proposta para revisão: registros próprios do Worker no mesmo banco, por interfaces pequenas e transações curtas, sem modificar diretamente o estado START/STOP/PUBLISH pertencente ao supervisor. A migração, os campos e a concorrência das duas conexões devem ser definidos com Vitor antes da implementação.

Persistir intenção do Worker antes de iniciar Java, salvar, suspender ou parar; registrar resultado antes de devolver sucesso. Usar a mesma identidade lógica de operação fornecida pelo supervisor. Distinguir ausência confirmada, operação aceita em andamento e resultado terminal. Falha do SQLite bloqueia novos efeitos, mas não pode impedir a tentativa de reativar salvamento suspenso; nesse caso não afirmar confirmação durável nem autorizar publicação.

Se o supervisor cair depois da parada e antes de `ConfirmStop`, consultar o resultado durável do Worker e confrontar a identidade do processo encerrado. Não repetir a parada nem considerar ausência do processo prova de salvamento seguro. Se o Worker já encerrou normalmente, o resultado permanece no SQLite, vinculado à sessão; o token pode ser invalidado conforme RF52. Resultado ausente, incompleto ou contraditório exige recuperação assistida.

Se a queda ocorrer entre a intenção de START e o registro da identidade do processo, não iniciar uma segunda JVM para resolver a dúvida. L09 deve demonstrar como localizar e validar o processo já criado. Sem essa evidência, preservar a pendência. As limitações de retomada START/STOP do controlador atual continuam abertas até integrar esse caminho.

## Evidências e proteção do salvamento

Para `READY`, exigir simultaneamente processo correto ativo, conclusão nos logs da execução atual, resposta administrativa atual e Server List Ping compatível no endereço esperado (RF07). Marcar cada observação com a execução e a sequência/instante da coleta. Logs antigos e texto de chat não satisfazem a confirmação. A verificação do ping e do endereço deve ter dono explícito na composição; acesso de outro PC pela tailnet ainda depende de L10.

Para parada segura, exigir a gravação completa confirmada da operação, ausência de falha crítica de escrita e saída normal do processo correto com código esperado (RF09/RF42). Timeout, término forçado ou saída inesperada não autorizam captura final/publicação automáticas. Após a parada comprovada, o supervisor verifica conteúdo, perfil, tamanhos e integridade da captura antes de usar `PublicationStorage`.

Durante checkpoint, o temporizador de proteção pertence ao Worker e independe da conexão. Se a cópia falhar, o supervisor desaparecer ou o prazo esgotar, invalidar a autorização de captura e solicitar retomada. `FLUSHING` concluído não implica `ENABLED`. Um `FinishCheckpoint` atrasado não torna válida a captura invalidada. Sem confirmação da retomada, mostrar `UNKNOWN` ou `FAILED` conforme a evidência e aplicar RF55; ausência do supervisor isoladamente nunca encerra o Java.

## Erros e compatibilidade

Usar falha estruturada com categoria, código, mensagem e ação em português e indicação de nova tentativa. Códigos abaixo são propostos para o canal do Worker, não códigos já publicados da CLI.

| Código | Condição | Conduta |
|---|---|---|
| `WORKER_UNAUTHORIZED` | Credencial de sessão recusada | Não expor snapshot ou repetir com a mesma credencial. |
| `WORKER_IDENTITY_MISMATCH` | Sessão, mundo, perfil ou processo divergente | Manter dados e reserva; recuperação assistida. |
| `WORKER_CONTROL_STALE` | Vínculo de controle antigo | Recusar efeito; sincronizar e verificar legitimidade da reassociação. |
| `WORKER_PROTOCOL_INCOMPATIBLE` | Versão ou capacidade obrigatória incompatível | Não executar comandos; manter proteções locais. |
| `REQUEST_MISMATCH` | ID repetido com outros parâmetros de negócio | Preservar a operação original. |
| `WORKER_RESULT_UNCERTAIN` | Aceite/efeito sem confirmação conclusiva | Consultar operação e evidências; nunca reenviar com ID novo para contornar a dúvida. |
| `WORKER_CAPTURE_INVALID` | Captura cancelada, vencida ou sem retomada confirmada | Não compactar/publicar a tentativa; preservar a última cópia válida. |

Não copiar erros brutos do processo ou caminhos/credenciais nas mensagens. O adaptador do supervisor deve mapear essas falhas para o contrato do cliente sem afirmar ausência de efeitos. A definição Protobuf deverá manter números de campos/valores e reservar os removidos. Testar cliente anterior com serviço novo e cliente novo com serviço anterior; RPC ausente bloqueia a ação, sem alternativa por console ou inicialização de outro processo.

## Ensaios necessários antes da composição real

| Caso | Procedimento reproduzível | Resultado exigido / IDs |
|---|---|---|
| Credencial e contexto | Usar token do cliente, de outra sessão e da sessão atual; variar mundo, grupo e instalação | Somente contexto correto acessa o canal; nenhuma JVM iniciada nas recusas. CA51, CA56. |
| Disputa de controle | Dois supervisores candidatos ao mesmo vínculo; reconectar a instância antiga e enviar comando já enfileirado | Um vencedor e nenhuma ação da instância antiga após transferência. CA52. |
| Reserva indisponível | Reiniciar supervisor com Worker saudável e bloquear Firebase | Diagnóstico disponível, sem reassociação indevida, segunda JVM ou liberação. CA52, CA53.1. |
| START sem resposta | Perder resposta depois de criar o processo; reabrir diário e consultar pelo mesmo ID | Uma JVM e identificação conclusiva antes de qualquer repetição. CA48, CA52. |
| STOP sem resposta | Perder confirmação após saída segura, antes do registro do supervisor; encerrar Worker e reabrir SQLite | Recuperar o resultado local, sem segunda parada; publicar somente após captura verificada. CA48.1, CA51. |
| Captura interrompida | Usar relógio controlável no simulador; cortar o canal durante suspensão e enviar conclusão atrasada | Captura inválida, retomada confirmada ou incerteza explícita; cópia anterior preservada. L06, CA25, CA53–CA53.3. |
| Evidência falsa/antiga | Reutilizar PID, logs antigos, texto de chat e omitir cada confirmação de prontidão/parada | Não declarar READY ou parada segura. CA34, CA41, CA42. |
| Persistência falha | Bloquear gravação antes do efeito e antes do resultado; falhar durante suspensão | Sem novo efeito não registrado; tentativa de retomada preservada, sem sucesso durável inventado. CA53, RF19/RF22. |
| Compatibilidade | Exercitar versões anteriores, campos novos e estados desconhecidos | Diagnóstico seguro e recusa de ação incompatível; não reiniciar Java. L12, CA52. |

Primeiro implementar provas locais com processos simulados, relógio controlável e diretórios temporários. Depois executar L06 com servidor descartável e aceite de EULA pelo usuário; executar L09 nativamente no Fedora e Windows. Registrar processo observado, operação, número de efeitos, resultado do salvamento e evidências sem segredos. Compilação cruzada e simulação não aprovam esses ensaios.

## Pontos concretos para a revisão com Vitor

- Confirmar os RPCs e o mapeamento das evidências reais para as interfaces internas separadas de Worker e captura final.
- Definir a prova de encerramento/exclusividade do supervisor anterior e a identidade nativa de criação dos processos em ambos os sistemas.
- Definir migração e propriedade dos registros do Worker no SQLite, incluindo a janela entre criação do Java e persistência de sua identidade.
- Fixar o responsável pela coleta de cada evidência de RF07, os prazos de salvamento e o mecanismo de estabilização da cópia por versão do Minecraft no L06.
- Definir compatibilidade e completar o contrato tipado de avisos antes da primeira partida real; o assistente completo permanece em M5A.

Esses pontos não autorizam alterar a reserva por timeout nem usar respostas simuladas como evidência real. Até defini-los e validar os ensaios, manter o executável do supervisor sem hospedagem habilitada.
