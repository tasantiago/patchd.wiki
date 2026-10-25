# Layout — Aula 1: mapeamento da interface existente

[Voltar ao módulo de layout](https://github.com/tasantiago/patchd/wiki/Modulo-edicao-de-layout)

## 1. A investigação começa no código, não no CSS

O patchd tem API, painel web e regras de autorização descritos na documentação anterior. Contudo, não é seguro presumir uma biblioteca de componentes específica. O objetivo é descobrir a implementação **na revisão do colaborador** e montar um mapa confiável.

### 1.1. Preparar uma branch sem alterar produção

```bash
git clone https://github.com/tasantiago/patchd.git
cd patchd
git rev-parse --short HEAD
git status --short
git switch -c docs/mapear-interface
```

O clone não inicia servidor ou agente. Se já estiver trabalhando em uma cópia local, não faça outro clone: registre o commit e crie uma branch a partir da base combinada com o mantenedor.

### 1.2. Descobrir a tecnologia

```bash
# Listar arquivos candidatos sem pressupor um framework.
git ls-files | grep -Ei '(^|/)(web|ui|frontend|views|templates|static|assets)/|package.json$|vite.config|\.html$|\.css$|\.scss$|\.tsx$|\.jsx$|\.vue$|\.svelte$' | head -120

# Identificar bibliotecas e comandos existentes.
git ls-files | grep -E '(^|/)(package.json|go.mod|Makefile|Dockerfile.*|.*\.html)$' | head -100

# Localizar navegação, handlers HTML, assets e renderização.
git grep -n -E 'html/template|embed.FS|http.FileServer|text/html|<main|<nav|stylesheet|/static|/assets' -- '*.go' '*.html' '*.js' '*.ts' '*.tsx' '*.css' 2>/dev/null | head -120
```

**Como interpretar:** `package.json` pode indicar um build de frontend; templates `*.html` e `html/template` sugerem renderização no servidor; `embed.FS` pode indicar arquivos incorporados ao binário. Essas são **pistas**, não provas. Abra o arquivo e siga as chamadas até a rota HTTP real.

No PowerShell, os equivalentes para descobertas rápidas são:

```powershell
git ls-files | Select-String -Pattern 'web|frontend|templates|\.html$|\.css$|package.json$'
git grep -n 'html/template'
git grep -n 'http.FileServer'
```

### 1.3. Construir um mapa de uma tela

Escolha uma tela de **consulta** que exista no checkout (por exemplo, listagem de estações, se implementada). Preencha:

| Evidência | Onde anotar |
| --- | --- |
| Commit | `git rev-parse --short HEAD` |
| URL/rota HTML | Arquivo e registro da rota |
| Handler/entrypoint | Função encontrada |
| Template ou componente | Caminho real no repositório |
| CSS e ícones | Arquivos efetivamente importados |
| Fonte de dados | Endpoint/tipo de resposta localizado |
| Checagem de permissão | Middleware/handler do servidor |
| Testes | Arquivos `*_test.go` ou testes de UI existentes |

Não confunda esconder um botão na interface com proteger a operação: o servidor deve continuar impedindo a chamada sem autorização.

## 2. Entender o fluxo de dados da tela

Exemplo conceitual de uma listagem:

```text
Navegação → rota HTML → carregamento de dados → resposta API
→ estado da tela → tabela / empty state / mensagem de erro
```

Mapeie ao menos os estados `carregando`, `sucesso com itens`, `sucesso sem itens`, `sem permissão`, `falha de rede`, `dado parcial/desatualizado` (quando esse estado existir no contrato). Uma interface que mostra `0 máquinas` quando a API falha pode levar o operador a tomar decisões erradas.

### 2.1. Ferramentas do navegador

No ambiente **de homologação** ou com dados sintéticos:

1. Abra DevTools → Elements/Inspector para localizar classes e semântica.
2. Abra Network, recarregue a página e identifique requisições e códigos HTTP.
3. Observe se os dados são renderizados pelo servidor ou buscados pelo navegador.
4. Confirme o comportamento quando recebe `401`, `403`, `404`, `500` e timeout (sem chamar sistemas reais).
5. Registre se o conteúdo é exibido por texto seguro ou se há construção de HTML a partir de entradas não confiáveis.

**Não publique HAR, cookies, bearer tokens ou capturas com nomes/IPs de dispositivos reais.**

## 3. Exercício guiado

**Demanda:** o usuário não entende se a tabela está vazia porque não há dispositivos ou porque a API falhou.

- Localize a tela e o serviço de dados.
- Descreva a forma real da resposta sem inventar JSON.
- Proponha textos para os três estados: vazio legítimo, erro de carregamento e dado desatualizado.
- Identifique onde os testes devem provar essas distinções.
- Entregue apenas o mapa e a proposta; nenhuma implementação é obrigatória nesta aula.

## 4. Critérios de conclusão

- [ ] Registrei o commit e o framework/forma de renderização com evidência de arquivos.
- [ ] Identifiquei o caminho tela → dados → autorização no servidor.
- [ ] Sei listar os estados vazios, de erro e de acesso negado.
- [ ] Sei quais arquivos editar sem mexer na regra de negócio.
- [ ] Não compartilhei dados do ambiente real.

**Próxima:** [Aula 2 — Componentes e design visual](https://github.com/tasantiago/patchd/wiki/Layout-02-Componentes-e-design-visual).

## Prática guiada A — localizar uma tela sem conhecer o framework

Execute no **PowerShell**, na raiz do clone, sem iniciar serviços:

```powershell
$commit = git rev-parse --short HEAD
Write-Host "Revisão analisada: $commit"

# Somente caminhos versionados, sem varredura fora do repositório.
git ls-files | Select-String -Pattern '(^|/)(web|frontend|ui|templates|static|assets)/|package\.json$|\.html$|\.css$|\.tsx$'

git grep -n -i -e 'inventario' -e 'inventory' -- '*.go' '*.html' '*.tsx' '*.jsx' '*.js'
```

**Resultado esperado:** uma lista de caminhos e, possivelmente, linhas associadas à interface. Uma busca vazia **não** significa que a tela não exista: os textos podem ser internacionalizados ou gerados por templates.

**Se falhar:** confira `git status`, a pasta atual (`Get-Location`), os tipos de arquivos (`git ls-files`) e procure nomes de rotas ou chamadas HTTP. Não crie estrutura React/Vue apenas com base em exemplos desta Wiki.

### Ficha preenchida — exemplo fictício

```text
Commit: 0123456 (fictício)
Tela: Inventário > Equipamentos (nome ilustrativo)
Entrada HTTP: /api/exemplo/equipamentos (rota ILUSTRATIVA)
Componente: CAMINHO_A_CONFIRMAR
Estado vazio: exibido quando a lista tem zero itens
Estado erro: ainda não documentado
Risco da alteração: apresentação confundir falha com lista vazia
Próximo passo: verificar contrato HTTP e testes do componente
```

Substitua todos os campos fictícios por fatos observados no seu checkout. A ficha não é evidência do estado atual do projeto.

## Prática guiada B — rastrear um texto até a origem

1. Escolha um rótulo que apareça na tela real, como o título de uma coluna.
2. Pesquise o texto por `git grep -n -F 'TEXTO_EXATO_DA_TELA'`.
3. Se houver correspondência, abra o arquivo; veja quem o importa/chama e de onde vêm as propriedades.
4. Se não houver, identifique os arquivos de tradução e a rota HTTP que alimenta a tela.
5. Anote: **onde a informação nasce, onde é transformada e onde aparece**.

Não inclua respostas de API com nomes de usuários, endereços ou tokens na Issue pública.
