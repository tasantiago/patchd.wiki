# Trilha Júnior — Conhecendo e diagnosticando o patchd

A Trilha Júnior prepara colaboradores para **entender o funcionamento do patchd**, acompanhar a jornada de uma estação, interpretar dados e localizar problemas antes de contribuir com código.

> **Diferentemente da Trilha Pleno, esta formação não é um curso de Go.** Go, Git, SQL e testes aparecem apenas quando ajudam a investigar o produto. Todas as atividades podem começar com documentação, dados sintéticos e consultas autorizadas em homologação.

## Como os cinco módulos se conectam

| Etapa | Pergunta principal | Entrega da pessoa desenvolvedora |
| --- | --- | --- |
| [1 — Conhecendo o patchd](https://github.com/tasantiago/patchd/wiki/Trilha-junior-01-Primeiro-contato) | O que acontece com uma estação do cadastro à avaliação? | Mapa dos componentes e da jornada do equipamento |
| [2 — Instalação, agente e comunicação](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento) | Como o dispositivo se registra, faz check-in e envia dados? | Diagnóstico por camadas, sem alterar serviços |
| [3 — Inventário e fontes de dados](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go) | Como o sistema sabe quais softwares e patches existem? | Mapa da origem, horário e completude de uma coleta |
| [4 — Atualizações, compliance e jobs](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo) | Como uma evidência vira estado e como uma ação é comprovada? | Análise de conformidade e linha do tempo de um job |
| [5 — Diagnóstico e contribuição](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao) | Como transformar um incidente em correção pequena e segura? | Relatório de incidente e proposta de Issue ou PR |

**Atenção à navegação:** os endereços (slugs) das cinco páginas anteriores foram preservados para não quebrar os links já existentes; o conteúdo e os títulos foram reformulados.

## Roteiro de leitura

1. Entenda o comportamento esperado do sistema, começando por [Visão geral](https://github.com/tasantiago/patchd/wiki/Visao-geral-do-projeto) e [Fluxos principais](https://github.com/tasantiago/patchd/wiki/Fluxos-principais).
2. Estude um módulo por vez; não execute operações privilegiadas.
3. Confronte as descrições com a [documentação do repositório](https://github.com/tasantiago/patchd/tree/main/docs) e com a release de homologação, quando disponível.
4. Registre sempre **evidência, data, origem, hipótese e conclusão**.
5. Peça revisão do mantenedor após cada entrega.

## Exercício contínuo: acompanhe um único dispositivo fictício

Considere `LAB-APRENDIZ-01`:

| Evento fictício | O que muda? | O que ainda não sabemos? |
| --- | --- | --- |
| Agente instalado | Pode existir processo local | Se possui registro e conexão |
| Serviço executando | Processo local está ativo | Se TLS e credenciais funcionam |
| Check-in aceito | Há comunicação válida no instante observado | Se inventário e scans ocorreram |
| Inventário recebido | Dados de SO/software foram observados segundo uma fonte | Se atualização está disponível/aplicada |
| Scan válido | Atualizações podem ser avaliadas pela fonte efetiva | Se política exige ação e há reboot |
| Job reportado | Existe evento de execução | Se o efeito foi confirmado |
| Nova coleta após ação | Resultado do sistema pode ser observado | Se a política completa foi satisfeita |

Cada módulo responde uma parte desse quadro. **Não confunda estados e não preencha lacunas por suposição.**

## Limites de segurança

- Usar dados sintéticos ou máquinas explicitamente autorizadas em homologação.
- Não publicar tokens, segredos, certificados privados, inventário real ou identificadores institucionais.
- Não executar jobs, instalar patches, reiniciar estações, alterar identidade ou apagar registros como atividade didática.
- Não usar `--insecure` como correção de TLS.
- Não assumir que uma regra descrita nos requisitos está implementada em todas as versões.

## Como o mantenedor avalia a conclusão

O participante deve conseguir explicar a diferença entre check-in, inventário, scan, compliance, job e verificação de resultado. A avaliação inclui a capacidade de produzir um relatório com hipóteses concorrentes e um teste seguro, sem declarar causa sem evidência. Uma proposta de melhoria ou PR é útil, mas **não precisa envolver mudança de código** se o problema demonstrado for documental ou operacional.

### Relação com a Trilha Pleno

- **Júnior:** encontra a etapa com falha, reúne evidências, localiza requisito e propõe correção delimitada.
- **Pleno:** projeta e implementa mudanças entre API, banco, agente e sistema operacional; cobre concorrência, compatibilidade e segurança.

[Começar pelo Módulo 1](https://github.com/tasantiago/patchd/wiki/Trilha-junior-01-Primeiro-contato) · [Consultar o Manual do Usuário](https://github.com/tasantiago/patchd/wiki/Manual-do-usuario) · [Trilha Pleno](https://github.com/tasantiago/patchd/wiki/Trilha-pleno)
