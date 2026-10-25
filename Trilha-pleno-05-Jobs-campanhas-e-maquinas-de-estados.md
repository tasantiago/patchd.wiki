# Trilha Pleno — Módulo 5: Jobs, campanhas e máquinas de estados

> **Trilha:** Desenvolvedor pleno · **Edição:** aprofundada (outubro de 2026) · **Formato:** 100% Wiki, sem repositórios ou ZIPs de laboratório.  
> **Pré-requisitos:** Go, testes automatizados, Git e fundamentos da trilha júnior.  
> **Regra de evidência:** as decisões e os exemplos abaixo ensinam engenharia de software; não significam que uma função, tabela, endpoint ou estado já exista na revisão atual do `patchd`.

**Antes de alterar o sistema:** trabalhe em clone/branch local sem conexões de produção. Leia o commit escolhido, os documentos de requisitos, de segurança e os testes existentes. Quando não encontrar a implementação, escreva **“não confirmado no código analisado”**, em vez de preencher a lacuna por suposição. Nunca inclua credenciais, inventários reais ou identificadores institucionais em issues e PRs.

**Ao final deste módulo, a pessoa desenvolvedora deverá conseguir:**

- Modelar transições e estados desconhecidos.
- Controlar autorização e reentrega.
- Projetar campanhas por anéis.
- Exigir evidências para conclusão.

**Entrega verificável:** Máquina de estados e revisão de job. Explica deduplicação, autorização, verificação e rollout.

## Como começar pelo código real

Primeiro, identifique a revisão. Assim dois desenvolvedores conseguem discutir o **mesmo comportamento**, e não arquivos de commits diferentes:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' '*_test.go' | head -100
```

Para descobrir implementações e testes, prefira `git grep` a nomes presumidos de pacotes. Anote **caminho, função, chamada e teste** para cada afirmação. `grep` sem resultado significa apenas que aquele padrão não apareceu; talvez o projeto use outro nome ou outra organização.

Documentos de partida (verifique sua existência e atualização no clone): [README](https://github.com/tasantiago/patchd/blob/main/README.md), [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), [segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md), [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).

## 1. Qual é o problema que uma máquina de estados resolve?

Um job não é apenas uma função que será executada mais tarde. Ele possui **identidade**, **alvo autorizado**, **prazo**, **ação permitida**, **resultado**, **auditoria** e talvez **prova posterior de efeito**. Isso precisa resistir a reinício do agente, queda de rede e concorrência entre componentes.

Quando o estado é somente um texto livre, operações indevidas ficam possíveis: uma tarefa já concluída pode voltar a “pendente”; um cancelamento chega depois da execução; dois servidores podem entregar o mesmo comando; um script retorna zero sem atualizar o software. Uma máquina de estados explicita **quais transições são válidas** e o que cada uma significa.

## 2. Diferencie comando, execução e comprovação

Considere uma campanha que solicita atualização do pacote X:

1. **Decisão:** o servidor determina elegibilidade e autorização.
2. **Despacho:** entrega uma intenção específica a um alvo, com identidade e validade.
3. **Aceitação:** o agente verifica origem, alvo, capacidade e prazo.
4. **Execução:** mecanismo nativo realiza a ação permitida.
5. **Resultado de execução:** instalação foi tentada e houve uma resposta do mecanismo.
6. **Verificação posterior:** nova coleta mostra a versão/atualização efetivamente aplicada e se é necessária reinicialização.
7. **Conclusão:** o servidor registra um desfecho baseado na evidência exigida para aquele tipo de job.

**`exit code == 0` não é prova universal de atualização concluída.** Pode significar apenas que o instalador terminou sem erro imediato, que é necessário reboot ou que a versão observada mudou somente parcialmente.

## 3. Diagrama didático de estados

```mermaid
stateDiagram-v2
  [*] --> Pendente
  Pendente --> Autorizado: política aprova
  Autorizado --> Entregue: agente confirma recebimento
  Entregue --> Executando: agente inicia
  Executando --> AguardandoVerificacao: execução termina
  AguardandoVerificacao --> Concluido: evidência satisfatória
  AguardandoVerificacao --> Falhou: evidência negativa
  Pendente --> Cancelado: cancelamento aceito
  Autorizado --> Expirado: validade encerrada
  Entregue --> Desconhecido: perda de confirmação
  Desconhecido --> AguardandoVerificacao: reconciliação
```

**Os nomes dos estados são PROPOSTA DIDÁTICA**, não enumeração confirmada do `patchd`. O projeto pode usar outros estados, dividir `Falhou` por categoria ou incorporar reboots. O importante é comparar o diagrama com a implementação atual e registrar diferenças.

## 4. Como ler o gerenciador de jobs do patchd

```bash
git grep -n -Ei 'job|task|campaign|rollout|ring' -- '*.go' docs | head -160
git grep -n -Ei 'sign|signature|nonce|expires|target|scope' -- '*.go' docs | head -120
git grep -n -E 'FOR UPDATE|SKIP LOCKED|UPDATE.*RETURNING|ON CONFLICT' -- '*.go' '*.sql' || true
```

**Passo 1:** localize de onde vem uma solicitação de job. **Passo 2:** encontre quem verifica autorização administrativa e escopo da estação. **Passo 3:** rastreie serialização, integridade, prazo e entrega. **Passo 4:** identifique a validação do agente antes da execução. **Passo 5:** procure onde são persistidos resultado, evidência, cancelamento e histórico. **Passo 6:** encontre transições testadas. Não aceite “tem uma coluna status” como documentação suficiente.

## 5. Invariantes de segurança para jobs

| Invariante de projeto | Violação que deve ser bloqueada | Teste necessário |
| --- | --- | --- |
| Alvo é fixado e autenticado | Reaproveitar job de outra estação | Rejeição de alvo divergente |
| Ação pertence a conjunto permitido | Envio de shell arbitrário | Rejeição de tipo desconhecido |
| Autorização tem contexto e validade | Usar autorização expirada | Verificação temporal e de escopo |
| Operação lógica tem ID estável | Duplicar ação após reenvio | Reentrega com o mesmo ID |
| Estado avança somente por transições válidas | Reabrir job concluído indevidamente | Transições permitidas e negadas |
| Evidência é associada ao job correto | Resultado de outra estação encerrar a tarefa | Conferência de origem e vínculo |

Se o `patchd` assina determinados jobs, **confirme o que a assinatura protege**: somente o conteúdo, ou também alvo, expiração, parâmetros e versão? A presença de criptografia não prova que a aplicação autorizou corretamente a operação.

## 6. Exemplo em Go: transições explícitas

```go
type State string
const (
    Pending State = "pending"
    Delivered State = "delivered"
    Running State = "running"
    AwaitingVerification State = "awaiting_verification"
    Completed State = "completed"
)

func CanTransition(from, to State) bool {
    switch from {
    case Pending:
        return to == Delivered
    case Delivered:
        return to == Running
    case Running:
        return to == AwaitingVerification
    case AwaitingVerification:
        return to == Completed
    default:
        return false
    }
}
```

Esse código é **um recorte para leitura**, não máquina completa: omite erro, falha, cancelamento, expiração e reconciliação. A implementação real precisa persistir a transição atomicamente e verificar autorização e revisão de estado no banco.

Uma boa revisão pergunta: a função que valida transição é usada em todos os caminhos, inclusive rotas administrativas, reentrega e reprocessamento de fila? Há uma única definição de transições, ou vários `switch` divergentes?

## 7. Concorrência: dois despachantes, uma tarefa

Uma consulta simples `SELECT ... WHERE status='pending'` pode selecionar a mesma linha para duas instâncias de servidor. É preciso mecanismo atômico para **adquirir** a tarefa ou validar a transição de estado. Estratégias possíveis incluem `UPDATE ... WHERE status='pending' RETURNING`, locks ou *leases* com vencimento.

Exemplo SQL **ilustrativo**, não testado contra o esquema do patchd:

```sql
UPDATE jobs_example
SET status = 'leased', lease_owner = $2, lease_until = now() + interval '2 minutes'
WHERE id = $1 AND status = 'pending'
RETURNING id, status;
```

Somente uma transação deve conseguir a alteração quando concorre pela mesma linha na situação prevista. Porém `lease_until` tem semântica: se a lease expirar e a tarefa estiver em execução, uma nova entrega pode causar execução duplicada. Portanto, o agente precisa da identidade lógica e da reconciliação. **Lease não transforma efeito externo em exactly once.**

## 8. Idempotência em jobs é mais difícil que em inventário

Reenviar o mesmo resultado de uma atualização pode ser seguro se o servidor deduplica. Reexecutar a atualização não necessariamente é. Repetir o reboot pode ser disruptivo. **Não confunda idempotência da API de estado com idempotência do efeito no sistema operacional**.

Uma política robusta distingue:

- **Pedido duplicado:** mesmo job ID e conteúdo → reconhecer sem agendar duas ações.
- **Resultado duplicado:** mesmo ID e evidência → aceitar ou ignorar de modo previsível.
- **Mensagem contraditória:** mesmo ID com payload diferente → rejeitar/auditar.
- **Estado desconhecido:** houve timeout durante efeito local → consultar e verificar antes de repetir.
- **Novo job semelhante:** IDs diferentes com a mesma ação → política de colisão, manutenção e autorização.

Um agent reinstall não pode apagar silenciosamente toda a memória de operações recentes sem política documentada.

## 9. Cancelamento, expiração e recuperação

O cancelamento deve ser definido por estágio. Um job pendente geralmente pode ser cancelado antes da entrega. Depois que um instalador iniciou, “cancelar” talvez signifique apenas **não iniciar próximas etapas**; abortá-lo à força pode corromper o sistema. Uma tarefa expirada não deve ganhar nova validade por reentrega sem nova autorização.

| Situação | Pergunta obrigatória |
| --- | --- |
| Cancelamento antes do despacho | A transição bloqueia toda nova entrega? |
| Cancelamento durante download | É seguro interromper? Há resíduos? |
| Cancelamento durante instalação | O mecanismo nativo suporta aborto consistente? |
| Reinício pendente | Como o job sinaliza pendência sem marcar sucesso final? |
| Agente reiniciado | Qual estado durável permite reconciliação? |
| Relógio local errado | Como validade e ordem são verificadas? |

## 10. Campanhas e anéis de implantação

Uma campanha não é um `for` para disparar tarefas em toda a frota. É um controlador de risco. Anéis permitem executar em um conjunto inicial, coletar evidências e decidir a próxima fase.

```mermaid
flowchart LR
  P[Planejar] --> A[Anel piloto]
  A --> G{Critérios de saúde?}
  G -->|Sim e janela válida| B[Anel intermediário]
  G -->|Não| H[Pausar e investigar]
  B --> I{Critérios de saúde?}
  I -->|Sim| C[Anel ampliado]
  I -->|Não| H
```

O que medir antes de ampliar: sucesso **confirmado**, falhas por categoria, reinício pendente, indisponibilidade de agente, atraso de inventário, tempo desde o rollout, número absoluto de dispositivos afetados e presença de problemas críticos. Um percentual alto pode mascarar muitas falhas quando a frota é grande.

### Fórmula comentada

Se há 200 estações elegíveis e apenas 160 possuem prova válida de atualização, a taxa de confirmação é `160 / 200 × 100 = 80%`. As outras 40 **não são necessariamente falhas**: podem estar offline, pendentes de reinício ou sem coleta. O painel precisa discriminar os motivos.

## 11. Auditoria como trilha de causa e efeito

Um registro de auditoria útil responde: **quem** autorizou, **com qual permissão**, **qual alvo e escopo**, **qual ação e versão do payload**, **quando** foi autorizada, **que agente executou**, **que evidência foi recebida**, **qual mudança de estado ocorreu** e **que componente tomou a decisão**. Prefira IDs, horários e campos mínimos; não registre segredos, comandos sensíveis ou payloads brutos sem necessidade.

Garanta que eventos de auditoria não possam ser alterados de maneira invisível por uma simples edição de status. Se houver retenção ou requisitos regulatórios, documente-os com o mantenedor antes de escolher tecnologias.

## 12. Matriz de falhas e testes de regressão

| Cenário | Comportamento a demonstrar |
| --- | --- |
| Mesmo job recebido duas vezes | Uma única operação lógica local |
| Job destinado a outra estação | Rejeição e auditoria |
| Job expirado | Rejeição, sem execução |
| Assinatura/parâmetro alterado | Rejeição sem fallback inseguro |
| Queda após execução antes do ACK | Reconciliação sem executar novamente por impulso |
| Dois despachantes | Uma aquisição legítima da tarefa |
| Falha na verificação pós-instalação | Não marcar conclusão confirmada |
| Campanha pausada | Não liberar novas tarefas indevidamente |
| Agente com capacidade antiga | Rejeição controlada da ação incompatível |
| Reboot necessário | Estado explícito sem falso sucesso |

## 13. Atividade orientada

Escolha um tipo de job existente de baixo risco e trace sua autorização, entrega, execução, resultado, verificação e cancelamento. Preencha um diagrama **a partir do código** e localize as condições de corrida. Proponha um teste de reentrega que prove ausência de execução repetida, utilizando mocks de executor e banco isolado; não envie ações a estações reais.

**Critério pleno:** consegue descrever estado desconhecido, deduplicação, segurança do comando e decisão de avanço de campanha sem basear a conclusão exclusivamente no retorno do processo.

## Leituras técnicas

- [PostgreSQL — locking](https://www.postgresql.org/docs/current/explicit-locking.html)
- [PostgreSQL — UPDATE](https://www.postgresql.org/docs/current/sql-update.html)
- [Go — errors](https://go.dev/blog/go1.13-errors)
- [Go — context](https://pkg.go.dev/context)



## Oficina de segurança — assinar um job não basta

### Passo 1: escreva tudo que a autorização pretende vincular

Um job demonstrativo possui: identificador, tipo de operação, parâmetros, identificador e identidade do alvo, criador autorizado, escopo, versão do comando, momento de autorização e expiração. Se um campo relevante não estiver coberto pelo mecanismo de integridade, um atacante pode tentar alterá-lo. Se a verificação existir só no servidor, um agente comprometido ou uma entrega maliciosa pode tentar ignorá-la. Confirme as garantias reais na implementação — assinatura, armazenamento e verificação — sem divulgar chaves privadas ou credenciais.

### Passo 2: separe integridade de autorização

Assinatura criptográfica prova integridade/autoria dentro das condições da chave usada. Isso não responde se um usuário **tinha direito** a reiniciar aquela estação ou se a autorização ainda é válida. Uma política de autorização incorreta pode produzir um job perfeitamente assinado e igualmente indevido. Por isso, teste separadamente autorização do operador, escopo do dispositivo, integridade do payload e permissão local de execução.

### Passo 3: bloqueie reexecução

O agente precisa reconhecer identidade de tarefa que já executou. Essa memória deve suportar quedas e manter-se coerente com resultado persistido. Um número sequencial simples pode falhar em reinstalação; um UUID único sem durabilidade local também pode falhar. Compare alternativas com o ciclo de vida e o modelo de ameaças reais.

## Oficina de transições em três cenários

**Cenário A — cancelamento chega antes do despacho.** A transição deve ser registrada de modo que nenhum despachante leia o item como pendente. Se o despachante já adquiriu uma lease, deve existir protocolo para rejeitar ou interromper execução ainda não iniciada.

**Cenário B — o agente inicia instalação e perde conectividade.** Estado do servidor não é prova de que execução parou. Não entregue um job novo com o mesmo efeito sem verificar a situação. Registre e monitore um estado de reconciliação/indeterminação.

**Cenário C — atualização exige reinício.** O resultado inicial pode ser sucesso do instalador e pendência de reboot, não “compliance atingido”. Só após sinal apropriado (e uma coleta válida, quando exigida) é possível afirmar conclusão para aquela política.

## Campanha piloto: exercício numérico comentado

Suponha uma campanha fictícia com 250 estações elegíveis. Resultados: 180 verificadas com sucesso, 30 aguardando reboot, 20 offline, 10 falhas verificadas e 10 sem evidência suficiente.

| Categoria | Quantidade | Parcela do total |
| --- | ---: | ---: |
| Sucesso verificado | 180 | 72% |
| Aguardando reboot | 30 | 12% |
| Offline | 20 | 8% |
| Falha confirmada | 10 | 4% |
| Evidência insuficiente | 10 | 4% |
| **Total** | **250** | **100%** |

Cálculo de sucesso confirmado: `180/250 × 100 = 72%`. É incorreto anunciar 96% de sucesso simplesmente ignorando não confirmados ou usando apenas máquinas que responderam. Um limiar de avanço da campanha, se existir, precisa considerar categorias, criticidade, período de observação e regras autorizadas. **Os valores são didáticos, não resultados do patchd.**

## Perguntas sobre rollout

- O que caracteriza um anel: localização, grupo AD, perfil, sistema operacional ou seleção manual? Confirme o que existe.
- Quais condições impedem avanço automático? Erro crítico, reboot pendente, cobertura insuficiente, tempo mínimo ou decisão do operador?
- Como desconsiderar máquinas fora de escopo sem alterar artificialmente o denominador?
- Um job cancelado pode ser reativado por retentativa anterior?
- Há trilha de auditoria de quem pausou ou reabriu a campanha?

## Revisão final de uma mudança em jobs

A Issue deve relacionar **requisito aprovado → estado → transição → identidade/autorização → persistência → evidência → testes**. Em revisão, peça uma reprodução de: reentrega do mesmo job, assinatura inválida, alvo divergente, validade expirada, corrida entre dois despachantes, cancelamento tardio e resultado duplicado. Se qualquer cenário executar um comando proibido, a alteração deve ser rejeitada até correção.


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


**Próximo:** [Módulo 6 — Integração multiplataforma e fontes de verdade](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-06-Integracao-multiplataforma-e-fontes-de-verdade).

## Exemplo prático adicional — duas entregas da mesma tarefa

**Cenário fictício:** `job-123` foi disponibilizado ao agente. A rede falha; o servidor o entrega novamente. A regra é comprovar se a execução já ocorreu antes de tentar qualquer repetição.

| Instante | Evento | Estado lógico a investigar |
| --- | --- | --- |
| T0 | Servidor autoriza job `job-123` para VM-A | Pendente |
| T1 | Agente recebe e registra identidade estável | Recebido |
| T2 | Agente inicia execução autorizada | Em execução |
| T3 | Resposta de execução se perde | Incerto para o servidor |
| T4 | Servidor tenta reentregar | Agente deve consultar deduplicação |
| T5 | Nova evidência chega | Concluído/falhou/verificação pendente |

### Como revisar uma máquina de estados

```text
Transição a analisar: ENTREGUE -> EXECUTANDO
Pré-condições: assinatura/identidade válidas, alvo correto, dentro do prazo,
              estado anterior válido e lock/lease definido
Persistência: o claim do job e seu estado precisam ser consistentes
Concorrência: dois agentes/processos não podem assumir o mesmo job
Auditoria: registrar identidade autorizadora, horários e resultado
Cancelamento: definir até onde o processo consegue parar com segurança
```

**Perguntas obrigatórias:** a decisão de execução acontece uma única vez? Como lidar com *lease* vencido enquanto o processo ainda roda? O cancelamento é pedido, confirmado ou efetivamente aplicado? Uma campanha avança para o próximo anel só com evidência válida?

**Exercício no repositório:** encontre o tipo de job, persistência do estado e funções de entrega; faça uma matriz com transições permitidas, proibidas e reversíveis. Não realize teste de job destrutivo em estações de produção.
