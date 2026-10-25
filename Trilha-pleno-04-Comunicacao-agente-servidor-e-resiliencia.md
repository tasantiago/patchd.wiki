# Trilha Pleno — Módulo 4: Comunicação agente-servidor e resiliência

> **Trilha:** Desenvolvedor pleno · **Edição:** aprofundada (outubro de 2026) · **Formato:** 100% Wiki, sem repositórios ou ZIPs de laboratório.  
> **Pré-requisitos:** Go, testes automatizados, Git e fundamentos da trilha júnior.  
> **Regra de evidência:** as decisões e os exemplos abaixo ensinam engenharia de software; não significam que uma função, tabela, endpoint ou estado já exista na revisão atual do `patchd`.

**Antes de alterar o sistema:** trabalhe em clone/branch local sem conexões de produção. Leia o commit escolhido, os documentos de requisitos, de segurança e os testes existentes. Quando não encontrar a implementação, escreva **“não confirmado no código analisado”**, em vez de preencher a lacuna por suposição. Nunca inclua credenciais, inventários reais ou identificadores institucionais em issues e PRs.

**Ao final deste módulo, a pessoa desenvolvedora deverá conseguir:**

- Distinguir falha de rede de falha da operação.
- Projetar retentativas com limites.
- Diferenciar snapshots e eventos offline.
- Estabelecer compatibilidade e reconciliação.

**Entrega verificável:** Plano de resiliência. Diferencia entrega, confirmação, offline e reenvio seguro.

## Como começar pelo código real

Primeiro, identifique a revisão. Assim dois desenvolvedores conseguem discutir o **mesmo comportamento**, e não arquivos de commits diferentes:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' '*_test.go' | head -100
```

Para descobrir implementações e testes, prefira `git grep` a nomes presumidos de pacotes. Anote **caminho, função, chamada e teste** para cada afirmação. `grep` sem resultado significa apenas que aquele padrão não apareceu; talvez o projeto use outro nome ou outra organização.

Documentos de partida (verifique sua existência e atualização no clone): [README](https://github.com/tasantiago/patchd/blob/main/README.md), [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), [segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md), [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).

## 1. A armadilha fundamental dos sistemas distribuídos

Considere a seguinte sequência: agente envia coleta; servidor recebe; banco confirma o commit; conexão cai **antes** de o agente receber a resposta. O agente observa um timeout. Ele sabe que houve falha de comunicação, mas **não sabe** se o servidor gravou. Se tentar novamente sem identidade da operação, pode criar duplicidade. Se descartar sem tentar, pode perder o dado.

Não existe como deduzir a execução do servidor apenas do timeout visto no cliente. Para projetar resiliência, separe **entrega da requisição**, **persistência no servidor** e **execução remota de uma ação**.

```mermaid
sequenceDiagram
  participant A as Agente
  participant S as Servidor
  participant D as Banco
  A->>S: Evento #42
  S->>D: Gravar com chave #42
  D-->>S: Commit OK
  Note over A,S: Rede perde a resposta
  A->>S: Reenvia evento #42
  S->>D: Verifica chave #42
  D-->>S: Já registrado
  S-->>A: Confirma operação conhecida
```

## 2. Diferencie as garantias de entrega

- **No máximo uma tentativa:** evita reenvio, mas pode perder informação.
- **Pelo menos uma tentativa entregue:** exige retentativas, então duplicatas são possíveis.
- **Efeito lógico único (deduplicado):** combina identificador estável, persistência e semântica da operação. Isso não é garantia automática de toda ação externa; reboot e instalação exigem verificação e política próprias.

Evite escrever “exactly once” sem escopo. É mais verificável dizer: “duas mensagens com o mesmo identificador de operação produzem **um único registro lógico**, inclusive sob concorrência”. Mesmo assim, uma instalação externa pode ter sido iniciada antes da falha de rede.

## 3. Descubra o transporte do patchd antes de alterar

```bash
git grep -n -E 'http.Client|NewRequestWithContext|Do\(|DialContext|retry|backoff' -- '*.go' || true
git grep -n -E 'context.WithTimeout|context.WithDeadline|Retry-After|429|503' -- '*.go' || true
git grep -n -Ei 'checkin|heartbeat|queue|offline|acknowledge' -- '*.go' docs || true
```

Identifique quais chamadas seguem do agente ao servidor, os deadlines, a fonte das credenciais, o mecanismo de controle de versão e o armazenamento de pendências. Documente se há comunicação por polling, push ou outra abordagem; **não presuma** um protocolo. Veja se as tarefas são recuperadas por leitura repetida e o que as retira da fila.

## 4. Timeout e cancelamento têm responsabilidades distintas

Um timeout HTTP limita quanto tempo uma tentativa pode consumir; o `context.Context` propaga cancelamento ao longo das chamadas que respeitam contexto. Nenhum dos dois garante que o servidor desfez uma transação que já confirmou. Defina prazo total da operação, prazo de cada tentativa e orçamento máximo de tentativas.

```go
func SendOnce(ctx context.Context, client *http.Client, endpoint string, payload []byte) error {
    req, err := http.NewRequestWithContext(ctx, http.MethodPost,
        endpoint, bytes.NewReader(payload))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    resp, err := client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode/100 != 2 {
        return fmt.Errorf("servidor respondeu %d", resp.StatusCode)
    }
    return nil
}
```

O exemplo usa `bytes`, `context`, `fmt`, `net/http` e demonstra **uma tentativa**; não implementa autenticação, validação do corpo de resposta, idempotência ou classificação de erros. Por isso **não deve ser copiado como cliente de produção**. O próximo passo é classificar a resposta conforme contrato real e atribuir identidade estável à operação.

## 5. Quando retentar? Decisão por tipo de efeito

| Situação observada | Retentativa automática? | Condição essencial |
| --- | --- | --- |
| Falha de DNS transitória | Pode fazer sentido | Prazo e limite de tentativas |
| Timeout após POST de inventário | Depende | Identificador lógico e servidor deduplicando |
| 400 por JSON inválido | Em geral não | Corrigir payload e registrar erro |
| 401 por credencial inválida | Não fazer loop cego | Fluxo explícito de recuperação da autenticação |
| 429 com `Retry-After` | Pode fazer sentido | Respeitar contrato e orçamento |
| 503 transitório | Pode fazer sentido | Backoff e idempotência |
| Job de reinicialização executado mas resposta perdida | Não repetir cegamente | Consultar resultado/estado primeiro |

**Importante:** um HTTP 500 pode ocorrer depois de uma operação externa já ter acontecido; classificação pelo status sozinha é insuficiente para efeitos destrutivos.

## 6. Backoff exponencial e jitter — cálculo explicado

Uma política ilustrativa usa:

\[
D_n=\min(D_{\max},D_0 \times 2^{n-1})
\]

Depois escolhe um atraso aleatório dentro de um intervalo previamente definido, por exemplo `Uniforme(0, D_n)` (*full jitter*). Se a base é 1 segundo e o teto é 16 segundos, os limites superiores das primeiras tentativas são 1, 2, 4, 8 e 16 segundos. **Isso é exemplo**, não configuração sugerida para toda frota.

Por que jitter? Se milhares de agentes perdem conexão ao mesmo tempo, um backoff determinístico sincroniza novas tentativas e pode produzir outra sobrecarga. Jitter distribui a demanda. Também defina um limite por operação: tentativas, prazo e espaço em disco ocupado pela fila.

### Pseudocódigo com decisão de segurança

```text
para cada mensagem pendente:
    recuperar identidade da mensagem e contrato de retentativa
    tentar uma vez com prazo
    se confirmação durável: remover da fila de pendências
    se erro permanente: registrar quarentena sem loop infinito
    se estado desconhecido de operação com efeito: consultar status
    se erro transitório e reenvio seguro: aguardar backoff com jitter
    se prazo/orçamento esgotado: preservar pendência e alertar
```

Esse processo diferencia erro **temporário**, **definitivo** e **resultado desconhecido**. Tratar tudo como transitório cria tempestades de pedidos e repetição de ações privilegiadas.

## 7. Fila offline: não é só um arquivo JSON

Uma fila durável deve definir pelo menos: identificador lógico; tipo da mensagem; versão do contrato; criação e validade; número de tentativas; prioridade; integridade local; limites de volume; e política de remoção **somente após confirmação apropriada**.

**Por que isso importa?** Um endpoint offline por 30 dias pode acumular milhões de eventos. Sem limites e compactação, o agente pode consumir o disco. Por outro lado, compactar snapshots indiscriminadamente pode eliminar eventos que precisam de histórico de auditoria. Distinguir **estado substituível** (snapshot) de **evento irreversível** (resultado de job) é parte do design.

Teste queda abrupta do processo no meio da gravação, arquivo corrompido, ausência de permissão, disco cheio, mudança de versão da fila e relógio atrasado. Não armazene tokens de longa duração no mesmo formato aberto da fila.

## 8. Compatibilidade entre agente antigo e servidor novo

Construa uma matriz que cubra ao menos: servidor antigo + agente antigo; servidor novo + agente antigo; servidor novo + agente novo; e rollback de servidor com agente novo. Decida como negociar capacidade, como rejeitar de forma controlada uma ação não suportada e como lidar com campos desconhecidos.

Uma chamada de check-in pode transportar uma versão de protocolo, mas **não assuma que esse campo já existe**. Se for proposto, documente valores ausentes e compatibilidade para agentes já distribuídos.

## 9. Segurança no transporte e replay

TLS protege o canal quando validado corretamente, mas não substitui **identidade de dispositivo** nem autorização do lado do servidor. Uma mensagem antiga autenticada pode não ser válida para sempre: comandos sensíveis precisam de vínculo com alvo, validade temporal, identidade da operação e proteção contra reexecução. A proteção pode combinar assinatura, nonce e registro durável de operações; a escolha depende dos requisitos e do modelo de ameaças.

Não registre tokens em URL, logs ou artefatos de CI. Evite qualquer exemplo com `InsecureSkipVerify: true` como suposta solução de certificado. Um erro TLS deve ser diagnosticado com cadeia de confiança e nome correto do host, não ignorado.

## 10. Caso guiado: queda de servidor durante uma campanha

**Linha do tempo ilustrativa:** 10:00 o servidor autoriza tarefa, 10:01 o agente recebe, 10:02 a conexão cai, 10:03 a estação aplica a atualização, 10:05 o servidor volta. Perguntas:

1. A tarefa está “entregue”, “em execução” ou “desconhecida” sob a ótica do servidor?
2. O agente persistiu localmente o identificador do job e o resultado?
3. Uma nova entrega repetirá a instalação ou apenas reenviará o status?
4. Como o servidor evita promover a campanha sem comprovação pós-atualização?
5. Como a resposta distingue sucesso do processo e estado efetivo do software?

Um desenho aceitável mostra os dois lados do fluxo, a durabilidade da identidade do job e a coleta posterior que fornece evidência.

## 11. Observabilidade útil para diagnosticar falhas

Registre identificadores não sensíveis de operação, fase, duração, contagem de retentativas, categoria de erro e versão de protocolo. Não registre corpo integral contendo software/usuários por conveniência. Métricas possíveis: atraso de sincronização; tamanho da fila; idade da pendência mais antiga; rejeições por versão; taxa de timeout; confirmações duplicadas; e quantidade de resultados desconhecidos.

**Sinal de alerta:** throughput alto não comprova consistência. Um sistema pode processar rapidamente muitas mensagens repetidas.

## 12. Atividade orientada no projeto

Trace uma requisição do agente ao servidor e responda: que erro dispara retry? Que chave permite reenvio? Como o estado é confirmado? O que acontece após reinício da máquina? Construa uma tabela com pelo menos dez falhas (DNS, TLS, 400, 401, 429, 503, timeout, resposta perdida, fila cheia, versão incompatível). Proponha alteração em uma camada e documente o efeito nas demais.

**Critério pleno:** demonstra que duas requisições repetidas não causam duas operações lógicas, reconhece estado desconhecido e não transforma timeout em autorização de execução duplicada.

## Leituras técnicas

- [Go — context](https://pkg.go.dev/context)
- [Go — net/http Client](https://pkg.go.dev/net/http#Client)
- [RFC 9110 — semântica HTTP](https://www.rfc-editor.org/rfc/rfc9110)
- [AWS — Timeouts, retries and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)



## Oficina de falhas — reconciliação sem perda ou duplicidade

### Caso 1 — O banco confirma, a resposta desaparece

**Evidência do agente:** timeout. **Evidência do servidor:** commit concluído. Sem protocolo de correlação, cada lado possui fatos diferentes. Uma chave de operação permite ao servidor responder ao reenvio com estado já conhecido. Teste a perda da resposta em vez de simular apenas “servidor indisponível antes de processar”. São falhas semanticamente diferentes.

### Caso 2 — O agente reinicia com a fila parcialmente escrita

Uma fila em arquivo sem gravação atômica pode estar truncada. Alternativas incluem formato com checksum, gravação em arquivo temporário seguida de sincronização/renomeação dentro das garantias do filesystem ou banco embarcado. Cada escolha envolve durabilidade, tamanho, custos e comportamento em falha. **Não declare uma técnica universal sem verificar plataformas e filesystem suportados.**

### Caso 3 — O proxy responde erro HTML em vez de JSON

Um cliente que decodifica todas as respostas como JSON e cai em pânico transforma uma indisponibilidade transitória em falha local. Primeiro classifique status, limite e descarte corpo de resposta, valide tipo de conteúdo conforme contrato e produza erro estruturado sem incluir HTML da infraestrutura no log. Defina como tratar 502/503 e respeito a `Retry-After`.

### Caso 4 — Dez mil agentes voltam após manutenção

Se todos tentam reconectar no mesmo segundo, o servidor sofre pico concentrado. Backoff com jitter ajuda; limites de concorrência no agente e no servidor também são relevantes. Uma janela de reconexão pode distribuir carga, mas precisa respeitar urgência e validade dos jobs. Monitore simultaneamente taxa de requisições, banco, fila e idade dos dados, para não “resolver” o problema apenas produzindo inventário desatualizado.

### Caso 5 — Um job de execução privilegiada entra em estado desconhecido

O agente iniciou a operação, caiu e voltou. Um simples retry pode aplicar uma segunda vez um patch, um reboot ou outra ação. O desenho deve incluir **consulta de efeito e reconciliação**: verificar identidade do job, marca persistida da tentativa, estado da operação nativa e política específica de retentativa. Se a verificação não é confiável, preserve estado de incerteza e exija decisão segura; não force “sucesso” para limpar pendências.

## Matriz de ensaio: injete falhas em estágios distintos

| Instante da falha | Estado provável | O que provar |
| --- | --- | --- |
| Antes de enviar bytes | Nada chegou | Repetição conforme orçamento |
| Após enviar, antes de validar | Servidor pode ter recebido parcialmente | Rejeição sem efeito ou timeout controlado |
| Após validar, antes de gravar | Processo interrompido | Não há confirmação falsa |
| Após gravar, antes de responder | Efeito pode existir | Reenvio deduplicado |
| Após receber resposta, antes de retirar fila local | Agente pode reenviar | Identidade estável e remoção eventual |
| Durante atualização externa | Efeito parcial/desconhecido | Reconciliação antes de nova execução |

Replique esses casos no nível correspondente: teste unitário da política de retry, teste de integração com API/banco ou ensaio de agente em VM. Não é necessário executar trabalho real na frota para comprovar os princípios.

## Instrumentação: sinais e limites

Para cada tentativa, defina se é útil registrar: `operation_id` fictício/seguro, tentativas, elapsed time, categoria de erro, status HTTP, versão de contrato e tamanho da fila. Faça cuidado com cardinalidade: adicionar IDs únicos como rótulos de métrica pode gerar explosão de séries. Prefira correlação detalhada em logs adequados e métricas agregadas para tendências.

## Perguntas de aprofundamento

**O que `context.WithTimeout` faz após o `Do` retornar?** Controla a vida útil definida pelo contexto e libera recurso mediante cancelamento; não desfaz automaticamente um commit remoto. **Por que diferenciar retry e reconciliação?** Retry repete tentativa; reconciliação consulta efeito de uma tentativa anterior antes de decidir o próximo passo. **Quando um snapshot pode substituir outro?** Só conforme contrato de ordenação e qualidade da fonte; uma mensagem vazia por erro não deve apagar inventário bom.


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


**Próximo:** [Módulo 5 — Jobs, campanhas e máquinas de estados](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-05-Jobs-campanhas-e-maquinas-de-estados).

## Exemplo prático adicional — retentativa de check-in

**Cenário:** uma coleta idempotente encontra 503 ou falha de conexão. Retentativa pode ser adequada **se o contrato garantir deduplicação**; isso não autoriza reenviar um job destrutivo.

```go
// Exemplo DIDÁTICO: escolha de retentativa, não cliente completo.
package example

import "net/http"

func deveTentarNovamente(status int, seguroRepetir bool) bool {
    if !seguroRepetir { return false }
    switch status {
    case http.StatusTooManyRequests,
        http.StatusBadGateway,
        http.StatusServiceUnavailable,
        http.StatusGatewayTimeout:
        return true
    default:
        return false
    }
}
```

O cliente real precisa respeitar `Retry-After` quando aplicável, `context.Context`, timeout por tentativa, limite de tentativas, jitter e observabilidade. Códigos HTTP isolados não provam se uma operação foi aplicada; se o servidor fez commit e a resposta se perdeu, o resultado continua incerto até reconciliação.

### Cenários de revisão

| Evento | Deve reenviar automaticamente? | Condição |
| --- | --- | --- |
| Consulta GET falhou por rede | Possivelmente | Limite, timeout e proteção contra carga |
| Check-in com ID imutável e idempotência garantida | Possivelmente | Contrato e deduplicação efetivos |
| Job de reinício após timeout | **Não às cegas** | Primeiro obter estado/execução anterior |
| HTTP 401/403 | Não | Corrigir identidade ou autorização |
| HTTP 400 por JSON inválido | Não | Corrigir payload |

**Exercício:** encontre o cliente HTTP real, registre timeout, retentativa e tratamento de 401/403. Proponha testes de interrupção durante envio, depois do commit e durante a resposta. Nenhum teste deve reiniciar um endpoint real.
