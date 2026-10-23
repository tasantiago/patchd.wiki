# Trilha pleno — Módulo 6: Integração multiplataforma e fontes de verdade

> **Nível:** pleno · **Pré-requisitos:** módulos 1 a 5 da trilha pleno ou competências equivalentes.  
> **Objetivo:** desenhar e revisar coletores do agente para Windows, Linux e macOS preservando os contratos compartilhados, a proveniência e a qualidade dos dados.  
> **Formato:** somente documentação na Wiki. Os exemplos estão nesta página, **sem laboratório externo**.  
> **Segurança:** todos os procedimentos de investigação desta aula são de **leitura**, preferencialmente em VM ou dispositivo de teste. Não instalar atualizações, alterar o WSUS, executar campanhas ou reiniciar equipamentos reais durante a formação.

**Limitação de verificação (23/10/2026):** não foi possível obter o commit remoto atual de `tasantiago/patchd`. Esta página usa como referência a documentação já preparada para o projeto e a documentação dos fabricantes. Nomes de interfaces, pastas, payloads e exemplos Go abaixo são **propostas pedagógicas**, não afirmações sobre o código atualmente implementado. Antes de propor uma alteração, consulte o commit local e [`docs/fontes-de-verdade.md`](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md); esse documento, quando presente na revisão examinada, deve orientar a escolha das fontes no projeto.

## 6.1 — O que significa ser multiplataforma

Um agente multiplataforma **não** deve reproduzir os mesmos comandos em todos os sistemas. Ele expõe um **contrato de dados comum**, mas utiliza mecanismos nativos adequados a cada ambiente.

```mermaid
flowchart TD
  A[Contrato comum do agente] --> B[Adaptador Windows]
  A --> C[Adaptador Linux]
  A --> D[Adaptador macOS]
  B --> E[WUA / Registro / APIs do Windows]
  C --> F[APT e DPKG / DNF e RPM]
  D --> G[Software Update / system_profiler / pkgutil]
  E --> H[Normalização e evidências]
  F --> H
  G --> H
  H --> I[Servidor e avaliação de política]
```

**Separação fundamental:**

1. **Coleta:** observar o estado real, com fonte, data, versão do mecanismo e erro quando ocorrer.
2. **Normalização:** transformar observações heterogêneas em um contrato interno, **sem inventar campos ausentes**.
3. **Avaliação:** servidor decide conformidade e prioridade, considerando políticas e a qualidade das evidências.
4. **Execução:** um caminho diferente, restrito a operações tipadas e autorizadas; não é uma extensão automática do coletor.
5. **Verificação:** nova observação comprova o resultado de uma ação, conforme estudado no Módulo 5.

### Quatro coisas que não devem ser confundidas

| Informação | Exemplo | O que **não** demonstra sozinha |
| --- | --- | --- |
| **Instalado** | Aplicativo X, versão Y, observado pelo inventário | Que existe atualização disponível |
| **Oferecido** | Atualização indicada pelo atualizador local | Que foi instalada ou que corrige uma CVE determinada |
| **Aplicável** | Atualização selecionada para o dispositivo segundo o mecanismo/política | Que está aprovada para instalação pelo patchd |
| **Corrigido** | Versão/pacote e evidência correlacionados ao aviso do fornecedor | Que qualquer máquina com número de versão parecido está segura |

Não conclua que uma máquina está atualizada porque um comando produziu saída vazia, a coleta falhou ou o dispositivo está offline. **Desconhecido não é conforme**.

## 6.2 — Descobrir os adaptadores reais do patchd

Execute no checkout local. Estes comandos não instalam nem alteram software:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files '*.go' 'docs/*.md'
git grep -n -i -E 'inventory|inventario|software|update|advisory|compliance|collector|adapter' -- '*.go' 'docs/*.md'
git grep -n -E 'GOOS|go:build|_windows|_linux|_darwin' -- '*.go'
git grep -n -i -E 'wua|wsus|dpkg|apt|rpm|dnf|softwareupdate|system_profiler|pkgutil' -- '*.go' 'docs/*.md'
```

**Se uma pesquisa não retornar resultados**, registre esse fato; ele não prova ausência de funcionalidade, porque o código pode utilizar outro nome ou biblioteca. Investigue os imports, o ponto de inicialização do agente e os testes a partir do commit identificado.

Preencha esta ficha antes de tocar em código:

| Pergunta | Evidência a entregar |
| --- | --- |
| Onde começa a coleta? | Arquivo e função, com linha e commit |
| Onde escolhe o sistema operacional? | Fábrica, build tag ou chamada equivalente |
| Onde está a interface compartilhada? | Assinaturas públicas e pacote de origem |
| Como erros chegam ao servidor? | Tipos de erro e contrato identificado |
| Onde a fonte e o instante são registrados? | Campo, serialização e teste relacionado |
| Como uma coleta parcial é representada? | Comportamento observado e evidência |
| Quem decide a conformidade? | Função/regra do servidor e documentação |

## 6.3 — Windows: inventário e atualizações

### Fontes e suas responsabilidades

| Necessidade | Fonte a investigar | Cuidados |
| --- | --- | --- |
| SO, build e revisão | APIs do Windows/Registro | Build e UBR são informações distintas; validar a fonte e o formato |
| Aplicativos tradicionais | Chaves `Uninstall` do Registro, nas visões adequadas | Não incluem obrigatoriamente todo software, apps portáteis ou todos os empacotamentos |
| Atualizações oferecidas e histórico | **Windows Update Agent (WUA)** | Consulta depende de serviços registrados, política e estado do mecanismo |
| Servidor/política de atualização | Serviço selecionado pelo WUA e política WSUS | Não pressupor Microsoft Update se a estação utiliza WSUS |
| Evidência de instalação | Novo scan e fontes de inventário apropriadas | `exit code=0` não substitui verificação posterior |

A Microsoft documenta que a API WUA é um conjunto de interfaces COM que consulta Windows Update e WSUS. O objeto `UpdateSearcher` realiza buscas e `QueryHistory` fornece entradas de histórico; são conceitos distintos de inventário de todo o software.  
**Fonte:** [Microsoft — Windows Update Agent API](https://learn.microsoft.com/en-us/windows/win32/wua_sdk/using-the-windows-update-agent-api).

**Investigação somente de leitura (PowerShell):**

```powershell
# Informações do sistema operacional
Get-CimInstance Win32_OperatingSystem |
    Select-Object Caption, Version, BuildNumber

# Alguns aplicativos registrados (não representa inventário completo)
$keys = @(
    'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*',
    'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*'
)
Get-ItemProperty -Path $keys -ErrorAction SilentlyContinue |
    Where-Object DisplayName |
    Select-Object DisplayName, DisplayVersion, Publisher

# Serviços registrados para atualização (consulta local)
$manager = New-Object -ComObject Microsoft.Update.ServiceManager
$manager.Services | Select-Object Name, ServiceID, IsManaged, IsDefaultAUService
```

> **Cuidado:** execução em Windows precisa respeitar arquitetura do processo, direitos da conta, serviços desativados e política organizacional. Coletas de COM não devem ser feitas por um shell remoto arbitrário apenas para contornar permissões.

**Perguntas para revisão:** se WUA retornar zero atualizações em uma estação offline, o resultado é “zero atualizações aplicáveis” ou “observação indisponível”? Como a revisão do patchd distingue WSUS, Windows Update e Microsoft Update? Como são tratados pacotes de terceiros fora do WUA?

## 6.4 — Linux: distribuições, pacotes e avisos de segurança

### Debian / Ubuntu e derivados

```bash
# Identidade da distribuição
cat /etc/os-release

# Pacotes instalados; formato de saída estável e sem cabeçalho
# (saída potencialmente grande; use em ambiente de teste)
dpkg-query -W -f='${binary:Package}\t${Version}\t${Architecture}\n'

# Apenas simulação; não instala/atualiza pacotes
apt-get -s upgrade

# Exemplo de comparação pela semântica nativa do dpkg
dpkg --compare-versions '1:2.0-1' gt '2.0-9'
echo $?
```

`apt-get -s` simula ações com base no estado **local** das listas e do sistema. Não garante que os metadados estão atuais, nem que a atualização seja de segurança. O código de saída do `dpkg --compare-versions` é parte de sua semântica: `0` corresponde à condição verdadeira.  
**Fontes:** [Debian — apt-get(8)](https://manpages.debian.org/testing/apt/apt-get.8.en.html), [Debian — dpkg(1)](https://manpages.debian.org/trixie/dpkg/dpkg.1.en.html).

### Fedora / Red Hat e derivados

```bash
cat /etc/os-release

# Pacotes instalados
rpm -qa --qf '%{NAME}\t%{EPOCHNUM}:%{VERSION}-%{RELEASE}\t%{ARCH}\n'

# Avisos de atualização, quando disponíveis nos metadados do repositório
dnf updateinfo info --available
```

O DNF pode associar advisories a pacotes e CVEs **quando o repositório fornece esses metadados**; ausência de advisory não prova ausência de vulnerabilidade. As relações entre versões precisam respeitar a semântica RPM, incluindo epoch, release e políticas de backport.  
**Fonte:** [DNF — Command Reference](https://dnf.readthedocs.io/en/latest/command_ref.html).

### Decisões para o adaptador Linux

- Identificar distribuição, versão, arquitetura e **gerenciador ativo** antes de coletar.
- Distinguir pacotes registrados em DPKG/RPM de softwares em Snap, Flatpak, AppImage, containers e instalações manuais. Definir **escopo** explícito para cada um; não afirmar cobertura global.
- Tratar banco de pacotes bloqueado, metadados obsoletos, repositório indisponível, privilégio insuficiente, parsing parcial e pacote em estado inconsistente.
- Registrar origem dos repositórios e política, mas nunca registrar segredos de credenciais embutidas em URLs.
- Preservar o identificador de arquitetura do pacote e sua versão **sem normalização destrutiva**.
- Evitar comparar versões de Debian, RPM e Windows com `strings.Compare` ou divisão simples por pontos.

## 6.5 — macOS: sistema, aplicativos e métodos de atualização

| Necessidade | Fontes e mecanismos a investigar | Limitação relevante |
| --- | --- | --- |
| Versão do macOS/build | `sw_vers` e mecanismos de sistema | Diferenciar versão do produto e build |
| Atualizações oferecidas pelo sistema | Atualização de Software / `softwareupdate` | Não cobre necessariamente os atualizadores próprios dos aplicativos |
| Aplicativos observáveis | `system_profiler SPApplicationsDataType` | Pode ter alto custo e não ser uma lista autoritativa de tudo instalado |
| Histórico de instalações | `system_profiler SPInstallHistoryDataType` | Histórico não demonstra cobertura completa nem estado atual |
| Recibos de instaladores | `pkgutil --pkgs` | Recibo não garante que o aplicativo continua íntegro ou instalado |
| Mac corporativo gerenciado | MDM / gerenciamento declarativo, conforme escopo | Estado desejado não deve ser confundido com estado observado |

**Consultas de leitura em um Mac de teste:**

```bash
sw_vers
softwareupdate --list
system_profiler SPInstallHistoryDataType -json
pkgutil --pkgs
```

A Apple documenta mecanismos de atualização gerenciada e uma consulta de versões publicamente disponíveis por meio do **Apple Software Lookup Service**. Isso é uma fonte de **catálogo**, não comprovação de que uma atualização foi instalada em um Mac específico.  
**Fonte:** [Apple — Deploying software updates using declarative management](https://developer.apple.com/documentation/devicemanagement/deploying-software-updates-using-declarative-management).

**Perguntas para revisão:** uma atualização do macOS corrige automaticamente o navegador, um aplicativo de terceiros e o agente de proteção? Como registrar que cada produto pode ter canal, fornecedor, política e mecanismo de atualização diferentes? Em Apple silicon, que restrições de gerenciamento/aprovação influenciam a execução, sem ampliar privilégios indevidamente?

## 6.6 — Contrato compartilhado em Go

O desenho abaixo é **proposta pedagógica**, não uma interface comprovada do patchd. A interface do projeto deve ser escolhida após mapear seu código real.

```go
package inventory

import (
    "context"
    "time"
)

// PackageObservation mantém a observação original, sem inferir compliance.
type PackageObservation struct {
    Name          string
    Version       string
    Architecture  string
    Manager       string // dpkg, rpm, registry, pkgutil etc.
    Source        string // fonte efetivamente consultada
    ObservedAt    time.Time
}

type Snapshot struct {
    Packages      []PackageObservation
    StartedAt     time.Time
    CompletedAt   time.Time
    Partial       bool
    Warnings      []string
}

type Collector interface {
    Collect(ctx context.Context) (Snapshot, error)
}
```

**Por que esses campos existem?** `Source` e `Manager` permitem rastrear origem e namespace; `Architecture` impede a mistura indevida de pacotes diferentes; `ObservedAt` distingue dado recente de dado obsoleto. `Partial` informa coleta incompleta, mas não substitui uma tipagem de erros mais expressiva.

**Extensões a discutir:** identificação do dispositivo, versão do schema, ID da coleta, tipo de fonte (`installed`, `offered`, `advisory`), carimbo de atualização dos metadados, confiança, identificadores nativos e códigos de falha. Não adicione campos ao payload do patchd sem verificar compatibilidade com servidor e armazenamento.

### Exemplo didático de normalização segura

Este é um **algoritmo demonstrativo**, não um parser Windows/Linux/macOS. Ele aceita observações sintéticas, elimina duplicidades **idênticas** e rejeita registros estruturalmente inválidos. Ele **não** compara versões nem conclui se alguma máquina está conforme.

```go
package inventory

import (
    "errors"
    "sort"
    "strings"
    "time"
)

type Observation struct {
    Manager      string
    Source       string
    Name         string
    Version      string
    Architecture string
    ObservedAt   time.Time
}

var ErrInvalidObservation = errors.New("observação incompleta")

func Normalize(items []Observation) ([]Observation, error) {
    unique := make(map[Observation]struct{}, len(items))
    for _, item := range items {
        item.Manager = strings.TrimSpace(item.Manager)
        item.Source = strings.TrimSpace(item.Source)
        item.Name = strings.TrimSpace(item.Name)
        item.Version = strings.TrimSpace(item.Version)
        item.Architecture = strings.TrimSpace(item.Architecture)
        if item.Manager == "" || item.Source == "" ||
            item.Name == "" || item.Version == "" || item.ObservedAt.IsZero() {
            return nil, ErrInvalidObservation
        }
        item.ObservedAt = item.ObservedAt.UTC()
        unique[item] = struct{}{}
    }
    out := make([]Observation, 0, len(unique))
    for item := range unique {
        out = append(out, item)
    }
    sort.Slice(out, func(i, j int) bool {
        a, b := out[i], out[j]
        if a.Manager != b.Manager { return a.Manager < b.Manager }
        if a.Source != b.Source { return a.Source < b.Source }
        if a.Name != b.Name { return a.Name < b.Name }
        if a.Version != b.Version { return a.Version < b.Version }
        if a.Architecture != b.Architecture { return a.Architecture < b.Architecture }
        return a.ObservedAt.Before(b.ObservedAt)
    })
    return out, nil
}
```

A deduplicação é intencionalmente conservadora: a mesma aplicação vista por **dois gerenciadores**, duas versões ou em **dois instantes** continua sendo duas observações distintas. O servidor precisa definir posteriormente a política de correlação, sem apagar a evidência original.

### Exemplo de teste em tabela

```go
package inventory

import (
    "errors"
    "testing"
    "time"
)

func TestNormalize(t *testing.T) {
    stamp := time.Date(2026, 10, 23, 12, 0, 0, 0, time.UTC)
    good := Observation{
        Manager: "dpkg", Source: "dpkg-query", Name: "exemplo",
        Version: "1:2.0-3", Architecture: "amd64", ObservedAt: stamp,
    }
    tests := []struct {
        name    string
        input   []Observation
        wantLen int
        wantErr bool
    }{
        {"vazio", nil, 0, false},
        {"valido", []Observation{good}, 1, false},
        {"duplicado exato", []Observation{good, good}, 1, false},
        {"sem fonte", []Observation{{Manager: "dpkg", Name: "exemplo", Version: "1", ObservedAt: stamp}}, 0, true},
        {"versoes distintas", []Observation{good, func() Observation { x := good; x.Version = "1:2.0-4"; return x }()}, 2, false},
        {"fontes distintas", []Observation{good, func() Observation { x := good; x.Source = "outra-fonte"; return x }()}, 2, false},
    }
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got, err := Normalize(tc.input)
            if (err != nil) != tc.wantErr { t.Fatalf("erro=%v, esperado erro=%v", err, tc.wantErr) }
            if tc.wantErr && !errors.Is(err, ErrInvalidObservation) { t.Fatalf("erro inesperado: %v", err) }
            if len(got) != tc.wantLen { t.Fatalf("itens=%d, esperado=%d", len(got), tc.wantLen) }
        })
    }
}
```

**Observação sobre o exemplo:** os dois trechos Go exibem tipos diferentes para ilustrar uma evolução de design; **não** devem ser colados no mesmo arquivo ou pacote ao mesmo tempo, pois o primeiro é a proposta da interface de coleta e o segundo é um exemplo isolado do normalizador. Na prática, adapte ao contrato existente no patchd antes de integrar.

## 6.7 — Compilação e diferenças de plataforma

O Go seleciona arquivos por sufixos como `_windows.go`, `_linux.go` e `_darwin.go` e por restrições `//go:build`. Uma interface comum permite manter implementações distintas, mas **compilar em três GOOS não equivale a testar em três sistemas**.  
**Fonte:** [Go — Build Constraints](https://pkg.go.dev/go/build#hdr-Build_Constraints).

Antes de propor uma mudança, identifique os pacotes reais, a toolchain exigida no `go.mod`, e possíveis dependências de COM, CGO ou bibliotecas nativas. Os comandos abaixo são **exemplos** para os pacotes do repositório; executar somente após conferir o ambiente e o módulo Go:

```bash
go version
go env GOOS GOARCH CGO_ENABLED
go test ./...
go vet ./...

# Apenas depois de confirmar que o pacote suporta cross-compilation:
GOOS=windows GOARCH=amd64 go build ./...
GOOS=linux   GOARCH=amd64 go build ./...
GOOS=darwin  GOARCH=arm64 go build ./...
```

Se um build falhar por dependências nativas ou versões de Go, registre o contexto; não modifique flags do projeto apenas para forçar um sucesso aparente.

## 6.8 — Erros, estados e evidências

**Modelo sugerido para discussão** (não contrato atual confirmado):

| Estado de uma fonte | Significado | Tratamento |
| --- | --- | --- |
| `observed` | Dado coletado com sucesso no instante informado | Pode apoiar avaliação, sujeito a validade temporal |
| `partial` | Parte da observação falhou | Exibir o que há e as limitações; não declarar cobertura completa |
| `unsupported` | Recurso não aplicável/suportado naquele ambiente | Informar capacidade e contexto |
| `unavailable` | Fonte temporariamente inacessível | Permitir reavaliação; registrar motivo e última observação válida |
| `failed` | O coletor tentou e encontrou erro | Guardar código contextualizado, sem segredo |
| `stale` | Última observação ultrapassou o limite de frescor | Não reclassificar como estado atual |

**Nunca transformar `unavailable`, `failed` ou `stale` em `zero atualizações` ou `conforme`.** O servidor também não deve sobrescrever sem critério uma observação nova com um resultado antigo entregue posteriormente.

### O que registrar no log

- Identificador de correlação e componente, sem dados pessoais desnecessários.
- Nome técnico da fonte (`WUA`, `dpkg-query`, `dnf updateinfo`, etc.) e versão/capacidade, quando disponível.
- Horário da observação em UTC e duração da coleta.
- Quantidade de itens válidos e inválidos, sem despejar inventário completo no log.
- Erro classificado (`timeout`, `permission_denied`, `unsupported`, `parse_error`, etc.) e se houve coleta parcial.
- Hash/versão do schema e do agente quando necessário para compatibilidade.

**Dados não permitidos em issues públicas:** nomes reais de estações, usuários, credenciais, tokens, políticas internas sigilosas e dados pessoais. Crie saídas sintéticas.

## 6.9 — Matriz de testes para um adaptador

| Cenário | Resultado esperado |
| --- | --- |
| Pacote válido com versão não trivial | Preservar versão original, arquitetura, fonte e horário |
| Pacotes com mesmo nome em arquiteturas diferentes | Não misturar as observações |
| Fonte indisponível/offline | Estado de falha, não inventar ausência de updates |
| Metadado de updates desatualizado | Sinalizar idade e impossibilidade de afirmar estado atual |
| Acesso negado ao Registro/DB de pacotes | Erro explícito, sem fallback enganoso |
| Saída parcial de ferramenta | Resultado parcial com motivo e contagem confiável |
| Idioma do sistema alterado | Não depender de mensagens localizadas para parse |
| Timestamp futuro ou ausente | Rejeitar ou marcar anomalia segundo contrato definido |
| Mesmo pacote em dois gerenciadores | Preservar proveniência e namespace |
| Versão Debian/RPM com epoch e release | Comparar somente pela semântica nativa correspondente |
| Atualizador nativo já em execução | Não disputar lock nem executar mutações durante coleta |
| Reinício entre scan e envio | Preservar ID e tempo da coleta; não trocar ordem de fatos |
| Fonte de CVE/advisory ausente | Manter estado desconhecido; não informar 'corrigido' |

Uma matriz de teste adequada inclui **testes com dados sintéticos**, testes de integração com uma fonte real em VM e testes por SO efetivamente suportado. Para código dependente de API nativa, o mantenedor deve exigir evidência do sistema afetado. O teste cruzado de compilação sozinho não substitui isso.

## 6.10 — Atividade orientada no código do patchd

**Situação:** um computador informa um pacote instalado, mas a verificação de atualizações falha por ausência de rede. Outra máquina envia advisories de segurança sem metadados de versão instalados. O servidor não deve tratar esses cenários como equivalentes.

**Missão (sem alterar produção):**

1. Escolha **um coletor realmente presente** no commit do projeto e registre arquivo, função, entrada, saída e testes.
2. Consulte a prioridade estabelecida em `docs/fontes-de-verdade.md`. Se a fonte não estiver definida, abra uma questão técnica antes de estabelecer uma nova precedência.
3. Documente ao menos **cinco condições de erro** e sua representação observável.
4. Defina um conjunto de fixtures **sintéticas** para entradas válidas, vazias, conflitantes, atrasadas e indisponíveis.
5. Proponha um ajuste pequeno e revisável, de preferência sem mudar contratos públicos de imediato.
6. Verifique impacto em uma plataforma diferente, inclusive o comportamento quando o adaptador não existe.
7. Prepare descrição de PR com risco, evidência de testes e estratégia de reversão.

### Modelo de entrega

```markdown
## Revisão de adaptador — patchd
- Commit analisado:
- Plataforma/distribuição/arquitetura:
- Fonte primária e documento de referência:
- Ponto de entrada no código (arquivo e função):
- Contrato observado (tipos e campos):
- Lacunas detectadas:
- Comportamento quando offline:
- Como representa estado parcial e dados obsoletos:
- Estratégia de testes por sistema operacional:
- Riscos de autorização, desempenho e compatibilidade:
- Alteração proposta e plano de reversão:
- Evidência de validação (comandos, saídas e limitações):
```

### Critérios de aprovação

- [ ] Identificou o código-fonte e o commit analisados, sem presumir que requisitos estão implementados.
- [ ] Justificou a fonte de verdade por SO com documentação.
- [ ] Separou instalada, oferecida, aplicável e corrigida na análise.
- [ ] Preservou a versão original, gerenciador, arquitetura, origem e momento da coleta.
- [ ] Evitou transformar erro de leitura em inventário vazio ou sucesso de compliance.
- [ ] Não usou comparações ingênuas de versões entre ecossistemas.
- [ ] Apresentou casos de testes, inclusive offline, permissões e dados atrasados.
- [ ] Explicou impacto do ajuste sobre outros sistemas e compatibilidade de payload.
- [ ] Não propôs executar atualizações como efeito colateral da leitura.
- [ ] Entregou proposta revisável e sem dados internos ou pessoais.

## 6.11 — Referências oficiais e leituras complementares

- [Documentação patchd — fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) — conferir contra o commit analisado.
- [Wiki — Fontes de dados por SO](https://github.com/tasantiago/patchd/wiki/Fontes-de-dados-por-SO).
- [Wiki — Agente multiplataforma](https://github.com/tasantiago/patchd/wiki/Agente-multiplataforma).
- [Microsoft — Windows Update Agent API](https://learn.microsoft.com/en-us/windows/win32/wua_sdk/using-the-windows-update-agent-api).
- [Debian — apt-get(8)](https://manpages.debian.org/testing/apt/apt-get.8.en.html).
- [Debian — dpkg(1)](https://manpages.debian.org/trixie/dpkg/dpkg.1.en.html).
- [DNF — updateinfo e advisories](https://dnf.readthedocs.io/en/latest/command_ref.html).
- [Apple — Gerenciamento declarativo de atualizações](https://developer.apple.com/documentation/devicemanagement/deploying-software-updates-using-declarative-management).
- [Go — Build Constraints](https://pkg.go.dev/go/build#hdr-Build_Constraints).

---

**Próximo módulo:** [Trilha pleno — visão geral](https://github.com/tasantiago/patchd/wiki/Trilha-pleno) → **Módulo 7 — Entrega ponta a ponta e revisão** (página ainda não publicada). O foco será consolidar análise, implementação, testes, segurança, documentação, revisão e estratégia de reversão em um único fluxo de contribuição ao projeto.
