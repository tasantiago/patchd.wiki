# Trilha Júnior — Módulo 5: Diagnóstico do patchd e primeira contribuição

> **Meta:** transformar uma observação do sistema em um relato técnico reproduzível e, quando fizer sentido, em uma melhoria pequena e segura.  
> **Regra desta aula:** investigar primeiro; editar código depois; executar mudanças privilegiadas somente em um fluxo autorizado e revisado.

[Voltar à Trilha Júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior) · [Evolução: Trilha Pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno)

## 1. O que esperamos de um desenvolvedor júnior no patchd?

Não é saber implementar um mecanismo de atualização do zero. É conseguir:

1. Identificar **qual função do sistema** está envolvida: instalação, comunicação, inventário, scan, avaliação, job, painel.
2. Reproduzir o problema em homologação ou demonstrá-lo por dados fictícios consistentes.
3. Distinguir **fato observado**, **hipótese** e **conclusão**.
4. Localizar o requisito/documento que descreve o comportamento esperado.
5. Encontrar um ponto de investigação no repositório **sem alterar operações perigosas**.
6. Escrever uma Issue que outra pessoa consiga compreender.
7. Propor uma correção documental, mensagem de erro, teste ou ajuste de baixo risco, mediante revisão.

## 2. Método de diagnóstico: observação → evidência → hipótese → verificação

**Observação** é o que alguém vê: “inventário antigo”. **Evidência** é o dado verificável que sustenta a observação: horário da última coleta e consulta que o exibiu. **Hipótese** é uma explicação possível: “falha do coletor de software”. **Verificação** é o experimento ou leitura que permite confirmar/refutar essa hipótese.

```mermaid
flowchart TD
  O[Observação] --> E[Evidência, origem e horário]
  E --> F[Localizar etapa do fluxo]
  F --> H[Hipóteses concorrentes]
  H --> T[Teste seguro e autorizado]
  T --> C{Confirmou?}
  C -->|Sim| R[Propor correção limitada]
  C -->|Não| H
```

**Erro a evitar:** “o sistema não atualiza porque o agente está com bug”. Isso é diagnóstico prematuro. Primeiro separe se o problema está na fonte do SO, no coletor, na comunicação, na persistência, na regra ou na interface.

## 3. Cinco casos práticos e por onde começar

| Caso | Sintoma | Primeira verificação | NÃO fazer como primeira medida |
| --- | --- | --- | --- |
| A | Agente instalado, mas sem check-in | Serviço, DNS, TLS, identidade e logs | Reinstalar em toda a frota |
| B | Check-in recente, software desatualizado no painel | Horário/fonte do inventário, ingestão e filtros | Dizer que o agente está offline |
| C | Software aparece em duplicidade | Fontes, identificadores, versão e regra de normalização | Apagar entradas diretamente no banco |
| D | Job reportado como concluído, efeito ausente | Tipo, alvo, evidência posterior e reboot | Disparar novamente sem verificar identidade do job |
| E | Compliance muda após perda do catálogo | Disponibilidade e data da fonte/catálogo | Converter falha em “sem patches” |

### Caso A — exemplo resolvido

`LAB-07` não aparece com contato recente. Na estação, serviço executando; DNS resolve; TLS falha por cadeia de confiança incompleta.

**Conclusão provisória correta:** a falha TLS explica por que a comunicação pode não ter avançado, mas **não comprova** se o servidor aceitaria a identidade depois de corrigida a confiança. A ação é encaminhar conferência de certificados no fluxo oficial, sem `--insecure`.

### Caso B — exemplo resolvido

`LAB-08` faz check-in a cada período, mas o inventário continua com data antiga. O júnior descobre nos registros de homologação que o coletor local retornou erro antes do envio.

**Conclusão:** a conectividade está operacional no fluxo do check-in observado, mas o fluxo de coleta falhou. Escopo de melhoria possível: mensagem de erro mais específica e teste que assegure que a falha não vire “coleta bem-sucedida com zero itens”. O nome do arquivo de código só poderá ser definido após encontrá-lo na revisão.

### Caso C — duplicidade

Um programa aparece duas vezes no inventário. Compare identificadores da instalação, arquitetura 32/64 bits, fontes e versões. **Duas linhas semelhantes não são necessariamente o mesmo registro**. Documente a regra de identidade/correlação antes de alterar deduplicação.

### Caso D — job sem evidência

Servidor possui registro de job, mas não há coleta posterior. O problema pode estar na transmissão, na fonte de atualização, no reboot, na execução ou na persistência. Descreva o último passo confirmado; evite transformar timeout em falha definitiva e repetir uma operação que talvez tenha acontecido.

### Caso E — conformidade inesperada

Com a fonte indisponível, o painel mantém status verde antigo. Verifique a idade da evidência e a precedência das regras documentadas. A proposta de correção pode ser impedir que erro de coleta seja interpretado como lista vazia, **se o comportamento real e o requisito sustentarem o defeito**.

## 4. Como rastrear um problema no repositório sem virar aula de sintaxe Go

O objetivo da leitura de código é responder “**onde o sistema recebe, transforma e exibe essa informação?**”, não dominar o idioma Go inteiro.

Na cópia local do repositório, os comandos seguintes são consultas, não alteram arquivos:

```bash
git rev-parse --short HEAD
git grep -n -i 'checkin' -- '*.go' '*.md'
git grep -n -i 'inventory' -- '*.go' '*.md'
git grep -n -i 'compliance' -- '*.go' '*.md'
git grep -n -i 'job' -- '*.go' '*.md'
```

Nenhum resultado pode apenas significar que a implementação utiliza outros termos. Leia o [mapa do repositório](https://github.com/tasantiago/patchd/wiki/Mapa-do-repositorio) e siga o fluxo relacionado ao incidente. Não presuma pacote, função ou rota sem identificar sua ocorrência real.

**Mapa mínimo que queremos obter:**

```text
Problema observado: inventário não atualiza
Fonte do SO: onde é consultada (confirmado / não identificado)
Agente: onde prepara ou envia a informação
Servidor: onde valida e persiste
Interface: onde consulta/exibe o resultado
Teste existente: caminho e caso coberto, se localizado
Risco da alteração: baixo / requer mantenedor / não confirmado
```

## 5. Da investigação à Issue

Uma Issue bem descrita permite que outra pessoa valide a hipótese sem acesso a seu computador.

```markdown
# Inventário antigo apesar de check-in recente (homologação)

## Contexto
- Revisão: <hash real>
- Ambiente: homologação isolada
- Plataforma: Windows/Linux/macOS, conforme teste
- Dados usados: sintéticos ou anonimizados

## Comportamento esperado
Segundo <documento e seção>, uma coleta válida deveria ...

## Comportamento observado
O check-in consta às <hora>; inventário consultado consta às <hora>.

## Evidências
- Origem do dado e momento da coleta
- Log sem tokens ou nomes pessoais
- Trechos de código/documento encontrados

## Hipóteses
1. Falha do coletor: não confirmada / confirmada por ...
2. Erro de envio: não confirmado / refutado por ...

## Reprodução
Etapas seguras, sem operar dispositivos de produção.

## Critério de aceite
Quando o coletor falhar, o servidor não deve exibir a falha
como um inventário vazio bem-sucedido.

## Limites
Não envolve execução de jobs, reinícios ou alterações de identidade.
```

**Atenção:** a Issue é um modelo didático. Abra somente problemas realmente observados e cujos critérios sejam coerentes com o requisito e o comportamento existente.

## 6. Primeiro PR: pequena melhoria do patchd, não exercício genérico

Escolha uma mudança conectada ao diagnóstico e aprovada por um mantenedor. Exemplos:

- Explicar melhor no manual a diferença entre check-in e coleta.
- Corrigir uma mensagem de erro sem expor detalhes sensíveis.
- Documentar a diferença entre retorno vazio e fonte indisponível.
- Acrescentar um teste a um **parser já existente** para uma resposta parcial, sem chamadas privilegiadas.
- Corrigir uma exibição que atribui status de conformidade indevido **após provar o requisito e identificar o código**.

Evite como primeira contribuição: mudança de assinatura de jobs, mecanismo de atualização, credenciais, BIOS, reinício, exclusão de equipamentos, migração destrutiva e autorização de usuários.

### Fluxo reduzido de Git (somente depois de aprovar a Issue)

```bash
# Na sua cópia já clonada, confirme a branch principal vigente.
git status --short
git switch main
git pull --ff-only origin main
git switch -c docs/esclarece-inventario-e-checkin

# Após uma alteração documental aprovada:
git diff --check
git diff --stat
# Adicione explicitamente apenas o arquivo modificado.
git add CAMINHO_REAL_DO_ARQUIVO
git commit -m "docs: esclarece diferenca entre check-in e inventario"
```

O envio deve respeitar permissões e o fluxo de branch ou fork adotado pelo projeto. O PR deve registrar qual evidência motivou a mudança, o escopo, a verificação feita e o que ainda não foi testado.

## 7. Como revisar uma mudança em um sistema de gerenciamento de endpoints

| Pergunta do revisor | Por que importa |
| --- | --- |
| Corrige o comportamento observado? | Evita trabalho de código sem problema comprovado |
| Preserva diferença entre desconhecido e zero? | Evita falsa conformidade |
| Mantém autorização e escopo? | Evita ações fora da máquina/grupo permitido |
| Muda operação privilegiada? | Exige revisão de segurança e testes ampliados |
| Documenta plataforma e fonte? | Evita correções que só funcionam em um SO |
| Tem evidência de teste ou limitação explícita? | Permite decidir se a alteração é segura |

## 8. Atividade final — incidente completo

Receba do responsável um cenário sintético ou de homologação com três informações: **hora de check-in, hora de inventário e resultado de um scan**. Em até duas páginas:

1. Explique o estado que pode ser afirmado.
2. Liste **pelo menos duas hipóteses** para qualquer discrepância.
3. Mostre uma evidência que diferenciaria essas hipóteses.
4. Indique qual componente deve ser investigado primeiro.
5. Proponha um teste de leitura que não afete a estação.
6. Escreva o rascunho de Issue e classifique o risco de uma possível mudança.

**Exemplo sintético:** check-in hoje; inventário há seis dias; scan indisponível; painel exibe “em dia”. Resposta esperada: apontar inconsistência **potencial** entre estado da interface e evidências, verificando a política de frescor e a regra efetiva da release antes de afirmar defeito. Não basta repetir um job nem reinstalar o agente.

## 9. Avaliação de conclusão da Trilha Júnior

- [ ] Explica o fluxo do dispositivo do registro à avaliação.
- [ ] Distingue check-in, inventário e scan.
- [ ] Consulta fontes nativas de maneira segura, com noção de limitações.
- [ ] Interpreta compliance e resultado de jobs com evidências.
- [ ] Consegue produzir um diagnóstico sem inventar causa.
- [ ] Relaciona um problema do patchd a uma melhoria pequena e revisável.
- [ ] Reconhece quando é necessário escalar para desenvolvedor pleno/mantenedor.

**Conclusão da documentação não é aprovação automática do colaborador.** O mantenedor valida a entrega concreta. Após essa etapa, prossiga para a [Trilha Pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno) ou para mais investigações supervisionadas.
