# Glossário técnico

| Termo | Significado neste projeto |
| --- | --- |
| Agent / agente | Binário no endpoint que coleta e executa jobs reconhecidos |
| Server / servidor | API, persistência, políticas de conformidade, orquestração e painel |
| Enrollment | Registro inicial da máquina no servidor |
| Check-in | Contato periódico autenticado do agente |
| Inventário | Foto do estado de hardware/SO/software, com origem e instante |
| Scan | Busca por atualizações e condições relacionadas |
| Fonte de verdade | Origem confiável que o SO/fornecedor usa para informar um fato |
| Freshness / frescor | Quão recente e válido é o dado observado |
| Advisory | Informação de segurança/correção de fornecedor ou distribuição |
| CVE | Identificador de vulnerabilidade no esquema CVE |
| CVRF | Formato de relatório de vulnerabilidades/correções |
| WSUS | Windows Server Update Services; fonte gerenciada para updates Windows |
| WUA | Windows Update Agent; interface do Windows Update |
| UBR | Update Build Revision (revisão numérica de build no Windows) |
| Backport | Correção aplicada por distro sem adotar a mesma versão upstream |
| Reboot pendente | Atualização/aplicação só será plenamente efetiva após reiniciar |
| Job | Ação controlada e tipada destinada a máquina específica |
| Campanha | Conjunto de jobs orquestrado por critérios e etapas |
| Anel | Conjunto de máquinas liberado em etapa/piloto |
| Janela | Intervalo permitido para execução/entrega conforme regra |
| Idempotência | Repetir pedido/operação sem produzir efeito indevido adicional |
| Migration | Alteração versionada do esquema de banco |
| OIDC | OpenID Connect, protocolo de autenticação baseado em identidade |
| Ed25519 | Algoritmo utilizado no desenho de assinaturas do projeto |
| RDM | Processo de gestão de mudanças; não substitui aprovação para produção |
| PR | Pull Request: proposta de alteração revisável |
| CI | Integração contínua: automações de build, testes e outras verificações |

**Conceito ainda confuso?** Abra uma issue de documentação com um exemplo de dúvida real.
