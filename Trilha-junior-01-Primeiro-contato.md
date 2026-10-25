# Trilha Júnior — Módulo 1: Entendendo o patchd como sistema

> **Público:** pessoa desenvolvedora júnior que está chegando ao projeto.  
> **Meta:** explicar a jornada de um equipamento e o papel de cada componente antes de alterar código.  
> **Pré-requisito:** saber navegar por arquivos e páginas da Wiki. **Não é necessário programar nesta aula.**

[Voltar à Trilha Júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior) · [Próximo: agente e comunicação](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento)

## 1. O problema que o patchd pretende resolver

Uma organização possui máquinas Windows, Linux e macOS. Saber que um computador está ligado não responde a perguntas como:

- Qual sistema operacional e qual versão estão instalados?
- O inventário de software ainda é confiável?
- Quais atualizações são oferecidas pela fonte efetiva da máquina?
- Uma atualização foi apenas solicitada, executada ou efetivamente aplicada?
- O equipamento atende à política de conformidade? Com qual evidência?

O **patchd** é o sistema de gerenciamento de inventário e atualizações descrito em seus [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md). O propósito desta formação é acompanhar essas perguntas ao longo do sistema, não decorar classes e arquivos.

**Regra de ouro:** o agente observa e executa ações autorizadas; o servidor centraliza políticas e decisões. Um registro disponível não significa automaticamente informação atualizada nem equipamento conforme.

## 2. Quem faz o quê?

| Componente | Responsabilidade conceitual | O que NÃO devemos concluir apenas por ele |
| --- | --- | --- |
| `patchd-agent` | Consultar fontes do sistema operacional, enviar coletas, receber e validar ações autorizadas | Agente em execução ≠ inventário recente |
| `patchd-server` | Autenticar/validar mensagens, manter estado, avaliar políticas, coordenar operações | Requisição aceita ≠ correção aplicada |
| PostgreSQL | Persistir dados, relacionamentos e históricos de operação | Linha no banco ≠ dado atualizado e válido |
| Fontes do SO | Informar programas, versões, atualizações e estado do sistema | Fonte indisponível ≠ ausência de atualização |
| Interface web | Mostrar ao operador o estado conhecido e permitir ações conforme autorização | Cor verde na tela não substitui evidência válida |

**Atenção:** o desenho acima representa a arquitetura lógica descrita na documentação existente. O comportamento da versão utilizada deve ser verificado no código, na release e nos testes correspondentes.

```mermaid
flowchart LR
  OS[Windows / Linux / macOS] -->|Fontes nativas| AG[Agente]
  AG -->|Contato e coletas| API[Servidor / API]
  API <--> DB[(PostgreSQL)]
  API --> POL[Políticas e avaliação]
  UI[Painel e operador] --> API
  API -->|Jobs autorizados| AG
```

## 3. A jornada de um equipamento — oito acontecimentos distintos

Imagine um computador fictício `PC-EXEMPLO-01` (nome inventado, sem relação com uma máquina real).

1. **Instalação:** o software do agente é colocado na estação por um procedimento aprovado.
2. **Registro/enrollment:** a máquina passa por um processo de identificação/autorização; o modo exato depende da implementação.
3. **Check-in:** o agente consegue se comunicar com o servidor e informa presença/estado.
4. **Inventário:** informações de sistema operacional e software são coletadas e enviadas.
5. **Scan de atualização:** o agente consulta a fonte de patches aplicável àquela máquina.
6. **Avaliação:** o servidor analisa idade, completude, fonte e política; calcula o estado conhecido.
7. **Operação autorizada:** quando permitido, uma ação tipada pode ser oferecida ao agente, como novo scan.
8. **Verificação:** nova evidência determina se a operação provocou o efeito esperado.

**Esses passos não são equivalentes.** Uma máquina pode estar registrada sem ter feito check-in; pode fazer check-in e falhar no inventário; pode concluir um instalador e continuar precisando reiniciar.

### Quadro de evidências

| Afirmação | Evidência necessária | Evidência insuficiente |
| --- | --- | --- |
| “O agente está instalado” | Serviço/pacote ou binário identificável na estação | Registro antigo no painel |
| “A máquina se comunica” | Contato recente válido e identificável no servidor | Processo local em execução |
| “O inventário é atual” | Coleta com origem e horário dentro do limite definido | Check-in recente sozinho |
| “Não há patches aplicáveis” | Scan concluído por fonte disponível, com contexto e data | Lista vazia de uma consulta que falhou |
| “Job resolveu o problema” | Nova observação do estado esperado, respeitando reboot e política | Apenas HTTP 200 ou código de saída 0 |

## 4. Caso resolvido — o que significa “online, mas desatualizado”?

**Dados fictícios para ensino:**

- Equipamento: `PC-EXEMPLO-01`, Windows.
- Último contato com o servidor: hoje, às 09:15.
- Último inventário aceito: três dias atrás.
- Último scan de atualizações: não identificado.
- Resultado anterior: zero patches listados.

**Análise passo a passo:**

1. O check-in indica comunicação recente **se o servidor autenticou e persistiu esse contato**.
2. O inventário possui idade própria; contato novo não atualiza automaticamente o horário da coleta anterior.
3. Não há prova de que o scan tenha sido concluído com sucesso.
4. A lista anterior vazia não autoriza concluir “em dia”.
5. O diagnóstico inicial deve ser **“comunicação observada; estado de atualizações não confirmado”**.
6. A investigação continua nos registros e nas fontes de dados, sem disparar atualizações.

### Pergunta ao colaborador

Se o painel mostrasse uma etiqueta “em dia” nesse cenário, qual problema você investigaria primeiro? Resposta esperada: identificar a fonte, a data e a regra que produziram a etiqueta. **Não** começar alterando a cor da interface nem executar um patch para “ver se melhora”.

## 5. Explorando a aplicação sem alterar nada

Se houver ambiente de homologação e perfil **somente leitura**, siga este roteiro. Não invente uma tela: registre os nomes que encontrar na release instalada.

1. Acesse o endereço de homologação fornecido pelo responsável.
2. Identifique onde se consultam dispositivos, último contato, inventário e histórico de ações — se essas áreas estiverem disponíveis para o seu perfil.
3. Escolha um equipamento fictício de teste ou explicitamente autorizado.
4. Anote quais dados a interface mostra: identificação, SO, último contato, último inventário, último scan, origem, estado e motivo.
5. Para campos inexistentes, escreva **“não exibido nesta versão”**.
6. Compare o observado com a [visão geral](https://github.com/tasantiago/patchd/wiki/Visao-geral-do-projeto), os [fluxos](https://github.com/tasantiago/patchd/wiki/Fluxos-principais) e os [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).

**Sem acesso à aplicação?** Faça a leitura documental e registre explicitamente que a inspeção de telas ficou pendente. Não use imagens antigas como prova da versão atual.

## 6. Onde procurar a verdade no projeto

Leia, nesta ordem, os arquivos do [repositório](https://github.com/tasantiago/patchd):

1. `README.md`: contexto e objetivo da versão.
2. `docs/requisitos.md`: comportamento esperado; não é prova de implementação.
3. `docs/fontes-de-verdade.md`: de onde podem vir os dados.
4. `docs/operacao.md`: procedimentos previstos de instalação/operação.
5. `docs/seguranca.md`: limites de privilégio, identidade e ações.
6. `docs/rotas.md`: contratos HTTP documentados, a confirmar na revisão.

O passo inicial é **entender**, não executar tudo o que aparece nesses arquivos.

Se você já possuir Git, uma única consulta de leitura ajuda a identificar a revisão:

```bash
git rev-parse --short HEAD
git status --short
```

## 7. Atividade guiada — faça seu mapa do sistema

Preencha este quadro usando a documentação e, quando disponível, o painel homologado:

| Pergunta | Minha resposta | Evidência (página, tela ou arquivo) |
| --- | --- | --- |
| Quem consulta o software instalado? | | |
| Quem mantém a identidade da máquina? | | |
| O que um check-in comprova? | | |
| Qual componente calcula compliance? | | |
| Onde aparecem resultados de um job? | | |
| Qual evento comprova uma atualização? | | |

### O que entregar

Um texto de uma página com: **diagrama de 5 componentes**, a **jornada de 8 passos** em suas palavras, **dois estados que podem ser confundidos** e **uma dúvida cuja resposta dependa de confirmar o código atual**.

### Critérios de conclusão

- [ ] Diferencio agente, servidor, PostgreSQL, fonte de dados e interface.
- [ ] Sei explicar por que check-in e inventário não são sinônimos.
- [ ] Não declaro “em dia” sem evidência recente.
- [ ] Consigo indicar o documento que suporta cada explicação.
- [ ] Distingo requisito documentado de funcionalidade confirmada na release.

**Continuação:** [Módulo 2 — Agente, instalação e comunicação](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento).
