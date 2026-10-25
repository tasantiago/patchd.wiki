# Trilha Júnior — Módulo 4: Atualizações, conformidade, jobs e campanhas

> **Meta:** interpretar o resultado que o patchd exibe sobre uma estação e acompanhar uma operação até a verificação final.  
> **Nesta aula:** leitura de dados e decisões; **nenhuma atualização real será instalada como exercício**.

[Voltar à Trilha Júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior) · [Próximo: diagnóstico e contribuição](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao)

## 1. O que é “conformidade” no patchd?

Uma estação pode estar instalada, online e inventariada, mas **não estar conforme**. Compliance é uma **avaliação** sobre evidências e políticas. Não é um campo que o agente deva inventar sozinho com base no sucesso de uma função.

Na documentação de requisitos consultada anteriormente, a regra `RF-23` usa uma precedência entre dados recentes, disponibilidade das fontes, atualizações faltantes e reboot. A regra vigente deve ser confirmada na release e na política em uso.

### Ordem didática baseada na versão documentada do requisito

1. Sem contato válido além do limite documentado → **sem dado recente**.
2. Inventário essencial ou fonte/catálogo indispensável indisponível → **desconhecido**.
3. Evidência de atualização obrigatória faltando → **faltando**.
4. Reboot ainda necessário → **reboot pendente**.
5. Sem os impedimentos anteriores, respeitadas as políticas → **em dia**.

O requisito consultado menciona um limite de **sete dias** no primeiro caso. **Não o trate como valor configurado na release sem conferir os requisitos, configurações e testes atuais.** A regra completa pode ter exceções e especificidades por plataforma.

## 2. Análise de cinco dispositivos fictícios

Suponha que estamos analisando uma frota de homologação, com o prazo de contato vigente já conhecido pelo operador:

| Dispositivo | Dados observados | Diagnóstico esperado |
| --- | --- | --- |
| `LAB-A` | Último contato fora do prazo; histórico antigo dizia “sem patches” | Sem dado recente prevalece |
| `LAB-B` | Contato novo; fonte de patches falhou | Desconhecido, não “em dia” |
| `LAB-C` | Dados recentes; patch exigido ainda não aplicado | Faltando |
| `LAB-D` | Correção observada, reinicialização necessária | Reboot pendente, observada a precedência aplicável |
| `LAB-E` | Dados atuais e completos, nenhuma correção obrigatória pendente | Pode ser “em dia” se a regra autorizar |

**Exemplo calculado, não indicador real:** 5 máquinas avaliadas, 1 potencialmente em dia. Se a política considera todas no denominador, percentual = `1 ÷ 5 × 100 = 20%`. Não remova automaticamente os casos “desconhecidos” do denominador: essa decisão depende da especificação do indicador e deve ficar explícita no relatório.

## 3. Por que Windows pode mostrar correções diferentes?

Uma atualização publicada no catálogo público não é obrigatoriamente **oferecida** ao computador. A decisão depende de aplicabilidade, política de atualização, origem efetiva (como WSUS gerenciado ou Microsoft Update), aprovações e estado do sistema.

**Situação fictícia:** o site do fornecedor publica a correção Z, mas o agente consulta o mecanismo autorizado da estação e não recebe Z como oferecida.

O júnior registra: “correção publicada; oferta para esta estação não comprovada”. Antes de classificar falha, compare fonte configurada, critérios de aplicabilidade, aprovação, scan válido e tempo de observação.

A mesma cautela vale para Linux (repositório habilitado, versão candidata, advisory e backport) e macOS (mecanismo de atualização e histórico).

## 4. O que é um job?

Um job é uma **intenção controlada de executar um tipo de trabalho** em uma máquina. Para existir com segurança, precisa ser vinculado ao alvo, ao tipo de ação, à autorização, à validade e a um resultado auditável.

Na documentação do projeto, jobs são tratados como trabalhos tipados e assinados. Não é correto oferecer um campo genérico para executar comandos de shell como se todo comando tivesse o mesmo nível de risco. Consulte os requisitos de jobs e o [modelo de ameaças](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md).

### Linha do tempo ilustrativa: job de rescan

```mermaid
sequenceDiagram
  participant Op as Operador
  participant S as Servidor
  participant A as Agente
  participant SO as Sistema operacional
  Op->>S: Solicita rescan autorizado
  S->>S: Confere escopo e registra job
  S-->>A: Entrega instrução tipada
  A->>A: Valida alvo, integridade e prazo
  A->>SO: Consulta fonte permitida
  SO-->>A: Dados ou erro da consulta
  A->>S: Envia resultado e nova evidência
  S->>S: Valida e atualiza estado
```

O desenho é **didático** e não declara o nome das rotas ou dos estados implementados na revisão atual.

## 5. O que comprova cada etapa?

| Evento observado | Prova | NÃO prova |
| --- | --- | --- |
| Job criado | Pedido/decisão registrado | Entrega ao dispositivo |
| Job entregue | Um mecanismo de entrega aceitou/confirmou segundo o contrato | Execução bem-sucedida |
| Processo retornou `0` | Execução do processo reportou sucesso imediato | Software atualizado e efetivo |
| Nova coleta exibe versão esperada | Fonte observou mudança de versão | Ausência de outras pendências |
| Reboot pendente foi resolvido e nova evidência chegou | Um requisito de efetivação pode ter sido satisfeito | Cumprimento de todas as políticas sem reavaliação |

### Caso resolvido — “o job foi concluído, mas o patch não aparece”

1. Verifique o tipo do job e a ação realmente autorizada (scan não é instalação).
2. Confira o alvo, a data da execução e a evidência da fonte.
3. Se houve instalação, verifique se a versão ou correção efetiva foi observada depois do job.
4. Investigue se havia reboot pendente ou se a fonte está indisponível.
5. Verifique se a UI mostra estado do trabalho ou estado de conformidade: são indicadores diferentes.
6. Se a comprovação está ausente, registre como **resultado não confirmado** em vez de repetir automaticamente a tarefa.

## 6. Por que um job não deve ser repetido cegamente?

Imagine que o servidor recebeu um pedido e criou o job, mas o navegador perdeu a conexão antes da resposta. O usuário vê erro e clica novamente. Agora podem existir dois pedidos distintos para o mesmo alvo.

**O cuidado correto:** consultar o histórico e a identidade da operação antes de reenviá-la. A solução de deduplicação/reconciliação pertence ao código e à política; um júnior não experimenta isso contra equipamentos reais.

## 7. Campanhas e anéis: o que o operador acompanha

Os requisitos do projeto descrevem um mecanismo de progressão por **anéis de distribuição**, iniciando com piloto e avançando sob critérios definidos. O número e a configuração dos anéis disponíveis dependem da release; a documentação consultada menciona anéis de 0 a 9.

| Momento | Pergunta fundamental |
| --- | --- |
| Antes do piloto | Quem são os alvos, e há autorização e janela? |
| Durante o piloto | Quantos concluíram com evidências? Quantos falharam ou estão sem contato? |
| Antes do próximo anel | Os critérios de avanço foram satisfeitos? |
| Se houver falha | O avanço foi bloqueado e o problema registrado? |
| Após a campanha | O estado final foi reavaliado em cada máquina? |

**Exemplo de campanha fictícia:** dois endpoints descartáveis no piloto e quatro no segundo grupo. Se um dos dois do piloto teve resultado inconclusivo, **não classifique piloto como 100% bem-sucedido**. A taxa de sucesso comprovado é `1 ÷ 2 × 100 = 50%`, se apenas um tiver evidência positiva; a decisão de avançar depende das regras aprovadas.

## 8. Roteiro de inspeção de homologação (somente leitura)

1. No painel autorizado, encontre um dispositivo de teste e sua última avaliação.
2. Identifique **qual regra** produziu a classificação, quando disponível.
3. Consulte a origem e a data da observação usada.
4. Localize um job de teste **já existente**; não crie um novo para a aula.
5. Compare `solicitado`, `entregue`, `executado` e `verificado` conforme os estados realmente suportados.
6. Se houver campanha de teste, procure critérios de pausa e registros de autorização.
7. Liste o que é visível na release e o que não foi possível observar.

Sem painel disponível, use as hipóteses desta página e a [documentação de jobs](https://github.com/tasantiago/patchd/wiki/Jobs-e-campanhas) para preencher o exercício com **dados fictícios**.

## 9. Atividade: decida o que pode ser afirmado

**Cenário fictício:** `LAB-F` está online, o servidor registra um job de atualização, o agente informa `exit code 0`, a última coleta de versão é anterior ao job e o Windows indica possível necessidade de reinicialização.

Preencha:

```text
Comunicação recente: sim / não / não confirmado
Job entregue: sim / não / não confirmado
Execução reportada: sim / não / não confirmado
Atualização efetivamente aplicada: sim / não / não confirmado
Reboot pendente: sim / não / não confirmado
Estado de conformidade justificável:
Evidência ausente mais importante:
Próximo passo seguro, sem disparar novo job:
```

**Resposta de referência:** há relato de execução, mas **não há comprovação posterior de instalação efetiva**; o reboot deve ser confirmado na fonte. Antes de repetir o job, investigar a identidade da operação e solicitar/aguardar evidência pelo mecanismo autorizado.

### Critérios de conclusão

- [ ] Interpreto conformidade com fonte, idade e regra.
- [ ] Distingo patch publicado, oferecido, instalado e efetivo.
- [ ] Entendo a diferença entre criar, entregar, executar e verificar um job.
- [ ] Sei por que uma campanha piloto não deve avançar sem evidências exigidas.
- [ ] Não uso `exit code 0` como prova universal de correção.

**Continuação:** [Módulo 5 — Diagnóstico e primeira contribuição](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao).
