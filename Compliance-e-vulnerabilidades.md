# Compliance e vulnerabilidades

**Conformidade não é apenas versão instalada.** A avaliação considera evidências, fontes de dados, catálogo confiável, última coleta e a necessidade de reboot. O próprio requisito do projeto destaca que uma atualização instalada pode ainda não estar efetiva.

## Estados do requisito RF-23

Na especificação consultada, as regras são avaliadas nesta ordem:

| Ordem | Condição resumida | Estado |
| --- | --- | --- |
| 1 | Último check-in válido excede o limite documentado de 7 dias | Sem dado recente |
| 2 | Inventário necessário ou catálogo do SO indisponível | Desconhecido |
| 3 | Existe correção pendente (ou SO macOS sem suporte, na regra aplicável) | Faltando |
| 4 | Existe reboot pendente | Reboot pendente |
| 5 | Nenhuma condição anterior | Em dia |

**Não troque a precedência ao implementar uma refatoração.** O dado sem contato recente não deve aparecer como 'em dia' mesmo que o último scan tenha sido bom.

## Como a vulnerabilidade entra nessa avaliação

O projeto descreve fontes de advisories e catálogos (ex.: MSRC, avisos de distribuições Linux, Apple, CISA KEV). O trabalho não consiste em comparar somente o número da versão publicado pelo upstream: uma distribuição pode corrigir um problema por **backport**, com sua própria versão/release.

## Exemplo para teste (conceitual)

Imagine uma estação cujo último contato foi há oito dias, com scan antigo registrando zero pendências. O estado **não é 'em dia'**; prevalece 'sem dado recente'. Se houve um scan novo e uma atualização instalada que pede reinício, a regra deve refletir o reboot conforme a precedência de correções pendentes e reboot.

## Casos essenciais de teste

- Ausência de dados: não transformar em conforme.
- Clock fora da tolerância: não tratar horário inválido como frescor.
- Advisory sem dados suficientes: indicar desconhecido, não sucesso.
- Versão com backport: usar comparador da distribuição.
- Mesmo KB publicado mas não oferecido/aprovado pela fonte efetiva da estação.
- Correção aplicada sem reinício quando o reboot é necessário.

Fonte: [RF-21, RF-22, RF-23 e RF-27](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).

## Exemplo prático: diferença entre “sem atualização” e “sem evidência”

| Observação fictícia | Interpretar como |
| --- | --- |
| Fonte consultada com sucesso e retornou zero atualizações aplicáveis | “Nenhuma atualização identificada pela fonte consultada” |
| Fonte indisponível e retorno vazio | “Não avaliado: fonte indisponível” |
| Pacote instalado mas advisory não correlacionado | “Correção de CVE não confirmada” |
| Dados coletados há muito tempo | “Informação defasada, requer atualização da evidência” |

**Exercício:** escolha um indicador real do projeto, identifique numerador, denominador, janela de frescor e fonte de dados. Documente como tratar `unknown` antes de calcular percentuais. Nunca converta ausência de dados em conformidade.
