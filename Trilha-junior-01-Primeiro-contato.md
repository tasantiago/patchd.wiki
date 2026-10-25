# Trilha júnior · Módulo 1 — Primeiro contato com o patchd

> **Público:** desenvolvedores júnior e novos colaboradores com noções de Git e programação.  
> **Objetivo:** explicar a finalidade do sistema, reconhecer os componentes e localizar as fontes técnicas do projeto **antes de modificar código**.  
> **Pré-requisito:** acesso de leitura ao [repositório público](https://github.com/tasantiago/patchd).  
> **Risco operacional:** baixo — esta aula contém apenas leitura, busca e inspeção; não executar agentes contra estações reais.

## 1. O problema que estamos resolvendo

Em um parque com Windows, Linux e macOS, os mecanismos nativos de atualização e de inventário diferem. O `patchd` consolida evidências de inventário, atualizações pendentes, reinicialização e estado do sistema para apoiar a gestão de patches e a avaliação de conformidade.

O sistema **não deve deduzir** que uma atualização foi aplicada apenas porque um comando de instalação terminou sem erro. Há diferença entre **executar**, **coletar nova evidência** e **confirmar o estado**.

Leia: [README](https://github.com/tasantiago/patchd/blob/main/README.md) e [docs/requisitos.md](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).

## 2. Conheça os dois componentes

| Componente | Responsabilidade geral | Exemplos |
| --- | --- | --- |
| **patchd-agent** | Coletar evidências locais e executar somente trabalhos válidos e autorizados | Inventário de software, consulta de patches, avaliação de reboot pendente, rescan |
| **patchd-server** | Centralizar informações, aplicar regras e coordenar trabalhos | API, regras de compliance, jobs e painel, com persistência em PostgreSQL |

**Princípio P-01:** “O agente coleta e executa; o servidor decide.” — [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).

### Modelo mental (simplificado)

```mermaid
flowchart TD
    S["patchd-server: decide e coordena"] -->|"trabalhos autorizados"| A["patchd-agent nas estações"]
    A -->|"inventário e resultados de novos scans"| S
    S <--> DB[(PostgreSQL)]
```

> O desenho é conceitual. Não representa o protocolo de autenticação, a topologia de produção nem a implementação de todas as rotas. Consulte os documentos de arquitetura, rotas e segurança para detalhes.

## 3. Três regras que merecem atenção

**Regra 1 — Um dado precisa de fonte.** Um item de inventário deve registrar sua origem. Quando uma fonte falhar, a resposta correta não é inventar um valor. Consulte [docs/fontes-de-verdade.md](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md).

**Regra 2 — Compliance exige estado bom e evidência recente.** Uma máquina que estava atualizada há muito tempo não deve ser considerada necessariamente atualizada agora só por possuir um resultado antigo. Consulte P-02 em [docs/requisitos.md](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).

**Regra 3 — Uma atualização instalada pode depender de reinicialização.** O resultado da instalação e seu efeito prático são estados diferentes. O agente deve coletar nova evidência e informar se há reboot pendente; o servidor deve aplicar a regra pertinente. Consulte RF-05 e RF-08 nos [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).

## 4. Reconheça o repositório sem executar o sistema

Veja a [árvore do repositório](https://github.com/tasantiago/patchd) e localize:

| Caminho | Por que ler |
| --- | --- |
| `README.md` | Visão geral do projeto e início rápido |
| `docs/requisitos.md` | Princípios, regras e requisitos numerados |
| `docs/fontes-de-verdade.md` | Origem confiável dos dados em cada sistema operacional |
| `go.mod` | Nome do módulo Go, versão requerida e bibliotecas |
| `cmd/` | Onde procurar os executáveis e comandos principais |
| `internal/` | Onde procurar regras, handlers e testes internos |
| `docker-compose.yml` | Como o contêiner de desenvolvimento é descrito |

**Observação sobre versões:** o `go.mod` da branch `main` consultado em 23/10/2026 declara `go 1.27.3`. Verifique esse arquivo novamente antes de instalar ou compilar, pois o repositório pode mudar.

### Se você já possui Git, faça uma inspeção local

No terminal, execute estes comandos de **leitura** (não iniciam agentes ou serviços):

```bash
git clone https://github.com/tasantiago/patchd.git
cd patchd
git log -1 --oneline
git grep -n 'P-01' -- docs/requisitos.md
git grep -n 'RF-08' -- docs/requisitos.md
```

**O que observar:**

- `git log` identifica o commit consultado, importante para evitar documentação sem referência de versão;
- `git grep` localiza o princípio P-01 e o requisito RF-08 no documento real;
- se não houver ocorrência, confira a branch e o histórico antes de assumir que a regra desapareceu.

Caso prefira o navegador, siga os links desta página. **Docker, PostgreSQL, serviços e execução de binários ficam para o Módulo 2.**

## 5. Estudo de caso guiado: atualizações pendentes

**Situação:** o agente registra que um equipamento possui atualização pendente. Mais tarde, uma tarefa de instalação é executada com êxito no sistema operacional.

**Raciocínio esperado:**

1. O êxito do comando não prova, isoladamente, que o equipamento está conforme.
2. É preciso uma nova coleta para confirmar o efeito.
3. A avaliação deve levar em conta se a informação é recente e se existe reinicialização pendente.
4. A decisão final de conformidade pertence às regras do servidor.

Esta explicação descreve o modelo especificado nos requisitos; para validar uma implementação concreta, localize o fluxo e seus testes.

## 6. Verificação de aprendizagem

Antes do próximo módulo, o colaborador deve ser capaz de responder, com suas palavras:

1. **Por que existem agente e servidor separados?**
2. **Qual a diferença entre instalação bem-sucedida e conformidade?**
3. **Por que precisamos registrar a fonte e a data da coleta?**
4. **Onde procurar o requisito de um job e onde procurar sua implementação?**

### Referência para o revisor

- O **agente** lida com evidências e execução local; o **servidor** centraliza decisões e coordenação.
- A **conformidade** depende de nova evidência, atualidade do dado e eventual reinicialização.
- Sem **fonte e data**, perde-se confiabilidade e capacidade de auditoria.
- A **regra** é buscada em `docs/requisitos.md`; a **implementação** deve ser rastreada em `cmd/`, `internal/` e testes, sem pressupor arquivo específico.

### Critérios de conclusão

- [ ] Explicou em linguagem própria o objetivo do sistema.
- [ ] Diferenciou as responsabilidades de agente e servidor.
- [ ] Localizou P-01 e RF-08 em `docs/requisitos.md`.
- [ ] Entendeu fonte, frescor e reboot pendente.
- [ ] Registrou o commit que está estudando ou consultou a branch `main` no navegador.

**Próxima etapa:** [Módulo 2 — Ambiente de desenvolvimento](https://github.com/tasantiago/patchd/wiki/Trilha-junior-02-Ambiente-de-desenvolvimento).

---

*Referências: [README](https://github.com/tasantiago/patchd/blob/main/README.md), [requisitos](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md), [fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) e [go.mod](https://github.com/tasantiago/patchd/blob/main/go.mod). Conteúdo produzido em 23/10/2026; conferir mudanças posteriores no repositório.*

## Exemplo prático adicional — desenhar o mapa do projeto

Na raiz do clone:

```bash
git rev-parse --short HEAD
git ls-files 'cmd/**' 'internal/**' 'docs/**' | head -80
```

**Exercício:** registre três caminhos reais (entrada do agente, entrada do servidor e documento de requisito), anote o papel de cada um e desenhe agente → servidor → persistência com os nomes efetivamente encontrados. **Aceite:** quem lê consegue abrir os caminhos e entender a separação de responsabilidades. Se uma pasta não existir, não a invente no mapa.
