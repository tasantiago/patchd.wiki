# Trilha pleno — Módulo 3: PostgreSQL, transações e migrations

> **Nível:** pleno · **Pré-requisitos:** módulos 1 e 2 da trilha pleno (ou experiência equivalente).  
> **Objetivo:** compreender e propor alterações de persistência que não percam dados, não gerem duplicidades e sejam compatíveis com a evolução do `patchd`.  
> **Formato:** somente documentação da Wiki e análise orientada do próprio repositório — **não há laboratório separado para instalar**.  
> **Escopo seguro:** use um banco de desenvolvimento isolado e dados sintéticos quando executar testes. **Não execute exemplos SQL em produção.**

**Aviso de verificação:** os exemplos SQL usam tabelas fictícias sob o esquema `exemplo_documentacao`. Elas **não são tabelas confirmadas do `patchd`**. Antes de modificar o sistema, localize as migrations, o esquema, a biblioteca de acesso a dados e os testes existentes no commit que será alterado. Em 23/10/2026, não foi possível acessar o repositório remoto para confirmar esses detalhes.

## 1. O que você será capaz de fazer

Ao concluir este módulo, você deverá conseguir:

1. Localizar a camada de persistência e identificar como o projeto usa PostgreSQL.
2. Reconhecer entidades, relacionamentos e restrições que preservam a integridade dos dados.
3. Explicar quando uma transação é necessária e como implementar `commit` e `rollback` em Go.
4. Evitar duplicidade de eventos e regressão do estado de inventário em requisições repetidas ou fora de ordem.
5. Projetar uma migration que permita atualizar versões diferentes do servidor com risco controlado.
6. Validar uma proposta de alteração com testes, evidências e plano de reversão.

A ideia principal não é aprender uma ferramenta específica de migrations: é saber **quais garantias precisam continuar verdadeiras antes, durante e depois de uma alteração no banco**.

## 2. Estudo de caso: check-in e histórico de inventário

Imagine que um agente reporte sua presença duas vezes porque a primeira resposta HTTP se perdeu. Ao mesmo tempo, uma requisição antiga chega depois de uma mais recente. O servidor precisa distinguir esses casos.

```mermaid
sequenceDiagram
    participant A as patchd-agent
    participant S as patchd-server
    participant P as PostgreSQL
    A->>S: Check-in (requisição R1, coleta T1)
    S->>P: Transação: registrar evento + atualizar estado
    P-->>S: Commit
    S--xA: Resposta perdida na rede
    A->>S: Reenvio da mesma requisição R1
    S->>P: Verificar chave de idempotência
    P-->>S: Evento já registrado
    S-->>A: Resultado consistente
    A->>S: Coleta antiga T0 chega depois
    S->>P: Preservar estado mais recente
    P-->>S: Sem retroceder timestamp
```

**Perguntas de projeto:**

- O que torna um dispositivo único? Um ID interno, um identificador da instalação, ou outro valor validado pelo servidor?
- Qual informação distingue o *mesmo envio repetido* de uma *nova coleta*?
- Qual timestamp representa o horário da coleta e qual representa o recebimento pelo servidor?
- Quando o estado consolidado deve ser atualizado?
- Onde fica registrado o histórico dos eventos?
- Como provar que nenhum dado foi gravado pela metade?

Essas respostas precisam ser obtidas no código e nos requisitos do `patchd`. O cenário acima **não afirma que a API atual já possua uma chave de idempotência**.

## 3. Localize a implementação real antes de alterar o banco

Abra o clone do projeto e registre o commit:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files '*sql' '*migrat*' '*schema*' 'go.mod' 'docs/*'
```

Procure a forma de acesso ao PostgreSQL e seus testes:

```bash
git grep -n -i 'postgres\|pgx\|database/sql\|beginTx\|transaction' -- '*.go' 'go.mod' 'docs' || true
git grep -n -i 'migration\|CREATE TABLE\|ALTER TABLE' -- '*.sql' '*.go' 'docs' || true
git ls-files '*_test.go'
```

**Para PowerShell:** retire o `|| true` caso sua versão do shell não aceite essa construção. O comando `git grep` pode retornar código 1 quando não encontra resultados; isso, isoladamente, não significa que a ferramenta falhou.

No seu mapa de persistência, preencha:

| Item | Onde encontrar | Evidência que deverá registrar |
| --- | --- | --- |
| Inicialização do banco | Ponto de entrada / configuração do servidor | Caminho e função, sem expor DSN ou senha |
| Driver ou biblioteca | `go.mod` e imports | Nome e versão usados **no commit** |
| Migrations | Arquivos versionados encontrados | Ordem, convenção e ferramenta real |
| Entidades de inventário | Consultas, schemas e tipos Go | Relação entre dispositivo, coleta e histórico |
| Transações | Chamadas e métodos identificados | Limites do `BEGIN` até `COMMIT/ROLLBACK` |
| Testes | Arquivos `*_test.go` e CI | Casos positivos, negativos e concorrentes |

Se algo não for encontrado, registre **“não localizado na revisão analisada”**. Não crie nomes de tabelas ou pacotes para preencher a tabela.

## 4. Integridade: o banco precisa defender suas próprias regras

Mesmo quando a API valida os dados, o banco deve aplicar as restrições essenciais.

| Recurso | Para que serve | Atenção |
| --- | --- | --- |
| `PRIMARY KEY` | Identificar univocamente uma linha | IDs de negócio e IDs internos podem ter papéis diferentes |
| `UNIQUE` | Impedir duplicidade por uma regra de negócio | Escolha a chave somente após compreender a identidade real |
| `FOREIGN KEY` | Evitar referências a registros inexistentes | Avalie o comportamento na exclusão |
| `NOT NULL` | Impedir ausência de valor obrigatório | Não imponha antes de verificar os dados existentes |
| `CHECK` | Restringir estados e valores | Mudar os estados exige revisar compatibilidade |
| `TIMESTAMPTZ` | Armazenar instantes com interpretação temporal consistente | Preserve também a origem e a semântica dos horários |
| Índices | Acelerar consultas e impor regras, quando únicos | Não indexe tudo; índices têm custo de manutenção |

### Exemplo conceitual: tabelas fictícias

Este SQL **ilustra um desenho** para discussão. Não corresponde ao schema do `patchd` e não deve ser copiado para uma migration real sem análise.

```sql
-- Apenas para leitura e discussão técnica; NÃO executar em produção.
CREATE SCHEMA exemplo_documentacao;

CREATE TABLE exemplo_documentacao.dispositivos (
    id UUID PRIMARY KEY,
    identificador TEXT NOT NULL UNIQUE,
    ultimo_checkin_em TIMESTAMPTZ
);

CREATE TABLE exemplo_documentacao.eventos_checkin (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    dispositivo_id UUID NOT NULL
        REFERENCES exemplo_documentacao.dispositivos(id),
    requisicao_id UUID NOT NULL,
    coletado_em TIMESTAMPTZ NOT NULL,
    recebido_em TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT eventos_checkin_unicos
        UNIQUE (dispositivo_id, requisicao_id)
);
```

Nessa hipótese, `requisicao_id` representa uma chave estável do mesmo envio. Ele precisa ser mantido quando o cliente repete **a mesma operação**, em vez de gerar um novo valor em cada tentativa. Isso **não prova** que tal campo exista hoje no agente do projeto.

**Duas informações diferentes:** `coletado_em` pode ser fornecido pelo agente e estar sujeito a relógio incorreto; `recebido_em` representa o instante registrado pelo servidor/banco. O desenho da política de validade temporal deve levar isso em conta.

## 5. Transações em Go: uma unidade de consistência

Considere a regra fictícia: salvar um evento de check-in e atualizar o último horário do dispositivo. As duas operações precisam formar uma unidade coerente. Em Go, `database/sql` oferece `BeginTx`, `Commit` e `Rollback` para esse fim.

### Exemplo didático — aplicação com `database/sql`

O trecho abaixo **não é uma função do repositório**. É um exemplo de padrão para revisar e adaptar ao driver, schema e decisões de domínio que realmente existirem.

```go
func RegistrarCheckin(
    ctx context.Context,
    db *sql.DB,
    dispositivoID string,
    requisicaoID string,
    coletadoEm time.Time,
) error {
    tx, err := db.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelReadCommitted,
    })
    if err != nil {
        return fmt.Errorf("iniciar transacao: %w", err)
    }
    defer tx.Rollback() // Ignorado após Commit bem-sucedido.

    var eventoID int64
    err = tx.QueryRowContext(ctx, `
        INSERT INTO exemplo_documentacao.eventos_checkin
            (dispositivo_id, requisicao_id, coletado_em)
        VALUES ($1, $2, $3)
        ON CONFLICT (dispositivo_id, requisicao_id)
            DO NOTHING
        RETURNING id
    `, dispositivoID, requisicaoID, coletadoEm).Scan(&eventoID)

    if errors.Is(err, sql.ErrNoRows) {
        // Reenvio da mesma operação: não cria novo evento.
        return tx.Commit()
    }
    if err != nil {
        return fmt.Errorf("inserir evento: %w", err)
    }

    _, err = tx.ExecContext(ctx, `
        UPDATE exemplo_documentacao.dispositivos
           SET ultimo_checkin_em = GREATEST(
               COALESCE(ultimo_checkin_em, $2), $2
           )
         WHERE id = $1
    `, dispositivoID, coletadoEm)
    if err != nil {
        return fmt.Errorf("atualizar ultimo checkin: %w", err)
    }

    if err := tx.Commit(); err != nil {
        return fmt.Errorf("confirmar transacao: %w", err)
    }
    return nil
}
```

Para compilar esse **trecho didático dentro de um pacote Go**, seriam necessários os imports `context`, `database/sql`, `errors`, `fmt` e `time`, além de um driver configurado no aplicativo que invoca a função. Ele não deve ser executado isoladamente na raiz do projeto.

**O que analisar no exemplo:**

- `tx.QueryRowContext` e `tx.ExecContext` pertencem à **mesma transação**. Não misture `db.ExecContext` no meio da operação transacional.
- `ON CONFLICT ... DO NOTHING` aproveita uma garantia de unicidade do banco para ignorar o reenvio.
- `GREATEST` evita que um timestamp anterior substitua um instante mais recente **na coluna demonstrada**; não resolve sozinho relógios inválidos nem toda a semântica do inventário.
- `defer tx.Rollback()` libera a transação nos caminhos de erro; o retorno dessa chamada, após `Commit` bem-sucedido, não deve substituir o resultado principal.
- Falha no `Commit` deve ser tratada como **resultado não confirmado** do ponto de vista do chamador. Se ocorrer, a aplicação deve reconciliar o estado antes de assumir que pode repetir qualquer efeito colateral.
- Este padrão **não realiza chamadas HTTP nem executa jobs** dentro da transação.

### Limites que o exemplo não resolve

O exemplo não implementa autenticação do agente, política de aceite de timestamps, geração segura de IDs, auditoria completa, autorização por escopo, observabilidade nem gestão do ciclo de vida das conexões. Também não valida o valor retornado por `RowsAffected()` da atualização; no desenho ilustrado, a chave estrangeira impede evento associado a dispositivo inexistente, mas essa garantia deve ser confirmada no schema real.

## 6. Concorrência: duas requisições podem chegar juntas

O PostgreSQL trabalha com controle de concorrência e níveis de isolamento. O nível padrão é **Read Committed**. Essa configuração não significa que toda sequência de leituras e gravações será automaticamente livre de anomalias de negócio.

### Estratégias que o pleno precisa conhecer

**Restrição única + operação idempotente:** adequada quando se quer impedir um mesmo evento de ser gravado duas vezes. Deve haver definição de chave de negócio correta.

**Atualização condicional (compare-and-swap):** evita sobrescrever uma versão que já mudou. Exemplo ilustrativo:

```sql
UPDATE exemplo_documentacao.dispositivos
   SET ultimo_checkin_em = $2
 WHERE id = $1
   AND (ultimo_checkin_em IS NULL OR ultimo_checkin_em < $2);
```

Uma atualização afetando zero linhas pode significar ausência do dispositivo **ou** que o horário novo não superou o atual. Não confunda os dois casos sem consultar o contexto.

**`SELECT ... FOR UPDATE`:** pode proteger uma leitura seguida de uma decisão que depende do estado da linha. Seu uso cria bloqueios; reduza o tempo da transação.

**Isolamento mais forte:** pode ser necessário para invariantes que dependem de várias linhas. Em `SERIALIZABLE`, a aplicação precisa estar preparada para repetir **a transação inteira**, quando apropriado, em caso de falha de serialização.

**Erros que merecem atenção:** SQLSTATE `40001` (falha de serialização) e `40P01` (deadlock). Uma política de nova tentativa deve ter limite, atraso apropriado, observabilidade e garantia de que não duplicará ações externas. Não repita cegamente o último SQL.

> **Regra de segurança:** banco consistente não garante que comandos externos foram executados exatamente uma vez. Se houver envio de jobs ou eventos para outros serviços, considere padrões como *outbox transacional* e confirmação de processamento; essa decisão pertence a um desenho arquitetural específico.

## 7. Migrations: evoluir o banco sem quebrar versões antigas

**Migration** é uma mudança versionada no esquema ou em dados. Não presuma que o `patchd` use uma ferramenta determinada: confira primeiro seus arquivos, o processo de aplicação e o histórico de mudanças.

### Roteiro expandir → preencher → migrar uso → contrair

Suponha, **somente como hipótese**, que o servidor precise começar a registrar `versao_inventario`, um campo novo.

**Fase A — Expandir:** criar um campo opcional, de forma compatível com o código já implantado:

```sql
-- Exemplo hipotético, NÃO aplicar diretamente no patchd.
ALTER TABLE exemplo_documentacao.dispositivos
    ADD COLUMN versao_inventario INTEGER;
```

**Fase B — Preencher e validar:** definir como serão tratados registros existentes, usar atualizações em lotes quando necessário e documentar como verificar nulos, valores inválidos e duração da operação.

**Fase C — Atualizar aplicação:** fazer as novas versões do servidor lerem/escreverem o campo, enquanto versões antigas continuam funcionando conforme o contrato de compatibilidade documentado.

**Fase D — Contrair:** apenas após confirmar que não existem consumidores incompatíveis e que os dados foram validados, considerar restrições novas ou remoção de campos anteriores.

**Pontos críticos para revisão:**

- Incluir uma coluna `NOT NULL` imediatamente pode falhar com dados antigos ou exigir cuidados com defaults e locks.
- `ALTER TABLE` pode bloquear operações simultâneas; a modalidade e a duração do bloqueio dependem da alteração.
- `CREATE INDEX CONCURRENTLY` pode reduzir a interferência em gravações, mas **não pode ser executado dentro de um bloco de transação**; o mecanismo de migrations escolhido precisa suportar a exceção.
- Um `down` não recupera dados apagados. Reversão de código, reversão de schema e restauração de backup são coisas distintas.
- Nunca edite silenciosamente uma migration já aplicada: produza uma nova etapa, seguindo as regras da ferramenta do projeto.
- `IF NOT EXISTS` não verifica que o objeto existente tenha a definição desejada. Inspecione o estado real.

## 8. Como testar mudanças de persistência

Não é necessário distribuir arquivos de laboratório. A validação acontece no **próprio projeto**, em banco descartável e sem dados operacionais.

| Cenário | O que comprovar |
| --- | --- |
| Banco vazio | Schema inicial pode ser criado pelo processo oficial do projeto |
| Banco com dados anteriores | Migration preserva e transforma os registros conforme o contrato |
| Requisição repetida | Não produz eventos duplicados se a funcionalidade exigir idempotência |
| Requisições concorrentes | Invariantes permanecem verdadeiros |
| Erro na segunda gravação | Primeira gravação é revertida quando fazem parte da mesma transação |
| Data de coleta antiga | Política temporal evita regressão indevida |
| Falha de conexão | Nenhuma conclusão é registrada sem evidência do commit |
| Versão antiga e versão nova | Janela de compatibilidade permanece válida, se prevista |
| Reaplicação de migrations | Ferramenta reconhece corretamente etapas já executadas |
| Plano de reversão | Descreve ações viáveis, limitações e preservação de dados |

### Comandos de leitura e validação do projeto

```bash
# Antes de qualquer alteração
 git status --short
 git rev-parse --verify HEAD

# Identificar testes e migrations do próprio repositório
 git ls-files '*_test.go' '*sql' '*migrat*'

# Testes Go — após preparar o ambiente da documentação existente
 go test ./...
 go vet ./...
```

**Importante:** não execute migrations através de comandos inventados. Use exclusivamente o processo encontrado na versão real do `patchd`, apontando explicitamente para um banco **de desenvolvimento isolado**. Não publique DSNs, senhas ou dumps com dados reais em issues e PRs.

### Evidência mínima de um teste de migration

Registre o commit-base, versão do PostgreSQL, ferramenta de migrations efetivamente utilizada, estado inicial (vazio/com dados sintéticos), comandos executados (sem segredos), resultados, tempo e operações de retorno. Se um teste não for possível, registre **“não executado”** com o motivo.

## 9. Atividade orientada: análise de uma alteração real

**Objetivo:** produzir uma proposta revisável antes de qualquer mudança no schema.

1. Selecione uma consulta ou persistência ligada a inventário, check-in ou histórico **que exista de fato** na revisão do repositório.
2. Identifique as tabelas e restrições consultando migrations e código existentes. Registre o commit e os arquivos.
3. Descreva uma necessidade pontual: por exemplo, uma consulta lenta comprovada por medição, uma regra de unicidade ausente ou um histórico incompleto.
4. Redija o desenho da alteração: contrato anterior, contrato proposto, SQL necessário e efeitos na API/agente.
5. Analise concorrência, riscos de locks, compatibilidade de versões e rollback.
6. Proponha testes de sucesso, erro e concorrência; execute-os apenas após aprovação, em ambiente isolado.
7. Submeta o documento e a implementação — quando autorizada — para revisão pelo mantenedor.

A atividade não pede que você crie tabelas fictícias no servidor real nem que publique scripts de laboratório no repositório.

## 10. Modelo de entrega para Issue ou Pull Request

Copie a estrutura abaixo para a descrição do trabalho ou para um comentário de revisão:

```markdown
### Persistência — ficha de alteração
- Commit-base:
- Requisito e problema observado:
- Evidência do código atual (arquivo/função):
- Tabelas e restrições realmente existentes:
- Mudança proposta:
- Invariante que não pode ser violada:
- Estratégia de idempotência/concorrência:
- Plano de migration e compatibilidade:
- Impacto esperado em locks e desempenho:
- Testes realizados (comandos e resultados):
- Testes não executados e motivos:
- Estratégia de reversão e limitações:
- Riscos de segurança e exposição de dados:
- Aprovação/revisão necessária:
```

## 11. Critérios para aprovação do módulo

O mantenedor deverá conseguir responder **sim** às seguintes perguntas com base na entrega:

- [ ] O desenvolvedor localizou o schema e os caminhos de persistência reais no commit estudado.
- [ ] Separou fatos confirmados de exemplos ou hipóteses.
- [ ] Consegue explicar atomicidade, `Commit`, `Rollback` e limites de uma transação.
- [ ] Definiu como impedir duplicidade e atualização indevida por mensagens fora de ordem.
- [ ] Identificou o impacto de concorrência, locks e nível de isolamento.
- [ ] Apresentou plano de migration compatível, reversão realista e testes negativos.
- [ ] Não utilizou banco de produção nem compartilhou credenciais, dumps ou dados pessoais.

**Conclusão:** estar aprovado neste módulo significa conseguir **projetar e revisar uma mudança de persistência**, não receber autorização automática para alterar o banco operacional.

## 12. Referências e continuação

**Referências técnicas oficiais:**

- [Go — Executing transactions](https://go.dev/doc/database/execute-transactions)
- [PostgreSQL — Transaction isolation](https://www.postgresql.org/docs/current/transaction-iso.html)
- [PostgreSQL — Explicit locking](https://www.postgresql.org/docs/current/explicit-locking.html)
- [PostgreSQL — ALTER TABLE](https://www.postgresql.org/docs/current/sql-altertable.html)
- [PostgreSQL — CREATE INDEX](https://www.postgresql.org/docs/current/sql-createindex.html)

**Documentação do projeto:** [Servidor, API e banco](https://github.com/tasantiago/patchd/wiki/Servidor-API-e-banco) · [Arquitetura](https://github.com/tasantiago/patchd/wiki/Arquitetura) · [Trilha pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno) · [Modelo de ameaças](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md).

**Próximo módulo:** **Módulo 4 — Comunicação agente-servidor e resiliência**, com foco em indisponibilidade de rede, sincronização, reconexão, repetição segura de requisições e compatibilidade entre versões.
