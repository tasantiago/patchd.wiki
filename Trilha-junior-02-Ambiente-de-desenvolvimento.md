# Trilha Júnior — Módulo 2: Instalação, agente e comunicação

> **Meta:** identificar em qual etapa uma estação deixa de ser acompanhada pelo patchd. **Não é uma aula de compilação.**  
> **Pré-requisitos:** [Módulo 1](https://github.com/tasantiago/patchd/wiki/Trilha-junior-01-Primeiro-contato), acesso a documentos e, opcionalmente, ambiente de homologação com autorização de consulta.

[Voltar à Trilha Júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior) · [Próximo: inventário e fontes](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go)

## 1. Cinco estados que parecem iguais, mas não são

1. **Arquivos do agente presentes:** existe uma instalação local identificável.
2. **Serviço operacional:** o sistema operacional está executando o processo esperado.
3. **Agente registrado:** o servidor conhece uma identidade de dispositivo, segundo o protocolo da release.
4. **Check-in recente:** o servidor observou um contato autenticado dentro do intervalo aplicável.
5. **Inventário atualizado:** uma coleta de dados válida chegou e foi processada, com seu próprio horário e fonte.

**Consequência prática:** se um equipamento aparece no banco, não sabemos ainda se o serviço está funcionando; se o serviço funciona, não sabemos se ele alcança o servidor; se alcança o servidor, ainda precisamos confirmar se está enviando inventário.

```mermaid
flowchart TD
  INST[Agente instalado] --> SERV[Serviço executando]
  SERV --> DNS[DNS / rede / TLS]
  DNS --> IDENT[Identidade / registro aceitos]
  IDENT --> CHECK[Check-in observado]
  CHECK --> COL[Coleta recebida]
  COL --> EVAL[Avaliação do servidor]
```

Esse fluxo é **um modelo de diagnóstico**, não uma declaração de nomes de rotas, serviços ou tabelas da versão atual.

## 2. Como começa a comunicação?

O processo de instalação pode colocar binários, definir o serviço e estabelecer arquivos de configuração. O protocolo de registro (*enrollment*) determina como o servidor passa a reconhecer o agente. Em seguida, o agente comunica seu estado por requisições autorizadas.

Do ponto de vista de suporte e desenvolvimento, acompanhe quatro perguntas:

| Pergunta | Verificação | Erro que NÃO deve ser cometido |
| --- | --- | --- |
| Há instalação local? | Processo/serviço/arquivos segundo o pacote da release | Assumir que cadastro antigo no servidor prova instalação |
| O processo está estável? | Estado do serviço, reinícios e erros locais | Confundir “running” com “conectado” |
| Consegue falar com o servidor? | Resolução de nome, porta, TLS, resposta HTTP | Desabilitar validação TLS para “corrigir” |
| O servidor aceita essa identidade? | Logs de autenticação, escopo e resultado do check-in | Enviar credencial/token em Issue pública |

### 2.1 TLS e identidade são problemas diferentes

- **DNS:** o nome do servidor resolve? Para qual endereço, segundo a rede homologada?
- **Conectividade:** existe caminho até a porta autorizada?
- **TLS:** o certificado e a cadeia são confiáveis para o nome usado?
- **Autenticação:** a credencial da máquina é válida e não está revogada?
- **Autorização:** a identidade pode executar aquela operação no escopo esperado?

Um erro de certificado não se resolve criando uma nova identidade. Um HTTP 401 não prova necessariamente bloqueio de firewall. Documente a camada que falhou antes de sugerir ação.

## 3. Como identificar o agente localmente (somente leitura)

Os comandos abaixo ajudam a procurar serviços **se os nomes correspondentes existirem**. Eles não instalam, não reiniciam e não alteram configurações.

### Windows — PowerShell

```powershell
# Investigue apenas: o nome exato depende da instalação.
Get-CimInstance Win32_Service |
  Where-Object { $_.Name -match 'patchd' -or $_.DisplayName -match 'patchd' } |
  Select-Object Name, DisplayName, State, StartMode, PathName
```

Se nenhum serviço aparecer, anote “não localizado por esse critério”. Não conclua automaticamente que o agente está ausente: a release pode usar outro nome ou modo de execução.

### Linux — terminal

```bash
# Consulta unidades conhecidas, sem iniciar nem parar nada.
systemctl list-unit-files --type=service --no-pager | grep -i patchd || true
systemctl --type=service --all --no-pager | grep -i patchd || true
```

Se localizar o nome exato, a próxima consulta pode ser `systemctl status NOME.service --no-pager`. Faça substituição explícita; não copie placeholder como se fosse nome de serviço.

### macOS — terminal

```bash
# Inspeção indicativa, sem descarregar serviços.
launchctl list | grep -i patchd || true
```

**Privacidade:** antes de compartilhar uma saída, remova nomes reais de máquinas, usuários, argumentos com tokens, caminhos pessoais e dados institucionais.

## 4. Como investigar o lado servidor?

Na interface ou nos registros de homologação autorizados, procure a identidade do dispositivo e anote separadamente:

| Campo lógico | Pergunta que responde |
| --- | --- |
| Identificador do dispositivo | “Estamos vendo a mesma máquina ao longo do tempo?” |
| Último check-in aceito | “Quando o servidor observou contato válido?” |
| Último inventário processado | “Quando dados de software/SO foram coletados?” |
| Último scan de atualizações | “Quando uma fonte de patches foi consultada?” |
| Último erro ou motivo | “Qual etapa declarou falha?” |

Não invente nomes de colunas. Se o painel não mostrar um dos campos, marque “não exposto”. A confirmação de como ele é armazenado pertence ao código/documentação da release.

## 5. Caso guiado A — serviço ligado, sem contato

**Situação fictícia:** `PC-TESTE-02` tem processo `patchd-agent` em execução na VM; o servidor não registra contatos recentes.

**Investigue em sequência:**

1. Confirme que os relógios da estação e do servidor estão coerentes; diferença grande pode invalidar interpretações de horário e credenciais.
2. Consulte a configuração pública/não secreta para identificar a **URL de homologação esperada**.
3. Verifique resolução DNS na rede e no dispositivo afetado.
4. Confira TLS e a identidade do servidor **sem desligar validações**.
5. Consulte os logs autorizados do serviço e da API em torno do mesmo instante.
6. Diferencie rede indisponível, certificado não confiável, identidade rejeitada e erro interno.
7. Escreva qual evidência sustenta a hipótese. Se nenhuma sustentar, mantenha como não confirmada.

**Exemplo de registro de diagnóstico:**

```text
Ambiente: homologação
Dispositivo: TESTE-02 (identificador fictício)
Serviço local: em execução às 10:14
DNS: resolvido no cliente
TLS: falha de confiança na CA — evidência anonimizada anexada
Último check-in no servidor: indisponível para consulta
Conclusão: problema de confiança TLS é hipótese sustentada;
            autenticação e ingestão ainda NÃO foram avaliadas
Próxima ação: conferir CA e cadeia no fluxo oficial
```

## 6. Caso guiado B — contato recente, inventário parado

**Situação fictícia:** check-in registrado agora, inventário datado de cinco dias atrás.

Não reinstale o agente imediatamente. Considere: agendamento ou frequência de coleta, erro no coletor local, falta de permissão na fonte, limite do payload, rejeição do servidor, fila offline, falha de persistência, diferença de relógio e atraso de processamento.

**Ordem de investigação segura:** último scan do agente → log de coleta → envio/aceitação na API → gravação/atualização vista no servidor → apresentação no painel. Você poderá descobrir que a falha está na interface e não no agente.

## 7. Reinstalação, cadastro duplicado e identidade

Uma reinstalação pode ter efeitos de identidade dependendo do desenho de enrollment. **Não presuma que dois registros com o mesmo nome são a mesma máquina**, nem que o registro com ID maior deve ser apagado ou conservado.

Antes de propor uma fusão/exclusão, consulte os critérios realmente documentados para identidade e reconciliação. Anote evidências confiáveis, como credencial atual, sequência de registro e sinais autorizados de hardware — sempre respeitando privacidade e política de retenção. O desenvolvedor júnior **não executa exclusão nem rotação de credenciais** como exercício.

## 8. Matriz de diagnóstico rápida

| Sintoma | Primeira camada a verificar | Hipóteses ainda abertas |
| --- | --- | --- |
| Serviço ausente | Instalação local | Nome alternativo, instalação incompleta |
| Serviço parado | Estado do processo | Falha de inicialização, configuração |
| DNS falha | Resolução de nome | Servidor pode estar saudável |
| TLS falha | Certificado/CA/nome | Autenticação não necessariamente testada |
| HTTP 401 | Identidade/autenticação | Certificado TLS pode estar correto |
| Check-in recente, inventário antigo | Fluxo de coleta/persistência | Agente não necessariamente offline |
| Dois registros semelhantes | Reconciliação de identidade | Podem ser máquinas distintas |

## 9. Entrega do módulo

Produza um **mapa de diagnóstico de uma estação fictícia ou de homologação**, sem dados sensíveis:

```text
Revisão/release analisada:
Dispositivo de teste:
1. Instalação local: evidência / não confirmado
2. Serviço: evidência / não confirmado
3. DNS e TLS: evidência / não confirmado
4. Registro/check-in: evidência / não confirmado
5. Inventário: evidência / não confirmado
6. Hipótese principal:
7. O que ainda não é possível concluir:
8. Próximo teste seguro:
```

### Critérios de conclusão

- [ ] Sei separar instalação, processo, registro, check-in e inventário.
- [ ] Sei explicar a diferença entre erro TLS, rede e autenticação.
- [ ] Não proponho apagar registros duplicados sem evidência de identidade.
- [ ] Documentei uma investigação sem instalar, reiniciar ou disparar jobs.
- [ ] Identifico em qual ponto faltou confirmação.

**Continuação:** [Módulo 3 — Inventário e fontes de dados](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go).
