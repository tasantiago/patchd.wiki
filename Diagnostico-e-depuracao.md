# Diagnóstico e depuração

Um relatório de bug que permite reprodução acelera a correção sem expor o ambiente real.

## Formato de diagnóstico

```text
Versão/revisão: [commit curto ou tag]
Componente: [agent / server / painel / banco / ambiente]
Plataforma: [SO + versão, arquitetura]
Passos: [comandos e dados SINTÉTICOS]
Esperado: [resultado correto]
Obtido: [mensagem/estado sem dados confidenciais]
Frequência: [sempre / intermitente]
Evidência: [teste ou log anonimizado]
```

## Roteiro curto

1. **Reproduzir:** o erro depende do SO, banco, rede, certificado ou estado anterior?
2. **Isolar:** simule a origem, utilize entradas controladas e desligue dependências desnecessárias.
3. **Conferir contratos:** requisitos, fontes de verdade, matriz de rotas e mensagem de erro.
4. **Observar:** timestamps, ID lógico do job, sequência de eventos e logs sem segredos.
5. **Testar regressão:** transforme o caso em teste que falhe antes do ajuste e passe depois.

## Problemas frequentes por categoria

| Sintoma | Verificar primeiro |
| --- | --- |
| Agente não se registra | Autorização do token, horário, canal TLS e erros do endpoint |
| Check-in não atualiza estado | Credencial, resposta HTTP, validação do payload, transação de persistência |
| Máquina aparentemente duplicada | Regras de identidade e colisão; não apagar o registro manualmente |
| Patching com status inesperado | Fonte efetiva do SO, aprovação WSUS, último scan, necessidade de reboot |
| Job aparece entregue e não concluído | Recebimento do resultado, scan de verificação, timeout, idempotência |
| Compose não sobe | Montagens locais, `.gitconfig`, UID/GID, portas, proxy e `docker compose config` |
| Teste de API não passa | Banco de laboratório, rota/autorização, migrations e fixture |

## Regras de proteção

Nunca anexe `.env`, dumps de produção, credenciais, segredos, chaves, certificados privados ou logs com nomes de usuários/máquinas internos. Substitua por dados sintéticos que reproduzam o erro.

Para operação real, leia [docs/operacao.md](https://github.com/tasantiago/patchd/blob/main/docs/operacao.md); esta Wiki não autoriza comandos em produção.

## Exemplo prático: problema por camada

```text
Sintoma: agente fez check-in mas o painel não atualizou o inventário.
Possibilidade A: check-in autenticou, porém payload foi recusado.
Possibilidade B: servidor recebeu, mas persistência falhou.
Possibilidade C: persistência ocorreu, mas consulta usa dados antigos.
Possibilidade D: painel recebeu dados, mas estado visual está incorreto.
```

**Como investigar:** compare horários UTC de agente, servidor, banco e navegador; utilize ID de correlação **somente se existir**; valide HTTP e camada de persistência antes de limpar/recriar registros. Um primeiro contato não prova que inventário está correto.
