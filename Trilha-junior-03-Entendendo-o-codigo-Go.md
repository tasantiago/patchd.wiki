# Trilha Júnior — Módulo 3: Inventário e fontes de dados

> **Meta:** entender **como o patchd sabe o que existe em um equipamento** e como avaliar a qualidade das evidências.  
> **Pré-requisito:** [Módulo 2](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento).  
> **Nesta aula:** observação e diagnóstico; programação é opcional.

[Voltar à Trilha Júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior) · [Próximo: patches, compliance e jobs](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo)

## 1. Inventário não é uma lista de nomes

Para ser útil, um inventário responde **o que**, **onde**, **quando** e **segundo qual fonte**. Pense em três tipos de dado:

| Dado | Exemplo fictício | O que representa |
| --- | --- | --- |
| Identificação do equipamento | `PC-LAB-03`, Windows 11 | Contexto do ativo, condicionado à identidade validada |
| Software instalado | Editor X, versão `3.2` | Observação da instalação via uma fonte específica |
| Atualizações oferecidas | Atualização Y oferecida por gerenciador | Resultado de um scan sob uma política específica |

Uma alteração em um desses conjuntos não atualiza automaticamente os demais. O servidor ainda precisa conhecer **hora da observação**, **hora de recepção**, **fonte**, **resultado da consulta** e **limitações**.

### Quatro palavras que o júnior precisa distinguir

- **Instalado:** a fonte encontrou uma instalação ou versão.
- **Disponível:** a fonte consultada encontrou uma atualização aplicável e oferecida segundo suas regras.
- **Corrigido:** uma regra confiável relacionou evidências observadas à correção desejada.
- **Desconhecido:** os dados necessários não existem, expiraram ou não são confiáveis; não equivale a zero pendências.

## 2. Fontes de verdade variam conforme o sistema operacional

Os mecanismos abaixo são famílias de fontes descritas na documentação do projeto. **Não são garantia de que cada coletor está implementado na release atual.** A prioridade das fontes deve seguir `docs/fontes-de-verdade.md`.

| Plataforma | Informação instalada | Atualizações e política | Armadilha frequente |
| --- | --- | --- | --- |
| Windows | Registro e fontes do sistema | Windows Update Agent e configuração WSUS/Microsoft Update | Catálogo publicamente disponível não significa atualização oferecida naquela estação |
| Ubuntu/Debian | Banco DPKG e metadados APT | Repositórios configurados, versões candidatas e advisories | Sem rede/cache inválido não equivale a “tudo atualizado” |
| Fedora/RHEL-like | RPM | DNF, repositórios e advisories | Versão upstream isolada ignora backport da distribuição |
| macOS | `system_profiler`, `pkgutil`, fontes do SO | `softwareupdate` e mecanismos compatíveis | Histórico de instalação não é prova única de atualização atual |

[Leia a página de fontes por SO](https://github.com/tasantiago/patchd/wiki/Fontes-de-dados-por-SO) e a [fonte primária do projeto](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md).

## 3. Exemplo Windows — descobrir o que o SO informa

Em uma **VM de homologação autorizada**, o PowerShell pode ler alguns registros de software instalado:

```powershell
$uninstallKeys = @(
  'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*',
  'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*'
)

Get-ItemProperty -Path $uninstallKeys -ErrorAction SilentlyContinue |
  Where-Object { $_.DisplayName } |
  Select-Object DisplayName, DisplayVersion, Publisher |
  Sort-Object DisplayName
```

**Interpretação correta:** o comando fornece uma **visão parcial** do que essas chaves registram. Alguns programas não usam essas entradas; a presença e a versão podem divergir do estado efetivo; a consulta manual não é necessariamente igual ao coletor do patchd.

**Perguntas para o desenvolvedor:** a fonte foi acessível? Havia ambas as visões do Registro? Qual o horário da consulta? O processo usado tinha permissão? Há sinais de resultados incompletos? Nunca compartilhe a lista real de softwares fora do ambiente autorizado.

O Windows Update Agent e o WSUS são assunto diferente do inventário de `Uninstall`: procure o que a **política de atualização da estação** permite descobrir, não apenas listas publicadas de KBs.

## 4. Exemplo Linux — software instalado versus atualização candidata

Em uma VM Ubuntu/Debian-like de homologação:

```bash
# Consulta pacotes já instalados, sem instalar ou atualizar nada.
dpkg-query -W -f='${binary:Package}\t${Version}\n' | head -30

# Mostra versão instalada e candidata de UM pacote conhecido.
apt-cache policy bash
```

- `dpkg-query` consulta a base local de pacotes.
- `apt-cache policy` mostra versões no contexto dos metadados existentes; **não prova que esses metadados foram atualizados agora**.
- Comparação de versões de pacotes Debian não deve usar comparação alfabética simples.

Em Fedora/RPM, exemplos de consultas somente leitura são:

```bash
rpm -q bash
# Com DNF disponível e repositórios configurados, investigue a política de consulta antes de executar comandos que acessem a rede.
```

Essas consultas ajudam a compreender as fontes. Não substituem o coletor nem comprovam o resultado de um patch.

## 5. Exemplo macOS — inventário e histórico não são sinônimos

Em macOS de homologação, com autorização:

```bash
sw_vers
system_profiler SPInstallHistoryDataType -json
```

O primeiro comando identifica a versão do SO. O segundo consulta histórico de instalações disponível nessa fonte. **Histórico de instalação não equivale a lista atual de softwares nem a comprovação universal de correção de CVEs.** A coleta pode ser lenta ou limitada conforme permissões e sistema; confira a disponibilidade e o volume de dados antes de usá-la em escala.

## 6. Modelo de uma evidência: entenda os campos

O JSON abaixo é **didático e não é o contrato confirmado da API**:

```json
{
  "device": "PC-LAB-03",
  "kind": "installed_software",
  "source": "windows_registry_uninstall",
  "observed_at": "2026-10-24T13:20:00Z",
  "received_at": "2026-10-24T13:20:08Z",
  "collection_status": "partial",
  "items_count": 124,
  "warning": "fonte secundaria nao avaliada"
}
```

**O que analisar:** `observed_at` responde quando o SO foi consultado; `received_at` informa quando o servidor recebeu; `source` indica a origem; `collection_status=partial` impede tratar o total como definitivo. Os nomes são apenas ilustrativos — a release pode adotar outros campos e valores.

## 7. Caso resolvido — inventário vazio não significa máquina vazia

**Situação fictícia:** `PC-LAB-03` aparece na lista de computadores; a área de software instalado não mostra nenhum aplicativo.

Possíveis interpretações, a confirmar com evidências:

1. O agente ainda não fez coleta de software.
2. O coletor falhou ou não tem acesso à fonte.
3. A coleta foi feita, mas falhou o envio.
4. O servidor recebeu e rejeitou por validação.
5. O servidor armazenou, mas a consulta/painel está filtrada ou com problema.
6. A consulta foi bem-sucedida e realmente retornou zero elementos para **aquela fonte**, sem provar ausência total de software.

**Investigação segura:** comparar horário do check-in, horário do inventário, registro de coleta no agente, aceitação/persistência e filtros do painel. Somente após descobrir a etapa quebrada faz sentido propor uma correção.

## 8. Caso resolvido — vulnerabilidade versus versão

Considere um pacote Linux instalado na versão `1.2.3-distribuicao4`. Uma fonte pública diz que a versão upstream corrigida é `1.2.4`. Sem consultar o advisory e a política da distribuição, não se pode concluir que a instalação atual está vulnerável: a distribuição pode ter aplicado correção por **backport** mantendo a versão base.

Por isso o patchd precisa preservar proveniência, origem do catálogo e comparador de versão compatível. Um júnior deve **registrar conflito de evidências**, não criar uma regra `versão textual menor → vulnerável`.

## 9. Exemplo de quadro comparativo de evidências

| Equipamento fictício | Último check-in | Última coleta | Fonte | Interpretação permitida |
| --- | --- | --- | --- | --- |
| A | Hoje | Hoje | Registro consultado com sucesso | Inventário daquela fonte recente |
| B | Hoje | 10 dias atrás | Fonte antiga | Comunicação recente, inventário possivelmente defasado |
| C | Hoje | Hoje | Coleta falhou | Sem evidência suficiente, não “zero softwares” |
| D | Desconhecido | Desconhecido | Não identificada | Não avaliado |

**Não** estabeleça um limiar de dias a partir da tabela: utilize a política documentada e a release que está sendo investigada.

## 10. Atividade prática — mapa de coleta

Escolha **uma plataforma de homologação** (ou trabalhe exclusivamente com os exemplos fictícios), identifique uma fonte de informação e entregue:

```text
Plataforma e release do SO:
Tipo de dado: instalado / oferecido / histórico / outro
Fonte observada:
Comando ou mecanismo de leitura autorizado:
Data e hora da observação:
Resultado: completo / parcial / erro / não confirmado
Onde o patchd deveria receber essa informação (documentação):
Onde aparece na release realmente inspecionada:
Limitações e fontes ausentes:
Conclusão que POSSO fazer:
Conclusão que NÃO posso fazer:
```

### Critérios de conclusão

- [ ] Sei identificar fonte, momento e completude de uma coleta.
- [ ] Distingo instalado, oferecido, corrigido e desconhecido.
- [ ] Não equiparo scan vazio a conformidade.
- [ ] Reconheço diferenças Windows/WSUS, Debian/APT, RPM/DNF e macOS.
- [ ] Consigo explicar por que dados aparentemente válidos podem estar defasados.

**Continuação:** [Módulo 4 — Atualizações, compliance e jobs](https://github.com/tasantiago/patchd/wiki/Trilha-junior-04-Testes-e-qualidade-de-codigo).
