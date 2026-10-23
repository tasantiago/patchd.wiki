# Visão geral do projeto

## Que problema o patchd tenta resolver?

Ambientes com muitas estações precisam saber **o que está instalado**, **quais correções estão disponíveis**, **quais correções estão realmente efetivas** e **se uma ação solicitada ao endpoint deu resultado**. O patchd organiza essa observação e a decisão de aplicar atualizações em um servidor central, com um agente para Windows, Linux e macOS.

## Dois papéis separados

| Responsável | Faz | Não deve fazer sozinho |
| --- | --- | --- |
| Agente | Identifica a máquina, coleta software e SO, escaneia pendências, informa estados, executa jobs **tipados** e devolve resultados | Inventar política de conformidade, executar comando arbitrário, declarar sucesso sem conferir efeito |
| Servidor | Identifica e registra máquinas, persiste coletas, relaciona vulnerabilidades, calcula conformidade, autentica operadores, organiza jobs/campanhas | Confiar cegamente em `exit code` ou assumir que dado desatualizado representa o presente |

## Vocabulário essencial

- **Inventário:** estado observado dos equipamentos, software, SO e metadados.
- **Scan:** consulta a fontes de atualização para detectar pendências.
- **Advisory:** documento ou registro de correção publicado por fornecedor/distribuição.
- **Compliance:** classificação de uma máquina com base em evidências e no frescor dessas evidências.
- **Job:** pedido específico e validado para um agente.
- **Anel:** grupo de implantação ordenado, por exemplo um piloto antes de outros grupos.
- **Campanha:** operação orquestrada que percorre anéis conforme critérios de continuidade.
- **Enrollment:** registro inicial de uma máquina no servidor.

## Escopo e limites

Os requisitos atuais descrevem integração com WUA/WSUS no Windows, APT e DNF no Linux, mecanismos próprios do macOS, self-service de software, autenticação e rastreabilidade. **Nem todo requisito deve ser tratado como implementação pronta**: confirme no commit da tarefa. Atualizações de antivírus, ITAM financeiro, MDM e monitoramento de desempenho são exemplos descritos como fora do escopo inicial.

## Leitura de referência

A especificação de requisitos contém os IDs `RF-*`, `RNF-*` e restrições `R-*`: [docs/requisitos.md](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md). Toda mudança de comportamento deve apontar para esses critérios e atualizar a especificação quando necessário.
