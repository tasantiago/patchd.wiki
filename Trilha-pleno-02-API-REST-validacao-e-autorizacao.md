# Trilha Pleno — Módulo 2: API REST, validação e autorização

> **Trilha:** Desenvolvedor pleno · **Edição:** aprofundada (outubro de 2026) · **Formato:** 100% Wiki, sem repositórios ou ZIPs de laboratório.  
> **Pré-requisitos:** Go, testes automatizados, Git e fundamentos da trilha júnior.  
> **Regra de evidência:** as decisões e os exemplos abaixo ensinam engenharia de software; não significam que uma função, tabela, endpoint ou estado já exista na revisão atual do `patchd`.

**Antes de alterar o sistema:** trabalhe em clone/branch local sem conexões de produção. Leia o commit escolhido, os documentos de requisitos, de segurança e os testes existentes. Quando não encontrar a implementação, escreva **“não confirmado no código analisado”**, em vez de preencher a lacuna por suposição. Nunca inclua credenciais, inventários reais ou identificadores institucionais em issues e PRs.

**Ao final deste módulo, a pessoa desenvolvedora deverá conseguir:**

- Diferenciar autenticação, autorização e validação.
- Analisar BOLA/BFLA e negações sem efeito.
- Ler handlers HTTP e definir contratos de erro.
- Propor testes HTTP com autorização por objeto.

**Entrega verificável:** Revisão de endpoint. Demonstra controle de função e objeto com testes negativos.

## Como começar pelo código real

Primeiro, identifique a revisão. Assim dois desenvolvedores conseguem discutir o **mesmo comportamento**, e não arquivos de commits diferentes:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' '*_test.go' | head -100
```

Para descobrir implementações e testes, prefira `git grep` a nomes presumidos de pacotes. Anote **caminho, função, chamada e teste** para cada afirmação. `grep` sem resultado significa apenas que aquele padrão não apareceu; talvez o projeto use outro nome ou outra organização.

Documentos de partida (verifique sua existência e atualização no clone): [README](https://github.com/tasantiago/patchd/blob/main/README.md), [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), [segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md), [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).

## 1. A diferença que determina a segurança de uma API

**Autenticação** responde “quem é o principal?”. **Autorização** responde “ele pode executar *esta ação sobre este objeto*?”. **Validação** responde “os dados fazem sentido?”. **Persistência** responde “o efeito foi registrado?”. Essas etapas são relacionadas, mas nenhuma substitui a outra.

Exemplo: um operador devidamente autenticado tenta alterar o rótulo de uma estação que pertence a outro escopo administrativo. Sua sessão é válida, portanto o problema não é autenticação. A operação pode ser negada por autorização mesmo que o JSON esteja correto.

| Caso | Resposta tipicamente apropriada | Justificativa |
| --- | --- | --- |
| Sem credenciais válidas | 401 | Principal não autenticado; política de autenticação aplicável |
| Autenticado, sem permissão | 403 | Identidade conhecida, ação não permitida |
| Objeto que não deve ser revelado | 404 pode ser deliberado | Evita revelar existência, se contrato definir assim |
| JSON inválido | 400 | Requisição malformada |
| Campos válidos semanticamente contraditórios | 422 pode ser utilizado | Verificar convenção do projeto |
| Conflito de revisão/versão | 409 pode ser utilizado | Atualização concorrente; verificar contrato |
| Falha interna de banco | 500/503 conforme contrato | Não incluir SQL nem segredos na resposta |

**Atenção:** códigos da tabela são referências de desenho, não mapeamento confirmado de nenhum endpoint do `patchd`.

## 2. Rastreando uma rota no código real

```bash
git grep -n -E 'HandleFunc|Handle\(|ServeMux|Router|Methods|POST|GET' -- '*.go' | head -100
git grep -n -i -E 'auth|oidc|token|principal|permission|scope' -- '*.go' | head -120
git grep -n -E 'httptest|NewRequest|ResponseRecorder' -- '*_test.go' | head -100
```

**Passo 1:** encontre o registro do endpoint. **Passo 2:** acompanhe middlewares em ordem real. **Passo 3:** identifique quem colocou uma identidade validada no contexto. **Passo 4:** localize como o ID do objeto é consultado e comparado com o escopo permitido. **Passo 5:** encontre a regra de aplicação e o repositório. **Passo 6:** confirme o comportamento com testes. Anote onde as permissões são configuradas e onde são impostas; uma permissão no menu da UI não substitui a validação do servidor.

## 3. Pipeline seguro para uma operação de escrita

```mermaid
flowchart TD
  A[Requisição HTTP] --> B{Método e tamanho permitidos?}
  B -->|Não| X[Erro sem efeito]
  B -->|Sim| C{Credenciais autenticadas?}
  C -->|Não| U[401]
  C -->|Sim| D[Decodificar e validar JSON]
  D -->|Inválido| V[400 ou 422 pelo contrato]
  D -->|Válido| E{Permissão sobre alvo?}
  E -->|Não| F[403 ou 404 deliberado]
  E -->|Sim| G[Executar caso de uso]
  G --> H{Commit comprovado?}
  H -->|Não| I[Erro controlado; sem falso sucesso]
  H -->|Sim| J[Resposta de sucesso]
```

A ordem exata de validação pode variar, mas a aplicação **nunca** deve executar efeitos antes de terminar os controles necessários. Autorização baseada apenas no `device_id` do corpo é insegura porque o cliente controla esse campo.

## 4. Código comentado: injeção de identidade e autorização

Este exemplo de `net/http` é **didático e intencionalmente incompleto**: o autenticador é uma interface injetada; ele não ensina a fabricar tokens, não valida JWTs sozinho e não se conecta ao Keycloak.

```go
type Principal struct {
    Subject string
    Scopes  map[string]bool
}

type Authenticator interface {
    Authenticate(r *http.Request) (Principal, error)
}

type LabelService interface {
    SetLabel(ctx context.Context, principal Principal, deviceID, label string) error
}

type Handler struct {
    Auth Authenticator
    Labels LabelService
}

func (h Handler) UpdateLabel(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPatch {
        http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
        return
    }
    p, err := h.Auth.Authenticate(r)
    if err != nil {
        http.Error(w, "autenticação necessária", http.StatusUnauthorized)
        return
    }
    if !p.Scopes["devices:write"] {
        http.Error(w, "acesso negado", http.StatusForbidden)
        return
    }
    r.Body = http.MaxBytesReader(w, r.Body, 4096) // limite ilustrativo
    var body struct {
        DeviceID string `json:"device_id"`
        Label    string `json:"label"`
    }
    dec := json.NewDecoder(r.Body)
    dec.DisallowUnknownFields()
    if err := dec.Decode(&body); err != nil {
        http.Error(w, "JSON inválido", http.StatusBadRequest)
        return
    }
    if err := dec.Decode(new(any)); err != io.EOF {
        http.Error(w, "JSON excedente", http.StatusBadRequest)
        return
    }
    if body.DeviceID == "" || strings.TrimSpace(body.Label) == "" {
        http.Error(w, "campos obrigatórios", http.StatusBadRequest)
        return
    }
    if err := h.Labels.SetLabel(r.Context(), p, body.DeviceID, body.Label); err != nil {
        http.Error(w, "operação não concluída", http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}
```

**Linha por linha do risco:** verificar `Scopes` é necessário, mas **não suficiente**. A camada `LabelService.SetLabel` ainda deve verificar se `p.Subject` pode alterar o `DeviceID` específico, preferencialmente consultando o objeto com escopo incorporado na operação transacional. O código omite métricas, rate limiting e distinção de erros para manter o foco; a versão real exigiria essas decisões. Os imports necessários seriam `context`, `encoding/json`, `io`, `net/http` e `strings`.

**Limite de corpo:** 4.096 bytes é um número ilustrativo, não parâmetro de produção. Um corpo fora do limite deve produzir erro controlado e observável; defina a política a partir de risco, tipo de endpoint e testes de desempenho.

## 5. BOLA e BFLA: duas falhas diferentes

**BOLA (Broken Object Level Authorization):** o usuário A pode editar o rótulo de um equipamento de B trocando apenas o ID do objeto. **BFLA (Broken Function Level Authorization):** um usuário com papel de leitura consegue chamar manualmente a rota de edição. São falhas distintas e precisam de casos de teste distintos.

| Teste | Principal | Alvo | Resultado esperado |
| --- | --- | --- | --- |
| Escrita autorizada | Editor do escopo X | Equipamento em X | Sucesso após validação |
| Função proibida | Leitor de X | Equipamento em X | Negado |
| Objeto fora do escopo | Editor de X | Equipamento em Y | Negado sem efeitos |
| Sem credenciais | Nenhum | Equipamento em X | 401 |
| Token válido mas expirado/revogado | Conforme política | Equipamento em X | Negado |
| Entrada malformada | Editor de X | Equipamento em X | Erro sem gravação |

Mesmo que seu design use RBAC, sempre considere **autorização por objeto**. Em operações em lote, a permissão precisa ser checada sobre cada alvo, não apenas sobre o primeiro item.

## 6. Autenticação de operador e de agente não é a mesma coisa

O painel de administração pode usar OIDC por provedor externo, enquanto agentes precisam de um mecanismo próprio de identidade de dispositivo. Não trate tokens de usuário como identidade do computador nem reaproveite chaves privilegiadas no agente sem justificativa. Para OIDC/JWT, verifique emissor, público (`audience`), assinatura, validade, origem das chaves e regras de rotação conforme a biblioteca e o provedor escolhidos; não implemente criptografia manual para um PR rotineiro.

No `patchd`, encontre primeiro quais métodos são realmente usados. Anote como rotas públicas, administrativas e de agentes são separadas e qual componente **faz** a autorização. Se a documentação e o código divergirem, registre como questão de revisão.

## 7. Testes HTTP com `httptest` — método e intenção

Em Go, `httptest.NewRecorder` observa status e corpo do handler, enquanto `httptest.NewRequest` cria requisição local. O teste mais importante de segurança não é apenas conferir o status: ele verifica que **nenhuma mutação ocorreu**.

```go
func TestUpdateLabelSemCredenciais(t *testing.T) {
    // Monte Handler com autenticador falso que retorna erro.
    // Injete serviço falso que conta quantas chamadas recebeu.
    // Faça PATCH com um corpo válido e sem autenticação.
    // Verifique HTTP 401 E quantidade de chamadas ao serviço == 0.
}
```

É um roteiro de teste, e não uma função compilável tal como está. Acrescente casos para excesso de JSON, campo inesperado, ID inexistente, ID fora de escopo e falha do repositório. Execute testes do pacote real e registre versões e saída relevantes sanitizadas.

## 8. Erros padronizados e observabilidade

Uma resposta de erro deve ser útil ao consumidor, mas não deve expor SQL, paths internos, tokens, certificados, `Authorization` ou dumps de payload. Use um identificador de correlação não sensível, um código de erro estável e uma mensagem controlada. Registre detalhes técnicos nos logs autorizados, com dados mínimos.

Exemplo ilustrativo:

```json
{"error":{"code":"forbidden_device_scope","message":"Operação não autorizada","request_id":"req-exemplo"}}
```

Se uma operação altera diversos registros, documente se é atômica ou se pode ter sucesso parcial. Evite que uma resposta `200` esconda itens negados.

## 9. Atividade orientada no patchd

Selecione **uma** rota de escrita de baixo risco. Trace: método → middleware → identidade → permissão por objeto → serviço → persistência → resposta. Faça uma matriz de testes que inclua sucesso, negação de função, negação de objeto, dado inválido, repetição e erro de banco. Proponha um teste faltante como primeiro PR do módulo; alteração de produção só com aprovação do mantenedor.

**Aceite pleno:** o revisor consegue reproduzir o teste, constatar ausência de efeitos em uma requisição negada e relacionar a alteração ao contrato existente.

## 10. Erros de desenho a observar

- **Confiar na UI:** esconder um botão não protege o endpoint.
- **Misturar sessão humana e agente:** cria escalada de privilégios.
- **Autorizar por papel sem consultar o objeto:** abre BOLA.
- **Usar mensagens de erro detalhadas demais:** expõe dados internos.
- **Usar um JWT sem validar propriedades críticas:** token sintaticamente bem-formado não basta.
- **Retornar 200 após erro de banco:** compromete a auditoria.

## Leituras técnicas

- [Go — HTTP](https://pkg.go.dev/net/http)
- [Go — httptest](https://pkg.go.dev/net/http/httptest)
- [OWASP — API Security Top 10](https://owasp.org/API-Security/editions/2023/en/0x11-t10/)
- [OpenID Connect Core](https://openid.net/specs/openid-connect-core-1_0.html)



## Oficina de revisão de endpoint — da vulnerabilidade ao teste de regressão

### Caso A — Permissão de função sem permissão de objeto

Uma pessoa com perfil `editor` altera o rótulo da estação X. O handler verificou `devices:write`, mas não consultou a qual unidade a estação pertence. Trocar X por Y modifica um equipamento fora do escopo. O bug não é falta de autenticação; é falta de **vincular permissão ao objeto real**.

Como corrigir de forma defensável: (1) o handler obtém o principal da sessão confiável; (2) o serviço consulta o dispositivo sob uma restrição de escopo válida; (3) a operação de escrita mantém essa restrição até o commit; (4) o teste configura editor de X e equipamento de Y; (5) verifica que o armazenamento não sofreu alteração. A decisão de retornar 403 ou ocultar a existência com 404 pertence ao contrato e precisa ser consistente.

### Caso B — A interface esconde botão, mas a API permite ação

Não confunda UX com segurança. Um cliente pode montar a chamada HTTP sem usar a interface gráfica. Ao revisar qualquer endpoint, rode o teste diretamente no handler/roteador, simulando um principal sem o papel exigido. Se os testes só renderizam o painel, não há cobertura suficiente da autorização.

### Caso C — Validação parcial e campos ignorados

Em Go, `json.Decoder` pode ignorar campos não previstos se `DisallowUnknownFields` não for usado. Isso não significa que *sempre* seja errado ignorá-los; versionamento de contrato pode exigir extensibilidade. A escolha precisa ser explícita por endpoint. Para comandos privilegiados, permissividade inadvertida é especialmente perigosa.

**Exemplo:** um cliente envia `{"device_id":"A","label":"X","force":true}`. Se a API ignora `force` e confirma sucesso, o cliente pode acreditar que pediu algo que o servidor não fez. Se o mesmo campo aparece no futuro com outra semântica, clientes antigos podem provocar comportamento surpreendente. Documente estratégia de campos desconhecidos por versão.

### Caso D — Autorização feita antes, objeto alterado depois

O serviço verifica permissão sobre o equipamento A, mas outra transação modifica seu vínculo administrativo antes da gravação. Esse é um problema de *time of check/time of use*. Dependendo da política, podem ser necessários bloqueio transacional, `UPDATE ... WHERE owner_scope = ...` ou outra condição atômica. Um teste unitário do handler sozinho não captura essa corrida; use teste de integração sobre a regra aprovada.

### Caso E — A identidade vazou para logs

Registrar `Authorization`, cookies ou payload completo pode expor credenciais, dados pessoais ou inventários da organização. Substitua por identificador de correlação, status, fase e categoria de erro. Faça um teste que force uma falha contendo conteúdo sensível e confirme que a resposta HTTP e os logs sanitizados não o reproduzem.

## Decomposição de testes `httptest`

A matriz abaixo ajuda a implementar testes com nomes precisos:

| Teste sugerido | Preparação | Prova |
| --- | --- | --- |
| `TestUpdate_RequiresAuthentication` | Autenticador retorna erro | 401 e zero mutações |
| `TestUpdate_RequiresFunctionPermission` | Principal sem `devices:write` | 403 e zero mutações |
| `TestUpdate_RejectsOtherScope` | Principal editor de X e alvo Y | Negação sem mutação |
| `TestUpdate_RejectsExtraJSON` | Campo desconhecido | Erro controlado |
| `TestUpdate_RejectsOversizedBody` | Corpo maior que limite adotado | Sem execução de serviço |
| `TestUpdate_RepositoryFailure` | Repositório simula falha | Sem resposta de sucesso |
| `TestUpdate_RepeatedRequest` | Mesmo ID lógico enviado duas vezes | Sem duplicação conforme contrato |

Não compare mensagens de erro humanas palavra por palavra sem motivo: elas podem mudar por tradução. Verifique códigos estáveis e semântica quando houver padrão de erro formal.

## Matriz de autorização que se torna documentação viva

Para cada rota sensível, registre método, recursos, papel permitido, escopo por objeto, autenticação aplicável, possíveis efeitos e testes. Uma matriz só no README envelhece; idealmente, testes de integração sinalizam quando o código passa a divergir do contrato. Uma rota nova sem cenário de negação deve ser tratada como alteração incompleta.

## Perguntas de entrevista técnica para concluir

**Qual é a diferença entre 401 e 403?** Falha de autenticação versus principal autenticado não autorizado, respeitando o contrato. **Por que 404 às vezes aparece em recurso proibido?** Para não revelar a existência do objeto, se a política adotar ocultação consistente. **Como comprovar negação?** Status + repositório inalterado + auditoria controlada. **Onde validar `scope`?** Próximo do caso de uso e da operação de dados que atua no objeto, não apenas em um botão nem somente em role global.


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


**Próximo:** [Módulo 3 — PostgreSQL, transações e migrations](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations).

## Exemplo prático adicional — matriz de testes negativos de uma rota

Antes de desenvolver, selecione **uma rota real e segura de leitura** do servidor e anote o handler e o middleware responsáveis. Não use endpoints de execução remota para experimentar autenticação.

| Entrada de teste (homologação) | Expectativa de segurança | Evidência |
| --- | --- | --- |
| Sem credencial | Não divulga dados protegidos | HTTP 401/contrato real |
| Credencial expirada | Não passa como usuário válido | Código e mensagem sem segredos |
| Identidade válida, objeto fora do escopo | Não devolve outro grupo | Normalmente 403 ou 404, conforme contrato |
| Filtro inesperado | Rejeita ou normaliza segundo contrato | Erro controlado, sem stack trace |
| Página grande demais | Limita recursos da requisição | Limite validado no servidor |

### Exemplo de teste Go totalmente didático

```go
package example

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestSemAutenticacao(t *testing.T) {
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Header.Get("Authorization") == "" {
            http.Error(w, "nao autenticado", http.StatusUnauthorized)
            return
        }
        w.WriteHeader(http.StatusNoContent)
    })
    req := httptest.NewRequest(http.MethodGet, "/recurso-exemplo", nil)
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)
    if rec.Code != http.StatusUnauthorized {
        t.Fatalf("esperado 401, obtido %d", rec.Code)
    }
}
```

Esse trecho demonstra **apenas o uso de `httptest`** e não é autenticação de produção. Um sistema real precisa de validação criptográfica, emissor, público, validade, revogação quando aplicável e regras de autorização por recurso. Use os mecanismos que o patchd efetivamente implementa.

**Critério de aceite:** o PR inclui testes positivos e negativos, não expõe segredos nos retornos e comprova autorização no servidor, não somente ocultação do botão.
