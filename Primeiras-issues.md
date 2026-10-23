# Primeiras issues — sugestões de escopo

> **Atenção:** esta é uma carteira de tarefas **candidatas**, não uma auditoria de bugs reais. Abra uma issue somente depois de verificar que o trabalho não foi realizado e não está duplicado.

| Proposta | Dificuldade | Como aceitar a entrega |
| --- | --- | --- |
| Auditar links da Wiki após publicação | Júnior | Todos os links internos abrem a página correta |
| Criar exemplos de testes para comparadores de versão, com dados sintéticos | Júnior | Testes cobrem ordenação, versões iguais e dados inválidos |
| Documentar a execução dos testes que exigem banco | Júnior/Pleno | Guia reproduzível em ambiente isolado, sem dados internos |
| Cobrir ausência/erro de uma fonte de inventário | Júnior/Pleno | Teste mostra estado explícito, sem inventar dado |
| Mapear um fluxo de API à rota e aos testes | Júnior/Pleno | Referências a código e teste revisadas pelo mantenedor |
| Testar frescor de dado na avaliação de compliance | Pleno | Casos com check-in recente/antigo confirmam RF-23 |
| Testar concorrência de avanço entre duas instâncias | Pleno | Teste de integração demonstra que não ocorre liberação dupla |
| Revisar testes negativos de autorização para uma rota nova | Pleno | Casos sem sessão/credencial errada são rejeitados |
| Investigar compatibilidade servidor/agente em rollout parcial | Pleno | Matriz de versões e comportamentos com testes claros |

## Como escrever uma issue boa

**Título:** `test(compliance): cobrir máquina com check-in antigo`

**Contexto:** link para RF-23 e função/teste existente; como observar o estado atual.

**Objetivo:** validar que um scan antigo bom não classifica máquina como 'em dia' após o limiar de frescor.

**Fora do escopo:** mudar limiar ou lógica de atualização.

**Critérios de aceite:** dados sintéticos, um teste positivo, um teste negativo, sem banco real.

## Evite como primeira issue

Novos tipos de jobs, autenticação, rotação de chaves, alteração de senha de BIOS, execução de instalação, reinício ou mudança de esquema de banco em produção. Esses itens são críticos e exigem discussão e responsável técnico.
