# Trilha pleno — Módulo 5: Jobs, campanhas e máquinas de estados

> **Nível:** pleno · **Pré-requisitos:** módulos 1 a 4 da trilha pleno ou competências equivalentes.  
> **Objetivo:** compreender e revisar o ciclo de vida de tarefas remotas, sua autorização e execução segura, evidência de resultado, concorrência, auditoria e campanhas por anéis.  
> **Formato:** somente documentação na Wiki; atividades no repositório `patchd`, sem pastas de laboratórios.  
> **Ambiente:** testes locais e isolados com dados sintéticos; **nunca** executar jobs de atualização/reinício em máquinas operacionais durante a formação.

**Limitação de verificação (23/10/2026):** não foi possível obter o commit remoto atual do `tasantiago/patchd`. Os estados completos, pseudocódigo, tabelas e contratos deste módulo são **modelos pedagógicos** — não declaração de que tenham sido implementados no projeto. A documentação de referência da Wiki descreve jobs tipados, assinados, com máquina-alvo e prazo, estados básicos (`pendente`, `entregue`, `concluido`, `falhou`, `rejeitado`, `cancelado`, `expirado`) e campanhas em anéis 0–9. Confirme tais requisitos no código e em [`docs/requisitos.md`](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), especialmente **RF-08 e RF-25**, antes de propor mudanças.

## 1. O que o desenvolvedor será capaz de fazer

Ao final, deverá conseguir:

1. Diferenciar **job**, **tentativa de entrega**, **execução**, **comprovação de efeito** e **campanha**.
2. Localizar criação, autorização, despacho, execução e registro de resultados em uma revisão identificada por commit.
3. Especificar transições válidas e rejeitar mudanças de estado impossíveis ou atrasadas.
4. Evitar duplicidade de efeitos diante de timeout, respostas perdidas, reinício de processos e concorrência.
5. Definir escopo de acesso, alvo, validade, assinatura, tipo permitido e parâmetros antes da execução.
6. Descrever cancelamento, expiração e recuperação de estados ambíguos sem inventar sucesso.
7. Projetar liberação gradual de campanhas e critérios verificáveis de pausa e avanço.
8. Produzir uma proposta de alteração com matriz de testes, rastreabilidade e plano de reversão.

**Regra central:** um `HTTP 200`, um ACK de entrega ou `exit code = 0` não provam que a atualização resolveu a necessidade. O efeito deve ser **comprovado por evidência posterior**, por exemplo novo scan e versão efetivamente observada.

---

## 2. Vocabulário e limites de responsabilidade

| Conceito | Significado | Erro comum |
| --- | --- | --- |
| **Job** | Instrução tipada, endereçada e autorizada pelo servidor | Tratar JSON livre como comando de shell |
| **Entrega** | Agente obteve a instrução | Marcar a tarefa como concluída ao entregar |
| **Tentativa** | Uma passagem pelo ciclo de execução/entrega | Achar que cada tentativa é um job novo |
| **Execução** | Agente tentou realizar a operação permitida | Equivaler processo encerrado a objetivo atingido |
| **Evidência** | Dado observado após a ação | Aceitar `exit code` como prova única |
| **Campanha** | Conjunto de alvos, regras, anéis e condições de progresso | Liberar toda a frota com base em um ACK |
| **Anel** | Grupo de implantação gradual | Avançar mesmo com falhas não avaliadas |
| **Idempotência** | Repetição da mesma operação lógica não duplica efeitos indevidos | Criar um identificador novo em todo reenvio |
| **Lease / concessão temporária** | Permissão limitada para consumir trabalho | Presumir que lease expirado cancela ação em andamento |
| **Fencing token** | Geração monotônica usada para rejeitar escritor obsoleto | Aceitar relatório de uma tentativa mais antiga como atual |

O **servidor** determina política, alvo, tipos autorizados, janela e decisões de negócio. O **agente** autentica o servidor, valida instruções e executa somente operações reconhecidas e aprovadas; não executa código arbitrário enviado por API.

## 3. Descobrindo o que realmente existe no patchd

No checkout local, registre a revisão e faça buscas **sem executar jobs**:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/*' 'internal/*' 'pkg/*' 'docs/*'
git grep -n -i -E 'job|campaign|campanha|ring|anel|scheduler|dispatch|replay|signature|assinatura' -- '*.go' 'docs/*.md'
git grep -n -i -E 'pendente|entregue|concluido|cancelado|expirado|failed|rejected|running|rescan|reboot' -- '*.go' 'docs/*.md'
```

O código de saída 1 de `git grep` significa somente que o padrão não foi localizado entre os arquivos pesquisados. Não deduza que o recurso não existe. Examine pacotes, documentação e variações de nomenclatura. Registre em uma ficha:

| Pergunta | O que registrar |
| --- | --- |
| Onde o job é criado? | Arquivo, função, rota, perfil autorizado, commit |
| Onde é validado? | Tipos, parâmetros, assinatura, destinatário, prazo, escopo |
| Onde é persistido? | Tabela/repositório real e chave de unicidade |
| Como o agente recebe? | Polling/streaming, formato de entrega, token de tentativa |
| Quem executa? | Mapeamento fechado tipo → executor e nível de privilégio |
| Como reporta? | Identidade do job/tentativa, estado, erro e evidência |
| Quem confirma o efeito? | Novo inventário/scan ou confirmação fundamentada |
| Como cancela? | Políticas para antes/depois do início e estado final |
| Como progride campanha? | Regras, transação e coordenação entre instâncias |
| Quais testes existem? | Caminhos felizes, falhas, duplicidades e concorrência |

Não inclua tokens, identificadores reais de estações, segredos, endereços internos ou saídas operacionais em PR público.

---

## 4. Modelo de máquina de estados

### 4.1 Estados mínimos descritos na Wiki

A página [Jobs e campanhas](https://github.com/tasantiago/patchd/wiki/Jobs-e-campanhas) documenta o fluxo simplificado abaixo. **É uma descrição de referência da Wiki; valide a correspondência com a implementação.**

```mermaid
stateDiagram-v2
    [*] --> pendente
    pendente --> entregue
    pendente --> cancelado
    pendente --> expirado
    entregue --> concluido
    entregue --> falhou
    entregue --> rejeitado
```

### 4.2 Proposta didática: separar execução da comprovação

O modelo abaixo acrescenta estados para ensinar tratamento de ambiguidade. Não substitua o enum real do projeto sem uma decisão arquitetural, migração de dados e testes de compatibilidade.

```mermaid
stateDiagram-v2
    [*] --> Pendente
    Pendente --> Entregue: agente recebe
    Pendente --> Cancelado: cancelamento antes da entrega
    Pendente --> Expirado: prazo vencido
    Entregue --> EmExecucao: início confirmado
    Entregue --> Rejeitado: validação falhou
    Entregue --> Expirado: não iniciado no prazo
    EmExecucao --> AguardandoVerificacao: executor terminou
    EmExecucao --> Falhou: erro comprovado
    AguardandoVerificacao --> Concluido: novo scan confirma
    AguardandoVerificacao --> Inconclusivo: evidência insuficiente
    AguardandoVerificacao --> Falhou: evidência contradiz objetivo
    Rejeitado --> [*]
    Cancelado --> [*]
    Expirado --> [*]
    Falhou --> [*]
    Concluido --> [*]
    Inconclusivo --> [*]
```

**Política a decidir:** um cancelamento durante `EmExecucao` pode significar **solicitação de cancelamento**, não cancelamento consumado. A operação pode ser irreversível ou continuar no SO. É incorreto registrar `Cancelado` como se o efeito não tivesse ocorrido. É necessário reavaliar o estado e conservar a trilha de auditoria.

### 4.3 Tabela de transições para revisão

| Origem | Evento | Destino esperado (didático) | Controle obrigatório |
| --- | --- | --- | --- |
| Pendente | Despacho autorizado | Entregue | Identidade, alvo, validade e contrato |
| Pendente | Prazo atingido | Expirado | Horário confiável do servidor |
| Pendente | Cancelamento autorizado | Cancelado | RBAC e motivo |
| Entregue | Rejeição pelo agente | Rejeitado | Motivo sanitizado e auditoria |
| Entregue | Início de execução | EmExecucao | Tentativa atual, limite de concorrência |
| EmExecucao | Executor retorna | AguardandoVerificacao | Resultado não é comprovação de efeito |
| AguardandoVerificacao | Nova coleta confirma objetivo | Concluido | Evidência atual e vinculada ao alvo |
| AguardandoVerificacao | Coleta contraditória | Falhou ou Inconclusivo | Política documentada |
| Qualquer terminal | Evento antigo ou repetido | Sem mudança | Rejeição/ACK idempotente e registro |

O exercício de pleno é justificar **cada** transição, não adicionar estados para “parecer completo”. Estados, nomes e campos definitivos precisam ser acordados com o esquema e API existentes.

### 4.4 Exemplo isolado de validação de transição em Go

Um núcleo puro permite testar regras sem chamar o SO. Este é **um exemplo didático**, não um trecho extraído do `patchd`:

```go
package jobstate

type State string

const (
    Pending   State = "pending"
    Delivered State = "delivered"
    Running   State = "running"
    Verifying State = "verifying"
    Succeeded State = "succeeded"
    Failed    State = "failed"
    Rejected  State = "rejected"
    Canceled  State = "canceled"
    Expired   State = "expired"
)

func CanTransition(from, to State) bool {
    transitions := map[State]map[State]bool{
        Pending:   {Delivered: true, Canceled: true, Expired: true},
        Delivered: {Running: true, Rejected: true, Expired: true},
        Running:   {Verifying: true, Failed: true},
        Verifying: {Succeeded: true, Failed: true},
    }
    return transitions[from][to]
}
```

Uma função como essa testa **regras de transição**, mas **não** resolve, sozinha, autorização, concorrência, versionamento, idempotência, autenticação nem persistência. A transição real deve ser atômica e condicionada ao estado/versão anteriores.

Exemplos de testes (`*_test.go`, somente para ilustrar o raciocínio):

```go
package jobstate

import "testing"

func TestCanTransition(t *testing.T) {
    tests := []struct {
        name       string
        from, to   State
        want       bool
    }{
        {"entrega permitida", Pending, Delivered, true},
        {"sucesso sem verificacao rejeitado", Running, Succeeded, false},
        {"terminal nao reabre", Succeeded, Running, false},
        {"cancelar antes da entrega", Pending, Canceled, true},
        {"rejeita estado desconhecido", State("?"), Running, false},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := CanTransition(tt.from, tt.to); got != tt.want {
                t.Fatalf("CanTransition(%q, %q) = %t; esperado %t", tt.from, tt.to, got, tt.want)
            }
        })
    }
}
```

---

## 5. Job seguro: identidade, autorização e prazo

Um job deve ser um **objeto de domínio tipado**: tipo de ação permitido, destino exato, parâmetros previamente validados, identidade de quem autorizou, janela/expiração, identificadores de deduplicação e dados de auditoria.

Exemplo **fictício de formato**, que **não** corresponde a um contrato confirmado do projeto:

```json
{
  "job_id": "job-exemplo-001",
  "target_id": "host-teste-001",
  "type": "rescan",
  "issued_at": "2026-10-23T14:00:00Z",
  "expires_at": "2026-10-23T14:15:00Z",
  "attempt_id": "tentativa-exemplo-01",
  "parameters": {}
}
```

**Revisão de segurança:**

- **Servidor antes de criar:** quem solicitou? Pode operar **esse** alvo? Tipo permitido? Janela? Exceções? Estado do ativo? Regras de campanha?
- **Agente antes de executar:** a instrução foi autenticada e íntegra? Destina-se a esta máquina? Está dentro do prazo? O tipo e os parâmetros estão na lista permitida? Já houve execução dessa identidade lógica?
- **Na execução:** privilégio mínimo, parâmetros validados, tempo limite, logs higienizados e nenhum shell arbitrário.
- **No retorno:** vincular resultado a job, tentativa e versão; rejeitar mensagem antiga, de identidade errada ou não autenticada.

Assinatura criptográfica e validade temporal dependem de desenho completo de distribuição/rotação de chaves, relógio e prevenção de replay; **não invente fallback inseguro** para aceitar jobs após falha de verificação. A criação ou alteração de mecanismo de assinatura exige revisão de segurança especializada.

---

## 6. Idempotência, reentrega e concorrência

### 6.1 Uma mesma operação lógica pode chegar várias vezes

Considere o cenário:

```mermaid
sequenceDiagram
    participant S as Servidor
    participant A as Agente
    participant D as Registro persistente
    S->>A: Job J, tentativa T1
    A->>D: Registrar recebimento/execução de J
    A->>A: Operação tipada permitida
    A--xS: Resposta perdida
    S->>A: Reentrega do mesmo J
    A->>D: Consultar registro de J
    D-->>A: Já processado / estado conhecido
    A-->>S: Repetir resultado conhecido, sem novo efeito
```

O identificador lógico do job deve permanecer **estável** no reenvio; o identificador da tentativa pode mudar. Um registro de deduplicação mantido apenas em memória desaparece no reinício. **Não é possível garantir automaticamente “exatamente uma execução” em toda falha de SO/rede**: quando há efeito externo não transacional, podem existir resultados ambíguos. O projeto deve registrar essa ambiguidade e reconciliar por evidência, não prometer o que não pode comprovar.

### 6.2 Despacho concorrente entre servidores

Se dois servidores selecionam o mesmo job ao mesmo tempo, ambos podem tentar entregá-lo. Técnicas possíveis (a selecionar **após** verificar o esquema real):

- **Transição condicional atômica** (`UPDATE ... WHERE state = 'pending' ... RETURNING`) para garantir quem ganhou o despacho.
- **`SELECT ... FOR UPDATE SKIP LOCKED`** quando adequado para consumidores concorrentes de uma fila relacional.
- **Lease com geração/fencing** para distinguir consumidor atual de consumidor obsoleto.
- **Unique constraints** para impedir duplicações lógicas na persistência.

> **Atenção:** `SKIP LOCKED` ajuda a selecionar trabalho concorrente, mas não substitui transação, persistência de resultado, deduplicação no agente ou proteção contra processador obsoleto. `lease` vencido **não** significa que a execução remota parou.

Exemplo SQL **conceitual**, não adaptado ao banco atual do patchd:

```sql
-- Exemplo de projeto: confirme tabelas e colunas antes de usar.
BEGIN;

WITH claim AS (
  SELECT id
  FROM job_queue
  WHERE state = 'pending'
  ORDER BY created_at, id
  FOR UPDATE SKIP LOCKED
  LIMIT 1
)
UPDATE job_queue AS j
SET state = 'delivered', generation = generation + 1
FROM claim
WHERE j.id = claim.id
RETURNING j.id, j.generation;

COMMIT;
```

**Limite desse exemplo:** ele marca `delivered` no servidor **antes** de comprovar o recebimento remoto. Uma implementação real precisa definir a semântica desse estado (por exemplo “reservado para entrega”), o tratamento de falha após o commit e o protocolo de ACK. Não copie para produção como solução pronta.

### 6.3 Resultados fora de ordem

Um resultado da tentativa antiga não pode sobrescrever o da geração corrente. Uma política viável exige combinação de:

1. `job_id` estável e `attempt_id`/geração identificável;
2. transição condicional no servidor (`estado anterior` + `versão`);
3. registro imutável de eventos, inclusive os descartados;
4. reconciliação com inventário posterior.

**Exemplo:** o servidor vê falha de T1, reenvia T2 e recebe sucesso atrasado de T1. O sucesso de T1 não deve ser assumido como estado atual sem validar a evidência e a política de geração.

---

## 7. Cancelamento, expiração e falhas parciais

| Situação | Tratamento recomendado a avaliar |
| --- | --- |
| Cancelou antes da entrega | Impedir despacho e registrar quem/motivo |
| Cancelou após a entrega, antes da execução | Propagar solicitação, aguardar ACK e auditar |
| Cancelou durante atualização | Não prometer reversão; verificar capacidade do executor e estado real |
| Job expirou enquanto agente estava offline | Agente deve rejeitar instrução vencida, conforme contrato |
| Servidor reiniciou após persistir | Recuperar estado durável; não reiniciar job indiscriminadamente |
| Agente reiniciou após iniciar efeito | Registrar estado desconhecido e consultar evidência antes de reexecutar |
| Resultado HTTP chegou duplicado | Aceitar de modo idempotente ou rejeitar sem novo efeito |
| Nova coleta não confirma a atualização | Estado inconclusivo/falha, não “concluído” por `exit code` |

A política de timeout e cancelamento deve ser específica para cada **tipo de job**; interromper uma instalação na metade pode ser mais perigoso do que deixá-la terminar sob observação. Não adote a mesma retentativa para `rescan`, instalação de patch, reboot e firmware sem análise individual.

---

## 8. Campanhas e anéis: liberação gradual

A descrição existente do projeto prevê **anéis 0 a 9**, janelas semanais por fuso local e decisões de avanço baseadas em resultados. Confirme a implementação e os critérios em [`docs/requisitos.md`](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md) (RF-25) e na [página de jobs](https://github.com/tasantiago/patchd/wiki/Jobs-e-campanhas).

### 8.1 Visão geral

```mermaid
flowchart TD
    A[Campanha criada e autorizada] --> B[Anel 0: piloto]
    B --> C[Coleta de resultado e inventário]
    C --> D{Critérios de avanço atendidos?}
    D -->|Sim| E[Autorizar próximo anel]
    D -->|Não| F[Pausar e registrar motivo]
    E --> G[Próximo anel autorizado]
    G --> C
    F --> H[Revisão e decisão humana]
    H -->|Retomar com autorização| C
```

### 8.2 O que medir antes de liberar o próximo anel

- Quantos equipamentos **eram elegíveis**, quantos receberam job, quantos o executaram e quantos **foram verificados**?
- Há evidências **novas** ou somente ACK antigo?
- Qual a taxa de falhas, de estados inconclusivos e de falta de check-in?
- Houve regressão, reinício não planejado ou incompatibilidade?
- O horário está dentro da janela do **fuso do ativo** e das exceções operacionais?
- Existem limiares aprovados e política explícita para dados insuficientes?

**Não invente percentuais ou metas**: métricas e gatilhos de avanço devem vir de decisão explícita de produto/segurança e de dados confiáveis. A ausência de evidência suficiente **não** é aprovação automática.

### 8.3 Impedir avanço duplo

Duas instâncias do servidor podem tentar liberar o mesmo anel. A aprovação e a transição devem ocorrer em uma operação persistente e concorrente-segura (por exemplo, versionamento otimista ou lock transacional no PostgreSQL), registrando autor, instante, versão de política e motivo. Registre **uma** liberação efetiva para cada transição; tentativas duplicadas não podem multiplicar a distribuição.

### 8.4 Pausar, retomar, encerrar e reverter

- **Pausar** impede novos despachos; não implica desfazer jobs em andamento.
- **Retomar** requer autorização, reavaliação de elegibilidade e janela.
- **Encerrar** não deve apagar histórico, relatórios ou evidências.
- **Reverter** depende do tipo de atualização e do suporte real do SO/pacote; não prometê-la sem testes e plano específico.

---

## 9. Auditoria e observabilidade

Para cada job, investigue se o código atual registra pelo menos os conceitos abaixo. A lista é **critério de revisão**, não afirmação de tabelas existentes:

| Campo conceitual | Finalidade |
| --- | --- |
| Identificador do job e campanha | Correlação |
| Alvo e escopo autorizado | Evitar execução em equipamento errado |
| Solicitante, aprovador, motivo e política | Responsabilização |
| Tipo e parâmetros permitidos (sem segredos) | Auditoria do pedido |
| Criação, entrega, início, fim e verificação | Linha do tempo |
| Tentativa, geração e versão do estado | Diagnóstico de reentrega/concorrência |
| Expiração, janela e fuso | Verificação temporal |
| Resultado de executor e evidência independente | Distinguir execução de efeito |
| Rejeição, cancelamento e falhas | Análise de negação/recuperação |
| Identificador de correlação | Rastrear a comunicação sem dados sensíveis |

Evite salvar tokens, chaves, comandos arbitrários, conteúdo de arquivos pessoais ou inventário sensível nos logs. Uma trilha de eventos deve preservar a distinção entre histórico observado e estado corrente calculado.

**Métricas sugeridas para desenho (não métricas confirmadas):** jobs por estado/tipo, latência entre criação-entrega-execução-verificação, backlog por anel, duplicatas deduplicadas, respostas fora de ordem, percentuais sem evidência e campanhas pausadas.

---

## 10. Testes obrigatórios a planejar

Escreva um plano de testes para o código realmente encontrado. Dê preferência a teste puro de transições e mocks/fakes de persistência e executor antes de qualquer teste integrado.

| Cenário | Resultado esperado |
| --- | --- |
| Tipo de job desconhecido | Rejeição; nada executado |
| Assinatura, destinatário ou validade inválidos | Rejeição auditável |
| Mesmo job entregue duas vezes | Nenhum efeito duplicado involuntário |
| Resultado de tentativa antiga | Não sobrescreve tentativa mais nova |
| Estado terminal recebe atualização | Não reabre job sem transição explicitamente prevista |
| Dois servidores tentam reservar mesmo job | Um único vencedor efetivo |
| Cancelamento antes da entrega | Nenhum novo despacho |
| Cancelamento durante execução | Não declarar cancelamento consumado sem evidência |
| Falha após commit e antes do ACK | Recuperação sem reinvenção do job |
| Fim do prazo no agente offline | Rejeitar execução vencida |
| `exit code = 0` sem novo inventário | Não marcar efeito como comprovado |
| Campanha com falha em anel piloto | Bloquear avanço automático conforme política |
| Duas instâncias liberam o próximo anel | Uma única transição persistida |
| Ativo aposentado, exceção ou não elegível | Impedir direcionamento conforme política |
| Telemetria com dados pessoais | Redação/mascaramento sem perder diagnóstico |

Critérios adicionais devem cobrir `go test ./...`, `go vet ./...`, testes de corrida quando aplicáveis e testes de integração com PostgreSQL **isolado**, usando dados sintéticos. Não rode endpoints de jobs reais apenas para “testar o caminho”.

---

## 11. Atividade prática — revisão técnica de um fluxo real

**Missão:** escolher **um** tipo de job já existente no commit analisado (preferencialmente `rescan`, se efetivamente implementado). Produzir uma proposta revisável sobre comportamento sob reentrega, timeout e resultado fora de ordem. **A atividade pode ser concluída por documentação e testes sem implantação nem execução remota.**

### Passo A — Evidência

- Anote o commit, requisito, rota/handler se existir, serviço/repositório real e executor do agente.
- Desenhe uma sequência **real**, marcada com referências a arquivos/funções.
- Separe fatos observados de hipóteses e lacunas.

### Passo B — Contrato

Descreva os dados necessários para validar alvo, tipo, prazo, tentativas e confirmação do efeito. Se o contrato não contempla alguma informação, trate como **proposta de mudança** com impacto em migração e compatibilidade.

### Passo C — Concorrência e falhas

Explique o que acontece em três casos: (1) servidor reinicia após persistir entrega; (2) agente reenvia resultado; (3) duas instâncias tentam despachar o mesmo job.

### Passo D — Testes

Relacione no mínimo 6 casos de teste para o comportamento encontrado: dois positivos, dois de negação e dois de recuperação/concorrência. Aponte testes existentes e lacunas, sem afirmar cobertura não medida.

### Passo E — Proposta para revisão

Prepare um documento de até duas páginas ou PR documental com:

```markdown
## Revisão de jobs — <tipo>
- Commit analisado:
- Requisito de referência:
- Fluxo real e arquivos/funções:
- Estados reais identificados:
- Critérios de autorização e validade:
- Deduplicação e concorrência atuais:
- Como o efeito é confirmado:
- Falhas observadas / riscos (com evidência):
- Alteração proposta e compatibilidade:
- Testes executados e não executados:
- Plano de reversão / mitigação:
- Revisores necessários:
```

**Não faça migration, alteração em RBAC, assinatura, execução remota ou liberação de campanha automaticamente:** proponha em Issue/PR, solicite revisão e só implemente após aprovação do escopo.

---

## 12. Critérios de aprovação do mantenedor

O módulo estará **concluído pedagogicamente** quando o colaborador:

- [ ] Diferenciar entrega, execução e comprovação de efeito com exemplo.
- [ ] Apresentar mapa do fluxo **do commit real** e evidência de cada ponto.
- [ ] Descrever transições permitidas/proibidas e eventos atrasados.
- [ ] Demonstrar como prevenir entrega/processamento duplicados.
- [ ] Identificar limites de cancelamento, expiração e reexecução.
- [ ] Propor critérios seguros de pausa e avanço da campanha.
- [ ] Fornecer testes de falha, negação e concorrência, ou lacunas justificadas.
- [ ] Documentar risco, compatibilidade, auditoria e reversão.
- [ ] Submeter material revisável, sem segredos nem uso de produção.

A avaliação da trilha **não** confere privilégios para operar máquinas, bancos ou campanhas. Uma implementação só poderá ser considerada pronta após testes e aprovação do mantenedor.

---

## 13. Referências

### Do patchd (validar na revisão usada)

- [Requisitos: RF-08 e RF-25](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md)
- [Modelo de ameaças](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md)
- [Operação](https://github.com/tasantiago/patchd/blob/main/docs/operacao.md)
- [Rotas documentadas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md)
- [Wiki: Jobs e campanhas](https://github.com/tasantiago/patchd/wiki/Jobs-e-campanhas)
- [Trilha pleno — Módulo 4](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia)

### Fontes técnicas oficiais

- [PostgreSQL — Explicit Locking](https://www.postgresql.org/docs/current/explicit-locking.html)
- [PostgreSQL — SELECT, cláusula `SKIP LOCKED`](https://www.postgresql.org/docs/current/sql-select.html)
- [Go — `context`](https://pkg.go.dev/context)
- [Go — `database/sql`](https://pkg.go.dev/database/sql)
- [Go — `testing`](https://pkg.go.dev/testing)
- [RFC 9110 — HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)

---

**Próximo:** [Trilha pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno) → **Módulo 6: Integração multiplataforma e fontes de verdade** (planejado; publicar link somente depois de criar a página).
