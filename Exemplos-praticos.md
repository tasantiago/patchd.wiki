# Exemplos práticos — patchd

> **Atualização da formação júnior:** os módulos 1–5 passaram a tratar da jornada da estação, da coleta e do diagnóstico do **patchd**. Exemplos genéricos de Go/testes permanecem como apoio para a Trilha Pleno, e não como pré-requisitos para entender o sistema. [Veja a nova trilha](https://github.com/tasantiago/patchd/wiki/Trilha-junior).


Este índice reúne atividades reproduzíveis para quem desenvolve e opera o patchd. Os exemplos foram acrescentados à documentação em 25/10/2026 e devem ser **confrontados com o commit da release utilizada**. Não se presume que os nomes de API, tabelas, serviços, componentes, arquivos ou telas ilustrativos estejam implementados.

## Como utilizar um exemplo

1. Leia os **pré-requisitos** e registre `git rev-parse HEAD` quando se tratar de código.
2. Observe se é **somente leitura**, **demonstração em código fictício** ou **operação a homologar**.
3. Execute somente o que se aplica ao ambiente e para o qual você possui autorização.
4. Registre **comando ou ação → resultado esperado → resultado real → análise do erro**.
5. Se algo divergir, procure o contrato/documento técnico da revisão; não force alterações em produção.

## Layout e experiência do usuário

| Exemplo | Onde encontrar | Entrega |
| --- | --- | --- |
| Descobrir a tecnologia e localizar tela real | [Layout 1](https://github.com/tasantiago/patchd/wiki/Layout-01-Mapeamento-da-interface) | Mapa de componentes, arquivos e chamadas |
| Mensagens acessíveis e responsividade | [Layout 2](https://github.com/tasantiago/patchd/wiki/Layout-02-Componentes-e-design-visual) | Estados claros e CSS validado |
| Lidar com 200 vazio, 403 e 503 na interface | [Layout 3](https://github.com/tasantiago/patchd/wiki/Layout-03-Fluxo-de-edicao) | Matriz de regressão e PR |
| Testar “não avaliado” e acessibilidade | [Layout 4](https://github.com/tasantiago/patchd/wiki/Layout-04-Qualidade-e-revisao) | Evidências de revisão |

## Instalação, configuração e uso

| Exemplo | Onde encontrar | Entrega |
| --- | --- | --- |
| Inspecionar método de implantação e Compose | [Instalação](https://github.com/tasantiago/patchd/wiki/Usuario-01-Instalacao) | Método/versão confirmados |
| Verificar serviço de agente por sistema | [Instalação](https://github.com/tasantiago/patchd/wiki/Usuario-01-Instalacao) | Estado e origem do agente |
| Testar identidade, autorização e TLS | [Configuração](https://github.com/tasantiago/patchd/wiki/Usuario-02-Configuracao) | Matriz de controle de acesso |
| Interpretar quatro equipamentos fictícios | [Utilização](https://github.com/tasantiago/patchd/wiki/Usuario-03-Utilizacao) | Decisão coerente e cálculo transparente |
| Compreender “job executado, não verificado” | [Utilização](https://github.com/tasantiago/patchd/wiki/Usuario-03-Utilizacao) | Conduta segura para operador |
| Inspecionar serviços e backup em homologação | [Manutenção](https://github.com/tasantiago/patchd/wiki/Usuario-04-Manutencao) | Plano de recuperação verificável |
| Investigar falhas por DNS, TLS, HTTP e agente | [Diagnóstico](https://github.com/tasantiago/patchd/wiki/Usuario-05-Diagnostico) | Chamado técnico reproduzível |

## Desenvolvimento júnior e pleno

| Exemplo | Onde encontrar |
| --- | --- |
| Mapear a jornada de um dispositivo e os componentes | [Júnior 1](https://github.com/tasantiago/patchd/wiki/Trilha-junior-01-Primeiro-contato) |
| Diagnosticar instalação, serviço e check-in sem alterar produção | [Júnior 2](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento) |
| Comparar fonte, data e completude de inventário | [Júnior 3](https://github.com/tasantiago/patchd/wiki/Trilha-junior-03-Entendendo-o-codigo-Go) |
| Interpretar compliance e distinguir execução de verificação | [Júnior 4](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo) |
| Produzir incidente reproduzível e propor melhoria de baixo risco | [Júnior 5](https://github.com/tasantiago/patchd/wiki/Trilha-junior-05-Primeira-contribuicao) |
| Rastrear check-in e contrato | [Pleno 1](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-01-Arquitetura-e-contratos) |
| Construir testes negativos de API com `httptest` | [Pleno 2](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-02-API-REST-validacao-e-autorizacao) |
| Proteger persistência de coleta fora de ordem | [Pleno 3](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-03-PostgreSQL-transacoes-e-migrations) |
| Escolher quando uma requisição pode ser repetida | [Pleno 4](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-04-Comunicacao-agente-servidor-e-resiliencia) |
| Revisar duplicidade de jobs | [Pleno 5](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-05-Jobs-campanhas-e-maquinas-de-estados) |
| Diferenciar fonte indisponível de zero patches | [Pleno 6](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-06-Integracao-multiplataforma-e-fontes-de-verdade) |
| Preparar Issue e PR ponta a ponta | [Pleno 7](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-07-Entrega-ponta-a-ponta-e-revisao-tecnica) |

## Registro de execução recomendado

```text
Exemplo: <título>
Commit/release: <confirmar>
Ambiente: <desenvolvimento/homologação>
Autor e autorização: <não incluir segredo>
Pré-condição: <condição verificada>
Resultado esperado: <critério objetivo>
Resultado observado: <resultado real>
Evidência: <log anonimizado/caminho do teste/captura>
Lacunas: <não confirmado>
Decisão: <concluído/corrigir/escalar>
```

## Limites de segurança

Não executar comandos de instalação, upgrade, restauração, inscrição de agente ou jobs privilegiados em produção somente com base na Wiki. Exemplos de SQL usam estruturas fictícias. URLs terminadas em `.invalid` são propositalmente ilustrativas. Senhas, tokens e dados pessoais não pertencem a Issues públicas nem a capturas de documentação.

## Referências externas

- [Docker Compose CLI e validação de configuração](https://docs.docker.com/reference/cli/docker/compose/config/)
- [Go — testes e transações](https://go.dev/doc/)
- [PostgreSQL — pg_dump](https://www.postgresql.org/docs/current/app-pgdump.html)
- [W3C — WCAG 2.2](https://www.w3.org/TR/WCAG22/)
