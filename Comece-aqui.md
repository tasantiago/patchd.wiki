# Comece aqui — seu primeiro contato com o patchd

Este guia é para quem nunca viu o código. Ao final, você deverá conseguir explicar os componentes, preparar o ambiente e propor uma mudança pequena — **sem executar nenhuma operação na frota de produção**.

## 1. Entenda o objetivo

Leia o [README](https://github.com/tasantiago/patchd/blob/main/README.md). Depois, responda com suas palavras:

- Qual dado é coletado pelo agente?
- Quem autoriza e agenda as ações?
- Por que um patch instalado pode ainda exigir reinicialização?
- Por que a fonte e o instante de coleta importam?

Se alguma resposta não estiver clara, leia [Visão geral](https://github.com/tasantiago/patchd/wiki/Visao-geral-do-projeto) e [Fluxos principais](https://github.com/tasantiago/patchd/wiki/Fluxos-principais).

## 2. Prepare as ferramentas

- Git com acesso ao repositório.
- Docker Engine e o plugin Docker Compose no host de desenvolvimento Linux, ou ambiente Linux compatível (por exemplo, WSL2 com Docker corretamente configurado).
- Editor com suporte a Go, como VS Code com a extensão Go.
- Familiaridade básica com terminal, branches e commits. O toolchain do projeto é preparado no container; a versão declarada no `go.mod` é **Go 1.27.3** na revisão consultada.

Veja o passo a passo em [Ambiente de desenvolvimento](https://github.com/tasantiago/patchd/wiki/Ambiente-de-desenvolvimento).

## 3. Descubra o mapa do código

Comece por `README.md`, `go.mod`, `cmd/`, `internal/` e `docs/`. Não tente ler todos os arquivos em sequência. Escolha um fluxo específico: **check-in**, **scan**, **job rescan** ou **listagem do painel**. Identifique a entrada, a camada de regra, a persistência e o teste desse fluxo.

## 4. Rode verificações seguras

Dentro do container de desenvolvimento:

```bash
go version
go build -o bin/ ./cmd/...
go test ./...
```

Os testes podem exigir dependências adicionais (como banco temporário) e alguns podem depender do SO. Se houver falha, registre o comando, a mensagem e o sistema em vez de alterar código até 'ficar verde'.

## 5. Faça a primeira contribuição

Escolha uma issue com escopo fechado, de preferência **documentação, testes de parser, mensagem de erro ou comportamento reproduzível**. Registre o comportamento atual, o esperado, um teste e o resultado. Abra PR pequeno seguindo [Como contribuir](https://github.com/tasantiago/patchd/wiki/Como-contribuir).

### Verificação antes do primeiro PR

- [ ] Não copiei dados ou credenciais reais.
- [ ] Entendi qual requisito e qual teste serão afetados.
- [ ] Executei formatação e testes pertinentes.
- [ ] Meu PR explica como reproduzir e validar.
- [ ] Não alterei jobs ou operações privilegiadas sem revisão.

**Depois:** [Trilha júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior) ou [Trilha pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno).

## Primeira atividade em 15 minutos (sem instalar nada)

```bash
git clone https://github.com/tasantiago/patchd.git
cd patchd
git rev-parse --short HEAD
git ls-files 'README.md' 'docs/**' 'cmd/**' | head -50
```

**O que registrar:** commit, documentos encontrados e localização dos programas Go. Se o clone falhar por rede ou permissão, peça acesso ou use a cópia institucional aprovada; não reutilize um ZIP de procedência incerta.

Depois escolha seu caminho no [Índice de exemplos práticos](https://github.com/tasantiago/patchd/wiki/Exemplos-praticos). Ele separa comandos somente de leitura, cenários didáticos e procedimentos que exigem homologação.
