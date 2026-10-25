# Trilha júnior · Módulo 4 — Testes e qualidade de código

> **Público:** desenvolvedores júnior ou pleno iniciando contribuições no patchd.  
> **Pré-requisito:** [Módulo 3 — Entendendo o código Go](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go).  
> **Objetivo:** escrever testes repetíveis, interpretar falhas e usar ferramentas de qualidade antes de propor mudanças.  
> **Entregável:** laboratório funcionando **e** uma proposta de caso de teste para uma função existente no patchd, identificada por arquivo e commit.

**Estado da verificação (23/10/2026):** o laboratório didático deste módulo foi executado em ambiente isolado com Go 1.23.2. O conteúdo atual da `main` do patchd não pôde ser acessado integralmente durante a elaboração; portanto **não** afirmamos que seus testes atuais passam, nem que os exemplos abaixo já existem no projeto. O laboratório utiliza somente a biblioteca padrão Go e não altera o repositório patchd.

## 1. Por que testes são importantes no patchd?

O patchd trabalha com informações e operações sensíveis: inventário de estações, estado de atualizações, avaliações de conformidade e tarefas que podem causar alterações no sistema operacional. Por isso, a pergunta correta não é somente *«o código compilou?»*, mas também:

- **Resultado correto:** diante de uma entrada conhecida, o resultado é o esperado?
- **Falha segura:** entradas inválidas são recusadas sem efeitos colaterais?
- **Regressão:** uma mudança pequena mantém comportamentos já existentes?
- **Repetibilidade:** o teste funciona sem acesso a servidores reais e sem dados pessoais?
- **Evidências:** quem revisa consegue executar o mesmo teste e comparar o resultado?

> **Princípio:** teste aprovado não prova a ausência de todos os defeitos. Demonstra somente os comportamentos cobertos pelos cenários executados.

### Camadas que você encontrará

| Tipo | O que verifica | Dependências recomendadas neste módulo |
| --- | --- | --- |
| **Unitário** | Função pequena, como normalização, parser ou cálculo | Somente dados em memória |
| **Componente** | Interação entre funções ou handler com dependências simuladas | `httptest`, doubles/mocks, se usados pelo pacote |
| **Integração** | Operação com PostgreSQL, filas ou protocolo real | Ambiente isolado, controlado e autorizado |
| **Plataforma** | Integração com WUA, `apt`, `dnf` ou mecanismos nativos | VM descartável; **fora do escopo da aula** |
| **Segurança** | Rejeição de requisições e tarefas não autorizadas | Fixtures sintéticas; nunca credenciais reais |

Começaremos por teste unitário, pois é mais fácil reproduzir e revisar. Para a estratégia ampla do projeto, veja [Testes e qualidade](https://github.com/tasantiago/patchd/wiki/Testes-e-qualidade) e [Segurança no desenvolvimento](https://github.com/tasantiago/patchd/wiki/Seguranca-no-desenvolvimento).

## 2. Descubra os testes existentes antes de editar

Na pasta clonada do patchd, registre a referência de trabalho:

```bash
git rev-parse --short HEAD
git status --short
git ls-files '*_test.go'
```

O último comando lista **arquivos de teste versionados no Git**. Se a lista for grande, pode usar `git ls-files '*_test.go' | head -n 30` em Linux/WSL; no PowerShell, `git ls-files '*_test.go' | Select-Object -First 30`.

Para entender os nomes dos testes existentes em um arquivo específico:

```bash
# Substitua CAMINHO_DO_TESTE.go pelo arquivo encontrado no checkout.
git grep -n '^func Test' -- 'CAMINHO_DO_TESTE.go'
```

Não execute toda a suíte sem antes consultar `README.md`, os arquivos `*_test.go` e as instruções de laboratório: alguns testes de integração podem depender de serviços ou variáveis de ambiente. Em particular, não utilize credenciais de produção, não dispare jobs e não aponte o laboratório para servidores corporativos.

## 3. Laboratório isolado: primeiro teste Go

Este exercício é **autônomo**, não é uma funcionalidade alegadamente existente no patchd. Vamos criar uma função didática que normaliza nomes de sistemas operacionais. Ela ajudará a demonstrar casos válidos, sinônimos, espaços em branco e erros.

### 3.1 Criar a pasta do laboratório

Crie uma pasta **fora** do repositório `patchd`, para que seus arquivos de treinamento não entrem em um Pull Request acidentalmente:

```bash
mkdir -p ~/patchd-lab-testes
cd ~/patchd-lab-testes
go mod init example.org/patchd-lab-testes
```

No Windows com PowerShell, o equivalente é:

```powershell
New-Item -ItemType Directory -Force "$HOME\patchd-lab-testes" | Out-Null
Set-Location "$HOME\patchd-lab-testes"
go mod init example.org/patchd-lab-testes
```

O `go.mod` do laboratório é independente do `go.mod` do patchd. Não copie nem altere dependências do sistema real para executar este exemplo.

### 3.2 Escreva o teste **antes** da função

Crie `plataforma_test.go` com o conteúdo completo abaixo:

```go
package laboratorio

import "testing"

func TestNormalizarPlataforma(t *testing.T) {
    casos := []struct {
        nome      string
        entrada   string
        esperado  string
        deveErrar bool
    }{
        {nome: "windows", entrada: "Windows", esperado: "windows"},
        {nome: "linux em maiusculas", entrada: "LINUX", esperado: "linux"},
        {nome: "macos com espacos", entrada: " macOS ", esperado: "darwin"},
        {nome: "darwin", entrada: "darwin", esperado: "darwin"},
        {nome: "vazio", entrada: "", deveErrar: true},
        {nome: "desconhecido", entrada: "freebsd", deveErrar: true},
    }

    for _, caso := range casos {
        t.Run(caso.nome, func(t *testing.T) {
            obtido, err := normalizarPlataforma(caso.entrada)

            if (err != nil) != caso.deveErrar {
                t.Fatalf("entrada %q: erro = %v; deveErrar = %v", caso.entrada, err, caso.deveErrar)
            }
            if obtido != caso.esperado {
                t.Errorf("entrada %q: obtido %q; esperado %q", caso.entrada, obtido, caso.esperado)
            }
        })
    }
}
```

Observe os elementos do teste:

- `*_test.go` identifica o arquivo de testes para a ferramenta Go;
- `TestNormalizarPlataforma` é uma função de teste com `*testing.T`;
- `casos` é uma **tabela de cenários**, com entrada e saída esperada;
- `t.Run` dá um nome a cada cenário;
- `t.Fatalf` encerra o subteste atual se a condição fundamental falhar;
- `t.Errorf` registra a divergência e permite outras verificações.

> Não use `t.Parallel()` automaticamente: primeiro certifique-se de que os cenários não compartilham estado mutável nem dependências globais.

Agora execute:

```bash
go test -v ./...
```

**Resultado esperado nesta fase:** a compilação do teste falhará, pois a função `normalizarPlataforma` ainda não foi criada. Isso é parte do método de aprender com um teste primeiro, não um defeito do ambiente.

### 3.3 Implemente a menor função que atende ao contrato

Crie `plataforma.go` na mesma pasta:

```go
package laboratorio

import (
    "fmt"
    "strings"
)

// normalizarPlataforma padroniza nomes de SO para uso neste laboratório.
func normalizarPlataforma(entrada string) (string, error) {
    valor := strings.ToLower(strings.TrimSpace(entrada))

    switch valor {
    case "windows":
        return "windows", nil
    case "linux":
        return "linux", nil
    case "darwin", "macos":
        return "darwin", nil
    default:
        return "", fmt.Errorf("plataforma não suportada: %q", entrada)
    }
}
```

**Entenda o código:** `TrimSpace` remove espaços do início e do fim; `ToLower` padroniza maiúsculas/minúsculas; `switch` escolhe o caso; para entradas sem suporte, devolvemos um `error` e uma string vazia. Os valores aceitos **são regras didáticas deste laboratório**, não uma especificação oficial do patchd.

Execute:

```bash
gofmt -w plataforma.go plataforma_test.go
go test -v ./...
```

Agora os seis cenários devem passar. Se algo falhar, compare cuidadosamente o conteúdo digitado com o exemplo; não esconda a falha removendo o caso de teste.

### 3.4 Demonstre uma regressão e recupere a qualidade

Altere **temporariamente** a linha do caso `"darwin", "macos"` para aceitar apenas `"darwin"`. Execute novamente:

```bash
go test -v ./...
```

**Comportamento esperado:** o cenário `macos com espacos` falha. Restaure `case "darwin", "macos":` e execute de novo até a suíte passar.

Esta é a evidência de que o teste consegue **detectar a quebra**, não apenas informar sucesso quando tudo está correto.

## 4. Ferramentas de qualidade — prática guiada

Execute os comandos a seguir **na pasta isolada do laboratório**, onde os testes não acessam banco, agentes nem serviços externos:

| Comando | Para que serve |
| --- | --- |
| `go test -v ./...` | Executa testes, mostrando os nomes e os resultados |
| `go test -count=1 ./...` | Repete os testes ignorando o cache de resultados de testes |
| `go vet ./...` | Procura classes conhecidas de erros suspeitos no código |
| `gofmt -l .` | Lista arquivos Go que precisam ser formatados |
| `go test -coverprofile=coverage.out ./...` | Instrumenta e registra cobertura de código |
| `go tool cover -func=coverage.out` | Exibe cobertura por função e total |

A cobertura ajuda a encontrar linhas ou blocos não exercitados, mas **100% de cobertura não significa 100% de correção**. Um teste pode executar uma linha sem verificar a saída ou as falhas que ela deve tratar.

Se o compilador suportar o detector de corridas na plataforma usada (e houver os pré-requisitos, como CGO quando necessário), execute opcionalmente:

```bash
go test -race ./...
```

`-race` detecta determinadas corridas de dados durante a execução dos caminhos testados; não garante ausência de problemas de concorrência em caminhos que não foram exercitados.

### Ler um resultado de teste

| Saída | Interpretação inicial | Próxima ação |
| --- | --- | --- |
| `ok` | O pacote foi testado com sucesso | Registre comando e ambiente |
| `FAIL` | Um teste falhou ou não compilou | Encontre nome do teste, mensagem e entrada |
| `[no test files]` | Aquele pacote não contém testes Go reconhecidos | Não trate isso como cobertura aprovada |
| `go: command not found` | Go indisponível naquele terminal | Confirme host/contêiner e PATH |
| Erro de módulo/dependência | Ambiente ou configuração não permite compilar | Confira `go.mod`, conectividade e instruções do projeto; não altere versões sem revisão |

## 5. Aplicando ao patchd: da leitura ao caso de teste

Com o laboratório funcionando, volte ao **clone do patchd** e ao mapa entregue no Módulo 3.

**Objetivo desta parte:** identificar uma função **já existente** e sugerir um teste útil para ela. Não precisamos editar ainda o repositório: a alteração real ficará para o Módulo 5, sob revisão.

Escolha preferencialmente algo sem efeito colateral: tratamento de strings, parser, comparação, normalização ou validação local **cujo contrato já esteja documentado**. Se não localizar uma função segura, registre a limitação e peça ao mantenedor que delimite uma issue apropriada.

### 5.1 Identifique o alvo e o contrato

Registre:

```text
Commit analisado:
Pacote:
Arquivo Go:
Nome real da função:
Contrato documentado ou teste existente:
Comportamento atual:
Cenário ainda não coberto:
Risco de alterar:
```

Localize testes próximos ao pacote, usando as pastas que **existirem** no seu checkout:

```bash
# Execute na raiz do patchd.
git ls-files '*_test.go'

# Substitua o nome pelo símbolo real identificado no código.
git grep -n 'NOME_REAL_DA_FUNCAO' -- '*.go'
```

### 5.2 Especifique um teste de regressão

Escreva o comportamento com entrada e saída concreta, sem inventar regras de negócio:

```text
Dado: [entrada sintética que reproduz uma condição]
Quando: [função real encontrada no código é executada]
Então: [resultado observável conforme contrato do projeto]
E: [nenhuma chamada privilegiada nem acesso externo é necessário]
```

Um **bom teste** falha quando o comportamento prometido deixa de existir; um teste fraco só confirma que «a função não entrou em pânico».

### 5.3 Execute apenas o pacote seguro, quando autorizado

Se o pacote tiver testes sem efeitos externos e as dependências estiverem disponíveis:

```bash
# Obtém a lista de pacotes reconhecidos pelo Go; pode requerer dependências.
go list ./...

# Use um caminho EXISTENTE retornado pelo comando anterior.
go test -v ./CAMINHO_REAL_DO_PACOTE
```

Não copie literalmente `CAMINHO_REAL_DO_PACOTE`: é um marcador a ser substituído. Se os testes do pacote invocarem serviços externos, primeiro prepare mocks, banco de teste ou configuração isolada conforme o projeto.

**Evite nesta etapa:** alterações de autorização, credenciais, entrega de jobs, reboot, atualização de SO, BIOS, persistência de segurança e instalação remota. Essas áreas exigem planejamento, testes de integração e revisão mais experiente.

## 6. Como registrar uma falha sem confundir fatos e suposições

Use o modelo abaixo. Não registre apenas «não funciona»:

```text
Título: Teste de [comportamento] em [pacote]
Commit: <hash>
Ambiente: <SO, arquitetura, versão Go>
Comando executado: <comando completo>
Esperado: <resultado a partir do contrato>
Obtido: <erro ou resultado observado>
Reprodução: <passos mínimos com dados fictícios>
Impacto conhecido: <confirmado / não avaliado>
Dependências externas: <nenhuma / laboratório configurado / não disponíveis>
Limitações: <o que não foi testado>
```

Se não souber se o defeito existe na implementação atual, registre como **hipótese a verificar**, nunca como bug comprovado. Não inclua tokens, URLs internos, nomes reais de máquinas, certificados privados, inventários ou qualquer dado restrito.

## 7. Checklist de qualidade para uma mudança futura

- [ ] O comportamento esperado é sustentado por requisito, documentação versionada ou teste existente.
- [ ] O cenário de erro foi considerado, e dados inválidos não geram efeitos indevidos.
- [ ] Há teste específico que falharia se o defeito retornasse.
- [ ] Os arquivos editados são formatados com `gofmt`.
- [ ] `go test` e `go vet` foram executados nos pacotes aplicáveis, ou a impossibilidade foi registrada.
- [ ] Nenhum teste depende de credenciais ou máquinas reais.
- [ ] O escopo é pequeno e a revisão é possível.
- [ ] Uma eventual mudança no contrato público será refletida em `docs/` junto com o PR.

## 8. Entrega e critérios de conclusão

Entregue ao mantenedor dois registros:

**A. Laboratório:** versão do Go, resultado de `go test -v ./...`, `go vet ./...`, `go tool cover -func=coverage.out` e descrição da regressão que você provocou e corrigiu. Não há percentual mínimo obrigatório neste treinamento.

**B. Proposta de teste no patchd:** commit, arquivo e função reais, contrato observado, um caso positivo e um negativo ou de fronteira, além da avaliação de risco. Se o teste não foi executado no código do patchd, escreva claramente **«não executado»**.

O módulo está concluído quando a pessoa sabe **criar, quebrar, reparar e explicar** um teste determinístico e propor um novo cenário para código realmente identificado, sem realizar operações privilegiadas.

## 9. Próxima etapa

No [**Módulo 5 — Primeira contribuição**](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao), transformaremos uma tarefa aprovada em branch, alteração mínima, testes, documentação e Pull Request. Até lá, consulte [Como contribuir](https://github.com/tasantiago/patchd/wiki/Como-contribuir) e [Primeiras issues](https://github.com/tasantiago/patchd/wiki/Primeiras-issues).

---

### Referências oficiais

- [Go: Add a test](https://go.dev/doc/tutorial/add-a-test)
- [Go Wiki: TableDrivenTests](https://go.dev/wiki/TableDrivenTests)
- [Go Blog: Using Subtests](https://go.dev/blog/subtests)
- [Go: comando `go test`, `go vet` e cobertura](https://pkg.go.dev/cmd/go)
- [Código e documentação do patchd](https://github.com/tasantiago/patchd)
- [Testes e qualidade na Wiki](https://github.com/tasantiago/patchd/wiki/Testes-e-qualidade)

## Exemplo prático adicional — teste simples em tabela

```go
package example

import "testing"

func temEvidenciaValida(fonte string, sucesso bool) bool {
    return fonte != "" && sucesso
}

func TestTemEvidenciaValida(t *testing.T) {
    casos := []struct { fonte string; sucesso, esperado bool }{
        {"wua", true, true},
        {"", true, false},
        {"apt", false, false},
    }
    for _, c := range casos {
        if obtido := temEvidenciaValida(c.fonte, c.sucesso); obtido != c.esperado {
            t.Errorf("fonte=%q: obtido %v, esperado %v", c.fonte, obtido, c.esperado)
        }
    }
}
```

Esse é um **exemplo didático**, não uma função do patchd nem regra suficiente de compliance. O desenvolvedor deve aprender a escrever caso de sucesso, falha e ausência de evidência; na aplicação real, o contrato de dados pode exigir outras verificações. Execute `go test ./...` somente na pasta/módulo Go confirmado no projeto e registre eventuais falhas anteriores à mudança.
