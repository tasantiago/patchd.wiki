# O agente multiplataforma

## Responsabilidade

O `patchd-agent` é o componente no endpoint. Seu trabalho é observar o SO, informar com fonte e horário, receber **trabalhos tipados**, validar cada trabalho, executar apenas o permitido e reportar resultado verificável.

## O que você deve procurar no código

| Área | O que examinar |
| --- | --- |
| Identidade | Evidências locais, enrollment, persistência da credencial, tratamento de reinstalação/colisão |
| Inventário | SO/build, software instalado, último boot, usuário conectado, estado do atualizador |
| Scan | Fonte de atualizações, erros, freshness, diferenças entre publicado e oferecido |
| Comunicação | Check-in, retry, TLS, autenticação, fila offline de resultados |
| Jobs | Parse, tipos aceitos, prazo, assinatura, máquina-alvo, replay, efeito confirmado |
| Serviço | Inicialização, parada limpa, permissões de arquivos, diferenças entre Windows/Linux/macOS |

## Tipos de problemas comuns

- Um comando retorna sucesso, mas o software não foi atualizado.
- Duas fontes discordam; o código não identifica qual venceu.
- O scan falha e a aplicação conserva um estado antigo como se fosse fresco.
- Depois do reboot, a tarefa foi executada mas o resultado ainda não foi transmitido.
- Um erro só ocorre em arquitetura ou distribuição específica.

## Como implementar sem quebrar outro SO

1. Descreva a fonte de verdade e o dado esperado.
2. Coloque a coleta atrás da separação específica de plataforma já existente.
3. Para parsers, prefira saídas estruturadas (registro, COM/WMI, JSON, plist e formatos determinísticos) à interpretação de mensagens localizadas.
4. Escreva fixture de teste sem informações identificáveis.
5. Se uma fonte não existir, exponha estado/erro coerente em vez de inventar valor.
6. Valide build e testes dos sistemas que a alteração atinge.

**Referências:** [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [requisitos RF-01 a RF-11](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).

## Aprofundamento — Trilha pleno

Leia [Módulo 6 — Integração multiplataforma e fontes de verdade](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-06-Integracao-multiplataforma-e-fontes-de-verdade) para investigar coletores nativos, proveniência, dados parciais, versões e compatibilidade sem executar jobs reais.
