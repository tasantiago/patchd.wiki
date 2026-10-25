# Trilha Pleno — Módulo 6: Integração multiplataforma e fontes de verdade

> **Trilha:** Desenvolvedor pleno · **Edição:** aprofundada (outubro de 2026) · **Formato:** 100% Wiki, sem repositórios ou ZIPs de laboratório.  
> **Pré-requisitos:** Go, testes automatizados, Git e fundamentos da trilha júnior.  
> **Regra de evidência:** as decisões e os exemplos abaixo ensinam engenharia de software; não significam que uma função, tabela, endpoint ou estado já exista na revisão atual do `patchd`.

**Antes de alterar o sistema:** trabalhe em clone/branch local sem conexões de produção. Leia o commit escolhido, os documentos de requisitos, de segurança e os testes existentes. Quando não encontrar a implementação, escreva **“não confirmado no código analisado”**, em vez de preencher a lacuna por suposição. Nunca inclua credenciais, inventários reais ou identificadores institucionais em issues e PRs.

**Ao final deste módulo, a pessoa desenvolvedora deverá conseguir:**

- Distinguir installed/update/advisory.
- Respeitar fontes nativas por SO.
- Projetar contrato comum com proveniência.
- Definir testes em sistemas reais.

**Entrega verificável:** Revisão de fonte nativa. Preserva origem e limitações, incluindo tratamento de falhas.

## Como começar pelo código real

Primeiro, identifique a revisão. Assim dois desenvolvedores conseguem discutir o **mesmo comportamento**, e não arquivos de commits diferentes:

```bash
git status --short
git rev-parse --verify HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' '*_test.go' | head -100
```

Para descobrir implementações e testes, prefira `git grep` a nomes presumidos de pacotes. Anote **caminho, função, chamada e teste** para cada afirmação. `grep` sem resultado significa apenas que aquele padrão não apareceu; talvez o projeto use outro nome ou outra organização.

Documentos de partida (verifique sua existência e atualização no clone): [README](https://github.com/tasantiago/patchd/blob/main/README.md), [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), [segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md), [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).

## 1. Por que um agente multiplataforma precisa de contratos?

O objetivo não é criar três sistemas independentes com a mesma marca. É permitir que Windows, Linux e macOS produzam informações **comparáveis sem apagar suas diferenças**. Uma versão instalada, uma atualização disponível e um aviso de segurança são objetos distintos; não devem ser mesclados apenas porque possuem nomes parecidos.

O contrato comum deve preservar **identidade do item, origem da evidência, horário, escopo, estado da consulta, versão e limitações**. O adaptador do SO decide como consultar a origem; o servidor aplica a política de inventário e conformidade conforme requisitos aprovados.

## 2. Quatro entidades que não devem ser confundidas

| Entidade | Exemplo | O que comprova |
| --- | --- | --- |
| Software instalado | Pacote `example` versão 1.0 | Inventário observado naquela fonte |
| Atualização aplicável | Versão 1.1 oferecida pelo provedor | Oferta disponível naquele contexto/política |
| Resultado de instalação | Instalador retornou uma condição | Operação realizada; pode exigir verificação |
| Evidência de correção de vulnerabilidade | Versão e advisory correspondentes | Necessita correspondência válida entre pacote e correção |

Uma atualização não aparecendo em consulta online **não prova** que o sistema esteja seguro. A consulta pode ter falhado, usado WSUS com aprovação restrita, estar sem rede ou desconhecer o produto.

## 3. Descubra a implementação do projeto

```bash
git ls-files | grep -Ei '(windows|linux|darwin|macos|inventory|update|collector|advisory)' | head -120
git grep -n -Ei 'UpdateSearcher|Windows Update|softwareupdate|dpkg|apt|rpm|dnf' -- '*.go' docs || true
git grep -n -E 'GOOS|go:build|runtime.GOOS' -- '*.go' || true
```

Registre **o que está implementado**, **o que é documentado como requisito** e **o que depende de pesquisa futura**. O mesmo binário Go pode conter interfaces compartilhadas e arquivos específicos por plataforma via build tags; isso precisa ser confirmado no repositório.

## 4. Windows: WUA, WSUS e inventário de software

O WUA oferece interfaces COM para pesquisar atualizações (`IUpdateSearcher`), consultar propriedades e obter resultados. A política do Windows pode direcionar a origem de atualização para WSUS ou outros serviços, e a consulta deve respeitar o provedor configurado. **Procurar uma atualização na Microsoft Update não é equivalente a consultar a política de uma estação gerenciada por WSUS**.

### Etapas de investigação

1. Identifique quais serviços WUA estão registrados e qual o serviço padrão/gerenciado da estação.
2. Entenda critérios da pesquisa, categorias, atualização substituída (*supersedence*) e modo online/offline.
3. Registre código e mensagem de erro da API COM de maneira sanitizada.
4. Colete inventário de software considerando chaves `Uninstall` de 32 e 64 bits e instalações por usuário, quando compatíveis com escopo e permissão.
5. Não considere títulos de pacote como chave universal; use identidade provida pela fonte quando disponível.
6. Separe atualização detectada, instalada e reinício requerido.

Para checagem **somente de leitura** em VM Windows:

```powershell
$session = New-Object -ComObject Microsoft.Update.Session
$searcher = $session.CreateUpdateSearcher()
$searcher | Select-Object ServerSelection, ServiceID, Online
```

Esse código ilustra propriedades que dependem de interface e versão do WUA; teste em VM adequada. Ele não instala nem aprova atualizações. A API COM tem regras próprias de inicialização, permissões e resultados; código Go que a consome precisa tratar esses detalhes.

### Armadilhas comuns no Windows

- Consultar só HKLM 64 bits e considerar inventário completo.
- Assumir que o nome do programa representa um ID estável.
- Interpretar ausência de resultado por falha do WSUS como zero pendências.
- Misturar atualização instalada pelo Windows Update com qualquer aplicativo de terceiros.
- Ignorar reboot pendente ou resultado parcial do instalador.

## 5. Linux Debian/Ubuntu: APT não é um banco de CVEs

`dpkg-query` descreve pacotes instalados; APT resolve versões disponíveis nas fontes configuradas. O fato de uma versão APT ser maior não prova sozinho que ela corrige determinada CVE, pois distribuições podem fazer **backport** de correções mantendo números de versão de upstream aparentemente antigos.

Comandos de observação em ambiente descartável:

```bash
cat /etc/os-release
dpkg-query -W -f='${binary:Package}\t${Version}\t${Architecture}\n' | head
apt-cache policy bash
dpkg --compare-versions '1:2.0-1' gt '1:1.9-9'; echo "$?"
```

`apt-cache policy` mostra versões candidatas conforme índices existentes; índices desatualizados mudam o significado do resultado. `dpkg --compare-versions` respeita a semântica Debian (incluindo epoch). Não implemente comparações lexicográficas `"10" > "9"` para versões de pacotes.

### Relação entre advisory e pacote

Um advisory pode citar CVE, produto, versão corrigida, distribuição e arquitetura. Para classificá-lo, o adaptador precisa saber **qual distribuição/repositório** e a identidade do pacote. Não conclua “vulnerável” só porque a versão upstream é anterior a um patch genérico.

## 6. Linux RPM/Fedora/RHEL: origem e metadados importam

No ecossistema RPM, inventário e comparação de versões têm semântica própria. DNF pode fornecer avisos de segurança quando metadados e repositórios apropriados estão disponíveis.

```bash
cat /etc/os-release
rpm -qa --qf '%{NAME}\t%{EPOCH}:%{VERSION}-%{RELEASE}\t%{ARCH}\n' | head
dnf updateinfo list --available  # pode depender de metadados e permissões
```

Esses comandos são **consulta**, não instalação, mas podem depender do ambiente e da rede. Falha em `dnf updateinfo` não demonstra ausência de CVEs. Registre se repositórios estavam habilitados, data dos metadados e origem do advisory. Comparações devem obedecer à semântica RPM, não ao algoritmo de versões Debian.

## 7. macOS: SO, apps e atualizadores distintos

No macOS, `softwareupdate` cobre atualizações expostas pelo mecanismo da Apple. `system_profiler` apresenta inventário e histórico, mas esse histórico não necessariamente cobre todos os mecanismos de atualização. `pkgutil` fornece recibos de instaladores de pacote; aplicativos podem possuir atualização própria.

Consultas típicas em um Mac de teste:

```bash
sw_vers
softwareupdate --list
system_profiler SPInstallHistoryDataType -json
pkgutil --pkgs | head
```

**Cuidado:** `softwareupdate --list` pode usar rede e não representa inventário universal de aplicativos. `system_profiler` pode retornar dados grandes e informações sensíveis; saneie qualquer fixture. Uma entrada histórica de instalação não prova a versão ainda instalada agora.

## 8. Interfaces Go sem apagar diferenças

A interface deve ser suficientemente simples para teste, mas preservar a semântica da fonte.

```go
type SourceStatus string
const (
    SourceOK SourceStatus = "ok"
    SourcePartial SourceStatus = "partial"
    SourceUnavailable SourceStatus = "unavailable"
)

type InventoryRecord struct {
    Source string
    Name string
    Version string
    Architecture string
    ObservedAt time.Time
}

type InventoryResult struct {
    Status SourceStatus
    Records []InventoryRecord
    CollectedAt time.Time
    Warnings []string
}

type Collector interface {
    Collect(ctx context.Context) (InventoryResult, error)
}
```

**Leitura do código:** `Records` vazio com `Status=ok` pode representar inventário vazio **naquela fonte**; `Records` vazio com `unavailable` representa ausência de evidência; `partial` exige detalhamento do que foi coletado. A aplicação real precisaria definir IDs de origem, categorias, paginação, estabilidade da identidade e tratamento de strings, mas o exemplo já impede uma ambiguidade comum: `nil error` com lista vazia não é a única informação relevante.

## 9. Normalização: não deduplique além do que sabe

Dois resultados com nome `Firefox` podem ser o mesmo software obtido por dois mecanismos, mas isso **não pode ser presumido**. Uma estratégia é manter observações com IDs de fonte e derivar um registro de software consolidado por regra explícita e testada.

Casos que devem aparecer em testes: mesmo item vindo de duas fontes, versões diferentes, arquitetura diferente, pacote removido desde última coleta, relógio divergente, saída localizada, caractere inválido, ferramenta ausente, limite de execução e ausência de rede.

**Exemplo de regra perigosa:** `strings.ToLower(name)` como chave universal. Pode fundir produtos distintos, ignorar edição, fornecedor, arquitetura ou IDs oficiais. Prefira critérios específicos por fonte e deixe itens ambíguos como não conciliados até haver evidência.

## 10. Testes multiplataforma: compile, execute e compare

Compilar para Windows, Linux e Darwin **não testa comportamento nativo**. Um pacote com build tags pode nem ser incluído no alvo atual. Testes de parser devem usar fixtures anônimas; testes de integração precisam ser executados em VMs reais dos sistemas suportados e versões representativas.

```bash
go test ./...                        # onde o módulo Go permitir
GOOS=windows GOARCH=amd64 go build ./...   # validação cruzada parcial
GOOS=linux GOARCH=amd64 go build ./...
GOOS=darwin GOARCH=arm64 go build ./...
```

Os comandos são **exemplos para ambiente preparado**. Dependências COM/CGO e outros vínculos nativos podem impedir cross-build; informe a falha sem fingir que o comportamento runtime foi validado.

## 11. Matriz de cobertura e falha que todo novo adaptador precisa

| Teste | Windows | Debian/Ubuntu | RPM/Fedora | macOS |
| --- | --- | --- | --- | --- |
| Fonte disponível | WUA/Registro | DPKG/APT | RPM/DNF | `softwareupdate`/recibos |
| Sem rede | Diferenciar origem local/consulta | Índice local pode estar velho | Metadados podem estar velhos | Consulta online pode falhar |
| Resultado parcial | Por produto/provedor | Pacote sem advisory | Repositório sem updateinfo | App fora do canal Apple |
| Versão | Semântica Windows/fonte | `dpkg` | RPM | Bundle/recibo/canal |
| Execução | VM com WUA adequado | VM da distro suportada | VM da distro suportada | Mac compatível |

## 12. Aplicação orientada no patchd

Escolha **uma fonte** que já existe. Localize o adaptador, seu parser, o contrato comum e os testes. Faça uma proposta de melhoria de tratamento de falha, sem adicionar novos coletores antes de dominar os atuais. Documente três evidências que a fonte fornece e três que **não** fornece. Acrescente casos de teste para retorno vazio, erro, atraso de cache e dados parciais.

**Critério pleno:** jamais transforma ausência de informação em conformidade e consegue explicar por que comparações de versão e fontes de atualização dependem do SO.

## Leituras técnicas

- [Microsoft — modelo de objetos WUA](https://learn.microsoft.com/en-us/windows/win32/wua_sdk/windows-update-agent-object-model)
- [Microsoft — interfaces WUA](https://learn.microsoft.com/en-us/windows/win32/wua_sdk/interfaces)
- [Debian — referência sobre pacotes](https://www.debian.org/doc/manuals/debian-reference/ch02.en.html)
- [DNF — comandos updateinfo](https://dnf.readthedocs.io/en/latest/command_ref.html)
- [Apple — softwareupdate](https://support.apple.com/guide/terminal/welcome/mac)
- [Go — build constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints)



## Oficina de normalização — duas versões diferentes podem estar corretas

### Situação-problema

Uma ferramenta retorna “1.2” e outra retorna “1.2-1ubuntu2”. O que é mais novo? Sem saber se as duas versões representam o mesmo produto, a distribuição, o epoch e a revisão, não há comparação universal. Mesmo versões maiores não demonstram sozinhas o estado da CVE sem fonte oficial e contextualização de backports.

**Passo 1:** classifique a identidade do pacote, a origem e a arquitetura. **Passo 2:** use o algoritmo de versão nativo da origem. **Passo 3:** correlacione advisory e pacote pela distribuição/canal correto. **Passo 4:** preserve a evidência e seu horário. **Passo 5:** só então avalie conforme a política de compliance validada.

### Modelo de evidência por fonte

| Campo sugerido | Motivo | Risco quando ausente |
| --- | --- | --- |
| `platform` | Plataforma e versão | Comparar formatos incompatíveis |
| `source_type` | WUA, APT, RPM, pacote Apple etc. | Misturar mecanismos |
| `source_id` | Identidade nativa quando disponível | Conciliação por nome frágil |
| `package_version` | Versão retornada | Perder revisão e epoch |
| `observed_at` | Quando o SO foi consultado | Exibir cache como atual |
| `source_status` | Sucesso, parcial, indisponível | Tratar falha como inventário vazio |
| `provider_context` | Repositório/WSUS/canal | Interpretar catálogo errado |

Os nomes são sugestões de contrato, não campos existentes comprovados na API.

## Caso Windows — “a atualização não aparece”

Antes de declarar conformidade, pergunte: qual servidor/serviço WUA foi consultado? Quais políticas se aplicam ao agente? O catálogo está acessível? A pesquisa inclui apenas atualizações ainda aplicáveis ou exclui superseded? Há reinício pendente? Um dispositivo com WSUS gerenciado pode ter resultado diferente de Microsoft Update público. O relatório deve descrever o **contexto da consulta**, não só a contagem de updates.

## Caso Linux — “versão antiga significa CVE?”

Nem sempre. Distribuições corporativas podem incorporar correções de segurança em pacotes com versão upstream mantida e revisão da distribuição alterada. Para uma CVE, avalie boletim da distribuição, versão corrigida específica, arquitetura e fonte dos metadados. Um scanner que compara apenas o número upstream pode produzir falso positivo; um inventário sem boletins confiáveis também não deve produzir falso negativo.

## Caso macOS — “o histórico mostra app atualizado”

Histórico de instalação mostra um evento histórico. Isso não prova que a versão atual permanece instalada, nem que todos os componentes foram atualizados pelo mesmo mecanismo. Combine fonte adequada do estado atual, recibos/histórico quando úteis e aviso de limitação do coletor. Não interprete ausência de histórico como inexistência do aplicativo.

## Testes por adaptação nativa: estrutura recomendada

1. **Parser isolado:** recebe fixture anonimizada, retorna campos normalizados; teste saída vazia, inválida e traduzida.
2. **Contrato comum:** assegura `source_status`, origem, instante e semântica de erro.
3. **Adaptação do SO:** consulta API nativa sob permissões controladas e aplica timeout.
4. **Integração com servidor:** envia dados sem perder os atributos de proveniência.
5. **Regressão de versão:** compara comportamento em duas versões suportadas do SO e do agente.
6. **Avaliação operacional:** verifica tempo da coleta, impacto de recursos e restrições quando offline.

## Perguntas de aprofundamento

**Por que compilar em `GOOS=darwin` não garante suporte macOS?** Porque chamada de API, permissões e comportamento de runtime exigem execução no sistema real. **Por que `SourceUnavailable` não pode equivaler a lista vazia?** Porque a ausência é falta de evidência e não observação de zero itens. **Por que normalização por nome não basta?** Porque colisão, edição, arquitetura e fonte podem diferir. **Por que inventário e CVE precisam de fontes diferentes?** Porque saber versão instalada não fornece sozinho status de vulnerabilidade/correção contextualizado.


## Autoverificação: explique sem consultar a solução

1. Quais dados você consegue **comprovar no código** e quais são apenas decisões propostas?
2. Que resultado é observado no cenário normal e no cenário de falha?
3. Como evitar falso sucesso, execução repetida ou perda silenciosa de dados?
4. Quais testes demonstram o requisito, inclusive quando entradas são inválidas?
5. Quem precisa revisar uma mudança que ultrapassa a fronteira de um componente?

## Como registrar a entrega para o mantenedor

Copie para uma Issue ou PR (não é necessário criar arquivos auxiliares):

```markdown
### Evidências
- Commit analisado: <hash>
- Arquivos/funções estudados: <caminho e símbolos reais>
- Requisito relacionado: <documento e seção>

### Comportamento observado
- Fluxo normal: <explicação e evidência>
- Falhas e limitações: <explicação e evidência>

### Proposta
- Mudança necessária: <escopo pequeno>
- Alternativas e decisão: <opções com riscos>
- Impacto agente/servidor/banco/API: <o que muda e o que não muda>

### Verificação
- Testes executados: <comandos, ambiente e resultados>
- Testes não executados: <motivos>
- Segurança, compatibilidade e rollback: <evidências>
```

> A conclusão de um módulo é uma **avaliação de aprendizagem**, não uma autorização para implantar código nem uma confirmação de que ele já passou por revisão de produção.


**Próximo:** [Módulo 7 — Entrega ponta a ponta e revisão técnica](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-07-Entrega-ponta-a-ponta-e-revisao-tecnica).

## Exemplo prático adicional — registrar proveniência sem inventar conformidade

**Registro JSON conceitual**, não um payload confirmado da API do patchd:

```json
{
  "device_id": "vm-piloto",
  "os": "linux",
  "fonte": "apt",
  "tipo_observacao": "atualizacoes_disponiveis",
  "coletado_em_utc": "2026-10-25T12:00:00Z",
  "status_coleta": "erro",
  "itens": null,
  "erro_categoria": "fonte_indisponivel"
}
```

**Interpretação:** `itens: null` junto de `status_coleta: erro` significa **não foi possível determinar**, nunca “zero atualizações disponíveis”. Um pacote instalado não prova por si só correção de CVE: é preciso relacionar versão, fornecedor, advisory e política de avaliação.

### Comandos de observação (sem instalar/atualizar)

```powershell
# Windows — PowerShell, somente leitura; não enumera atualizações pendentes.
Get-CimInstance Win32_OperatingSystem |
  Select-Object Caption, Version, BuildNumber
```

```bash
# Debian/Ubuntu: inventário local de pacotes instalados, sem atualização.
dpkg-query -W -f='${binary:Package} ${Version}\n' | head -20

# Distribuições RPM: lista pacotes instalados (se RPM estiver disponível).
rpm -qa --queryformat '%{NAME} %{VERSION}-%{RELEASE}\n' | head -20
```

```bash
# macOS: histórico local; não confundir com lista de patches faltantes.
system_profiler SPInstallHistoryDataType -json
```

**Resultado esperado:** inventário/histórico da fonte nativa da plataforma. Esses comandos não comprovam compliance e podem retornar dados diferentes conforme versões e políticas dos sistemas. Documente restrições, permissões e fontes efetivamente suportadas pelo agente da revisão atual.
