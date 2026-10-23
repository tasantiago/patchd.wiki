# Arquitetura do patchd

O desenho lógico abaixo mostra **responsabilidades**, não um contrato de implantação ou nomes exatos de pacotes Go. A organização concreta deve ser confirmada na revisão de código analisada.

```mermaid
flowchart LR
    subgraph Endpoints[Estações Windows / Linux / macOS]
      A[patchd-agent]
      OS[Fontes nativas do SO]
      A --> OS
    end
    A <-->|TLS: check-in, inventário, scans, jobs, resultados| API[patchd-server / API]
    API <--> DB[(PostgreSQL)]
    API <--> CAT[Catálogos / advisories]
    WEB[Painel web / operador] --> API
    API --> Q[Jobs e campanhas]
    Q --> API
```

## 1. Fronteiras de confiança

**Estação ↔ servidor.** A credencial de agente identifica a máquina. O transporte deve respeitar o desenho de TLS e autenticação documentado. Um dado recebido não ganha autoridade por ter chegado à API: precisa de validação de tamanho, formato, autorização e origem.

**Operador ↔ servidor.** Permissões distintas controlam leitura e administração. Usuários de leitura não devem conseguir criar jobs, mudar anéis ou aprovar ações.

**Servidor ↔ banco.** O banco armazena estados e histórico, mas **alterar uma linha no banco não pode criar automaticamente um job confiável**. Os requisitos documentam assinatura criptográfica dos jobs e validação pelo agente.

**Agente ↔ SO.** O agente atua com privilégios relevantes. Entradas de jobs devem ser limitadas a tipos/argumentos conhecidos e validados antes de qualquer execução.

## 2. Fluxos de dados importantes

1. **Enrollment:** agente recebe identidade do servidor para comunicações futuras.
2. **Check-in:** informa presença, capacidades e recebe trabalhos disponíveis.
3. **Inventário e scan:** coletados separadamente, com fonte e horário; servidor persiste.
4. **Compliance:** servidor cruza dados recentes e referências oficiais para avaliar estado.
5. **Execução:** servidor cria job assinado, agente valida tipo/escopo e executa.
6. **Confirmação:** nova leitura do SO confirma ou refuta o resultado esperado.

## 3. Decisões arquiteturais presentes nos requisitos

- Linguagem Go, construção multiplataforma e binários por SO/arquitetura.
- Toolchain em container, servidor com PostgreSQL.
- Fontes estruturadas, independentes de idioma, sempre que possível.
- Fila de resultados local quando há indisponibilidade de conectividade.
- Janelas, anéis, campanhas, trilha de auditoria e retenção.

## 4. Mudou uma fronteira?

Uma mudança em autenticação, rota, assinatura, segredo, tipo de job ou capacidade deve incluir discussão de ameaça e teste negativo. Consulte [modelo de ameaças](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md) e [matriz de rotas](https://github.com/tasantiago/patchd/blob/main/docs/rotas.md).
