# Trilha júnior · Módulo 3 — Entendendo o código Go

> **Público:** desenvolvedores júnior e novos colaboradores que concluíram a preparação do ambiente.  
> **Pré-requisito:** [Módulo 2 — Ambiente de desenvolvimento](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento).  
> **Objetivo:** encontrar o caminho de uma requisição no código Go, desde a entrada HTTP até a resposta, identificando autenticação, validação, regra, armazenamento e testes.  
> **Resultado:** um mapa de rastreamento da funcionalidade, com arquivos, funções e evidências do commit analisado. **Não haverá alteração de código neste módulo.**

> **Limite importante da revisão:** esta aula foi preparada a partir da documentação pública examinada anteriormente e das páginas já reunidas na Wiki, **sem novo acesso ao conteúdo integral da `main` em 23/10/2026**. O endpoint `/api/v1/agent/checkin` aparece na matriz de rotas descrita por essa documentação; o aluno deve verificar nomes, localização e comportamento no **commit clonado**. Não pressupomos nomes exatos de handlers, serviços, structs ou tabelas.

## 1. Por que rastrear antes de programar?

Uma solicitação como «ajustar o check-in» parece pequena, mas pode atravessar várias camadas. Alterar uma função sem conhecer seus consumidores pode quebrar a autenticação, mudar o contrato da API ou registrar dados inconsistentes.

Neste módulo seguimos **uma requisição de check-in do agente**. A escolha é didática: temos um comportamento documentado, com fluxo verificável, sem precisar acionar instalação de software, reinício, atualização nem BIOS.

```mermaid
flowchart TD
    A[Agente envia check-in] --> B[Servidor recebe a requisição]
    B --> C{Identidade válida?}
    C -- Não --> D[Resposta de erro; sem gravar estado]
    C -- Sim --> E[Validação de dados]
    E --> F[Regra de negócio]
    F --> G[Persistência, quando aplicável]
    G --> H[Resposta ao agente]
```

*Este é um fluxo conceitual para orientar a leitura. A implementação pode reunir ou separar etapas e exigir outras verificações; confirme os passos no código.*

## 2. Preparação: identifique exatamente o código lido

Abra o terminal **na pasta do repositório** `patchd` (no host ou no container de desenvolvimento). Execute:

```bash
git rev-parse --show-toplevel
git rev-parse --short HEAD
git status --short
```

**Entenda a saída:** o primeiro comando confirma a pasta; o segundo mostra o commit da investigação; o terceiro indica mudanças locais. Se houver mudanças locais, considere usar uma cópia limpa para não confundir comportamento de `main` com modificações ainda não revisadas.

Confira o mapa e os requisitos antes do código:

```bash
ls cmd internal docs

git grep -n -i 'check.in' -- docs

git grep -n 'agent/checkin' -- docs
```

Se uma busca não retornar ocorrências, não significa que a funcionalidade inexista: o documento pode ter sido movido, renomeado ou usar outro termo. Leia [docs/rotas.md](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md), [docs/requisitos.md](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md) e o README **do seu commit**, quando existirem.

**Atenção:** a matriz `docs/rotas.md` foi descrita na Wiki anterior como gerada por testes. **Não edite esse arquivo manualmente para alterar uma rota.** Localize o contrato real e sua origem.

## 3. Como o Go organiza uma aplicação

Go organiza código em **pacotes**. O nome da pasta ajuda a orientar, mas não substitui a leitura dos arquivos e das importações.

| Conceito | O que procurar no arquivo Go | Por que importa |
| --- | --- | --- |
| `package main` e `func main()` | Início de um executável | Entender como a aplicação começa e de quais componentes depende |
| `import` | Pacotes usados por um arquivo | Encontrar chamadas que levam de uma camada à seguinte |
| `func` | Funções e métodos | Identificar comportamento e fluxo de execução |
| `type ... struct` | Estruturas e dependências | Descobrir dados recebidos, estados e composição de componentes |
| `type ... interface` | Contratos entre pacotes | Entender como substituir componentes em testes sem chamar recursos reais |
| `context.Context` | Contexto da requisição | Verificar propagação de cancelamento e prazo, quando aplicável |
| `error` / `if err != nil` | Caminhos de falha | Entender resposta, tratamento e ausência de efeitos indevidos |
| `*_test.go` e `TestXxx` | Testes Go | Ver como uma regra é validada |

**Regra de navegação:** não leia o repositório inteiro em sequência. Comece por uma entrada conhecida e siga *chamadas e tipos realmente encontrados*.

## 4. Encontre a entrada do servidor

A primeira busca visa descobrir onde a API registra ou atende o endpoint de check-in.

```bash
git grep -n -i 'checkin' -- '*.go'
git grep -n -i 'check-in' -- '*.go'
git grep -n 'agent/checkin' -- '*.go'
```

Também é válido usar a busca global do VS Code (`Ctrl+Shift+F`) para `checkin` e `/api/v1/agent/checkin`. Leia os resultados: um comentário, um teste e o registro de uma rota não têm o mesmo papel.

Se não aparecer nenhum resultado, consulte os testes de rotas e os nomes dos pacotes antes de procurar por outro termo:

```bash
git grep -n -i 'rota' -- docs '*.go'
git grep -n 'HandleFunc\|Methods\|POST' -- '*.go'
```

> `git grep` retorna código de saída `1` quando não há correspondências. Isso por si só **não é um erro na aplicação**.

Agora abra **o arquivo encontrado no seu commit**. Registre:

1. Caminho do arquivo e nome da função que recebe a requisição;
2. Onde a rota é registrada e o método HTTP exigido;
3. Qual componente verifica a credencial do agente;
4. O que acontece com dados malformados;
5. Onde é produzida a resposta HTTP.

Quando um item não estiver claro, escreva **«não localizado»**, não invente a resposta.

## 5. Siga as chamadas sem perder o contexto

Imagine que a função de entrada chama outras funções. Para cada chamada relevante, abra a definição no editor (**Go to Definition / F12**) ou procure seu nome:

```bash
# Troque NOME_DA_FUNCAO por um nome real encontrado no seu checkout:
git grep -n 'NOME_DA_FUNCAO' -- '*.go'
```

Acompanhe separadamente estas perguntas:

### 5.1 Entrada e decodificação

- Como o servidor obtém o corpo e os cabeçalhos da requisição?
- Há limite de tamanho e validação de tipos/campos?
- Onde são gerados códigos e mensagens HTTP?

### 5.2 Identidade e autorização

- Como o agente é identificado?
- Que função ou middleware rejeita um agente sem credencial válida?
- O dado de identidade usado na regra veio de uma fonte autenticada ou só do corpo enviado pelo cliente?

**Não crie requisições com tokens reais nem tente autenticar em servidores da organização.** Ler código e testes sintéticos é suficiente para esta aula.

### 5.3 Regra de negócio

- Que decisão é tomada depois da validação?
- Há uma condição em que o servidor rejeita o check-in?
- Existe alteração de estado de máquina, horário de último contato ou capacidade registrada? **Só marque se encontrar a escrita correspondente.**

### 5.4 Persistência e resposta

- Há chamadas para banco ou repositório?
- Algum erro de banco altera o código HTTP ou o estado da requisição?
- O retorno indica somente recepção ou comprova outro efeito?

Aplique a distinção importante do patchd: **receber um resultado não é o mesmo que comprovar uma atualização**. Nesta aula não estamos rastreando a execução de jobs.

## 6. Reconheça construções básicas do Go

O trecho abaixo é **um exemplo didático fictício**, não uma transcrição do repositório:

```go
// Exemplo fictício: ilustra a propagação de erros.
func processarEntrada(ctx context.Context, valor string) error {
    if valor == "" {
        return errors.New("valor obrigatório")
    }

    if err := validar(ctx, valor); err != nil {
        return fmt.Errorf("validar entrada: %w", err)
    }

    return nil
}
```

Leia linha a linha:

- `func` declara a função e seus parâmetros;
- `context.Context` pode transportar cancelamento e prazos de operações;
- `error` é um valor que o chamador deve tratar;
- `if err != nil` representa o caminho de falha;
- `%w` encapsula um erro com contexto, preservando sua causa;
- `return nil` indica ausência de erro retornado pela função, **não** a confirmação de qualquer efeito externo.

Uma dúvida útil durante a leitura é: **se `validar` falhar, quais instruções ainda são executadas?** No exemplo, a função retorna imediatamente; o trecho seguinte não prossegue.

Para consultar documentação local de um símbolo conhecido:

```bash
go doc context.Context
go doc errors.Is
```

A documentação oficial de Go é a referência para semântica de linguagem: [A Tour of Go](https://go.dev/tour/), [Effective Go](https://go.dev/doc/effective_go) e [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).

## 7. Localize os testes do comportamento

Antes de modificar código, descubra se a rota já é coberta por testes.

```bash
find cmd internal -type f -name '*_test.go' -print

git grep -n -i 'checkin' -- '*_test.go'

git grep -n 'TestMatrizDeRotas' -- '*_test.go'
```

A ausência do nome `TestMatrizDeRotas` no seu checkout não prova que não há testes de rotas; ele foi citado no material anterior, e pode ter mudado.

Ao ler um teste, identifique o padrão **preparação → execução → verificação**:

| Parte | Pergunta |
| --- | --- |
| Preparação | Qual entrada e quais dependências de laboratório são construídas? |
| Execução | Que função ou rota é chamada? |
| Verificação | Qual resposta, status ou efeito é esperado? |
| Teste negativo | Uma credencial inválida ou um corpo malformado é recusado? |
| Isolamento | O teste usa dados sintéticos ou depende de banco/serviços reais? |

Se encontrar um pacote com testes realmente seguros e sem dependências externas, execute apenas os testes adequados ao ambiente:

```bash
# Substitua pelo caminho REAL do pacote exibido por `go list ./...`.
go test ./CAMINHO/DO/PACOTE
```

**Não execute cegamente suites de integração ou testes com efeitos externos.** Primeiro leia o corpo do teste, requisitos do laboratório e configuração. Se um teste precisar de PostgreSQL ou outro serviço, use apenas a infraestrutura isolada prevista para desenvolvimento.

## 8. Monte o mapa da funcionalidade (entrega do módulo)

Preencha a tabela com o que encontrou **no código do seu próprio commit**:

| Etapa | Arquivo e função confirmados | Evidência/observação |
| --- | --- | --- |
| Registro da rota | A localizar | Método e caminho HTTP |
| Autenticação | A localizar | Critério de aceitação e rejeição |
| Validação | A localizar | Campos, erros e limites |
| Regra de negócio | A localizar | Decisão do servidor |
| Persistência | A localizar ou não aplicável | Onde grava/lê; erro de banco |
| Resposta HTTP | A localizar | Status e payload, se houver |
| Teste(s) | A localizar | Caso positivo e negativo |

Em seguida, registre um resumo em texto, sem dados sigilosos:

```text
Módulo: 3 — Rastreamento de check-in
Commit: <saída de git rev-parse --short HEAD>
Rota confirmada no código: <método + rota, ou não localizado>
Entrada (arquivo/função): <localização>
Autenticação: <arquivo/função ou não localizado>
Validação: <arquivo/função ou não localizado>
Persistência: <arquivo/função ou não aplicável>
Resposta: <arquivo/função>
Testes existentes: <arquivos e cenários ou não localizado>
Dúvidas e riscos: <itens concretos>
```

É aceitável não conseguir encontrar uma camada de primeira: registre a dúvida com a busca realizada. Um relatório honesto é mais útil que um diagrama aparentemente completo e incorreto.

## 9. Critérios para conclusão

- [ ] Sei dizer qual commit foi analisado.
- [ ] Localizei a rota ou documentei por que não foi localizada.
- [ ] Consigo explicar **entrada → autenticação → validação → regra → persistência → resposta** sem inventar funções.
- [ ] Entendo o papel básico de `func`, `struct`, `interface`, `context.Context` e `error`.
- [ ] Encontrei pelo menos um teste relacionado ou registrei objetivamente que a cobertura não foi localizada.
- [ ] Entreguei um mapa com arquivos e funções reais, sem dados da infraestrutura corporativa.
- [ ] Não executei jobs, atualizações, instalações ou acesso a servidores de produção.

**O responsável pela revisão deve conferir os caminhos apontados contra o mesmo commit** antes de considerar o módulo concluído.

## 10. Próximo passo

No [Módulo 4 — Testes e qualidade de código](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo), usaremos esse mapa para compreender um teste existente e preparar uma mudança pequena, com cenário reproduzível. O Módulo 5 será a primeira contribuição por Pull Request.

---

### Referências

- [patchd — repositório](https://github.com/tasantiago/patchd)
- [Rotas documentadas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md)
- [Requisitos documentados](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md)
- [Mapa do repositório na Wiki](https://github.com/tasantiago/patchd/wiki/Mapa-do-repositorio)
- [Fluxos principais na Wiki](https://github.com/tasantiago/patchd/wiki/Fluxos-principais)
- [Servidor, API e banco](https://github.com/tasantiago/patchd/wiki/Servidor-API-e-banco)
- [Go — A Tour of Go](https://go.dev/tour/)
- [Go — Effective Go](https://go.dev/doc/effective_go)
- [Go — Review Comments](https://go.dev/wiki/CodeReviewComments)

## Exemplo prático adicional — rastrear uma função real

```bash
git grep -n -i -e 'checkin' -e 'check-in' -- '*.go' docs
git grep -n 'func ' -- 'cmd/*.go' 'cmd/**/*.go'
```

Abra um símbolo encontrado e identifique **entrada → validação → chamada → resultado → teste**. Produza uma tabela com arquivo e linha para cada etapa, sem assumir que `checkin` é o nome utilizado na revisão. **Aceite:** outra pessoa consegue reproduzir o caminho no mesmo commit. Não é necessário executar o agente.
