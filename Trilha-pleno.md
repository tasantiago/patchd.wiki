# Trilha pleno — responsabilidade sobre um fluxo inteiro

**Objetivo:** assumir mudanças interligadas de forma planejada, com contrato claro, compatibilidade e testes realistas.

## Etapa 1 — desenho antes do código

Mapeie um fluxo completo (por exemplo: check-in → scan → persistência → compliance → painel). Identifique contratos, tolerância a falhas, autorização, timeouts, concorrência e rastreabilidade no banco.

## Etapa 2 — análise de impacto

Antes de tocar servidor/agente, responda:

1. O que acontece quando o agente é mais antigo que o servidor?
2. O que acontece sem rede, após reboot ou com relógio divergente?
3. A transição de estado do banco é idempotente?
4. Existe condição de corrida entre instâncias?
5. Como testes demonstram falhas de autorização e payload adulterado?
6. O que será registrado em log sem expor segredo?
7. Como migrar/retroceder com segurança?

## Etapa 3 — implementação

Escreva um plano resumido no corpo da issue ou PR: cenário, estados, mudanças de contrato, testes e riscos. Implemente uma etapa por vez, mantendo backward compatibility quando necessário. Migrations e jobs merecem revisão cruzada por alguém do servidor e alguém do agente.

## Etapa 4 — revisão e entrega

- Unitários: casos extremos e negativas.
- Integração: banco e handlers em ambiente isolado.
- Plataforma: validação em VM quando SO importa.
- Segurança: ameaça nova, se houver.
- Documentação: requisito e página específica atualizados.

**Primeiros temas de pleno:** testes de transições de campanha, concorrência de fila, integridade de estado, normalização/versão de fonte, comportamento offline e desenho de migração. Alguns exigirão um mantenedor para autorizar execução funcional.
