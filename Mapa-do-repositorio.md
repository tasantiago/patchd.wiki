# Mapa do repositório

Os diretórios abaixo foram **observados na raiz** da branch `main` consultada em 22/10/2026. A tabela explica como usá-los para navegar; ela não substitui a inspeção dos arquivos reais.

| Local | Por onde começar |
| --- | --- |
| `README.md` | Propósito e comandos iniciais de desenvolvimento |
| `go.mod`, `go.sum` | Módulo, versão do Go e dependências |
| `cmd/` | Procure os pontos de entrada dos binários, flags e comandos |
| `internal/` | Procure implementações internas e testes; `internal/api` é citado na documentação |
| `packages/` | Inspecione o conteúdo antes de presumir finalidade ou interfaces |
| `docs/` | Requisitos, operação, ameaças, fontes oficiais e matriz de rotas |
| `deploy/` | Arquivos e scripts de operação do servidor; não execute em produção para testar PR |
| `.docker/` | Suporte ao ambiente de desenvolvimento e exemplos locais |
| `.github/workflows/` | Workflows existentes: abra e leia antes de assumir quais verificações são executadas |
| `scripts/` e `zap/` | Ferramentas auxiliares / segurança: confira o propósito de cada script antes de rodar |
| `docker-compose.yml`, `Dockerfile.dev` | Definição do container de desenvolvimento |

## Como localizar uma funcionalidade

**Exemplo: quero alterar o check-in.**

1. Na especificação, procure `check-in` e os requisitos pertinentes.
2. Procure a rota `POST /api/v1/agent/checkin` na [matriz de rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).
3. Use busca do editor por `/api/v1/agent/checkin` e por `checkin`.
4. Leia handler, validações, regras de domínio, operações no banco e testes associados.
5. Crie um teste de regressão que demonstre a alteração antes de refatorar o fluxo.

Com terminal Unix dentro da árvore de código:

```bash
git grep -n 'checkin'
git grep -n 'TestMatrizDeRotas'
find cmd internal -name '*_test.go' | head -50
```

## Dica para quem está começando

Não trate nome de pasta como garantia da arquitetura. Sempre encontre a **chamada real** no código e identifique os efeitos colaterais: banco, arquivo, rede, serviço, reinício ou instalação.

**Aula orientada:** [Módulo 3 — Inventário e fontes de dados](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go) explica como uma informação nasce na fonte do SO e chega ao servidor. Para rastrear código com maior profundidade, consulte a [Trilha Pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno).

## Exemplo prático: mapa baseado no checkout (não em nomes presumidos)

```bash
git rev-parse --short HEAD
git ls-files | grep -E '(^|/)(cmd|internal|pkg|docs|deploy)/|(^|/)go\.mod$' | head -120
```

Classifique os arquivos retornados em cinco colunas: **entrada**, **domínio**, **persistência**, **interface**, **testes**. Marque como **não identificado** onde não houver evidência. As pastas citadas são filtros de busca, não uma declaração de que existem no commit.
