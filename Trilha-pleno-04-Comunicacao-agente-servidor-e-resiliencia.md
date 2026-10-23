# Trilha pleno — Módulo 4: Comunicação agente-servidor e resiliência

> **Nível:** pleno · **Pré-requisitos:** módulos 1, 2 e 3 da trilha pleno (ou conhecimentos equivalentes).  
> **Objetivo:** analisar e projetar comunicação confiável entre `patchd-agent` e `patchd-server`, incluindo falhas de rede, recuperação, sincronização, segurança e compatibilidade de versões.  
> **Formato:** documentação e atividades diretamente na Wiki, **sem laboratório separado**.  
> **Escopo:** testes somente em ambiente isolado, com dados sintéticos e sem agentes ligados a equipamentos operacionais.

**Limitação de verificação (23/10/2026):** não foi possível consultar o commit atual do repositório remoto. Os fluxos, URLs, payloads, nomes de funções e estruturas apresentados nesta aula são **exemplos de projeto**, não afirmações de que estejam implementados. Antes de alterar o `patchd`, aponte o commit, o código e o documento de requisito correspondente. O arquivo `docs/rotas.md`, se presente na revisão, deve ser confrontado com o registro real das rotas.

## 1. Competências esperadas

Ao terminar este módulo, você deverá conseguir:

1. Identificar o caminho completo de uma mensagem entre agente e servidor.
2. Diferenciar erro de conexão, timeout, erro HTTP e sucesso do efeito de negócio.
3. Definir limites de tempo, cancelamento e retentativas com controle de carga.
4. Explicar por que uma resposta perdida pode gerar duplicidade mesmo quando o servidor funcionou.
5. Projetar idempotência, confirmação de recebimento e sincronização offline.
6. Prevenir que mensagens antigas substituam informações mais recentes.
7. Avaliar compatibilidade entre versões do protocolo e controles de autenticação/TLS.
8. Documentar testes de falha e indicadores para diagnóstico de produção.

**Regra central:** transmissão, persistência, autorização, execução e comprovação do resultado são eventos diferentes. Uma resposta HTTP bem-sucedida não prova, por si só, que uma atualização foi instalada ou que um job foi concluído.

## 2. Primeiro: encontre o protocolo que realmente existe

Abra o projeto localmente e registre a revisão analisada:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/*' 'internal/*' 'pkg/*' 'docs/*'
```

Procure pelos pontos que iniciam e recebem chamadas HTTP. Os padrões abaixo são pistas, não contratos confirmados:

```bash
git grep -n -E 'http\.Client|NewRequestWithContext|\.Do\(|http\.HandleFunc|ServeMux|ListenAndServe' -- '*.go'
git grep -n -i -E 'check.?in|heartbeat|inventario|inventory|retry|backoff|timeout|agent' -- '*.go' 'docs/*.md'
git grep -n -i -E 'token|certificate|tls|auth|version' -- '*.go' 'docs/*.md'
```

> No Windows PowerShell, os três primeiros comandos também funcionam quando o Git está no `PATH`. `git grep` retorna código 1 se não houver correspondências; isso não comprova ausência da funcionalidade. Confira outras convenções de nomes.

Monte a ficha de evidências antes de concluir que há determinado endpoint ou mecanismo:

| Elemento | Evidência a procurar | Resultado da investigação |
| --- | --- | --- |
| Inicialização do agente | Arquivo, função e ciclo de execução | Registrar caminho e commit |
| Cliente HTTP | Criação do `http.Client`, timeouts, TLS e cabeçalhos | Confirmar ou marcar “não localizado” |
| Registro das rotas | Método HTTP, caminho e handler do servidor | Confirmar com código e `docs/rotas.md`, se existir |
| Identificação do agente | Credencial, certificado, token ou outro mecanismo | Descrever limites de confiança, sem copiar segredos |
| Formato da mensagem | Tipo Go, campos JSON e validação | Referenciar structs ou schemas reais |
| Confirmação do recebimento | Status HTTP e resposta semântica | Confirmar o que a resposta garante |
| Persistência | Transação, chaves e ponto de commit | Vincular ao Módulo 3 |
| Jobs | Local de autorização, despacho, execução e resultado | Verificar rastreabilidade e reentrega |
| Testes | Casos de timeout, retransmissão e protocolo | Indicar lacunas com evidência |

Não invente caminhos de arquivo, números de porta ou versões mínimas do agente para preencher lacunas.

## 3. Estudo de caso: o servidor grava, mas a resposta não chega

Considere uma mensagem **fictícia** de check-in. A sequência ilustra a ambiguidade típica de sistemas distribuídos:

```mermaid
sequenceDiagram
    participant A as Agente
    participant R as Rede
    participant S as Servidor
    participant B as Banco
    A->>R: Envio da mensagem M1
    R->>S: Entrega M1
    S->>B: Persistir M1
    B-->>S: Commit confirmado
    S--xA: Resposta perdida
    Note over A,S: Agente não sabe se o commit ocorreu
    A->>S: Reenvio M1 (mesma identidade lógica)
    S->>B: Detectar M1 já recebida
    B-->>S: Retornar resultado registrado
    S-->>A: Confirmação consistente
```

Se o agente gerar uma nova identidade de mensagem no reenvio, o servidor pode tratar a repetição como um novo evento. Por isso, **identidade estável da operação e deduplicação no servidor** são relevantes para operações que admitem repetição.

**Perguntas que um pleno deve fazer:**

- Quem gera a identidade estável da mensagem e onde ela é preservada?
- A identidade é específica do agente, do tipo de operação e do conteúdo?
- Como o servidor lida com a mesma chave acompanhada de conteúdo diferente?
- Em que ponto o servidor pode confirmar processamento com segurança?
- Como o agente deve agir quando a resposta não é conclusiva?

Este caso **não afirma** que o protocolo atual do `patchd` já possua `message_id` ou uma tabela de deduplicação.

## 4. Timeout, cancelamento e consumo de recursos

Em Go, use `context.Context` para propagar cancelamentos. `http.Client.Timeout` impõe um limite máximo para o cliente, incluindo a leitura do corpo de resposta. Os valores abaixo são **apenas didáticos** e precisam ser definidos por medição do sistema.

```go
package exemplo

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"
)

// EnviarUmaVez envia um JSON já preparado. Não contém retentativa automática.
// URL e credenciais devem vir da configuração validada do projeto.
func EnviarUmaVez(ctx context.Context, client *http.Client, url string, payload []byte) error {
	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("montar requisicao: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("requisicao falhou: %w", err)
	}
	defer resp.Body.Close()

	// Interpretar o status HTTP não substitui validar o contrato da API.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("servidor respondeu HTTP %d", resp.StatusCode)
	}
	return nil
}
```

**Atenção:** o exemplo acima não envia autenticação, não verifica o significado da resposta e não deve ser integrado ao agente sem os controles já existentes no projeto. Em código real, configure um `http.Client` reutilizável e seguro, não desative a verificação de certificados e avalie o tratamento do corpo de resposta. O exemplo não define política de repetição para `POST`.

Para investigar cancelamento e timeout em código existente:

```bash
git grep -n -E 'context\.WithTimeout|context\.WithDeadline|Client\{.*Timeout|Timeout:' -- '*.go'
```

Registre os limites medidos, a origem da configuração e os resultados de testes com latência simulada.

## 5. Retentativas: quando fazer e quando não fazer

Uma retentativa pode **ampliar** uma indisponibilidade se milhares de agentes repetirem solicitações ao mesmo tempo. Por isso, a política deve ter orçamento limitado, espera progressiva e **jitter** (variação para distribuir carga).

| Situação | Decisão de projeto sugerida | Motivo |
| --- | --- | --- |
| Falha transitória de conexão / timeout | Repetir **somente** se a operação for seguramente idempotente | O servidor pode ter aplicado o efeito antes de a conexão cair |
| `429 Too Many Requests` | Aplicar espera e respeitar política do servidor | Controle de carga; considerar `Retry-After` quando fornecido |
| `503 Service Unavailable` | Retentativa limitada; interpretar `Retry-After` quando disponível | Falha geralmente temporária, mas pode haver sobrecarga |
| `502`/`504` | Avaliar retentativa limitada para operação idempotente | Não há garantia de que a ação interna não ocorreu |
| `400`/`422` | **Não** repetir sem corrigir dados | Repetir dados inválidos normalmente não resolve |
| `401`/`403` | **Não** entrar em loop de repetição | Credencial ou permissão requer diagnóstico/renovação autorizada |
| `409 Conflict` | Consultar contrato, reconciliar conflito | Não transformar conflito de estado em repetição infinita |
| Certificado inválido / nome do servidor incompatível | **Não** ignorar TLS para forçar sucesso | Potencial comprometimento de segurança |

A especificação HTTP desencoraja retentativas automáticas de operações não idempotentes quando o cliente não tem garantia de segurança. O próprio método `POST` não torna a operação idempotente; isso precisa ser definido e garantido pelo contrato e pela persistência. Consulte [RFC 9110](https://datatracker.ietf.org/doc/html/rfc9110/#section-9.2.2).

### Exemplo de política, não configuração oficial

Uma proposta para discussão pode ser:

- Máximo de **3 tentativas no total**, incluindo a tentativa inicial.
- Atrasos de referência de **1 s** e **2 s** nas retentativas, com jitter e limite global de tempo.
- Respeitar o prazo da operação e o `Retry-After` aplicável.
- Não repetir operações de efeito privilegiado sem contrato idempotente e reconciliação de estado.

**Cálculo:** 3 tentativas totais = 1 envio inicial + 2 novos envios. Os 1 s e 2 s são exemplos, não valores medidos nem definidos para o `patchd`. Um servidor sobrecarregado pode justificar pausas maiores e menos tentativas.

O código de produção deve centralizar a política para não multiplicar retentativas em diversas camadas.

## 6. Idempotência, deduplicação e confirmação

**Idempotência:** reexecutar a mesma operação lógica não deve criar novo efeito indevido. **Deduplicação:** identificar que uma mensagem já foi processada. São propriedades relacionadas, mas não são sinônimos.

Exemplo conceitual de contrato **a ser projetado**, não rota confirmada:

```json
{
  "message_id": "uuid-gerado-e-persistido-no-agente",
  "agent_id": "identidade-do-agente-validada",
  "kind": "inventory_snapshot",
  "sequence": 42,
  "collected_at": "2026-10-23T12:00:00Z",
  "payload": {"os": "exemplo"}
}
```

O servidor precisaria decidir, entre outras coisas:

1. Como autenticar o agente sem confiar apenas em `agent_id` recebido no JSON.
2. Como restringir a chave idempotente ao escopo correto (identidade autenticada + operação).
3. Se a mesma chave e o mesmo corpo retornam o resultado já gravado.
4. Se a mesma chave com conteúdo **diferente** deve gerar erro de conflito e auditoria.
5. Por quanto tempo manter o registro de deduplicação, considerando a janela máxima real de reenvio.
6. Qual evidência é necessária antes de confirmar a entrega.

**Jobs privilegiados:** aceitar uma mensagem repetida não significa autorizar uma segunda execução. A autorização deve ser verificada pelo servidor e pelo agente no fluxo já estabelecido; resultado de execução não pode ser inferido somente de uma resposta HTTP ou `exit code`.

### Semântica das confirmações

| Etapa | O que sabemos | O que ainda não sabemos |
| --- | --- | --- |
| Mensagem transmitida | O cliente tentou enviar | Se o servidor recebeu ou persistiu |
| Resposta HTTP recebida | Houve comunicação com um servidor | O que foi efetivamente gravado ou executado sem conhecer o contrato |
| Registro persistido | O servidor confirmou um estado durável, se o contrato assim definir | Se um job produziu o resultado esperado |
| Job executado | Um comando ou ação foi disparado | Se a atualização ou configuração produziu o efeito esperado |
| Efeito verificado | Há evidência independente do estado final | Se futuras verificações manterão o mesmo estado |

## 7. Sincronização offline e fila local

Quando o agente fica desconectado, a arquitetura deve definir **o que pode ser armazenado** e o que não pode. Não presuma que a versão atual do `patchd` já possua fila persistente.

Para projetar uma fila local, documente:

- **Tipos permitidos:** inventário e eventos informativos não têm o mesmo risco de comandos ou credenciais.
- **Durabilidade:** sobreviver a reinicializações, sem perda silenciosa de eventos importantes.
- **Limites:** máximo de registros, espaço em disco, idade dos dados e descarte explicitamente auditável.
- **Ordem:** snapshots de inventário podem exigir a aplicação apenas do mais recente; eventos imutáveis podem exigir preservação de todos os identificadores.
- **Confirmação:** retirar o item da fila somente após confirmação durável compatível com o contrato.
- **Confidencialidade:** evitar segredos no armazenamento; considerar proteção do disco/arquivos e permissões adequadas.
- **Recuperação:** estado consistente após queda de energia entre gravação, envio e confirmação.

### Snapshot não é histórico

Suponha duas coletas do mesmo equipamento:

| Coleta | Sequência lógica | Horário informado pelo agente | Chegada ao servidor |
| --- | ---: | --- | --- |
| A | 10 | 10:00 | 10:15 |
| B | 11 | 10:10 | 10:12 |

A coleta **B** chegou antes da **A**. Se o sistema simplesmente sobrescrever o estado consolidado na ordem de chegada, a coleta antiga A pode substituir a mais recente B. O desenho precisa identificar a semântica da sequência e a possibilidade de reinstalação/reset do agente, além de registrar separadamente horário de coleta e horário de recebimento. Não confie exclusivamente no relógio da estação, que pode estar incorreto.

**Nunca** transforme “ficou offline e voltou” em autorização implícita para executar comandos antigos. Jobs exigem política própria de validade, prazo, assinatura/autorização, cancelamento e reconciliação.

## 8. Versões do agente e contrato evolutivo

Em frotas, o agente e o servidor podem ser atualizados em momentos diferentes. Isso exige uma política explícita de compatibilidade:

- Quais versões de protocolo o servidor aceita?
- O agente informa versão da aplicação e de protocolo separadamente?
- O que acontece com campos JSON desconhecidos? E com campos obrigatórios novos?
- Novos recursos exigem negociação de capacidade (*feature flags/capabilities*)?
- Como rejeitar uma versão insegura com erro claro, sem instruir bypass de validação?
- Uma atualização do servidor continua aceitando, durante a janela definida, agentes mais antigos?
- O protocolo deve aceitar eventos coletados antes de uma atualização de schema?

Uma matriz **didática** para discussão:

| Agente | Servidor | Expectativa |
| --- | --- | --- |
| Protocolo N | Protocolo N | Comunicação no contrato atual |
| Protocolo N–1 | Protocolo N | Aceito **somente** se a política de compatibilidade permitir |
| Protocolo N+1 | Protocolo N | Recusar ou limitar recursos com erro explícito |
| Agente revogado | Qualquer versão | Negar comunicação, respeitando a estratégia real de credenciais |

`N` não representa uma versão real do projeto. **Não inclua números de versão aceitos no código sem teste e aprovação.**

## 9. Autenticação, TLS e proteção contra replay

Comunicação confiável não é apenas disponibilidade. O desenho também precisa impedir que mensagens e comandos sejam alterados, falsificados ou reutilizados indevidamente:

1. Identifique onde é validada a identidade autenticada do agente; um identificador no payload não basta.
2. Exija conexão TLS com validação do nome do servidor e cadeia confiável; não use `InsecureSkipVerify` como correção operacional.
3. Separe credenciais do agente e credenciais administrativas do servidor, seguindo o modelo real do projeto.
4. Defina estratégia para renovação, expiração e revogação de credenciais sem ciclos infinitos de reconexão.
5. Analise replay de mensagens e jobs, validade temporal e chaves/identificadores por operação.
6. Exclua tokens, chaves, dados pessoais e inventário sensível dos logs de teste e dos PRs.
7. Trate redirecionamentos para hosts inesperados e proxies como parte da análise de risco.

> Atenção à distinção: **idempotência ajuda a impedir efeito duplicado**, mas **não substitui** autenticação, autorização, proteção criptográfica, expiração de jobs e prevenção contra replay malicioso.

Referência: [OWASP — Transport Layer Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html).

## 10. Observabilidade sem expor dados

Para diagnosticar uma falha intermitente, o mantenedor precisa saber o que ocorreu sem depender de reproduzir o problema com dados reais.

| Sinal | Finalidade | Precaução |
| --- | --- | --- |
| ID de correlação | Seguir uma mensagem do agente ao servidor | Não usar token como ID |
| Tentativa, atraso e motivo | Diagnosticar retentativas | Evitar loop de logs por segundo |
| Tempo de conexão e resposta | Identificar gargalos | Coletar métricas agregadas quando possível |
| Tamanho e idade da fila | Detectar acúmulo offline | Não expor conteúdo sensível |
| Última coleta x último recebimento | Diferenciar dado antigo de agente desconectado | Registrar origem dos horários |
| Versões de protocolo | Detectar incompatibilidade | Não presumir que toda versão anunciada é confiável |
| Mensagens deduplicadas | Detectar resposta perdida e reenvio | Validar identidade antes de aceitar chave |
| Erros de TLS/autorização | Diferenciar indisponibilidade de bloqueio de segurança | Não registrar credenciais |

**Critério operacional:** é possível responder “por que esta máquina aparece desatualizada?” com evidências de coleta, recebimento e aplicação de estado, sem executar ações privilegiadas na estação?

## 11. Matriz de cenários a testar no próprio projeto

Antes de integrar qualquer alteração, o desenvolvedor deve propor cenários e localizar os testes existentes. Quando autorizado, implementar testes unitários, de contrato e de integração no fluxo de testes **do próprio repositório**, e não em pasta de laboratório.

| Nº | Cenário | Resultado que deve ser definido e verificado |
| ---: | --- | --- |
| 1 | DNS indisponível | Erro classificado, sem loop agressivo |
| 2 | Timeout antes da conexão | Tentativas limitadas e canceláveis |
| 3 | Resposta perdida depois do commit | Reenvio idempotente, sem evento duplicado |
| 4 | `503` com `Retry-After` | Política respeita espera e limite global |
| 5 | `429` sob alta concorrência | Sem tempestade sincronizada de retentativas |
| 6 | `401` ou `403` | Não repetir indefinidamente, preservar evidências |
| 7 | Certificado TLS inválido | Falha segura, sem desabilitar validação |
| 8 | Mensagem repetida com mesmo ID/corpo | Resultado consistente e nenhuma duplicidade indevida |
| 9 | Mesmo ID com conteúdo diferente | Conflito rejeitado e auditável |
| 10 | Coleta antiga chega depois da recente | Estado consolidado não retrocede indevidamente |
| 11 | Agente reinicia com fila pendente | Recupera itens válidos sem corrupção |
| 12 | Fila cresce além do limite | Comportamento de retenção e alerta definido |
| 13 | Cliente mais antigo que servidor | Comportamento determinado pela matriz de compatibilidade |
| 14 | Job expirado chega após reconexão | Não é executado apenas por estar enfileirado |
| 15 | Cliente cancela requisição | Recursos liberados e estado do servidor conhecido/reconciliável |
| 16 | Duas instâncias tentam enviar o mesmo evento | Deduplicação e concorrência testadas |

**Não afirme que esses 16 cenários já passaram:** são um plano de verificação. Registre separadamente `executado`, `falhou`, `não executado` e `não aplicável`, sempre com evidência do commit.

### Exemplo de teste de classificação de retentativa

A função abaixo é **apenas uma regra simples de demonstração**. Na produção, a decisão depende de orçamento de tempo, tipo de operação, `Retry-After`, semântica do contrato, validação de resposta e segurança de repetição.

```go
// PodeTentarNovamente não consulta o contrato; quem chama precisa garantir
// que a operação é comprovadamente idempotente.
func PodeTentarNovamente(idempotente bool, status int, erroRede bool) bool {
	if !idempotente {
		return false
	}
	if erroRede {
		return true
	}
	switch status {
	case 429, 502, 503, 504:
		return true
	default:
		return false
	}
}
```

No próprio repositório, um teste em tabela deverá validar, no mínimo, `503` idempotente, `401` idempotente, timeout idempotente e timeout **não idempotente**. Isso não autoriza uma retentativa automática infinita para nenhum caso.

## 12. Atividade orientada — análise de um fluxo real

Sem criar um projeto paralelo:

1. Escolha **um único fluxo que exista** na revisão, preferencialmente um envio de inventário, check-in ou relatório de estado.
2. Registre hash do commit, arquivo/função do cliente e handler correspondente.
3. Desenhe a sequência de request, validação, persistência e resposta, indicando etapas **confirmadas** e **inferidas**.
4. Identifique timeout, autenticação, deduplicação, logs, versão e tratamento de erro já existentes.
5. Descreva a falha mais arriscada para o fluxo e uma mudança mínima proposta.
6. Proponha testes negativos e limites de compatibilidade.
7. Submeta um desenho técnico para revisão **antes de alterar rotinas de execução privilegiada**.
8. Somente após aprovação, implemente no projeto e documente as evidências; não conecte o teste a estações ou bancos operacionais.

### Modelo de entrega para Issue ou PR

```markdown
### Comunicação agente-servidor — ficha de análise
- Commit-base:
- Fluxo escolhido (requisito e objetivo):
- Cliente (arquivo/função):
- Endpoint e handler confirmados (método, rota, arquivo):
- Autenticação e controles de confiança confirmados:
- Formato/versão atual do contrato:
- Garantia real da resposta HTTP:
- Timeout e política de retentativa existentes:
- Comportamento quando a resposta é perdida:
- Idempotência e deduplicação existentes ou ausentes:
- Fila local/estado offline (evidência ou ausência):
- Compatibilidade com versões antigas:
- Risco principal e alternativa proposta:
- Testes planejados, executados e não executados:
- Telemetria/logs sem dados sensíveis:
- Impacto, plano de reversão e aprovação necessária:
```

## 13. Critérios de conclusão do módulo

O mantenedor poderá aprovar quando todas as questões abaixo tiverem resposta documentada:

- [ ] O fluxo foi encontrado no **código da revisão analisada** e o commit foi registrado.
- [ ] O desenvolvedor separou envio, recebimento, persistência, execução e evidência do resultado.
- [ ] Consegue explicar por que timeout não significa necessariamente falha do efeito.
- [ ] Propostas de retentativa têm limite, contexto cancelável e proteção contra picos.
- [ ] Existe desenho para impedir duplicidade e regressão de estado em reenvios.
- [ ] A estratégia offline não executa automaticamente jobs antigos ou revogados.
- [ ] Compatibilidade e falhas de TLS/autorização são tratadas com segurança.
- [ ] Testes negativos, métricas e rollback são verificáveis.
- [ ] Nenhuma credencial, endpoint interno ou dado real foi publicado.

**Aprovação significa competência para propor e revisar uma mudança de comunicação; não concede permissão para alterar ambientes de produção.**

## 14. Referências e próximos passos

**Fontes técnicas:**

- [Go — pacote `context`](https://pkg.go.dev/context)
- [Go — `net/http` (Client e Request)](https://pkg.go.dev/net/http)
- [Go — cancelamento de operações](https://go.dev/doc/database/cancel-operations)
- [RFC 9110 — semântica e idempotência HTTP](https://datatracker.ietf.org/doc/html/rfc9110/#section-9.2.2)
- [RFC 9110 — `Retry-After`](https://datatracker.ietf.org/doc/html/rfc9110/#section-10.2.3)
- [AWS Builders' Library — timeouts, retries e backoff com jitter](https://aws.amazon.com/pt/builders-library/timeouts-retries-and-backoff-with-jitter/)
- [OWASP — Transport Layer Security](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)

**Dentro do patchd:** [Arquitetura](https://github.com/tasantiago/patchd/wiki/Arquitetura) · [Fluxos principais](https://github.com/tasantiago/patchd/wiki/Fluxos-principais) · [Segurança no desenvolvimento](https://github.com/tasantiago/patchd/wiki/Seguranca-no-desenvolvimento) · [Módulo 3: persistência](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations) · [Índice da Trilha Pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno).

**Próximo módulo:** **Módulo 5 — Jobs, campanhas e máquinas de estados**, com atenção à autorização, expiração, idempotência, estados persistentes, concorrência e comprovação do efeito executado.
