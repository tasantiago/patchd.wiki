# Módulo de edição de layout e interface — patchd

**Público:** desenvolvedores júnior/pleno, designers técnicos e revisores de interface.  
**Objetivo:** permitir que um colaborador encontre a interface existente, compreenda o contrato com o servidor, altere aparência ou interação e entregue a mudança com evidências visuais, testes de comportamento e revisão de segurança.

> **Estado de verificação (23/10/2026):** a documentação anterior confirma a existência de um painel web no desenho do patchd, mas não foi possível consultar o commit remoto atual. Portanto, **não afirmamos que o projeto use React, Vue, HTMX, Tailwind, Bootstrap ou um diretório `frontend/`**. A primeira tarefa é descobrir o stack e os arquivos reais. Todos os exemplos de HTML/CSS e Go abaixo são **didáticos**, não cópias do repositório.

## Roteiro das aulas

| Aula | Página | Entrega |
| --- | --- | --- |
| 1 | [Conhecer a interface e localizar o código](https://github.com/tasantiago/patchd/wiki/Layout-01-Mapeamento-da-interface) | Mapa tela → rota → template/componente → dados |
| 2 | [Design visual e componentes reutilizáveis](https://github.com/tasantiago/patchd/wiki/Layout-02-Componentes-e-design-visual) | Especificação de um componente, estados e tokens |
| 3 | [Alterar telas com segurança](https://github.com/tasantiago/patchd/wiki/Layout-03-Fluxo-de-edicao) | Pequena alteração visual com diff e evidências |
| 4 | [Responsividade, acessibilidade e revisão](https://github.com/tasantiago/patchd/wiki/Layout-04-Qualidade-e-revisao) | Checklist de aceitação e plano de testes |

## O que é uma alteração de layout?

Uma mudança de layout é uma alteração na **apresentação ou organização visual**: espaçamentos, hierarquia, tabelas, cores, navegação, mensagens de estado, responsividade e acessibilidade. Ela não deveria alterar regras de autorização, política de patch, criação de jobs, aprovação de campanhas ou o significado de campos da API.

Exemplo: exibir o estado de um dispositivo de forma mais compreensível. A interface pode melhorar o texto e a organização dos estados **com base na resposta da API**; não pode simplesmente converter `unknown` ou `sem coleta` em `conforme`.

### Limites de responsabilidade

```mermaid
flowchart LR
  A[Usuário] --> B[Interface web]
  B --> C[API do servidor]
  C --> D[(Dados e regras)]
  D --> C
  C --> B
  B --> A
```

- **Interface:** apresenta estados reais, oferece feedback e organiza fluxos.
- **Servidor:** valida identidade, autorização e consistência, inclusive se alguém manipular requisições fora da interface.
- **Agente:** coleta e executa apenas operações explicitamente autorizadas.

## Habilidades trabalhadas

1. Ler a implementação real e identificar a tecnologia usada antes de editar.
2. Separar conteúdo, layout, comportamento e autorização.
3. Reutilizar estilos/elementos existentes em vez de criar padrões incompatíveis.
4. Proteger interfaces contra conteúdo não confiável e ações acidentais.
5. Validar com teclado, larguras de tela diferentes, estados vazios, carregamento, erros e permissões.
6. Apresentar antes/depois, critérios de aceite e impacto em um Pull Request.

## Requisitos mínimos de uma Issue de layout

```markdown
### Problema observado
Em [tela/rota], o usuário não consegue [tarefa].

### Comportamento esperado
Mostrar [informação] sem alterar [regra de negócio].

### Escopo
Alterar [arquivos reais encontrados no repositório].

### Critérios de aceite
- [ ] Funciona com dados reais e com estados vazios (somente em homologação).
- [ ] Não exibe ações para usuários sem permissão; servidor continua autorizando.
- [ ] Navegável por teclado; estados comunicados por texto, não só cor.
- [ ] Validado no tamanho desktop e tela pequena.
- [ ] PR contém imagens antes/depois sem dados internos.
```

**Continuar:** [Aula 1 — Mapeamento da interface](https://github.com/tasantiago/patchd/wiki/Layout-01-Mapeamento-da-interface).  
**Referências:** [Mapa do repositório](https://github.com/tasantiago/patchd/wiki/Mapa-do-repositorio), [Segurança no desenvolvimento](https://github.com/tasantiago/patchd/wiki/Seguranca-no-desenvolvimento), [MDN — CSS](https://developer.mozilla.org/pt-BR/docs/Web/CSS), [W3C — WCAG](https://www.w3.org/TR/WCAG22/).

## Caso prático guiado do módulo: tornar os estados do inventário compreensíveis

**Situação fictícia:** uma lista exibe “Nenhum equipamento” tanto quando a API devolve zero registros quanto quando a API está indisponível. Essa ambiguidade pode induzir o operador ao erro.

**Primeiro passo no patchd real:** localizar a tela na versão atual, reproduzir o problema e registrar o commit. O comportamento acima é um **estudo de caso**, não um defeito confirmado.

| Etapa | Ação concreta | Evidência exigida |
| --- | --- | --- |
| Diagnóstico | Abrir a tela no navegador e inspecionar a resposta HTTP | Código HTTP, estado visível e captura sem informações pessoais |
| Contrato | Identificar quais campos vêm do servidor | Caminho do handler, campo de dados e tratamento de erro |
| Interface | Separar `loading`, `empty`, `error`, `forbidden`, `ready` | Capturas ou gravação do comportamento em cada estado |
| Acessibilidade | Navegar sem mouse e verificar mensagens | Foco visível, rótulos e anúncio do estado |
| Regressão | Repetir testes com dados e permissões diferentes | Registro dos testes e resultado |

**Critério de aceite:** zero resultados reais gera uma mensagem de lista vazia; HTTP 403 exibe ausência de permissão; falha de rede apresenta erro recuperável; nenhum estado desconhecido vira “conforme”.

Comece pelo [mapeamento](https://github.com/tasantiago/patchd/wiki/Layout-01-Mapeamento-da-interface), siga o [fluxo de edição](https://github.com/tasantiago/patchd/wiki/Layout-03-Fluxo-de-edicao) e finalize com a [revisão](https://github.com/tasantiago/patchd/wiki/Layout-04-Qualidade-e-revisao).
