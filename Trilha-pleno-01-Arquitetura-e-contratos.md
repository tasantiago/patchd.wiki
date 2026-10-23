# Trilha pleno — Módulo 1: Arquitetura e contratos entre componentes

> **Nível:** pleno | **Pré-requisitos:** trilha júnior concluída ou equivalência demonstrada.  
> **Objetivo:** desenhar, explicar, validar e revisar um fluxo entre agente, servidor e persistência, antes de modificar o sistema.  
> **Estudo de caso:** check-in de agente.  
> **Tipo de atividade:** leitura do projeto + laboratório isolado em Go (sem acesso a endpoints reais).

**Atenção à evidência:** os detalhes deste estudo de caso são um roteiro didático. Não presuma nomes de pacotes Go, structs, respostas HTTP ou contratos reais; confirme-os no commit analisado. Os documentos `docs/requisitos.md`, `docs/rotas.md`, `docs/fontes-de-verdade.md` e `docs/seguranca.md` são referências no repositório; a implementação e os testes da revisão analisada prevalecem na verificação do que já funciona.

## 1. O que muda do júnior para o pleno?

Na trilha júnior, a pessoa consegue localizar funções, alterar código de baixo risco e criar testes. Na trilha pleno, espera-se que ela consiga **justificar uma mudança entre camadas** e responder:

- Quem é responsável por receber, autenticar, validar e persistir os dados?
- O que pode falhar e como a falha aparece para os outros componentes?
- O que acontece quando duas versões diferentes do sistema se comunicam?
- Que mudanças exigem testes negativos, migrations ou atualização de documentação?
- Como comprovar a conclusão sem depender apenas de log ou `exit code`?

## 2. Visão conceitual

```mermaid
sequenceDiagram
  participant Ag as patchd-agent
  participant Api as patchd-server / API
  participant Db as PostgreSQL
  Ag->>Api: check-in (autenticação e dados)
  Api->>Api: autenticar, validar e aplicar regras
  Api->>Db: persistir em transação quando necessário
  Db-->>Api: sucesso ou falha
  Api-->>Ag: resposta HTTP
```

O diagrama não define detalhes da implementação. Por exemplo, não se deve concluir dele que o campo `agent_id`, um cabeçalho de autenticação ou um determinado status HTTP já existe.

**Princípio:** o agente coleta e executa; o servidor decide. O banco é uma dependência de persistência, não o autor de decisões de segurança.

## 3. Investigue a revisão real antes de desenhar uma mudança

A partir de um clone **não conectado a produção**, registre o commit-base:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' '*_test.go' | head -100
```

Busque referências ao fluxo e confira os testes (o termo exato pode variar):

```bash
git grep -n -i 'checkin\|check-in' -- '*.go' docs || true
git grep -n '/api/v1/agent/checkin' -- '*.go' docs || true
git grep -n 'httptest\|Test.*Check' -- '*_test.go' || true
```

**Tarefa de leitura:** trace, sem supor o nome de nenhuma função: ponto de entrada → autenticação → validação → regra → armazenamento → resposta. Quando um passo não aparecer no código, registre "não localizado" com o comando usado. Não substitua evidência por suposição.

## 4. Identifique as fronteiras de confiança

| Fronteira | Pergunta obrigatória | Risco a observar |
| --- | --- | --- |
| Agente → API | Como a identidade é verificada? | Confiança indevida em um ID informado pelo cliente |
| API → regra de domínio | Como entradas e permissões são validadas? | Requisições malformadas ou ações fora de escopo |
| API → PostgreSQL | Qual transação garante consistência? | Atualização parcial, dupla gravação, falha concorrente |
| Servidor → agente | Como são controladas versões e capacidades? | Comando incompatível, resposta mal interpretada |
| Código → logs/métricas | Que dados podem ser observados? | Exposição de tokens, inventários e informações internas |

**Nunca** trate um identificador fornecido no corpo de uma requisição como autenticação suficiente. O laboratório anexo simula uma identidade já autenticada no contexto do handler; não implementa autenticação de produção.

## 5. Documente o contrato com precisão

Antes de alterar um endpoint, preencha a ficha abaixo **com dados comprovados pela revisão analisada**:

| Aspecto | O que registrar | Evidência necessária |
| --- | --- | --- |
| Rota e método | Método, caminho, versão e consumidores | Declaração de rota e testes |
| Identidade | Mecanismo de autenticação e associação ao agente | Middleware, handler e testes negativos |
| Requisição | Campos, tipos, obrigatoriedade, limites, versão | Tipos Go e validações |
| Resposta | Status HTTP e payload de sucesso/erro | Handler e testes |
| Persistência | Tabelas, transação e invariantes de integridade | Código de acesso ao banco e migrations |
| Compatibilidade | O que cliente/servidor antigos fazem com campos novos | Testes de versões e documentação |
| Observabilidade | Logs e métricas autorizados, sem segredos | Código e revisão de segurança |

Os seguintes cenários são **hipóteses de teste**, não declarações do comportamento da API atual:

1. Requisição válida e autenticada → processamento bem-sucedido.
2. Requisição sem identidade autenticada → operação negada.
3. Identidade autenticada divergente do alvo informado → operação negada.
4. JSON malformado/campo inesperado → rejeição controlada.
5. PostgreSQL indisponível → ausência de confirmação falsa de persistência.
6. Entrega repetida → comportamento documentado e consistente.
7. Agente de versão anterior → resposta compatível ou falha explícita, nunca execução silenciosa incompatível.

Se o código ainda não especificar um caso, documente a lacuna e leve-a à revisão técnica antes de propor a implementação.

## 6. Contratos não são apenas JSON

Um contrato inclui **semântica e tempo**, além dos campos serializados. Exemplos de perguntas de projeto:

- A resposta significa que o servidor **recebeu**, **validou** ou **persistiu** os dados?
- O servidor pode aceitar um check-in e rejeitar inventário no mesmo ciclo?
- Existe garantia de ordenação ou dados antigos podem sobrescrever coletas novas?
- Um agente pode retransmitir uma requisição após timeout sem criar duplicatas?
- Há limites de tamanho, tempo e taxa para evitar abuso de recursos?
- A hora informada pelo agente é confiável? O servidor registra sua própria hora?

Não invente as respostas. Localize a implementação atual ou proponha uma decisão registrada em uma ADR.

## 7. Evolução segura do contrato

Ao propor a inclusão de um novo campo, por exemplo `capabilities`, discuta antes de implementar:

- Como um servidor atual trata o campo ausente?
- Como um agente antigo reage à resposta que não conhece?
- Campo ausente é diferente de campo vazio?
- Existe uma versão mínima do protocolo? Onde ela é validada?
- É preciso alterar banco, API, testes, documentação ou agente no mesmo PR?
- Qual sequência de implantação impede interrupções de comunicação?

**Escolha arquitetural:** quando houver múltiplas estratégias válidas, escreva uma ADR curta com contexto, alternativas, decisão, consequências, estratégia de teste e rollback. Use o modelo anexo.

## 8. Laboratório Go — contrato HTTP em isolamento

A pasta `laboratorio-pleno-01/` do pacote contém um exemplo deliberadamente simples, que **não é o código do patchd**. Ele demonstra:

- Handler HTTP com método e limite de corpo.
- Validação estrita do JSON e rejeição de campos extras.
- Identidade previamente validada **simulada pelo teste**, não extraída do corpo.
- Abstração de armazenamento para teste sem banco.
- Erros de persistência sem confirmação falsa de sucesso.
- Testes usando `net/http/httptest`, sem comunicação com produção.

Na pasta do laboratório:

```bash
go version
go test -v ./...
go test -race ./...
go vet ./...
```

`go test -race` requer toolchain/suporte à detecção de corrida no ambiente. Quando não puder executar, registre a limitação; não declare aprovação.

**Estudo dirigido:** explique por que o teste de requisição sem identidade não pode inserir dados; depois altere temporariamente o código do laboratório para ignorar a conferência de identidade e observe qual teste falha. Reverta essa modificação.

> O exemplo usa um limite didático de 1 KiB e códigos HTTP selecionados para o laboratório; **não** os copie como contrato do patchd sem decisão explícita e validação no código real.

## 9. Prática supervisionada no repositório patchd

1. Escolha o fluxo de check-in existente na sua revisão e registre o hash.
2. Monte um mapa com arquivos, funções e tipos reais encontrados.
3. Desenhe o diagrama de sequência que corresponde ao **código**, não ao exemplo genérico.
4. Identifique três invariantes demonstrados por testes e duas lacunas, sem inventar.
5. Proponha **uma mudança pequena de contrato, sem implementação**, com análise de impacto em agente, API e banco.
6. Registre a decisão em `modelo-adr.md` e apresente ao mantenedor para validação.

**Fora do escopo:** usar banco da organização; divulgar endpoint interno; alterar credenciais; instalar jobs; testar em endpoints reais; atualizar BIOS; criar migrations sem alinhamento.

## 10. Entregáveis para revisão

Entregue em uma Issue de desenho ou um PR documental (conforme autorização do mantenedor):

- `commit-base.txt` com hash e branch.
- `mapa-de-fluxo.md` preenchido com referências a arquivos, funções e testes.
- `contrato-checkin.md` com os campos/status **observados**, não adivinhados.
- `decisao-arquitetural.md` com a proposta de evolução (ou registro de que não há mudança proposta).
- Logs ou saída de teste **sanitizados** do laboratório, incluindo falhas.

Os modelos desses documentos estão em `modelos-pleno-01/` no ZIP.

## 11. Critérios de conclusão do módulo

- [ ] Identifica a responsabilidade de cada componente no fluxo analisado.
- [ ] Indica pelo menos uma evidência concreta (arquivo + função/teste) por afirmação de implementação.
- [ ] Distingue autenticação, autorização, validação e persistência.
- [ ] Descreve comportamentos em falhas de rede, banco e versões divergentes.
- [ ] Executa o laboratório ou descreve honestamente a limitação técnica.
- [ ] Apresenta uma proposta de contrato com testes negativos e impacto de compatibilidade.
- [ ] Recebe e registra a revisão do mantenedor.

A conclusão é **formativa**: não implica aprovação automática de PR, criação de funcionalidades nem acesso a ambientes corporativos.

## 12. Referências

**No projeto:**

- [README](https://github.com/tasantiago/patchd/blob/main/README.md)
- [Requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md)
- [Matriz de rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md)
- [Fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md)
- [Segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md)
- [Arquitetura da Wiki](https://github.com/tasantiago/patchd/wiki/Arquitetura)
- [Servidor, API e banco](https://github.com/tasantiago/patchd/wiki/Servidor-API-e-banco)

**Documentação oficial:** [Go — `httptest`](https://pkg.go.dev/net/http/httptest), [Go — testes](https://go.dev/doc/tutorial/add-a-test), [GitHub — links em Wiki](https://docs.github.com/en/communities/documenting-your-project-with-wikis/editing-wiki-content).

**Próxima etapa:** [Módulo 2 — API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno) (a aula será incorporada quando estiver pronta).


**Continuação:** [Módulo 2 — API REST, validação e autorização](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao).
