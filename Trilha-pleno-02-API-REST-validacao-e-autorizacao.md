# Trilha pleno — Módulo 2: API REST, validação e autorização

> **Nível:** pleno | **Pré-requisito:** [Módulo 1 — Arquitetura e contratos](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos).  
> **Resultado da aula:** saber projetar, implementar, testar e revisar uma rota HTTP protegida, distinguindo autenticação, autorização por função e autorização por objeto.  
> **Estudo de caso:** alteração de etiqueta de dispositivo em um **laboratório isolado**. A rota, os nomes dos perfis e os dados abaixo **não representam um endpoint implementado no patchd**.

## O que será entregue

Ao concluir este módulo, a pessoa desenvolvedora deverá apresentar:

1. Um **mapa do fluxo HTTP** (roteamento → autenticação → autorização → validação → caso de uso → persistência → resposta).
2. Uma **matriz de permissões e respostas** para o contrato estudado.
3. Os resultados documentados dos testes automatizados do laboratório, com evidências de casos de negação.
4. Uma **ficha de revisão** de uma rota existente no repositório `patchd`, identificando pontos confirmados, lacunas e riscos, sem modificar produção.
5. Opcionalmente, uma sugestão de Issue ou PR pequeno, previamente validado com o mantenedor.

**Sem acesso à branch atual:** esta aula não confirma nomes de handlers, claims OIDC, roles, rotas ou implementações existentes. Use o commit do clone para investigar o projeto real. Documentação planejada e funcionalidade implementada são coisas diferentes.

## 1. Por que segurança de API é arquitetura, e não um `if` no handler?

O servidor recebe dados que **não devem ser confiados** simplesmente por estarem em JSON, cabeçalhos ou parâmetros de URL. Em gerenciamento de endpoints, essa distinção é especialmente importante: um endpoint de leitura de inventário não equivale a um endpoint que altera configuração, cria job ou autoriza operações remotas.

```mermaid
flowchart TD
    A[Requisição HTTP] --> B{Método e rota reconhecidos?}
    B -- Não --> C[404 ou 405]
    B -- Sim --> D{Identidade comprovada?}
    D -- Não --> E[401]
    D -- Sim --> F{Pode executar esta função?}
    F -- Não --> G[403]
    F -- Sim --> H{Pode atuar neste objeto?}
    H -- Não --> I[403 ou 404 conforme contrato]
    H -- Sim --> J{Entrada válida?}
    J -- Não --> K[400, 413 ou 415]
    J -- Sim --> L[Executa caso de uso]
    L --> M{Persistência concluída?}
    M -- Não --> N[Resposta controlada e auditoria]
    M -- Sim --> O[204 sem corpo]
```

**Este é um fluxo didático**, não uma afirmação da ordem exata de middlewares do servidor real. Alguns projetos validam aspectos sintáticos antes da autenticação. A política de exposição de informações e efeitos colaterais deve ser analisada no contrato existente.

### Autenticação, autorização e escopo

- **Autenticação (AuthN):** determina *quem* está solicitando, por meio de sessão, token ou outro mecanismo verificado pelo servidor.
- **Autorização funcional (AuthZ):** determina *o que* esse sujeito pode fazer (`viewer` não altera informações).
- **Autorização por objeto:** determina *sobre qual dispositivo* pode atuar, mesmo possuindo a função de operador.
- **Validação de entrada:** verifica formato e regras dos dados recebidos; não substitui nenhuma das etapas anteriores.

**Exemplo importante:** validar que alguém é `operator` não basta para permitir alterações em *qualquer* equipamento. Todo identificador de objeto enviado pelo cliente precisa passar pela política adequada.

Fontes recomendadas: [OWASP API1:2023 — BOLA](https://api-security.owasp.org/editions/2023/en/0xa1-broken-object-level-authorization/), [OWASP API5:2023 — autorização funcional](https://api-security.owasp.org/editions/2023/en/0xa5-broken-function-level-authorization/).

## 2. Conheça o contrato fictício do laboratório

**Operação:** definir uma etiqueta textual de um dispositivo, sem provocar ações na estação.

```http
POST /v1/lab/tenants/tenant-a/devices/pc-01/labels
Authorization: Bearer operator-a
Content-Type: application/json

{"label":"Sala 10"}
```

**Atenção:** `operator-a` é um token *falso*, reconhecido apenas pelo autenticador simulado. Este contrato não usa o login real do patchd, nem deve ser publicado como rota operacional.

**Política didática:** um `operator` ou `admin` autenticado pode alterar a etiqueta de equipamento **no próprio tenant**. Um `viewer` não pode alterar. Um operador de outro tenant deve ser negado. O laboratório tem um `fakeStore`; a verificação real de que o dispositivo pertence ao tenant teria de ocorrer na camada de dados — não confiar somente no caminho da URL.

| Situação | HTTP | Motivo |
| --- | ---: | --- |
| Operador válido, escopo correto, dados válidos | `204` | Operação concluída sem corpo |
| Sem token ou token inválido | `401` | Não autenticado |
| `viewer` tenta editar | `403` | Sem permissão funcional |
| Operador de outro tenant | `403` | Sem permissão sobre o escopo |
| JSON malformado, campo desconhecido ou ID inválido | `400` | Entrada rejeitada |
| Corpo ultrapassa 1.024 bytes | `413` | Limite do laboratório |
| `Content-Type` incompatível | `415` | Tipo de conteúdo não suportado |
| Falha simulada de persistência | `503` | Dependência indisponível, resposta sem detalhes internos |
| Método HTTP não aceito | `405` | Operação disponível apenas por POST |

A escolha de `403` para outro tenant é **uma decisão do exemplo**. Algumas APIs respondem `404` para não revelar a existência do objeto. O importante é definir um contrato consistente e testá-lo.

## 3. Preparar e executar o laboratório

Na distribuição deste módulo, abra a pasta `laboratorio-pleno-02/`. Ela contém:

```text
laboratorio-pleno-02/
├── go.mod
├── api.go
├── api_test.go
└── README.md
```

**Pré-requisitos:** Go 1.23 ou superior; nenhuma dependência externa. O exemplo é executado *sem banco, sem servidor e sem equipamentos reais*.

```bash
cd laboratorio-pleno-02
go version
go test -v ./...
go vet ./...
go test -cover ./...
```

Para executar também o detector de concorrência, se a máquina o suportar:

```bash
go test -race ./...
```

**Como interpretar:** `PASS` indica que o conjunto de cenários executado passou; não comprova que o sistema de produção está seguro. Cobertura mede linhas/instruções exercitadas, não qualidade nem suficiência da política de segurança.

## 4. Ler o código com uma sequência de perguntas

Abra `api.go` e acompanhe:

1. `API.Handler()` registra o método e o padrão da rota no `http.ServeMux`.
2. `setLabel()` exige um cabeçalho `Authorization: Bearer ...` não ambíguo.
3. `Authenticator.Authenticate()` retorna um **Principal** para o código confiar. No laboratório o autenticador é simulado, nos testes.
4. O handler verifica a função e o escopo. Não aceita `user_id`, `role` ou `tenant` vindos do corpo para definir quem é o solicitante.
5. Os identificadores passam por validação de formato.
6. O `Content-Type` é interpretado por `mime.ParseMediaType`; o corpo é limitado usando `http.MaxBytesReader`.
7. `json.Decoder.DisallowUnknownFields()` rejeita propriedades extras. Uma segunda leitura impede concatenação de documentos JSON.
8. A etiqueta é validada antes da gravação.
9. O repositório simulado (`LabelStore`) é a fronteira de persistência. Não é um banco real.
10. Em sucesso, retorna `204`; em erro, respostas padronizadas e sem mensagens internas de exceção.

### Exemplo — dependências explicitadas

```go
type Authenticator interface {
    Authenticate(ctx context.Context, token string) (Principal, error)
}

type LabelStore interface {
    SaveLabel(ctx context.Context, tenantID, deviceID, label string) error
}
```

Por que isso ajuda? O handler pode ser testado substituindo autenticação e persistência por implementações falsas, sem acessar servidor de identidade, banco ou rede.

**Atenção de segurança:** o laboratório não fornece prova criptográfica de identidade, controle de rate-limit, vínculo verificado entre dispositivo e tenant, auditoria persistente nem TLS. Essa separação é proposital para aprendizagem. **Nunca reutilize o autenticador falso em produção.**

## 5. Entender os testes negativos

Em `api_test.go`, localize `TestSetLabelHTTP`. A tabela organiza 21 cenários, entre eles:

- `401` sem token, inválido ou duplicado;
- `403` para perfil de leitura, operador de outro tenant ou administrador fora do escopo;
- `400` para dados malformados, IDs inesperados, etiqueta inválida, campos desconhecidos e JSON concatenado;
- `413` para corpo grande e `415` para mídia errada;
- `503` para falha da persistência simulada;
- `405` para método não suportado;
- `204` para operações autorizadas.

Há ainda `TestDependenciasAusentes`, um teste independente. Para **cada cenário de negação**, os testes conferem se `SaveLabel` deixou de ser chamado. Para falhas de persistência, conferem que detalhes internos não são devolvidos ao cliente.

**Ponto de reflexão:** testar apenas o HTTP `403` sem verificar ausência de gravação seria insuficiente, pois o serviço poderia modificar dados e só depois retornar erro.

### Laboratório orientado (pequena mudança de código)

Adicione um caso para etiqueta com **65 caracteres**: a regra atual admite até 64 caracteres Unicode. Execute o teste, registre o resultado e explique por que contar caracteres é diferente de contar bytes UTF-8. Depois crie um cenário que use **64 caracteres Unicode válidos** e confirme o comportamento da validação.

**Não altere** o limite apenas para fazer o teste passar. Se o contrato mudar, atualize primeiro o requisito, depois o código e os testes correspondentes.

## 6. Comparar o laboratório com a API real do patchd

A partir do clone do repositório principal, registre a versão analisada:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files '*_test.go' 'docs/*.md' | head -80
```

Encontre as rotas e componentes relacionados, sem supor nome de pacote:

```bash
git grep -n 'HandleFunc\|Handle(\|ServeMux\|httptest' -- '*.go' || true
git grep -n -i 'oauth\|oidc\|auth\|rbac\|permission' -- '*.go' docs || true
git grep -n -i 'agent\|job\|inventory' -- docs/rotas.md docs/requisitos.md || true
```

> `docs/rotas.md` e outros arquivos podem ter mudado de nome ou não existir na branch analisada. Nesse caso, registre a ausência e pesquise os arquivos existentes, sem criar caminhos fictícios no seu relatório.

Escolha **uma rota de leitura, preferencialmente sem efeito colateral**, e preencha o formulário em `modelos-pleno-02/modelo-revisao-rota.md`. O trabalho aqui é **análise**, não refatoração automática. Responda:

- Onde a rota é registrada? Qual função executa o handler?
- Qual identidade o servidor valida? Onde a autorização acontece?
- Há decisão por função e por objeto? Como a consulta limita o acesso aos recursos?
- Como o JSON é interpretado e como tamanho, tempo e estrutura são restringidos?
- Qual o contrato de resposta? Os erros expõem detalhes técnicos ou credenciais?
- Existe teste para ausência de acesso, recurso externo ao escopo e dados inválidos?
- Como a observabilidade preserva o contexto sem gravar tokens ou inventário sensível?

O `patchd` tem contextos de segurança distintos para agentes, usuários administrativos e componentes internos. **Não misture essas identidades ou reutilize um mecanismo de autorização indiscriminadamente.** Confirme a separação no código.

## 7. Checklist de revisão antes de propor PR

- [ ] A rota e o seu contrato são encontrados no commit analisado.
- [ ] O solicitante é autenticado por um mecanismo confiável, não por um campo de JSON.
- [ ] Há distinção entre perfil e escopo do recurso (autorização por objeto).
- [ ] Toda negativa ocorre **antes** dos efeitos colaterais.
- [ ] Entradas são limitadas e rejeitadas quando inválidas.
- [ ] Respostas de erro são estáveis e não vazam segredos.
- [ ] Há testes para sucesso, falta de autenticação, falta de autorização, objeto fora do escopo, entrada inválida e indisponibilidade.
- [ ] A documentação de contratos é atualizada caso a interface mude.
- [ ] Nenhum token real ou dado de infraestrutura foi incluído nos testes/PR.
- [ ] Mudanças em permissões, emissão de jobs ou operações privilegiadas são submetidas à revisão específica de segurança.

## 8. Critérios de avaliação — pleno

| Critério | O que o avaliador procura |
| --- | --- |
| **Desenho do contrato** | Especifica campos, tipo, status, consequências e erros sem ambiguidade |
| **Segurança funcional** | Identifica AuthN, AuthZ, escopo do objeto e rejeição prévia a efeitos |
| **Engenharia de Go** | Usa interfaces pequenas, `context.Context`, `net/http`, `encoding/json` e testes em tabela de forma coerente |
| **Validação demonstrada** | Anexa comandos e saída dos testes; diferencia o que executou do que não executou |
| **Leitura do patchd** | Registra commit, arquivo e função real; evita afirmar detalhes não verificados |
| **Prontidão para revisão** | Propõe escopo pequeno, risco, rollback e documentação relacionada |

**Conclusão:** o desenvolvedor apresenta o relatório e uma demonstração local. O mantenedor confirma o resultado; finalizar a aula não concede permissão de deploy ou modificação de jobs.

## 9. Limites e referências

O laboratório é intencionalmente isolado. Ele **não** implementa autenticação OIDC/JWT, nem prova associação entre registro do dispositivo e tenant no banco. Em um produto real, esses controles exigem integração com o provedor de identidade, a camada de persistência e políticas de acesso verificáveis.

Fontes externas para estudo:

- [Go `net/http`](https://pkg.go.dev/net/http)
- [Go `net/http/httptest`](https://pkg.go.dev/net/http/httptest)
- [Go `encoding/json`](https://pkg.go.dev/encoding/json)
- [OWASP API Security Top 10](https://owasp.org/www-project-api-security/)

**Referências internas:** [Módulo 1 — Arquitetura e contratos](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos), [Segurança no desenvolvimento](https://github.com/tasantiago/patchd/wiki/Seguranca-no-desenvolvimento), [Servidor, API e banco](https://github.com/tasantiago/patchd/wiki/Servidor-API-e-banco) e o repositório principal (`docs/requisitos.md`, `docs/seguranca.md`, `docs/rotas.md`, se disponíveis no commit analisado).

**Próximo módulo:** PostgreSQL, transações, migrations e concorrência: conectar autorização por objeto à consulta real, impedir alteração cruzada de registros e preservar consistência em falhas.
