# Trilha júnior · Módulo 2 — Ambiente de desenvolvimento

> **Público:** desenvolvedores júnior e novos colaboradores.  
> **Pré-requisito:** [Módulo 1 — Primeiro contato](https://github.com/tasantiago/patchd/wiki/Trilha-junior-01-Primeiro-contato).  
> **Objetivo:** preparar um ambiente de laboratório, verificar o Docker Compose, compilar o código Go e executar as verificações iniciais, registrando o resultado.  
> **Limite de segurança:** **não** instalar o agente em máquinas reais, vincular o laboratório à infraestrutura corporativa nem executar jobs de atualização, reinicialização ou firmware.

## Resultado esperado

Ao finalizar o módulo, você deve ter: uma cópia do código com o commit identificado; um container de desenvolvimento iniciado; comandos de compilação e testes executados ou falhas documentadas; conhecimento de como encerrar o ambiente.

**Nota de versão:** o material desta Wiki foi preparado com base na configuração anteriormente examinada na branch `main` (22–23/10/2026). O repositório evolui: **leia o `README.md`, `go.mod` e `docker-compose.yml` do commit clonado antes de executar qualquer comando**. Não foi possível validar novamente a branch pública durante a preparação desta edição. Os comandos abaixo são o procedimento documentado de laboratório, não garantia de execução na revisão atual.

## 1. Entenda o que vamos iniciar

O projeto usa um ambiente de desenvolvimento com Docker Compose, que na revisão documentada continha o serviço `dev`, com toolchain Go. O container de desenvolvimento **não é** o mesmo que iniciar o servidor operacional ou implantar agentes. O arquivo `docker-compose.yml` é a referência definitiva para o comportamento de cada serviço.

Fluxo de trabalho:

```mermaid
flowchart LR
    Git["Código clonado no host"] --> C["Container dev"]
    C --> B["go build"]
    C --> T["go test / go vet"]
    B --> R["Resultados de validação"]
    T --> R
```

O container é um ambiente **de trabalho**, não um sandbox absoluto. Volumes montados podem dar acesso aos arquivos do host: confira os mounts antes de subir o Compose.

## 2. Pré-requisitos

| Ferramenta | Para que serve | Como verificar |
| --- | --- | --- |
| Git | Baixar e versionar o código | `git --version` |
| Docker Engine / Docker Desktop | Executar o container local | `docker version` |
| Docker Compose v2 | Ler e iniciar serviços do projeto | `docker compose version` |
| Linux ou Ubuntu no WSL2 | Executar os comandos deste roteiro | `uname -s` e `id -u` |
| Editor de código | Ler e editar Go/Markdown | VS Code ou outro de sua preferência |

**Windows:** o caminho recomendado para este guia é **Windows + WSL2 (Ubuntu) + Docker Desktop com integração WSL habilitada**. Abra um terminal Ubuntu para executar os comandos Linux deste módulo. Em PowerShell, você pode começar verificando:

```powershell
wsl --status
wsl --list --verbose
```

No Docker Desktop, confira **Settings → Resources → WSL Integration** e habilite a distribuição usada no projeto. Dentro do Ubuntu, execute `docker version` e `docker compose version` para validar a integração. Se ainda não estiver instalado, siga a documentação oficial do Docker (links no final); não misture Docker Engine instalado dentro do Ubuntu com o Engine do Docker Desktop sem necessidade.

**Linux nativo:** confirme que o usuário consegue falar com o daemon Docker usando `docker version`. Evite aplicar permissões amplas ou executar o editor como root para contornar problemas de acesso.

## 3. Clonar e identificar a revisão

Em **Ubuntu/WSL2 ou Linux**, use uma pasta pessoal para o projeto. Exemplo:

```bash
mkdir -p "$HOME/projetos"
cd "$HOME/projetos"
git clone https://github.com/tasantiago/patchd.git
cd patchd
git status --short
git rev-parse --short HEAD
```

Interpretação:

- Se `git status --short` não imprimir nada, não há modificações locais detectadas.
- `git rev-parse --short HEAD` mostra a revisão que você vai compilar: registre-a para relacionar o resultado ao código exato.
- Se o clone falhar, resolva rede/acesso/Git primeiro. Isso ainda **não** é problema no código Go.

Faça uma leitura inicial, sem instalar nada:

```bash
sed -n '1,100p' README.md
sed -n '1,45p' go.mod
sed -n '1,180p' docker-compose.yml
```

**O que procurar:** versão requerida pelo módulo Go; serviços do Compose; volumes montados; variáveis necessárias; diretórios de compilação e instruções específicas do README. Se o projeto alterar esses caminhos, ajuste o roteiro em vez de executar comandos cegamente.

## 4. Preparar a configuração local do Compose

Na configuração usada como referência para esta Wiki, o Compose utiliza `UID` e `GID` do Linux e monta itens do `$HOME` do desenvolvedor, inclusive `~/.gitconfig` e itens ligados a SSH. Por isso, **inspecione as montagens** antes de iniciar o container. Nunca conceda ao container acesso a chaves de produção desnecessariamente.

Antes de criar o `.env`, verifique se ele já existe:

```bash
ls -la .env .env.example 2>/dev/null || true
```

**Somente se o `.env` ainda não existir** e o Compose do seu commit ainda exigir `UID`/`GID`, crie um arquivo mínimo:

```bash
umask 077
printf 'UID=%s\nGID=%s\n' "$(id -u)" "$(id -g)" > .env
```

> Não sobrescreva um `.env` pré-existente: pode conter configurações importantes. O `.env` é local e não deve ser enviado a um Pull Request. Se houver `.env.example` ou procedimento atualizado no README, **prefira a configuração indicada pelo próprio repositório**.

Confira a montagem de Git:

```bash
if [ -d "$HOME/.gitconfig" ]; then
    echo 'ATENÇÃO: ~/.gitconfig é um diretório; revise antes de iniciar o Compose.'
else
    echo 'Verificação OK: ~/.gitconfig não é diretório.'
fi
```

Na configuração anteriormente observada, o Compose espera um **arquivo** `~/.gitconfig`. Se ele não existir, crie-o com `touch "$HOME/.gitconfig"` (apenas quando o caminho estiver ausente) ou configure o Git normalmente; se for um diretório, **não apague automaticamente**, pois ele pode conter dados importantes — investigue a causa.

**Valide o Compose antes de subir os containers:**

```bash
docker compose config --quiet
docker compose config --services
```

O primeiro comando verifica a configuração; o segundo informa os serviços efetivos. Se `dev` não aparecer, **pare e consulte o Compose da versão clonada**. A saída completa de `docker compose config` pode conter variáveis sensíveis; não publique sem revisão.

## 5. Iniciar o container de desenvolvimento

Se o Compose foi validado e apresenta o serviço `dev`, execute:

```bash
docker compose up -d --build dev
docker compose ps
```

`up -d --build` constrói a imagem e inicia o serviço em segundo plano. O projeto pode precisar de acesso à internet para baixar imagens ou dependências. Se ocorrer uma falha, veja a mensagem de erro; isso **não prova** que a aplicação Go esteja quebrada.

Abra o terminal do serviço:

```bash
docker compose exec dev zsh
```

Se não existir `zsh`, confira o `Dockerfile` e o comando/shell configurado; não suponha que toda imagem tenha o mesmo shell. Para investigar o estado sem executar código do agente:

```bash
docker compose ps
docker compose logs --tail=60 dev
```

> **Segurança:** mesmo em laboratório, logs podem carregar tokens ou dados internos. Revise antes de anexar a uma issue pública.

## 6. Primeira compilação Go

Os comandos deste bloco são executados **dentro do container `dev`**, na pasta de código que o Compose mapeia. Confira a localização antes de compilar:

```bash
pwd
ls
cat go.mod | head -25
go version
go env GOMOD GOOS GOARCH
```

- `go version` informa o compilador efetivo do container.
- `go env GOMOD` deve indicar o arquivo `go.mod` do projeto (e não `/dev/null`).
- `GOOS` e `GOARCH` indicam a plataforma da compilação. Um build Linux **não comprova** compatibilidade com Windows/macOS.

Compile os comandos disponíveis para a plataforma atual:

```bash
go build -o bin/ ./cmd/...
```

Se o build falhar, registre a mensagem exata e o `git rev-parse --short HEAD` em vez de editar códigos aleatoriamente. A falha pode ser de dependência, configuração, toolchain ou uma regressão de código; é preciso investigá-la.

### 6.1 Por que não instalar o agente nesta aula?

Compilar um executável e instalar um serviço com permissões elevadas são atividades diferentes. Esta aula se limita a compilar e validar o código: **não rode instaladores, serviços persistentes ou jobs contra máquinas reais**.

## 7. Testes básicos e análise estática

Ainda dentro do `dev`:

```bash
go test ./...
go vet ./...
```

`go test ./...` tenta executar os testes dos pacotes Go alcançados pelo padrão `./...`. Alguns testes de integração podem exigir serviços ou configurações adicionais; se falharem, **separe falha do ambiente de defeito de código**. `go vet ./...` verifica padrões suspeitos no código, mas não substitui testes e revisão.

Para diagnosticar sem compartilhar dados secretos:

```bash
git rev-parse --short HEAD
go version
go env GOOS GOARCH
docker compose version
```

Registre para cada comando: **executado / passou / falhou / não executado**, com motivo resumido. Não marque testes que não rodaram como aprovados.

## 8. Desligar com segurança

Saia do shell do container (`exit`) e, no terminal Linux do **host**, faça:

```bash
docker compose down
```

Esse comando remove os containers e redes do projeto, mas normalmente preserva volumes nomeados. **Não use `docker compose down -v`** neste módulo: a opção `-v` solicita remover volumes e pode destruir dados do laboratório.

## 9. Diagnóstico — problemas mais comuns

| Sintoma | O que verificar primeiro | Próximo passo seguro |
| --- | --- | --- |
| `docker: command not found` | Docker não instalado ou integração WSL desativada | Corrigir instalação/integração; rodar `docker version` |
| Docker daemon indisponível | Docker Desktop/Engine parado ou sem acesso | Iniciar serviço e validar acesso, sem usar `sudo` de forma indiscriminada |
| Erro em `docker compose config` | Variáveis ou volumes do compose não resolvidos | Ler Compose e `.env.example`; revisar paths |
| `~/.gitconfig` é um diretório | Bind mount aponta para tipo inesperado | Investigar e preservar o conteúdo; não excluir automaticamente |
| `dev` não existe | O Compose mudou desde esta Wiki | Usar nome de serviço efetivo e atualizar documentação |
| `docker compose exec` falha | Serviço não iniciado / saiu | `docker compose ps` e `docker compose logs --tail=60 dev` |
| `go env GOMOD` aponta a outro local | Shell fora da pasta do projeto | Consultar `pwd`, volumes e `go.mod` |
| `go build` falha | Versão do Go, dependências ou erros do código | Copiar erro e anotar commit; não adulterar dependências para esconder falha |
| `go test` falha | Teste unitário vs. teste de integração; dependência de laboratório | Registrar o nome e investigar o requisito e o setup do teste |

## 10. Registro mínimo de execução

Para uma Issue de diagnóstico ou comentário em PR, use este modelo **sem nomes de máquina, IPs internos, tokens, senhas ou logs brutos não revisados**:

```text
Módulo: 2 — Ambiente de desenvolvimento
Host: Ubuntu/Linux ou Ubuntu no WSL2
Commit: <saída de git rev-parse --short HEAD>
Docker Compose: <versão>
Go: <versão dentro de dev>
Compose config: passou | falhou | não executado
Container dev: iniciou | falhou | não executado
Build: passou | falhou | não executado
Testes: passaram | falharam | não executados
Vet: passou | falhou | não executado
Erro resumido (se houver): <sem segredos>
```

## 11. Critérios para concluir o módulo

- [ ] Sei dizer por que usamos o container `dev` antes de instalar componentes do sistema.
- [ ] Identifiquei o commit, a versão Go exigida pelo projeto e os serviços do Compose.
- [ ] Revisei os volumes e não expus credenciais corporativas ao container.
- [ ] Validei o Compose e tentei iniciar o serviço `dev`.
- [ ] Executei `go build`, `go test` e `go vet` **ou documentei claramente por que algum deles não pôde ser executado**.
- [ ] Sei encerrar o ambiente com `docker compose down`.
- [ ] Consigo comunicar uma falha com contexto suficiente para outra pessoa reproduzi-la.

**Próximo módulo:** [Módulo 3 — Entendendo o código Go](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go).

---

### Fontes de referência

- [patchd — README](https://github.com/tasantiago/patchd/blob/main/README.md), [go.mod](https://github.com/tasantiago/patchd/blob/main/go.mod) e [docker-compose.yml](https://github.com/tasantiago/patchd/blob/main/docker-compose.yml) — sempre utilizar a revisão clonada.
- [Docker — `docker compose up`](https://docs.docker.com/reference/cli/docker/compose/up/).
- [Docker — WSL2 e Docker Desktop](https://docs.docker.com/desktop/features/wsl/).
- [Go — documentação de introdução](https://go.dev/doc/tutorial/getting-started).
- [Ambiente de desenvolvimento — versão resumida](https://github.com/tasantiago/patchd/wiki/Ambiente-de-desenvolvimento).

## Exemplo prático adicional — diagnóstico da instalação local

```bash
git status --short
go version
docker compose version
# Se e somente se a revisão trouxer um Compose aplicável:
docker compose config --quiet
docker compose config --services
```

**Resultado esperado:** ferramentas identificadas e, quando houver Compose, configuração válida. `docker compose config` não inicia containers. Se `go version` não existir, instale o Go aprovado pelo projeto; se falhar a resolução de variáveis do Compose, consulte a documentação sem publicar segredos. Registre versão e commit antes de pedir ajuda.
