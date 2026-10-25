# Trilha Pleno — Módulo 3: PostgreSQL, transações e migrations

> **Trilha:** Desenvolvedor pleno · **Edição:** aprofundada (outubro de 2026) · **Formato:** 100% Wiki, sem repositórios ou ZIPs de laboratório.  
> **Pré-requisitos:** Go, testes automatizados, Git e fundamentos da trilha júnior.  
> **Regra de evidência:** as decisões e os exemplos abaixo ensinam engenharia de software; não significam que uma função, tabela, endpoint ou estado já exista na revisão atual do `patchd`.

**Antes de alterar o sistema:** trabalhe em clone/branch local sem conexões de produção. Leia o commit escolhido, os documentos de requisitos, de segurança e os testes existentes. Quando não encontrar a implementação, escreva **“não confirmado no código analisado”**, em vez de preencher a lacuna por suposição. Nunca inclua credenciais, inventários reais ou identificadores institucionais em issues e PRs.

**Ao final deste módulo, a pessoa desenvolvedora deverá conseguir:**

- Reconhecer invariantes de dados e transações.
- Identificar duplicidade e concorrência no banco.
- Explicar migrations compatíveis.
- Especificar testes de integração e rollback.

**Entrega verificável:** Desenho de persistência. Comprova invariantes, concorrência e evolução segura do schema.

## Como começar pelo código real

Primeiro, identifique a revisão. Assim dois desenvolvedores conseguem discutir o **mesmo comportamento**, e não arquivos de commits diferentes:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' '*_test.go' | head -100
```

Para descobrir implementações e testes, prefira `git grep` a nomes presumidos de pacotes. Anote **caminho, função, chamada e teste** para cada afirmação. `grep` sem resultado significa apenas que aquele padrão não apareceu; talvez o projeto use outro nome ou outra organização.

Documentos de partida (verifique sua existência e atualização no clone): [README](https://github.com/tasantiago/patchd/blob/main/README.md), [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), [segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md), [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).

## 1. Por que persistência é uma regra de negócio?

No inventário, **identidade**, **coleta** e **estado atual** são conceitos diferentes. Uma estação pode mudar de nome; uma reinstalação pode trocar o identificador do agente; uma coleta parcial não substitui todos os dados anteriores; mensagens repetidas podem atravessar a rede. Se o banco não expressa essas diferenças, relatórios inconsistentes são consequência previsível.

**Regra prática:** primeiro escreva os invariantes em português; só depois desenhe as tabelas.

- Uma coleta recebida duas vezes não deve criar duas operações lógicas idênticas.
- Uma estação não pode ser vinculada a outra identidade sem processo de reassociação explícito.
- Uma observação histórica não deve desaparecer por substituir o snapshot.
- Falha no segundo comando de uma unidade transacional não pode confirmar só o primeiro.
- Um timestamp do agente e o timestamp do servidor não devem ser tratados como equivalentes.

Verifique quais dessas regras são requisitos aprovados no `patchd`. Elas são apresentadas como hipóteses de análise, não fatos sobre o esquema atual.

## 2. Descubra o banco e a estratégia de migration usados no projeto

```bash
git ls-files | grep -Ei '(migrat|\.sql$|schema|postgres|store|repository|database)' | head -120
git grep -n -E 'BeginTx|Commit\(|Rollback\(|ON CONFLICT|FOR UPDATE' -- '*.go' '*.sql' || true
git grep -n -E 'CREATE TABLE|ALTER TABLE|CREATE UNIQUE INDEX' -- '*.sql' || true
```

Depois, abra o `go.mod` para identificar o driver e a biblioteca de migração utilizados. Não introduza uma segunda ferramenta de migrations sem necessidade e aprovação. Inspecione sequências, índices, constraints, FKs, rotinas de transação e critérios de retenção. Um `schema.sql` encontrado em documentação não significa necessariamente que as migrations atuais o reproduzam.

## 3. Modelo relacional didático: equipamento, coleta e histórico

As tabelas abaixo são **ilustrativas**; os nomes e constraints não foram verificados no PostgreSQL do `patchd`:

```sql
CREATE TABLE devices_example (
    id UUID PRIMARY KEY,
    agent_identity TEXT NOT NULL UNIQUE,
    current_collection_id UUID,
    last_received_at TIMESTAMPTZ
);

CREATE TABLE observations_example (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    device_id UUID NOT NULL REFERENCES devices_example(id),
    collection_id UUID NOT NULL,
    observed_at TIMESTAMPTZ,
    received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    source TEXT NOT NULL,
    payload JSONB NOT NULL,
    UNIQUE (device_id, collection_id)
);
```

**Por que `device_id` e `collection_id` separados?** O primeiro identifica o dispositivo do ponto de vista do servidor; o segundo identifica uma tentativa lógica de coleta e suporta deduplicação. `UNIQUE` fornece uma defesa transacional que continua funcionando quando chegam duas requisições concorrentes. `TIMESTAMPTZ` representa um instante; exige decisões explícitas de conversão, timezone e confiança no relógio do agente. `payload JSONB` pode ser adequado a observações heterogêneas, mas **não** substitui modelagem de atributos frequentemente filtrados, indexação e retenção.

### Erro recorrente: identificar um dispositivo só pelo hostname

O nome pode ser repetido, renomeado ou reaproveitado. A identidade estável precisa ser definida no desenho de segurança, com procedimento para reinstalação e fusão de duplicados. Nunca aplique exclusões automáticas apenas para fazer coincidir nomes.

## 4. Entenda ACID a partir de uma falha concreta

Imagine que o servidor precisa registrar a observação e associá-la como estado atual. Primeiro `INSERT` funciona, segundo `UPDATE` falha. Sem transação, fica um histórico novo que talvez não esteja associado corretamente ao estado atual. Com uma transação bem desenhada, há escolha explícita: confirmar os dois ou nenhum. Isso é a **atomicidade**.

- **Atomicidade:** grupo de alterações é confirmado como unidade.
- **Consistência:** invariantes, constraints e lógica preservam regras do modelo.
- **Isolamento:** transações concorrentes observam resultados conforme o nível configurado, que precisa ser analisado.
- **Durabilidade:** mudanças confirmadas são persistidas conforme garantias do banco e configuração operacional.

**Cuidado:** ACID não sabe que o relógio de uma estação está incorreto; consistência semântica continua sendo trabalho de design.

## 5. Transações Go, com comentários sobre erros

```go
func SaveObservation(ctx context.Context, db *sql.DB, deviceID, collectionID string) error {
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        return fmt.Errorf("iniciar transação: %w", err)
    }
    defer tx.Rollback() // sem efeito se Commit já encerrou a transação

    _, err = tx.ExecContext(ctx, `
        INSERT INTO observations_example (device_id, collection_id, source, payload)
        VALUES ($1::uuid, $2::uuid, $3, $4::jsonb)
        ON CONFLICT (device_id, collection_id) DO NOTHING`,
        deviceID, collectionID, "exemplo", `{}`)
    if err != nil {
        return fmt.Errorf("gravar observação: %w", err)
    }

    // Uma transação real também resolveria concorrência e snapshot atual.
    if err := tx.Commit(); err != nil {
        return fmt.Errorf("confirmar transação: %w", err)
    }
    return nil
}
```

**Este fragmento só demonstra transação e parametrização.** Ele requer `context`, `database/sql`, `fmt` e tabelas fictícias. Não executa atualização de snapshot e **não é implementação pronta de inventário**. O comportamento `ON CONFLICT DO NOTHING` é uma escolha: se um mesmo `collection_id` vier com payload diferente, a política deve prever detecção e auditoria, em vez de descartar uma inconsistência sem registro.

Não misture `tx.ExecContext` com `db.ExecContext` dentro da unidade transacional: o segundo usa outra conexão e não participa daquela transação. Não faça chamadas de rede demoradas mantendo locks abertos.

## 6. Concorrência: por que SELECT + INSERT pode falhar?

Duas requisições A e B consultam a ausência de registro ao mesmo tempo. Ambas decidem inserir. Sem constraint única, ambas podem gravar. Apenas verificar no Go **não** fornece garantia sob concorrência. A solução pode envolver `UNIQUE`, `INSERT ... ON CONFLICT`, locks de linha, controle otimista de versão ou isolamento maior. Escolha pela invariante, não por preferência estética.

### Três estratégias a comparar

| Estratégia | Adequada para | Armadilha |
| --- | --- | --- |
| `UNIQUE` + `ON CONFLICT` | Deduplicar chave estável | Precisa distinguir repetição legítima de payload divergente |
| `UPDATE ... WHERE version = $n` | Controle otimista da versão | Falha condicional deve ser tratada, não ignorada |
| `SELECT ... FOR UPDATE` | Serializar alteração da mesma linha | Lock prolongado reduz concorrência; não resolve linha ainda ausente |

Para verificação, crie testes de integração em um banco descartável e dispare duas transações concorrentes. O critério não é “não ocorreu panic”, mas **só uma alteração lógica pôde vencer** e a outra teve resposta prevista.

## 7. Uma coleta antiga pode chegar depois de uma recente

Considere:

| Coleta | Hora local observada | Hora do recebimento | Qualidade |
| --- | --- | --- | --- |
| A | 09:00 | 09:10 | Completa |
| B | 09:05 | 09:06 | Parcial |

**Não existe regra universal** para escolher entre A e B sem contrato de ordenação, confiabilidade do relógio e semântica de coleta parcial. A solução precisa distinguir histórico, estado atual e estado de saúde da fonte. É perigoso usar apenas `MAX(received_at)` ou `MAX(observed_at)` quando a semântica do dispositivo não é garantida.

Registre: qual campo representa geração da coleta; qual provedor participou; como uma origem parcial afeta atributos não coletados; qual regra mantém o snapshot anterior quando fonte falha. Teste as duas ordens de chegada, inclusive após reinício do agente.

## 8. Migrations em produção: expandir, migrar, contrair

**Fase 1 — expandir:** acrescentar coluna/tabela sem remover campo antigo; manter comportamento existente, quando possível. **Fase 2 — preencher:** migrar registros em lotes com checkpoints e métricas. **Fase 3 — usar:** publicar servidor que escreve e lê o novo formato com fallback documentado. **Fase 4 — contrair:** remover estrutura antiga somente quando todas as versões suportadas deixarem de depender dela.

Exemplo de **proposta**, não de migration existente:

```sql
ALTER TABLE devices_example
    ADD COLUMN inventory_source TEXT;
```

Parece trivial, mas um `ALTER TABLE` pode obter locks e afetar sistemas concorrentes. Em tabelas grandes, adições com validação, índices e backfills precisam de avaliação de plano, tamanho e janela de execução. Nunca execute o SQL da Wiki em um banco real sem versão, backup, plano de rollback e revisão.

### Matriz de compatibilidade obrigatória

| Momento | Servidor antigo | Servidor novo | Banco novo |
| --- | --- | --- | --- |
| Antes de migrar | Funciona com banco atual | Não implantado | Não |
| Após expandir | Precisa continuar funcionando | Pode ser testado | Sim, compatível |
| Após trocar servidor | Não pode quebrar rollback | Funciona | Sim |
| Após contrair | Potencialmente incompatível | Funciona | Sim, remoções aprovadas |

**Rollback de código não garante rollback do banco.** Preferir migrations aditivas e compatibilidade temporária facilita reverter deploy sem apagar dados.

## 9. Testes de persistência que realmente demonstram segurança

- Transação com segundo comando falhando → nenhum efeito parcial indevido.
- Duas inserções do mesmo `collection_id` → uma operação lógica.
- Mesmo ID, conteúdo diferente → conflito/auditoria conforme decisão.
- Falha de commit → API não confirma persistência.
- Coleta atrasada → estado atual preservado conforme contrato.
- Banco reiniciado durante operação → cliente recebe resultado semântico honesto.
- Migration aplicada duas vezes → falha controlada ou reexecução definida pela ferramenta.
- Rollback de aplicação com esquema expandido → compatibilidade comprovada.

Use um banco isolado com versão de PostgreSQL equivalente à suportada, fixtures anônimas e *asserts* sobre estado do banco. Um mock valida chamadas esperadas, mas **não substitui** testes de constraints, locks e transações reais.

## 10. Prática no projeto e avaliação

Analise uma operação de gravação encontrada no repositório. Produza um diagrama de tabelas **que existem**, uma lista de invariantes, uma explicação de onde a transação começa e termina e uma proposta pequena de melhoria. Se o problema for falta de unicidade, comprove com caso concorrente reproduzível em ambiente isolado. O PR deverá incluir migration versionada, plano de compatibilidade, teste de integração e rollback explicado.

**Critério pleno:** distingue validação de aplicação de garantia transacional; reconhece falsos sucessos, conflitos, migrações destrutivas e custo operacional de locks.

## 11. Diagnósticos frequentes

| Sintoma | Primeira investigação | Evite |
| --- | --- | --- |
| Identidades duplicadas | Chave de unicidade, processo de registro, reinstalação | Excluir registros arbitrariamente |
| Inventário volta para versão antiga | Ordenação e snapshots | Usar `last_received_at` como verdade universal |
| Migration interrompida | Histórico da ferramenta e estado do schema | Executar SQL manual por tentativa |
| Deadlock | Ordem de aquisição de locks e índices | Aumentar timeout sem diagnosticar |
| Lentidão de gravação | Plano de consulta, lock waits, volume de dados | Criar índices sem medir impacto de escrita |

## Leituras técnicas

- [Go — transações SQL](https://go.dev/doc/database/execute-transactions)
- [Go — acesso a bancos](https://go.dev/doc/database/)
- [PostgreSQL — isolamento](https://www.postgresql.org/docs/current/transaction-iso.html)
- [PostgreSQL — locks explícitos](https://www.postgresql.org/docs/current/explicit-locking.html)
- [PostgreSQL — INSERT / ON CONFLICT](https://www.postgresql.org/docs/current/sql-insert.html)



## Oficina de investigação de inconsistência — dados duplicados

### Cenário reprodutível

Duas requisições de check-in chegam simultaneamente com o mesmo identificador de coleta. Cada handler consulta o banco, não encontra o registro e tenta inserir. Se a única proteção estiver em um `SELECT` anterior, a janela entre consulta e inserção permite duplicidade. Uma restrição única com semântica correta no banco fecha essa janela.

**Plano de verificação:** (1) obtenha uma cópia de esquema sem dados reais; (2) crie um dispositivo fictício; (3) dispare transações concorrentes com a mesma chave lógica; (4) leia o número de registros resultante; (5) confirme qual transação foi aceita e como a outra foi tratada; (6) repita com payload divergente para a mesma chave; (7) verifique logs e métricas sem dados sensíveis.

### Onde uma `UNIQUE` pode ser inadequada?

Se o mesmo `collection_id` for gerado separadamente por fontes diferentes, `UNIQUE(collection_id)` pode rejeitar registros legítimos. Se sua invariante é “um identificador de coleta por dispositivo”, a chave poderia ser `(device_id, collection_id)`. Mas se um dispositivo muda de identidade após reinstalação, essa escolha exige política de associação. **Schema deriva da identidade de negócio, não do campo que parece conveniente.**

## Oficina de transação — interpretação de resultados

Imagine uma operação com três ações: gravar observação, atualizar índice do estado atual e registrar evento de auditoria. Há duas arquiteturas distintas:

**A. Tudo na mesma transação:** apropriado quando registros pertencem à mesma base e precisam de atomicidade. Evita estados parcialmente confirmados, mas aumenta duração/contensão da transação e exige analisar volume de histórico.

**B. Persistir estado principal e publicar evento depois:** reduz tempo de transação e permite consumo assíncrono, mas pode perder o evento se o processo cair entre commit e publicação. Uma solução possível é *transactional outbox*, que grava o evento pendente dentro da transação e publica depois. Isso também exige deduplicação no consumidor. Não adote outbox por moda: só use quando houver necessidade real de consistência entre persistência e comunicação assíncrona.

### Erro de commit não significa automaticamente que nada aconteceu

Um erro durante confirmação pode criar ambiguidade quando a conexão cai. O cliente pode não saber se a transação foi confirmada. Quando isso é relevante, use identidade estável de operação e consulta de estado para reconciliação. Evite “tentar inserir de novo” sem regra de duplicidade.

## Migration: exemplo de análise de mudança de coluna

Deseja adicionar uma fonte opcional de inventário. Compare duas propostas:

```sql
-- Adição compatível com registros antigos (exemplo):
ALTER TABLE observations_example ADD COLUMN inventory_source TEXT;

-- Alteração potencialmente incompatível se não houver backfill:
ALTER TABLE observations_example
ALTER COLUMN inventory_source SET NOT NULL;
```

O primeiro comando introduz estado ausente; o código deve interpretá-lo sem falsear conformidade. O segundo pode falhar com registros antigos ou impor custo de validação e locks. Um plano seguro analisa preenchimento, volume, momento de validação, índice, rollout de servidor e compatibilidade com versões anteriores. Registre quanto tempo a mudança leva em uma base de **tamanho representativo**, não apenas numa tabela com dez linhas.

## Oficina de concorrência com versões

Controle otimista pode usar coluna `revision`:

```sql
UPDATE devices_example
SET last_received_at = now(), revision = revision + 1
WHERE id = $1 AND revision = $2
RETURNING revision;
```

Se retornar zero linhas, a revisão já mudou ou o ID não existe. Diferencie as situações e defina se o chamador recalcula, recusa ou retorna conflito. Não reaplique cegamente uma alteração baseada em dados antigos. Controle otimista funciona bem com baixa colisão e fluxo de atualização conhecido; compare com locks de linha quando as colisões forem frequentes.

## Cinco perguntas de aprofundamento

1. **Um mock de SQL garante isolamento?** Não; ele pode comprovar chamadas esperadas, mas não comportamento de locks e constraints no PostgreSQL.
2. **`ON CONFLICT DO NOTHING` resolve toda duplicidade?** Não; pode esconder discrepâncias entre duas mensagens com a mesma chave.
3. **O horário mais recente sempre vence?** Não; relógio do agente, observação parcial e sequenciamento podem mudar a regra.
4. **`Rollback()` desfaz o que um processo externo fez?** Não; só as operações transacionais abrangidas pelo banco.
5. **É seguro remover coluna antiga na mesma release?** Depende de todas as versões de consumidor ainda ativas e de um plano de migração/rollback validado; com agentes distribuídos, costuma exigir fases.


## Autoverificação: explique sem consultar a solução

1. Quais dados você consegue **comprovar no código** e quais são apenas decisões propostas?
2. Que resultado é observado no cenário normal e no cenário de falha?
3. Como evitar falso sucesso, execução repetida ou perda silenciosa de dados?
4. Quais testes demonstram o requisito, inclusive quando entradas são inválidas?
5. Quem precisa revisar uma mudança que ultrapassa a fronteira de um componente?

## Como registrar a entrega para o mantenedor

Copie para uma Issue ou PR (não é necessário criar arquivos auxiliares):

```markdown
### Evidências
- Commit analisado: <hash>
- Arquivos/funções estudados: <caminho e símbolos reais>
- Requisito relacionado: <documento e seção>

### Comportamento observado
- Fluxo normal: <explicação e evidência>
- Falhas e limitações: <explicação e evidência>

### Proposta
- Mudança necessária: <escopo pequeno>
- Alternativas e decisão: <opções com riscos>
- Impacto agente/servidor/banco/API: <o que muda e o que não muda>

### Verificação
- Testes executados: <comandos, ambiente e resultados>
- Testes não executados: <motivos>
- Segurança, compatibilidade e rollback: <evidências>
```

> A conclusão de um módulo é uma **avaliação de aprendizagem**, não uma autorização para implantar código nem uma confirmação de que ele já passou por revisão de produção.


**Próximo:** [Módulo 4 — Comunicação agente-servidor e resiliência](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia).

## Exemplo prático adicional — impedir que uma coleta antiga sobrescreva a nova

**Cenário de engenharia (tabela fictícia):** o banco recebeu `coletado_em=14:00` e depois chega atrasada uma mensagem com `coletado_em=13:55`. A atualização atrasada não deve substituir o estado mais recente.

```sql
-- Tabela EXEMPLO; não execute no banco real do patchd.
CREATE TABLE inventario_exemplo (
    device_id text PRIMARY KEY,
    coletado_em timestamptz NOT NULL,
    versao text NOT NULL
);

INSERT INTO inventario_exemplo (device_id, coletado_em, versao)
VALUES ('vm-a', '2026-10-25 14:00:00+00', '1.1');

-- Chega coleta mais antiga; não deve substituir:
INSERT INTO inventario_exemplo (device_id, coletado_em, versao)
VALUES ('vm-a', '2026-10-25 13:55:00+00', '1.0')
ON CONFLICT (device_id) DO UPDATE SET
    coletado_em = EXCLUDED.coletado_em,
    versao = EXCLUDED.versao
WHERE inventario_exemplo.coletado_em < EXCLUDED.coletado_em;

SELECT device_id, coletado_em, versao FROM inventario_exemplo;
-- Esperado: vm-a / 14:00 / 1.1
```

**Atenção:** a comparação por horário só é segura se o timestamp representar uma fonte confiável e uma ordem válida; relógios de endpoints podem estar fora de sincronia. Em um projeto real, considere sequência monotônica, geração da coleta e identidade da observação. Não transfira esse SQL para as tabelas reais sem revisar a modelagem e os índices.

**Como testar:** execute em banco descartável, envie valores em ordem e fora de ordem, simule concorrência e confirme que leituras retornam a mesma versão mais recente. Documente rollback de migration e impacto sobre leitores antigos. [Transações em Go](https://go.dev/doc/database/execute-transactions).
