# Trilha Pleno — Módulo 1: Arquitetura e contratos entre componentes

> **Trilha:** Desenvolvedor pleno · **Edição:** aprofundada (outubro de 2026) · **Formato:** 100% Wiki, sem repositórios ou ZIPs de laboratório.  
> **Pré-requisitos:** Go, testes automatizados, Git e fundamentos da trilha júnior.  
> **Regra de evidência:** as decisões e os exemplos abaixo ensinam engenharia de software; não significam que uma função, tabela, endpoint ou estado já exista na revisão atual do `patchd`.

**Antes de alterar o sistema:** trabalhe em clone/branch local sem conexões de produção. Leia o commit escolhido, os documentos de requisitos, de segurança e os testes existentes. Quando não encontrar a implementação, escreva **“não confirmado no código analisado”**, em vez de preencher a lacuna por suposição. Nunca inclua credenciais, inventários reais ou identificadores institucionais em issues e PRs.

**Ao final deste módulo, a pessoa desenvolvedora deverá conseguir:**

- Explicar separação de responsabilidade e fronteiras de confiança.
- Rastrear um fluxo real com arquivos e testes.
- Documentar um contrato de entrada/saída/erros.
- Propor ADR e matriz de compatibilidade.

**Entrega verificável:** Mapa de chamadas e contratos. Explica o fluxo efetivamente encontrado, com riscos e decisão justificada.

## Como começar pelo código real

Primeiro, identifique a revisão. Assim dois desenvolvedores conseguem discutir o **mesmo comportamento**, e não arquivos de commits diferentes:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' '*_test.go' | head -100
```

Para descobrir implementações e testes, prefira `git grep` a nomes presumidos de pacotes. Anote **caminho, função, chamada e teste** para cada afirmação. `grep` sem resultado significa apenas que aquele padrão não apareceu; talvez o projeto use outro nome ou outra organização.

Documentos de partida (verifique sua existência e atualização no clone): [README](https://github.com/tasantiago/patchd/blob/main/README.md), [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), [segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md), [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).

## 1. Modelo mental: por que precisamos de arquitetura?

Considere uma estação que informa o sistema operacional, programas instalados e atualizações pendentes. Parece simples gravar um JSON e mostrá-lo na interface. Entretanto, existem decisões diferentes: **o que foi observado** na estação, **quando** foi observado, **quem** pode fornecer esse dado, **como** será armazenado e **qual política** decide conformidade. Misturar tudo em um único handler deixa difícil testar, evoluir o protocolo e evitar uma informação antiga sobrescrevendo uma coleta mais nova.

Uma pessoa pleno não precisa criar mais camadas por estética. Precisa encontrar um limite de responsabilidade real, assegurar que cada regra tenha **um dono definido** e demonstrar que a nova organização reduz um risco existente. No `patchd`, a separação conceitual de responsabilidades começa com:

| Parte | Recebe/produz | Deve decidir | Não deve assumir |
| --- | --- | --- | --- |
| Agente | Informações locais e resultado de ações autorizadas | Como consultar o SO e como executar com controles locais | Política global de compliance do órgão |
| API do servidor | Mensagens autenticadas | Validade da mensagem, autorização, semântica da operação | Que todo dado declarado pelo cliente é verdadeiro |
| Domínio/aplicação | Regras de negócio e estado | Transições permitidas e invariantes | Detalhes de SQL ou do framework HTTP |
| Repositório/banco | Dados transacionais | Garantias de unicidade e persistência | Autorização por perfil sem contexto |
| Interface/relatório | Estado consolidado | Como apresentar dados e incertezas | Interpretar ausência de coleta como conformidade |

A tabela é um **modelo para estudar a implementação**, não um inventário dos pacotes Go existentes.

## 2. Siga uma requisição concreta, não a estrutura de pastas

O estudo de caso será a recepção de uma coleta do agente. O caminho conceitual é:

```mermaid
sequenceDiagram
  autonumber
  participant A as Agente
  participant H as API HTTP
  participant S as Serviço de aplicação
  participant R as Repositório
  participant P as PostgreSQL
  A->>H: Requisição com identidade e dados
  H->>H: Autenticar + limitar + decodificar
  H->>S: Comando validado + identidade autenticada
  S->>S: Validar invariantes e versão
  S->>R: Persistir coleta/estado
  R->>P: Transação SQL
  P-->>R: Commit ou erro
  R-->>S: Resultado comprovado
  S-->>H: Resultado semântico
  H-->>A: HTTP e contrato de resposta
```

**Passo A — encontre a entrada.** Rode `git grep -n -i 'checkin\|check-in\|heartbeat' -- '*.go' docs`. Localize quem registra a rota e quem recebe o `http.Request`. Não presuma que `POST /api/v1/agent/checkin` permanece igual só porque foi citado na Wiki anterior.

**Passo B — identifique a fronteira de confiança.** No handler, determine de onde vem a identidade: certificado, token, sessão ou mecanismo diferente. Um ID no JSON **não** basta para autenticar o dispositivo. Descubra onde a identidade verificada é associada ao registro de dispositivo.

**Passo C — encontre a regra de aplicação.** Pergunte se o handler conhece SQL, se o repositório conhece HTTP e quem verifica uma coleta mais antiga. O objetivo não é impor nomes como `service` ou `repository`, mas localizar responsabilidades reais.

**Passo D — encontre evidência de persistência.** Observe se a API responde antes ou depois do `Commit`. Se o processamento for assíncrono, registre exatamente o que a resposta confirma (aceitação na fila, persistência ou conclusão do processamento).

**Passo E — localize os testes.** Se o teste só verifica `200 OK`, ainda faltam provas de autorização, erro de banco, repetição, versão incompatível e concorrência.

## 3. Contrato é comportamento observável, não apenas JSON

Um contrato técnico especifica pelo menos seis coisas: método e caminho; identidade e autorização; esquema de entrada; esquema de saída; efeitos no banco; e **semântica em falhas**. Além disso, contratos distribuídos precisam tratar versões, ordem e duplicidade.

Exemplo puramente **ilustrativo** de requisição:

```json
{
  "collection_id": "8c1b0f6e-3c65-45a0-bd03-322f7748aada",
  "schema_version": 2,
  "observed_at": "2026-10-23T12:15:00Z",
  "source": "windows-registry",
  "software": [{"name": "ExampleApp", "version": "1.2.3"}]
}
```

**Perguntas respondidas pelo desenho:** `collection_id` pode ser reaproveitado para reenvio? `observed_at` é o relógio local e potencialmente incorreto? `schema_version=2` aceita campos opcionais? `source` descreve a origem do inventário ou do pacote específico? O servidor armazena `received_at` separadamente? A resposta de sucesso garante uma transação concluída?

**Não copie esse payload para uma rota real:** ele serve para descobrir as decisões que precisam constar do contrato.

## 4. Explicando a regra central com Go

A separação de responsabilidades pode ser ensinada sem montar um laboratório externo. O fragmento abaixo apresenta somente **tipos de domínio demonstrativos** e a assinatura de uma interface, não o código atual do `patchd`:

```go
type Observation struct {
    AgentID      string
    CollectionID string
    ObservedAt   time.Time
    ReceivedAt   time.Time
    Source       string
}

type ObservationStore interface {
    SaveIfNewer(ctx context.Context, obs Observation) (saved bool, err error)
}

type ReceiveObservation struct { Store ObservationStore }

func (s ReceiveObservation) Execute(ctx context.Context, obs Observation) error {
    if obs.AgentID == "" || obs.CollectionID == "" || obs.Source == "" {
        return errors.New("identificação da coleta incompleta")
    }
    _, err := s.Store.SaveIfNewer(ctx, obs)
    return err
}
```

Lendo linha a linha: `Observation` representa um fato do domínio, mas ainda não comprova autenticidade. A camada HTTP deve derivar `AgentID` da identidade autenticada. `ObservationStore` expressa a necessidade de persistência, sem impor SQL ao serviço. `Execute` valida requisitos simples e propaga o erro; **não diz** que um `SaveIfNewer` falso é falha. Em um projeto real, a semântica de falso, repetição e rejeição de mensagem deveria estar tipada e testada com mais precisão.

### Por que o exemplo ainda não é suficiente?

A assinatura não resolve, sozinha, concorrência entre dois requests, clocks incorretos, versão incompatível nem transações parciais. Isso é intencional: **uma interface expressa uma fronteira; não substitui as garantias da implementação**. No Módulo 3, o banco será responsável por impedir violações de unicidade mesmo com múltiplos servidores.

## 5. Dependências e pontos de acoplamento

Leia o fluxo real e preencha uma tabela:

| Dependência | Efeito colateral | Falha possível | Teste que a demonstra |
| --- | --- | --- | --- |
| Identidade do agente | Aceitar/negar a requisição | Alvo não autenticado | Negação sem credenciais e com alvo divergente |
| Decoder | Converter JSON | Campos extras, truncamento, tamanho excessivo | Requisições negativas |
| Serviço | Aplicar invariantes | Coleta antiga ou sem fonte | Teste de regra |
| Repositório | Gravar | Banco indisponível / erro de commit | Teste com erro injetado |
| Rede | Entregar resposta | Commit feito, resposta perdida | Teste de reentrega |

**Antipadrão:** escrever `if err != nil { log.Print(err); return nil }`. Isso produz falso sucesso. Melhor propagar um erro classificado e permitir que a camada correta decida se o cliente deve tentar novamente.

## 6. Contratos compatíveis com versões antigas

Em distribuição de agentes, a atualização não é instantânea: servidores novos e agentes antigos podem coexistir. Examine três mudanças:

| Mudança proposta | Risco | Abordagem a discutir |
| --- | --- | --- |
| Campo opcional novo | Agente antigo não envia | Valor ausente tem semântica documentada |
| Campo antes opcional torna-se obrigatório | Clientes antigos deixam de funcionar | Versão nova de contrato ou migração em fases |
| Campo removido da resposta | Cliente antigo pode depender dele | Depreciação e testes de compatibilidade |

O desenho **expandir → migrar → contrair** vale para payloads, banco e processos de rollout. Nunca declare compatibilidade apenas porque o novo servidor compila.

## 7. ADR: como justificar uma decisão

Uma *Architecture Decision Record* pequena responde:

```markdown
# ADR-00X: tratar coletas repetidas pelo identificador da coleta
Status: Proposta
Contexto: o agente pode reenviar após timeout.
Alternativa A: inserir todo recebimento (gera duplicações).
Alternativa B: unicidade por agente e collection_id (deduplica reenvio).
Decisão proposta: B, após revisar o contrato e a retenção de histórico.
Consequências: migration; testes concorrentes; possibilidade de colidir ID mal gerado.
Compatibilidade: agentes sem collection_id exigem tratamento explícito.
Rollback: não remover a coluna até todas as versões serem compatíveis.
```

Um ADR não transforma uma hipótese em requisito aprovado. Ele registra **por que** uma solução foi escolhida, seus trade-offs e o que ainda precisa ser validado.

## 8. Caso comentado: duas coletas chegam fora de ordem

A coleta B foi feita às 10:05 e chegou ao servidor às 10:06. A coleta A foi feita às 10:00, mas ficou retida e chegou às 10:07. Se o banco atualizar o campo `last_seen` com todo recebimento e sobrescrever o inventário sem critério, a interface poderá mostrar um estado antigo como atual.

**Raciocínio correto, em ordem:** (1) `received_at` e `observed_at` são conceitos distintos; (2) o servidor não pode confiar cegamente no relógio do agente; (3) uma política explícita de ordenação (sequência validada, versão/geração ou outra garantia) deve ser definida; (4) `history` pode receber ambos sem promover A a snapshot atual; (5) teste o recebimento B→A e A→B; (6) registre o que acontece quando há diferença extrema de relógio.

### Perguntas de revisão

- O mesmo agente pode ser reinstalado e manter a sequência anterior?
- Qual é o identificador estável quando muda o hostname?
- Que fonte está efetivamente comprovada para inventário parcial?
- Um servidor anterior aceitará a nova versão de payload?

## 9. Prática guiada no próprio patchd

1. Encontre o ponto de entrada de uma coleta e registre commit, função, arquivo e linha aproximada.
2. Desenhe um diagrama **real** com um caminho de sucesso e um de falha.
3. Identifique a fonte de identidade; explique por que ela é confiável ou onde faltam evidências.
4. Escreva uma ficha de contrato contendo entrada, saída, erros, persistência e compatibilidade.
5. Proponha uma única melhoria e duas alternativas. Ainda não a implemente sem validação do mantenedor.
6. Procure os testes relevantes. Se faltarem, descreva os testes que deveriam ser adicionados.

**Entrega mínima:** mapa real + contrato + ADR + matriz de impacto. **Critério pleno:** o colaborador consegue justificar a fronteira entre HTTP, regra e banco e prever uma falha distribuída.

## 10. Erros comuns que devem ser corrigidos na revisão

| Erro observado | Por que falha | Correção esperada |
| --- | --- | --- |
| Usar `hostname` como prova de identidade | Nome declarado pelo cliente pode ser alterado | Vincular ao principal autenticado |
| Colocar SQL diretamente no handler por comodidade | Dificulta testes de regra e consistência | Extrair responsabilidade de persistência quando houver benefício real |
| Retornar sucesso ao capturar erro no banco | Confirma algo que não ocorreu | Propagar erro e documentar semântica |
| Mudar JSON sem discutir versões | Agentes antigos permanecem ativos | Matriz cliente/servidor e testes |
| Ignorar histórico ao atualizar snapshot | Mensagens atrasadas substituem fatos recentes | Política definida de ordenação e retenção |

## Leituras técnicas

- [Go — organização de projetos e módulos](https://go.dev/doc/modules/layout)
- [Go — uso de interfaces e erros](https://go.dev/doc/effective_go)
- [Go — HTTP](https://pkg.go.dev/net/http)
- [Go — testes de handlers](https://pkg.go.dev/net/http/httptest)



## Oficina de análise — transformando um check-in em especificação verificável

### Etapa 1: descreva o comportamento observável antes dos tipos Go

Escreva a frase: “quando a estação **autenticada** envia uma observação, o servidor pode aceitá-la somente quando o contrato é suportado e as informações mínimas são válidas”. Agora decomponha a frase. “Autenticada” depende de uma prova de identidade. “Observação” inclui origem e instante. “Aceitá-la” exige definição: HTTP recebido, fila persistida ou transação confirmada? “Contrato suportado” pressupõe negociação ou faixa de versões. Se essas palavras não forem definidas, dois desenvolvedores implementarão comportamentos diferentes e ambos dirão que atenderam à Issue.

### Etapa 2: localize e desenhe duas sequências

Para a **sequência de sucesso**, trace o método, o identificador de correlação, a identidade de agente, a versão da mensagem, a validação, o estado alterado, o commit e a resposta. Para a **sequência de banco indisponível**, trace onde o erro nasce, como atravessa as camadas e que resposta chega ao agente. A regra essencial: nunca inventar um passo que não esteja no código; assinale uma lacuna a ser decidida.

Use a ficha abaixo, preenchendo com nomes *reais* da revisão:

| Campo | Pergunta para investigação | Evidência |
| --- | --- | --- |
| Handler | Qual função recebe o HTTP? | Arquivo, símbolo, teste |
| Middleware | O que determina o principal? | Código de validação, cenários inválidos |
| DTO | Qual o contrato de mensagem? | Struct/tag JSON/schema |
| Serviço | Onde estão as invariantes? | Condições e testes |
| Repositório | O que confirma duravelmente o fato? | SQL/migration/transação |
| Resposta | O que status e corpo prometem? | Implementação, testes de contrato |
| Evolução | Quem depende do campo alterado? | Consumidores e matriz de versão |

### Etapa 3: compare duas decisões arquiteturais

**Proposta A:** o handler grava diretamente o inventário num repositório SQL. **Proposta B:** o handler chama um serviço que valida semântica e usa um contrato de persistência. A B facilita testar o domínio isoladamente, mas introduz mais pontos de navegação e interfaces potencialmente desnecessárias em um caso trivial. Para decidir, investigue se mais de um consumidor precisa da regra, se há invariantes compartilhadas e qual teste quebraria numa mudança de SQL. Uma ADR sólida não escreve “B porque Clean Architecture é melhor”; escreve o custo de cada alternativa no contexto presente.

### Etapa 4: teste o desacoplamento como uma hipótese

Imagine uma mudança de PostgreSQL para uma forma diferente de armazenamento de histórico. Quais funções mudariam? Um handler deveria mudar? Se ele conhece SQL e nomes de tabelas, provavelmente sim. Se o serviço usa uma interface estável de aplicação, a alteração pode ficar restrita ao repositório, **desde que a semântica da interface permaneça correta**. Esse “desde que” é a parte que o pleno precisa provar. A interface `SaveIfNewer` proposta anteriormente não explica o que “newer” significa: antes de implementá-la, defina qual sequência/relógio decide a ordem.

## Cinco perguntas de revisão com respostas comentadas

**1. A requisição traz um `device_id`; posso confiar nele?** Não por si só. O servidor deve associar o alvo à identidade autenticada e aplicar regras de autorização. O `device_id` pode servir à correlação, mas não à prova de identidade.

**2. Se o servidor respondeu 202, os dados foram gravados?** Não necessariamente. O código 202 tipicamente representa aceitação para processamento; o contrato deve dizer que persistência/execução foi confirmada, se foi o caso. Leia implementação e testes para não confundir aceitação com conclusão.

**3. Devo criar uma interface para todo tipo Go?** Não. Uma interface existe quando expressa uma necessidade real do consumidor e reduz acoplamento ou viabiliza testes. Interfaces criadas por antecipação podem esconder fluxos simples sem ganho de manutenção.

**4. Uma ADR deve conter a decisão final desde o primeiro dia?** Não. Pode ter estado proposta, aceita, substituída, rejeitada. Uma hipótese sem evidência deve continuar hipótese até ser aprovada.

**5. Se o módulo compila, o contrato é compatível?** Não. Go compilar não verifica como clientes antigos interpretam JSON, headers, códigos HTTP, autorização e ordem de mensagens.

## Exemplo de teste de contrato a planejar

```text
Dado um agente autenticado com versão antiga suportada
E um campo opcional da versão nova ausente
Quando envia uma observação válida
Então o servidor responde de acordo com o contrato antigo
E não cria um estado de conformidade sem evidência.

Dado um agente autenticado, mas vinculado a outro alvo
Quando envia uma observação para dispositivo divergente
Então o servidor rejeita a operação
E nenhuma alteração é persistida.
```

Esse formato facilita revisar comportamento antes de testar uma implementação. Depois transforme cada cenário em teste Go de contrato e, quando envolver constraints, em teste de integração.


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


**Próximo:** [Módulo 2 — API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao).

## Exemplo prático adicional — rastrear um check-in ponta a ponta

**Problema de trabalho:** mapear o ponto exato em que um dado enviado pelo agente é validado, persistido e devolvido ao cliente, sem pressupor a arquitetura do commit atual.

```bash
git rev-parse --short HEAD
git grep -n -i -e 'checkin' -e 'check-in' -- '*.go' docs
git grep -n -E 'HandleFunc|Handle\(|ServeHTTP|http\.NewRequest' -- '*.go'
```

Anote a cadeia de chamadas encontrada no código e produza uma ficha como esta:

```text
Request: método e caminho <confirmados no código>
Entrada: arquivo/função <...>
Autenticação: arquivo/função <...>
Validação: campos obrigatórios <...>
Persistência: função/repositório <...>
Resposta: códigos HTTP <...>
Testes: caminhos <...>
Contrato: versão e compatibilidade <...>
```

**Falha a simular em revisão de design:** a API recebe o inventário, grava no banco e a resposta se perde. O agente repetirá o envio? A identidade da coleta é estável? O servidor preserva a última coleta válida? Escreva a resposta usando **citações para arquivos e funções reais no PR**. Se não conseguir localizar um passo, registre “não confirmado”, não complete por suposição.

**Critério de aceite:** outra pessoa consegue abrir os arquivos indicados e reproduzir o trajeto descrito. O documento deixa claras as fronteiras de confiança e as operações privilegiadas.
