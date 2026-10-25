# Jobs e campanhas

Um job é uma ação **tipada, assinada, destinada a uma máquina e limitada no tempo**. A regra central é: o servidor solicita, o agente valida e executa, e o servidor confirma o efeito com novas evidências.

## Máquina de estados documentada

```mermaid
stateDiagram-v2
  [*] --> pendente
  pendente --> entregue
  pendente --> cancelado
  pendente --> expirado
  entregue --> concluido
  entregue --> falhou
  entregue --> rejeitado
```

A versão documentada inclui o job `rescan`, atualização Linux com limites específicos, reboot com aviso e atualização Windows via WUA; para demais tipos consulte a implementação e o requisito RF-08. **Nunca aceite nomes de jobs ou parâmetros desconhecidos por compatibilidade improvisada.**

## Requisitos de segurança de um job

- Identidade da máquina-alvo, validade e assinatura verificadas antes do efeito.
- Tipos e parâmetros em lista fechada, sem shell arbitrário.
- Repetições, atrasos e resultados fora de ordem não podem produzir novo efeito involuntário.
- Confirmação por novo scan/estado, não por `exit code` isolado.
- Auditoria de criação, autor, decisão e resultado.
- Bloqueio ou tratamento expresso para máquinas aposentadas.

## Campanhas e anéis

O requisito descreve anéis de `0` (piloto) a `9`, janelas semanais por fuso local e avanço por resultados: o primeiro anel é liberado, observado, e o próximo é liberado conforme regras. Uma falha deve **pausar** o avanço automático até decisão autorizada. O servidor usa coordenação no PostgreSQL para evitar que instâncias paralelas avancem o mesmo anel.

## Trabalho inicial adequado a júnior

Criar teste unitário que demonstre a recusa de um tipo de job desconhecido ou uma máquina-alvo incorreta **sem invocar o SO**. Já mudanças nos mecanismos de assinatura, replay, execução real ou reinício são de alta criticidade e exigem mantenedor.

Fonte: [RF-08 e RF-25](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).

## Aprofundamento para desenvolvedores plenos

Consulte [Trilha pleno — Módulo 5: Jobs, campanhas e máquinas de estados](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-05-Jobs-campanhas-e-maquinas-de-estados) para exercícios de rastreabilidade, concorrência, idempotência, evidência de efeito e progressão segura de campanhas. Os modelos avançados apresentados nessa aula são didáticos e dependem de validação na revisão do código.

## Exemplo prático: campanha-piloto proposta, sem disparo

```text
Campanha: PILOTO-SIMULADO (exemplo)
Alvo: 2 VMs isoladas
Anel 0: validação sem execução privilegiada
Anel 1: liberação somente após evidências aprovadas
Critérios de bloqueio: perda de contato, falha de verificação,
  aumento de erros de instalação, ausência de rollback aprovado
Critérios de avanço: métricas e aprovador registrados
```

Use o modelo para revisar políticas e contratos. **Não é uma configuração pronta para colar**, nem comprovação de que a release suporta todas essas opções. Operações destrutivas precisam de autorização específica, idempotência, janela e estratégia de recuperação.
