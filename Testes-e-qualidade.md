# Testes e qualidade

**Para quem já domina a jornada do dispositivo:** esta página aprofunda ferramentas de teste. A [Trilha Júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior) prioriza a compreensão do patchd; testes em Go podem ser estudados aqui como aprofundamento opcional.

Um PR é mais seguro quando demonstra o problema antes da mudança e o resultado depois. Nossa proposta de padrão de contribuição inclui **teste de comportamento**, **teste negativo** e **explicação do risco**.

## Camadas de teste

| Camada | O que validar | Exemplo |
| --- | --- | --- |
| Unidade | Parser, comparador, regra pura | 'a versão X é maior que Y segundo dpkg?' |
| Componente | Handler/repositório sem SO real | 'uma rota rejeita credencial de outra máquina?' |
| Integração | PostgreSQL ou protocolo, em laboratório | 'duas instâncias não entregam a mesma campanha?' |
| Plataforma | Runtime real em VM/host de testes | 'WUA encontra a atualização esperada?' |
| Regressão | Bug encontrado e corrigido | 'a mesma entrada não provoca erro novamente' |
| Segurança | Caminhos negados | 'job adulterado não executa' |

## Comandos iniciais

No ambiente compatível:

```bash
gofmt -l ./cmd ./internal
go test ./...
go vet ./...
go build -o bin/ ./cmd/...
```

`gofmt -l` lista arquivos fora de padrão, mas não altera nada. Use `gofmt -w` somente nos arquivos Go que alterou. Confira os workflows em `.github/workflows/` e os scripts de segurança antes de afirmar que uma checagem já é executada pela CI.

## Modelo de um teste de bug

```text
Dado: entrada específica que reproduz o defeito
Quando: a função/rota é chamada
Então: resultado esperado, mensagem/estado e ausência de efeitos não autorizados
```

## Definição de pronto para PR

- [ ] Problema e solução descritos sem ambiguidade.
- [ ] Teste existente mantido; teste novo cobre comportamento novo.
- [ ] Verificações aplicáveis executadas e registradas.
- [ ] Testes relevantes em SO/arquitetura ou limitação declarada.
- [ ] Segurança, compatibilidade e migrações consideradas.
- [ ] Documentação versionada alterada se o contrato mudou.

Falha de ambiente não deve ser escondida: informe nome do teste, pré-requisito faltante e como reproduzir.

## Exemplo prático: uma sequência reproduzível para PR Go

```bash
git rev-parse --short HEAD
git diff --check
go version
go test ./...
go vet ./...
```

**Pré-condição:** executar dentro do módulo Go apropriado; em monorepos com vários `go.mod`, a raiz pode não ser um módulo. **Resultado esperado:** sem erros nos comandos; se um teste já falhava antes, registre a falha no commit base. Não “conserte” teste desativando sua asserção. Cobertura é informação complementar, não prova isolada de correção.
