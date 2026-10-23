# Fluxos principais (do início ao fim)

Esta página ensina como rastrear funcionalidades. Os nomes dos fluxos correspondem aos conceitos documentados; os detalhes de implementação devem ser conferidos no commit de trabalho.

## Fluxo A — uma máquina passa a ser conhecida

```mermaid
sequenceDiagram
  participant Ag as Agente
  participant Api as Servidor
  participant Db as PostgreSQL
  Ag->>Api: Solicita enrollment com token
  Api->>Api: Valida token e identidade
  Api->>Db: Registra máquina/credencial
  Api-->>Ag: Devolve identificação
  Ag->>Api: Check-in autenticado
```

**Riscos:** reaproveitamento de token, colisões de identidade e armazenamento indevido de credenciais. Nunca faça fusão silenciosa quando há conflito entre evidências.

## Fluxo B — da coleta à conformidade

```mermaid
sequenceDiagram
  participant Ag as Agente
  participant So as Sistema operacional
  participant Api as Servidor
  Ag->>So: Inventário e scan
  So-->>Ag: Estado + fonte + instante
  Ag->>Api: Inventário / scan
  Api->>Api: Valida frescor e catálogo
  Api->>Api: Calcula conformidade
```

A ordem documentada de classificação é: dado sem contato recente; dados ou catálogo desconhecidos; correção faltando; reboot pendente; em dia. Consulte `RF-23` para regras completas.

## Fluxo C — job de rescan

1. Um operador autorizado solicita uma busca.
2. O servidor cria um trabalho tipado, com alvo, validade e assinatura.
3. O agente recebe, verifica e executa somente o tipo permitido.
4. O scan retorna ao servidor com novo horário.
5. O servidor reconhece conclusão **pela nova evidência recebida**.

**Casos para testar:** job duplicado, expirado, assinatura inválida, máquina aposentada, agente indisponível, resultado tardio e repetição de entrega.

## Fluxo D — campanha com anéis

O servidor identifica alvos por anel, libera o piloto, observa os resultados e avança somente quando as regras permitirem. Falha em um anel deve impedir progressão silenciosa. As janelas consideram horário local e o tipo do trabalho. Para detalhes, veja [Jobs e campanhas](https://github.com/tasantiago/patchd/wiki/Jobs-e-campanhas).
