# Trilha Pleno — Módulo 7: Entrega ponta a ponta e revisão técnica

> **Trilha:** Desenvolvedor pleno · **Edição:** aprofundada (outubro de 2026) · **Formato:** 100% Wiki, sem repositórios ou ZIPs de laboratório.  
> **Pré-requisitos:** Go, testes automatizados, Git e fundamentos da trilha júnior.  
> **Regra de evidência:** as decisões e os exemplos abaixo ensinam engenharia de software; não significam que uma função, tabela, endpoint ou estado já exista na revisão atual do `patchd`.

**Antes de alterar o sistema:** trabalhe em clone/branch local sem conexões de produção. Leia o commit escolhido, os documentos de requisitos, de segurança e os testes existentes. Quando não encontrar a implementação, escreva **“não confirmado no código analisado”**, em vez de preencher a lacuna por suposição. Nunca inclua credenciais, inventários reais ou identificadores institucionais em issues e PRs.

**Ao final deste módulo, a pessoa desenvolvedora deverá conseguir:**

- Definir Issue e critérios de aceite.
- Projetar mudança incremental entre camadas.
- Especificar testes e revisão de segurança.
- Documentar rollout, rollback e evidências.

**Entrega verificável:** Pull Request completo. Relaciona mudança real a teste, segurança, compatibilidade e reversão.

## Como começar pelo código real

Primeiro, identifique a revisão. Assim dois desenvolvedores conseguem discutir o **mesmo comportamento**, e não arquivos de commits diferentes:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' '*_test.go' | head -100
```

Para descobrir implementações e testes, prefira `git grep` a nomes presumidos de pacotes. Anote **caminho, função, chamada e teste** para cada afirmação. `grep` sem resultado significa apenas que aquele padrão não apareceu; talvez o projeto use outro nome ou outra organização.

Documentos de partida (verifique sua existência e atualização no clone): [README](https://github.com/tasantiago/patchd/blob/main/README.md), [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), [segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md), [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).

## 1. O que significa autonomia de uma pessoa pleno?

Autonomia não é alterar qualquer parte do sistema sem revisão. É conseguir transformar uma necessidade em um recorte que possa ser **compreendido, implementado, testado e revertido**, com rastreabilidade entre problema, solução e evidências. O mantenedor permanece responsável pela aprovação e pela implantação em ambientes controlados.

Uma entrega ponta a ponta precisa demonstrar o caminho **requisito → comportamento atual → desenho → implementação → testes → revisão → operação**. Se só existe código, falta explicar o motivo. Se só existem testes que passam, falta comprovar que testam o requisito. Se a migration funciona no banco novo mas não no antigo, falta compatibilidade.

## 2. Estudo de caso integrador: origem e data do inventário

**Problema de exemplo:** a interface exibe a lista de programas, mas o consumidor do dado não consegue distinguir observação recente de cache antigo ou fonte indisponível. Assim, interpretar o inventário como atual pode gerar decisões incorretas.

**Funcionalidade proposta:** expor, quando disponíveis, `source`, `collected_at` e um estado de coleta claramente definido (sucesso, parcial, indisponível), sem transformar dado ausente em status “em conformidade”. **Antes de implementar, procure se a função já existe e quais nomes e contratos ela usa.**

```mermaid
flowchart LR
  A[Fonte nativa do SO] --> B[Agente normaliza observação]
  B --> C[Servidor valida identidade e contrato]
  C --> D[(Persistência)]
  D --> E[API consulta evidência]
  E --> F[Interface exibe origem + horário + qualidade]
```

A melhoria pode existir em somente duas camadas ou exigir todas: a investigação deve determinar isso. Não faça uma migration porque o exemplo mostra um banco; talvez os dados já estejam persistidos e o problema seja apenas no DTO ou na UI.

## 3. Fase 0 — Investigue antes de abrir a Issue

```bash
git status --short
git rev-parse --verify HEAD
git grep -n -Ei 'collected_at|observed_at|inventory_source|source_status|last_seen' -- '*.go' '*.sql' docs || true
git grep -n -Ei 'inventory|inventario|provenance|origin' -- '*.go' docs | head -140
```

Preencha: (1) o comportamento comprovado; (2) a lacuna específica; (3) o requisito que a justifica; (4) as partes afetadas; (5) os testes e fluxos existentes; (6) o que está fora do escopo. Se não houver evidência suficiente, a primeira entrega pode ser uma Issue de investigação, **não** um PR de implementação.

## 4. Fase 1 — Escreva uma Issue revisável

```markdown
# Exibir origem e estado da última coleta de inventário

## Problema
A consulta não informa claramente se o dado veio de coleta recente,
parcial ou de fonte indisponível. Evidência: <URL para código/teste da revisão>.

## Comportamento esperado
Mostrar fonte e instante da observação quando conhecidos e exibir
estado indeterminado/indisponível quando não há comprovação suficiente.

## Critérios de aceite
- Dados de origem são preservados sem inferência.
- Falha de coleta não vira 'sem atualização pendente'.
- Agentes antigos têm tratamento documentado.
- Respostas não expõem segredos.
- Testes cobrem sucesso, parcial, ausência e dados fora de ordem.

## Fora do escopo
Reescrever motor de compliance, instalar patches ou criar novo inventário.

## Riscos
Compatibilidade de payload; migração de dados; desempenho da consulta.
```

**Por que essa Issue é melhor que “melhorar inventário”?** Ela especifica um problema observável, uma mudança pequena, critérios de aceite verificáveis, os riscos e o que não será feito.

## 5. Fase 2 — Desenhe as escolhas antes da implementação

| Decisão | Alternativa A | Alternativa B | O que verificar |
| --- | --- | --- | --- |
| Onde obter a fonte? | Coletar no agente | Derivar no servidor | Qual lado realmente conhece a origem? |
| Onde armazenar? | Campo estruturado | Metadado no JSON existente | Consultas, migration e retenção |
| Como lidar com ausência? | `null` explícito | String `unknown` | Compatibilidade e semântica |
| Como transmitir? | Novo campo opcional | Novo contrato versionado | Agentes antigos |
| Como exibir? | Data “último recebimento” | Data “última observação” | Qual relógio e que significado? |

Registre uma decisão arquitetural curta se houver efeito em várias camadas. Não invente novas camadas para atender um problema solucionável por pequeno ajuste de apresentação; igualmente, não coloque regra de integridade apenas na interface.

## 6. Fase 3 — Quebre a implementação em incrementos verificáveis

Uma sequência possível, sujeita à investigação do código:

1. Adicionar teste que descreva semântica de fonte ausente.
2. Adaptar tipo de domínio (se o tipo atual não representa a informação).
3. Preservar metadados da fonte no agente (se ainda não enviados).
4. Evoluir contrato de API com campo opcional/documentado.
5. Evoluir armazenamento sem retirar colunas antigas.
6. Atualizar consulta e apresentação com estados explícitos.
7. Adicionar testes de compatibilidade e métricas de falha.

**Não faça tudo em um commit opaco.** Se houver múltiplos PRs, cada etapa deve manter o sistema compilando e não causar quebra no rollout de versões. Uma mudança coordenada entre agente e servidor precisa de ordem de implantação e teste da coexistência.

## 7. Fase 4 — Exemplos de testes por camada

| Camada | Cenário positivo | Cenário negativo |
| --- | --- | --- |
| Coletor | Fonte disponível e horário válido | Fonte falha ou traz formato inesperado |
| Normalização | Mantém identidade e origem | Não agrupa fontes distintas sem evidência |
| API | Responde dados válidos e autorizados | Objeto fora do escopo e JSON/versão inválidos |
| Banco | Persiste observação com integridade | Duplicidade e falha de transação |
| Interface | Exibe data da fonte e estado parcial | Não exibe “OK” quando fonte está indisponível |
| Compatibilidade | Agente antigo + servidor novo | Campo desconhecido ou ausente |
| Operação | Processa nova coleta | Reenvio, timeout, reconexão e out-of-order |

**Distinção crucial:** um teste unitário do normalizador não prova que a transação SQL funciona. Um teste de integração não prova controles de autorização sem cenário negativo. E uma captura de tela não prova que a informação veio da origem correta.

## 8. Fase 5 — Faça um PR pequeno, reversível e legível

```bash
git switch main
git pull --ff-only origin main
git switch -c feat/inventory-provenance
# Edite apenas os arquivos necessários após investigação.
git diff --check
git diff --stat
git status --short
```

Para finalizar, rode **somente comandos que correspondam ao projeto e ao módulo presentes no checkout**; alguns repositórios possuem múltiplos `go.mod` ou `go.work`. Um roteiro inicial é `go test ./...` e `go vet ./...` na raiz apropriada, mas só declare aprovação após execução real e análise do resultado. Não faça `git add .` automaticamente se houver arquivos de configuração locais, credenciais ou dados de teste sensíveis.

### Modelo de PR

```markdown
## Por que
<problema e referência à Issue>

## O que mudou
<efeito por camada; arquivos relevantes>

## Contratos e compatibilidade
<servidor novo com agente antigo; migration; ausência de campos>

## Segurança e dados
<autorização, escopo, dados sensíveis e exposição em logs>

## Testes e evidências
- go test ...: <resultado comprovado>
- go vet ...: <resultado comprovado>
- Integração/migration: <resultado ou motivo de não execução>
- Casos negativos: <quais e onde>

## Riscos e reversão
<impacto, observabilidade, rollback de código e de banco>

## Fora do escopo
<o que permanece igual>
```

## 9. Fase 6 — Segurança e compatibilidade de verdade

Revise a alteração contra o modelo de ameaças. Pergunte:

- Houve inclusão de nova entrada controlada por agente ou operador? Como ela é validada?
- A API continua autorizando por identidade e por objeto?
- Existe dado interno que aparecerá em logs, erro HTTP ou telemetria?
- Um agente antigo continua se comunicando após o servidor evoluir?
- Uma rollback de servidor funciona com schema já expandido?
- Um cliente pode fazer reenvio e causar inserção repetida?
- O sistema distingue dados ausentes de coleta sem falhas?

Uma resposta “não aplicável” exige justificativa; não é um atalho para dispensar revisão.

## 10. Fase 7 — Rollout e rollback são parte da entrega

A implantação é responsabilidade de pessoas e processos autorizados. O desenvolvedor pleno deve fornecer um plano, não executar no parque corporativo por conta própria.

**Rollout proposto:** habilitar em ambiente isolado; validar contrato antigo; aplicar migration aditiva (se necessária); colocar servidor compatível; acompanhar métricas; habilitar consumo de novos campos; depois distribuir agentes. A ordem real depende das dependências encontradas.

**Rollback proposto:** desabilitar funcionalidade por configuração/flag quando houver; voltar para build compatível; preservar coluna nova até finalizar janela de compatibilidade; verificar recuperação de leitura; não executar migration destrutiva como “rollback rápido”.

**Indicadores de saúde:** erro de decodificação por versão, aumento de requisições negadas, fila de coleta, atraso entre observação e recebimento, contagem de fontes indisponíveis e queries lentas. Defina sinais e limiares durante o desenho; não invente métricas já existentes.

## 11. Revisão técnica: o que deve barrar um merge?

| Bloqueador | Evidência de que existe |
| --- | --- |
| Mudança sem requisito/Issue | Não há problema testável |
| Quebra de contrato antigo | Teste de compatibilidade falha |
| Autorização fraca | Acesso a objeto fora do escopo |
| Falso sucesso | Banco falha e API afirma gravado |
| Migration arriscada | DDL sem análise de lock/downtime |
| Sem teste negativo | Só existe caso feliz |
| Sem reversão | Não foi analisada versão antiga do servidor |
| Dados sensíveis no diff | Fixture ou log contém credencial real |

Um bom review não discute apenas estilo; avalia comportamento, invariantes, segurança, risco operacional e capacidade de depurar regressões.

## 12. Simulação de review — como responder a um comentário

**Comentário:** “O novo campo `collected_at` recebe `time.Now()` no servidor. Isso é a data da coleta?”

**Resposta insuficiente:** “Sim, é a hora atual e funciona.”

**Resposta adequada:** “Não necessariamente. `time.Now()` no servidor indica recebimento/processamento. Vamos manter semântica distinta entre horário observado pelo agente e recebido pelo servidor, documentar confiança do relógio e adicionar teste de divergência.”

**Comentário:** “Ao faltar origem de dados, a UI mostra ‘atualizado’.”

**Resposta adequada:** “Esse estado é um falso positivo. Precisamos representar ausência/indisponibilidade e negar inferência de conformidade até existirem evidências.”

## 13. Matriz de avaliação do mantenedor

Cada critério deve ser demonstrado por evidência, não autodeclaração:

| Critério | Insuficiente | Adequado | Excelente |
| --- | --- | --- | --- |
| Investigação | Afirma sem localização | Indica arquivo e função | Relaciona contrato, requisito e testes |
| Escopo | Modifica várias coisas desconexas | Mudança isolada | Plano incremental com prioridades |
| Código | Caso feliz apenas | Erros e validação | Limites e efeitos concorrentes considerados |
| Segurança | Não avalia | Permissões e dados protegidos | Testes negativos reproduzíveis |
| Compatibilidade | Não menciona | Analisa versões | Evidência de matriz de versões |
| Banco | Sem plano | Migration e reversão | Impacto operacional analisado |
| Observabilidade | Logs genéricos | Erros rastreáveis | Diagnóstico útil sem segredos |
| Review | Respostas vagas | Ajusta PR | Explica trade-offs e registra decisões |

## 14. Entrega final da Trilha Pleno

A pessoa candidata apresenta, em um PR ou conjunto coerente de PRs: uma Issue com comportamento verificável; mapa de código; decisão técnica; implementação delimitada; testes positivos, negativos e de integração aplicáveis; impacto de segurança; compatibilidade; rollback; e registro de revisão.

**Conclusão não significa aprovação automática de merge ou de implantação.** O mantenedor precisa revisar a evidência, decidir se o escopo foi cumprido e documentar quaisquer riscos aceitos.

## Leituras técnicas

- [Go — testing](https://pkg.go.dev/testing)
- [Go — coverage](https://go.dev/blog/cover)
- [GitHub — revisão de Pull Requests](https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests)
- [GitHub — protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches)



## Oficina de fechamento — simulando um PR que atravessa quatro camadas

### Marco 1 — Prove a necessidade

Apresente um caso ficcional: estação A tem inventário coletado há 15 dias, estação B foi coletada hoje, estação C falhou ao consultar a fonte. Se a API entrega apenas uma lista de softwares, um consumidor pode confundir os três casos. O requisito não é “mostrar uma data”; é **preservar a proveniência e impedir inferência de conformidade sem evidência**.

**Pergunta do revisor:** o projeto já armazena `collected_at`, `received_at` ou a origem? Se sim, o PR pode se restringir à API/interface. Se não, analise impacto em agente, persistência e compatibilidade. A solução correta é a menor que preserva o contrato e atende ao requisito.

### Marco 2 — Escolha a abordagem com menores riscos

**Alternativa A:** inferir a data pela hora de inserção da linha. Barata, mas pode representar recebimento, não observação. **Alternativa B:** enviar o horário de observação e registrar horário de recebimento separadamente. Semântica mais rica, mas depende do relógio do agente e de compatibilidade. **Alternativa C:** derivar frescor apenas do check-in. Pode ser inadequada se inventário tiver periodicidade diferente do heartbeat. Um pleno explica esses trade-offs antes de codificar.

### Marco 3 — Faça um plano de testes orientado a comportamento

| Estado de entrada | Condição | Comportamento esperado |
| --- | --- | --- |
| Completo e recente | Fonte OK, horário válido | Exibir origem e horário comprovados |
| Parcial | Fonte só retornou subconjunto | Exibir parcial; não assumir o que faltou |
| Indisponível | Consulta falhou | Exibir incerteza, não lista vazia “saudável” |
| Cliente antigo | Não fornece campos novos | Preservar compatibilidade sem inventar data |
| Coleta fora de ordem | Mensagem velha chega depois | Não promover automaticamente snapshot antigo |
| Usuário fora do escopo | Consulta alvo não autorizado | Negar sem revelar inventário |
| Banco indisponível | Falha em leitura/gravação | Exibir erro controlado sem afirmar atualização |

### Marco 4 — Explique o desenho de observabilidade

A proposta deve prever como detectar regressões no rollout: aumento de fontes indisponíveis, crescimento do atraso entre coleta e recebimento, falhas de decode por versão e crescimento de requisições negadas. Não basta adicionar log “ocorreu erro”: inclua categoria, fase e identificador seguro de correlação, mas omita campos sensíveis.

### Marco 5 — Mostre como reverter sem perder dados

Se a mudança acrescenta coluna opcional e o servidor antigo a ignora, é possível reverter aplicação sem remover a coluna. A operação precisa confirmar essa compatibilidade, não presumir. Se a aplicação nova passa a gravar apenas formato novo e servidor antigo não lê, o rollback de binário pode não funcionar. Registre ordem de implantação e qual versão foi validada no teste.

## Cinco situações de code review com resposta esperada

**1. “Por que adicionar interface aqui?”** Justifique com dependência concreta, múltiplos consumidores, teste de isolamento ou contrato reutilizado. Interface por convenção não basta.

**2. “Por que usar `null` em vez de string `unknown`?”** Explique a semântica: `null` pode significar informação ausente; uma enumeração pode distinguir indisponível, parcial e não suportado. A escolha precisa de documentação e clientes compatíveis.

**3. “O que acontece se duas coletas chegarem simultaneamente?”** Mostre a constraint/transação/controle de versão aplicável e o teste concorrente.

**4. “Você verificou o erro no caminho de negação?”** Mostre status e ausência de mutação; uma validação só na UI não passa.

**5. “Como descobriremos um problema em produção?”** Apresente métricas/observabilidade, limiares para pausar rollout e plano de reversão. Não prometa monitoramento que ainda não existe; indique a instrumentação proposta.

## Checklist final antes de solicitar merge

- [ ] Problema verificável, escopo e exclusões registrados.
- [ ] Evidências do código atual citadas com hash/arquivos.
- [ ] Contrato novo documentado e compatibilidade analisada.
- [ ] Testes de sucesso, erro e autorização vinculados ao requisito.
- [ ] Banco/migrations com plano de expansão e avaliação de rollback.
- [ ] Falha de rede, repetição e concorrência avaliadas quando aplicáveis.
- [ ] Métricas e logs preservam a privacidade dos dados.
- [ ] PR pequeno e revisável, sem credenciais ou artefatos temporários.
- [ ] Revisor confirma critérios de aceite e decide sobre implantação.

**Resultado esperado:** o mantenedor pode discordar da solução, mas consegue reproduzir as evidências, identificar cada risco conhecido e propor ajustes sem reconstruir o raciocínio do autor.


## Autoverificação: explique sem consultar a solução

1. Quais dados você consegue **comprovar no código** e quais são apenas decisões propostas?
2. Que resultado é observado no cenário normal e no cenário de falha?
3. Como evitar falso sucesso, execução repetida ou perda silenciosa de dados?
4. Quais testes demonstram o requisito, inclusive quando entradas são inválidas?
5. Quem precisa revisar uma mudança que ultrapassa a fronteira de um componente?

## Como registrar a entrega para o mantenedor

Copie para uma Issue ou PR (não é necessário criar arquivos auxiliares):

```markdown
### Evidências
- Commit analisado: <hash>
- Arquivos/funções estudados: <caminho e símbolos reais>
- Requisito relacionado: <documento e seção>

### Comportamento observado
- Fluxo normal: <explicação e evidência>
- Falhas e limitações: <explicação e evidência>

### Proposta
- Mudança necessária: <escopo pequeno>
- Alternativas e decisão: <opções com riscos>
- Impacto agente/servidor/banco/API: <o que muda e o que não muda>

### Verificação
- Testes executados: <comandos, ambiente e resultados>
- Testes não executados: <motivos>
- Segurança, compatibilidade e rollback: <evidências>
```

> A conclusão de um módulo é uma **avaliação de aprendizagem**, não uma autorização para implantar código nem uma confirmação de que ele já passou por revisão de produção.


**Encerramento:** retorne ao [índice da Trilha Pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno) e apresente as evidências de conclusão ao mantenedor.

## Exemplo prático adicional — PR completo para melhorar a frescura do inventário

**Issue proposta, dependente de confirmação no código:** “Exibir a data e a fonte da última coleta válida sem classificar informações ausentes como conformes”. Antes de abrir, verifique se isso já existe na release analisada.

### Critérios de aceite exemplificados

1. O servidor mantém data/hora com semântica explícita (UTC) e fonte da evidência, se o contrato existente comportar esses campos.
2. A API distingue dado ausente de falha de coleta e não expõe recursos fora do escopo do solicitante.
3. A interface representa “Não avaliado” quando não há evidência suficiente.
4. Os testes contemplam coleta recente, coleta antiga fora de ordem, fonte ausente, 401 e 403.
5. A mudança preserva compatibilidade com versões antigas de agente ou documenta política de transição.

### Exemplo de descrição do PR

```markdown
## Problema
A interface não evidencia a origem/frescura da observação em <tela confirmada>.

## Escopo
- Alterar <caminhos reais>
- Adicionar testes <nomes reais>
- Documentar semântica de campos e valores ausentes

## Fora do escopo
- Instalação de patches e execução remota
- Mudança no modelo de autorização

## Evidências
- Commit base: <hash>
- Testes executados: <comandos e resultados>
- Cenários negativos: <identidades e dados simulados>
- Capturas: <anonimizadas>

## Compatibilidade e rollback
- Agentes antigos: <resultado observado>
- Banco: <migration e recuperação, se aplicável>
- Plano de retorno: <confirmado>
```

**Aprovação:** não basta compilar. O mantenedor deve conferir contrato real, autorização por objeto, ausência de execução remota não pretendida, dados legados, testes e plano de reversão. Se qualquer ponto estiver indisponível, a entrega permanece bloqueada ou explicitamente condicionada.
