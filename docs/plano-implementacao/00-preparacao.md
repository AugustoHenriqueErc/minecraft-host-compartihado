# Preparação do desenvolvimento

[Plano geral](README.md) · [Próxima etapa — M1](01-troca-simulada.md)

A preparação integra o início de M1A. Use a branch de M1A para os primeiros arquivos. Augusto inicia no Fedora e Vitor registra a verificação no Windows assim que disponível. Os responsáveis podem assumir a vez um do outro.

## Antes de escrever a primeira funcionalidade

O [roteiro de M1](../testes/m1-troca-simulada.md) registra as versões do Fedora e o esboço dos contratos. Os itens atribuídos à dupla aguardam revisão. A execução no Windows continua pendente.

- [x] Conferir o estado da árvore, a branch e o remoto. Seguir o [fluxo da dupla](../entregas-mvp.md#fluxo-dupla) para partir da main atualizada ou retomar a branch recebida.
- [x] Conferir Git, Go e Task com `git --version`, `go version` e `task --version`. Registrar versões e arquitetura por sistema. Usar o caminho do repositório confirmado para o módulo Go.
- [ ] **Augusto, contrato de M1.** Descrever projeto, grupo, mundo, instalação, sessão, geração, revisão base, reserva e publicação condicional. Dar exemplos de sucesso, conflito e resposta incerta.
- [ ] **Vitor, L11.** Esboçar o diário mínimo com solicitação, operação, identidade, parâmetros sem segredos, etapa, tentativa e resultado. Explicar como reabrir uma operação após queda. Detalhar tabelas e migrações em M1B.
- [ ] **Augusto, L13.** Definir como serializar operações sobre a mesma instalação e impedir duas partidas. Distinguir o bloqueio local da reserva remota por grupo. Revisar os exemplos com Vitor.
- [x] Definir diretórios temporários para cada host, dados fictícios e diretórios locais a ignorar no Git. Conferir que a simulação funciona sem credenciais.

**Saída esperada.** A dupla consegue descrever quem vence uma disputa, qual evidência persiste e como reconciliar uma resposta perdida. Acompanhar a preparação no [arquivo da M1A](m1/M1A-reserva.md).

## Preparar somente quando necessário

| Antes de | Ambiente necessário | Evidência |
|---|---|---|
| M1B | SQLite e ferramentas de compilação exigidas pelo adaptador escolhido | Reabrir um banco temporário nos dois sistemas |
| M2A | Emulador Firebase e identidades fictícias. Para o ensaio real, projeto de teste autorizado, provedor Google e UID do OWNER configurado pelo responsável | Registrar regras testadas e resultado da disputa |
| M2B | Duas contas autorizadas, cliente OAuth, pasta de teste compartilhada, cofre e rclone privado | Verificar leitura e escrita por conta sem registrar segredos |
| M3 | Dois PCs, rede privada de teste, Java e servidor Vanilla descartável. O usuário decide sobre a EULA | Registrar prontidão, conectividade e isolamento |
| M4B | Dependências nativas de Wails, WebView, Node e npm em cada plataforma | Registrar versões e resultado do protótipo empacotado |
| M5D | Ambientes descartáveis para instalação e atualização, com o mesmo commit nos dois sistemas | Identificar pacotes, versão anterior e resultados da reversão |

Consultar o [guia](../guia-minehost.md) para as ações manuais. Manter um ensaio sem infraestrutura como não executado e avançar somente nas tarefas independentes.
