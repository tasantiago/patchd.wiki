# Manual do usuário — 4. Manutenção, atualização e recuperação

[Voltar ao manual](https://github.com/tasantiago/patchd/wiki/Manual-do-usuario)

**Público:** administradores da plataforma. Nenhum procedimento desta página deve ser executado em produção sem documentação da release, autorização e janela de mudança.

## 1. Operação rotineira

Ao menos nos ciclos definidos pela equipe, verifique:

- disponibilidade do servidor, conexão do banco e validade dos certificados;
- eventos de autenticação, erros de API e falhas de jobs;
- volume de agentes com contato recente e volume de inventários válidos;
- crescimento do PostgreSQL, espaço em disco e política de retenção;
- periodicidade e sucesso dos backups;
- vencimento/revogação de credenciais e rotação de segredos;
- discrepância entre campanhas previstas e evidências de instalação.

Não exponha nomes de máquina, credenciais ou logs sensíveis em dashboards ou chamados públicos.

## 2. Atualizar o servidor

Antes de atualizar, preencha:

| Verificação | Exigência |
| --- | --- |
| Origem da release | tag/artefato aprovado com autenticidade verificada |
| Compatibilidade de agentes | matriz de versões confirmada em notas de release |
| Banco | migrations identificadas, backup e recuperação testados |
| Segurança | diferenças em claims, permissões, TLS, secrets |
| Operação | janela de mudança, responsáveis, comunicação |
| Retorno | critérios objetivos de sucesso e interrupção |

### Sequência controlada recomendada

1. Reproduza a topologia em homologação (sem usar credenciais reais).
2. Leia notas de release, diff de configuração e migrations.
3. Faça backup **consistente** conforme método homologado.
4. Valide **restauração** em ambiente separado antes da mudança.
5. Suspenda campanhas/jobs novos **se o sistema oferecer o mecanismo de pausa**, conforme procedimento oficial.
6. Atualize servidor usando comandos da release; confirme migration e saúde da API.
7. Valide usuário de leitura, admin restrito, um agente piloto e inventário.
8. Monitore falhas e só então retome a operação.

**Não é seguro recomendar um `docker compose pull` ou `docker compose down -v` genérico** sem conhecer manifests, volumes, migrations ou estratégia da release. O Compose de desenvolvimento **não é um runbook de produção**.

## 3. Atualizar agentes

Um rollout de agentes deve respeitar compatibilidade com o servidor e permitir identificar a versão instalada. Recomenda-se piloto por sistema operacional e arquitetura antes de expandir. Se a versão antiga deixa de comunicar-se, não desinstale em massa sem plano de recuperação.

Registre: origem do binário/pacote, verificação de autenticidade, hosts-alvo, sequência, resultado da instalação, primeiro contato e efeito sobre coleta. Considere que alterações de permissões do SO podem exigir intervenção própria por plataforma.

## 4. Banco de dados, backup e restauração

O `pg_dump` e `pg_restore` são ferramentas oficiais do PostgreSQL para backups lógicos, mas **a adequação de um backup lógico, físico ou de snapshot à implantação do patchd exige decisão operacional**. Um backup isolado pode ser insuficiente se houver certificados, segredos e artefatos externos necessários para recuperar a instalação.

### Política mínima

- Backup periódico de dados e configurações essenciais.
- Segredos exportados somente por procedimento controlado.
- Cópias protegidas por autenticação e criptografia, com retenção definida.
- Teste de restauração em servidor **separado**.
- Verificação de compatibilidade entre binário e schema restaurado.
- Objetivos RPO/RTO definidos pela organização, não adivinhados pela Wiki.

**Exemplo apenas de verificação de ferramenta (não executa backup):**

```bash
pg_dump --version
pg_restore --version
```

Não cole senhas em linha de comando, logs ou comandos de documentação pública.

## 5. Reversão e migrations

Reverter o binário nem sempre reverte o banco: uma migration pode ter alterado esquema ou dados. Por isso:

- confirme se a release oferece migração reversível;
- avalie execução expand/contract e compatibilidade temporária de versões;
- considere restauração do backup consistente como caminho de recuperação;
- documente o que se perde entre o backup e o momento da falha;
- só autorize rollback com supervisão do responsável pelo banco.

## 6. Descomissionamento de dispositivo

Quando uma máquina é retirada, substituída ou reinstalada, o registro antigo não deve ser apagado sem verificar histórico, jobs pendentes e auditoria. Consulte a implementação de revogação/desinscrição da release. Preserve apenas os dados cuja retenção for necessária por política aprovada.

## 7. Critérios de manutenção bem-sucedida

- [ ] Operação documentada e autorizada.
- [ ] Backup/restauração comprovados.
- [ ] Versões de servidor, agente e schema registradas.
- [ ] Acesso e autorização testados após a mudança.
- [ ] Host piloto comunicou com fonte e hora de coleta corretas.
- [ ] Jobs/campanhas foram validados sem execução indevida.
- [ ] Alertas e indicadores operacionais voltaram a níveis aceitáveis definidos internamente.
- [ ] Plano de rollback continua exequível.

**Próximo:** [5 — Solução de problemas](https://github.com/tasantiago/patchd/wiki/Usuario-05-Diagnostico).  
**Referências:** [Operação do patchd](https://github.com/tasantiago/patchd/blob/main/docs/operacao.md), [PostgreSQL — Backup and Restore](https://www.postgresql.org/docs/current/backup.html).

## Exemplos práticos de manutenção

### Exemplo A — checklist de verificação periódica sem modificar dados

Em um host de homologação que use Docker Compose **confirmado na release**:

```bash
# Executar no diretório do Compose oficial.
docker compose ps
docker compose logs --since 30m --tail 100
```

**Resultado esperado:** estado dos serviços e últimos eventos, sem exigir a impressão de variáveis confidenciais. Em produção, restrinja o acesso aos logs e remova segredos antes de compartilhá-los. Para uma instalação systemd, substitua pelas consultas aos serviços oficiais verificados na release.

### Exemplo B — backup lógico de banco de HOMOLOGAÇÃO

O exemplo usa o `pg_dump` da distribuição PostgreSQL e supõe credenciais fornecidas pelo mecanismo seguro da organização. **Não é um plano completo de backup de produção** (não cobre necessariamente WAL, PITR, arquivos externos e segredos).

```bash
# Defina PGHOST, PGPORT, PGUSER e PGDATABASE de HOMOLOGAÇÃO
# pelo gerenciador de segredos utilizado na organização.
pg_dump --format=custom --file=backup-hml.dump --dbname="$PGDATABASE"
pg_restore --list backup-hml.dump | head -30
```

**O que deve acontecer:** um arquivo não vazio é criado, e a listagem mostra objetos do banco. Isso **não comprova restaurabilidade**. A validação final exige restauração em outro banco isolado, com nome e permissões aprovados:

```bash
# APENAS em banco descartável e vazio de homologação, criado previamente.
# Substitua TESTE_RESTORE_DB pelo nome confirmado.
pg_restore --dbname='TESTE_RESTORE_DB' --exit-on-error backup-hml.dump
```

Nunca restaure no banco operacional, nem execute `--clean` em produção com base neste exemplo. O backup pode conter dados sensíveis; use criptografia, retenção controlada e exclusão segura conforme política. [Referência do PostgreSQL para pg_dump](https://www.postgresql.org/docs/current/app-pgdump.html).

### Exemplo C — registrar pré e pós-atualização

| Item | Antes | Depois | Aceite |
| --- | --- | --- | --- |
| Release | tag/commit antigo | tag/commit novo | igual ao aprovado |
| Banco | versão/schema observados | versão/schema observados | migrações sem erro |
| Agente piloto | versão e último contato | nova coleta válida | compatível |
| Jobs pendentes | contagem registrada | contagem reconciliada | sem duplicações |
| API | casos críticos aprovados | mesmos casos aprovados | sem quebra de contrato |

**Rollback:** se a migration não for reversível, retornar o binário antigo não equivale a reverter a alteração. Documente previamente a estratégia de restauração/salvamento compatível e teste em homologação.
