# Trilha júnior — das primeiras leituras ao primeiro PR

**Objetivo:** desenvolver autonomia em tarefas delimitadas, preservando invariantes do sistema.

## Etapa 1 — contexto

**Inicie pela aula guiada:** [Módulo 1 — Primeiro contato](https://github.com/tasantiago/patchd/wiki/Trilha-junior-01-Primeiro-contato).

Leia [Home](https://github.com/tasantiago/patchd/wiki/Home), [Visão geral](https://github.com/tasantiago/patchd/wiki/Visao-geral-do-projeto), [Arquitetura](https://github.com/tasantiago/patchd/wiki/Arquitetura) e [Glossário](https://github.com/tasantiago/patchd/wiki/Glossario). Explique para alguém: **o agente coleta e executa; o servidor decide**.

## Etapa 2 — ambiente

**Faça a aula guiada:** [Módulo 2 — Ambiente de desenvolvimento](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento).

Siga [Ambiente de desenvolvimento](https://github.com/tasantiago/patchd/wiki/Ambiente-de-desenvolvimento). Confirme `go version`, compilação e, quando possível, testes. Se falhar, abra issue com diagnóstico objetivo: qual comando, erro, SO e o que já tentou.

## Etapa 3 — rastreamento

**Faça a aula guiada:** [Módulo 3 — Entendendo o código Go](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go).

Escolha uma função simples. Localize: entrada → validação → regra → resultado → teste. Não comece por jobs que instalam software, reiniciam equipamentos ou alteram BIOS.

## Etapa 4 — testes e qualidade de código

**Faça a aula guiada:** [Módulo 4 — Testes e qualidade de código](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo).

Aprenda a usar `testing`, testes em tabela, `go vet`, `gofmt` e cobertura em um laboratório isolado. Depois escolha **uma função real e sem efeitos externos** para propor um novo caso de teste.

## Etapa 5 — primeira entrega

**Aula guiada:** [Módulo 5 — Primeira contribuição](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao).

Escolha uma Issue real e de baixo risco, crie uma branch ou fork, produza uma alteração mínima, execute as validações aplicáveis e abra um Pull Request para revisão. Aprovação e merge cabem ao mantenedor.


Boas candidatas:

- Corrigir instrução inconsistente, com link para a fonte de verdade.
- Adicionar teste para parser que já existe, com fixture sintética.
- Cobrir caso de erro tratado de forma incorreta, sem modificar API pública.
- Melhorar mensagem de erro sem vazar informação confidencial.

## Como saber se concluiu

- [ ] Consigo explicar o requisito que toquei.
- [ ] Consigo rodar o teste que cobre a mudança.
- [ ] Sei dizer o que **não foi testado**.
- [ ] O PR descreve risco e evidência.
- [ ] Recebi revisão e resolvi comentários sem perder escopo.

**Evolução recomendada:** repetir o ciclo com um teste de integração ou refatoração local antes de assumir uma operação privilegiada.
