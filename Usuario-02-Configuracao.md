# Manual do usuário — 2. Configuração inicial

[Voltar ao manual](https://github.com/tasantiago/patchd/wiki/Manual-do-usuario)

**Público:** administrador de plataforma e responsável por segurança/identidade. Este capítulo começa **após** uma instalação de homologação validada. Não é uma lista de variáveis de ambiente prontas para copiar: os nomes reais dependem da release.

## 1. Ordem recomendada de configuração

```mermaid
flowchart TD
  A[Servidor e banco funcionais] --> B[HTTPS, CA e identidade]
  B --> C[Perfis, permissões e escopos]
  C --> D[Enrollment controlado de agente]
  D --> E[Coleta e catálogo de fontes]
  E --> F[Políticas e campanhas: inicialmente desativadas]
  F --> G[Logs, auditoria e backup]
  G --> H[Homologação de ponta a ponta]
```

## 2. Segurança da conexão

Confirme, na documentação e configuração da release:

- URL canônica do servidor em HTTPS;
- certificado válido para o DNS utilizado, com cadeia confiável nos clientes;
- como agentes verificam o servidor (não desabilitar verificação de certificado);
- como o servidor identifica agentes e usuários;
- validade, revogação e renovação de credenciais;
- proteção e rotação dos segredos;
- política de sessão e logs de autenticação.

**Não use `--insecure`/`-k` como solução permanente para falha TLS.** Corrija cadeia de certificados e DNS. Em caso de erro, registre mensagens sem expor tokens ou chaves.

## 3. Usuários, autenticação e permissões

A documentação de requisitos menciona integração de identidade e separação de acesso. **Antes de configurar OIDC ou grupos**, confirme no código/operador da release quais mecanismos e claims são efetivamente suportados. Não presuma que grupos de AD/Keycloak sejam sincronizados automaticamente.

### Matriz de autorização a preencher

| Ação | Leitura | Operação | Administração | Exige aprovação? |
| --- | --- | --- | --- | --- |
| Ver dispositivos autorizados | [validar] | [validar] | [validar] | não aplicável |
| Exportar inventário | [validar] | [validar] | [validar] | política de dados |
| Criar job | [validar] | [validar] | [validar] | [validar] |
| Aprovar campanha | [validar] | [validar] | [validar] | [validar] |
| Gerenciar usuários/perfis | [validar] | [validar] | [validar] | [validar] |

Os títulos de coluna são **papéis de referência**, não roles confirmadas do patchd. Preencha após inspecionar a implementação e testar pelo servidor.

### Testes mínimos de autorização

1. Um usuário autenticado de leitura consegue consultar apenas os dispositivos do seu escopo.
2. O mesmo usuário não consegue criar ou executar job nem por chamada direta à API.
3. A conta com função administrativa realiza ação de teste **não destrutiva** conforme permissão.
4. Usuário sem sessão recebe negativa apropriada, sem vazamento de dados.
5. Sessões revogadas deixam de autorizar operações de acordo com a política da release.

## 4. Registro de agentes (enrollment)

Para começar a implantação, limite o enrollment a um pequeno grupo de hosts de homologação. Antes de emitir token ou credencial:

- defina quais máquinas podem registrar-se e quem aprova;
- determine validade, uso único/restrições por token e revogação segundo a implementação;
- configure CA e endpoint do servidor;
- registre o identificador atribuído à máquina e evite duplicações;
- confirme que uma máquina não consegue assumir a identidade de outra;
- revise a política de descomissionamento e limpeza de registros antigos.

A documentação anterior aponta `POST /api/v1/enroll` como rota de referência, mas **o formato e o protocolo não foram confirmados no commit atual**. Nunca envie uma requisição manual com payload “imaginado”. Consulte `docs/rotas.md`, handler, testes e `docs/operacao.md`.

## 5. Inventário e fontes de atualização

O sistema precisa distinguir três perguntas diferentes:

| Pergunta | Evidência necessária |
| --- | --- |
| O software está instalado? | fonte de inventário, versão e data da coleta |
| Há atualização disponível? | consulta de atualização, contexto de repositório/WSUS e data |
| A vulnerabilidade foi corrigida? | evidência de instalação/versão e regra ou catálogo confiável |

Nunca configure o painel para exibir `conforme` quando a coleta falhar. Registre validade máxima de inventário e comportamento para fontes ausentes **segundo as regras realmente suportadas pelo servidor**.

### Particularidades por sistema

- **Windows:** a fonte pode envolver Windows Update Agent, WSUS e inventário de software; política do sistema pode limitar o que é visível.
- **Linux:** diferenças entre distribuições e repositórios alteram dados disponíveis; APT/DPKG e DNF/RPM não produzem contratos idênticos.
- **macOS:** histórico e mecanismo de atualização podem não abranger todos os componentes de terceiros.

Essas são considerações técnicas para validação; a [página de fontes de verdade](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md) é a referência sobre mecanismos aceitos pelo projeto.

## 6. Configurar política de tarefas e campanhas

Antes de habilitar operações de instalação ou reinício:

1. Liste tipos de job disponíveis na release.
2. Defina permissões, escopo e aprovação da ação.
3. Defina validade temporal de jobs, limites, manutenção e bloqueios por risco.
4. Teste reentrega e idempotência em ambiente isolado.
5. Exija verificação do efeito para marcar “concluído”.
6. Estabeleça janela de mudança, anéis piloto e critérios de interrupção.
7. Registre trilha de auditoria e plano de reversão.

**Não ative uma campanha ou job real apenas para verificar se a instalação funcionou.**

## 7. Observabilidade, retenção e backups

Defina quem pode ler logs, quanto tempo os dados permanecem e como recuperar o serviço. Logs podem conter identificadores de máquina, dados de inventário e usuários. Configure redaction e controle de acesso; não registre segredos brutos. Consulte a [página de manutenção](https://github.com/tasantiago/patchd/wiki/Usuario-04-Manutencao) para testes de backup e reversão.

## 8. Ficha de aceite da configuração

```text
Release/commit: __________________
Ambiente: homologação / produção
Endpoint e TLS validados: sim / não
Banco e migrations validados: sim / não
Método de identidade confirmado: __________________
Papéis e escopos testados: sim / não
Enrollment de host piloto: sim / não
Inventário e tempo da coleta: sim / não
Jobs de alto impacto bloqueados por padrão: sim / não
Logs sanitizados e backups testados: sim / não
Responsável técnico e aprovação: __________________
```

**Próximo:** [3 — Utilização do patchd](https://github.com/tasantiago/patchd/wiki/Usuario-03-Utilizacao).

## Exemplos práticos de configuração controlada

### Exemplo A — comprovar a diferença entre autenticação e autorização

Configure os perfis **de acordo com o mecanismo real** da versão instalada e teste com contas de homologação. Os papéis abaixo são ilustrativos; não são nomes garantidos do patchd.

| Conta de teste | Escopo simulado | Consultar dispositivos | Executar job | Resultado esperado |
| --- | --- | --- | --- | --- |
| Observador | Grupo A | Permitido no A | Negado | Leitura sem ação privilegiada |
| Operador | Grupo A | Permitido no A | Conforme política no A | Sem acesso ao Grupo B |
| Administrador | Grupo A+B | Conforme política | Conforme política | Ação auditada |
| Sem login | Nenhum | Negado | Negado | HTTP 401 (quando aplicável) |

**Teste guiado:** faça login como Observador, tente consultar um recurso do Grupo B, faça uma tentativa controlada de operação restrita e registre o código HTTP. O fato de um botão não aparecer não comprova a segurança: a API também deve negar a operação. Um usuário autenticado sem autorização geralmente recebe HTTP 403; confirme o contrato efetivo do serviço.

### Exemplo B — inspecionar certificado TLS (somente leitura)

```bash
# FQDN de homologação fornecido pelo administrador, não pela Wiki.
HOST='patchd.exemplo.invalid'
openssl s_client -connect "${HOST}:443" -servername "${HOST}" </dev/null 2>/dev/null | openssl x509 -noout -subject -issuer -dates
```

**Resultado esperado:** emissor, nome e validade do certificado. Este comando lê o certificado servido; **não é verificação completa** da cadeia e não substitui uma requisição HTTPS validada usando a CA autorizada. Se o handshake falhar, diagnostique DNS/TCP/TLS antes de prosseguir com matrícula de agente.

### Exemplo C — ficha de matrícula de um dispositivo piloto

```text
Identificador da VM: <identificador fictício>
Agente: versão <confirmada>
Servidor: <FQDN HTTPS homologado>
Credencial de enrollment: <identificador; NUNCA o segredo>
Autorização: <chamado / aprovador>
Data/hora da matrícula: <UTC>
Resultado: <aceito / rejeitado / pendente>
Última coleta: <UTC ou não disponível>
```

**Critério de aceite:** o dispositivo piloto é registrado sem gerar outra identidade para a mesma VM, não recebe jobs não autorizados e consegue comunicar-se por TLS confiável. Se a inscrição repetir IDs ou gerar duplicatas, interrompa o rollout e analise antes de continuar.

### Exemplo D — configurar políticas sem executar ações

Comece com uma proposta documental: alvo `Grupo-Piloto`, janela `homologação`, tarefa `consulta/inventário`, modo `sem execução remota` e aprovador identificado. Confirme se a release suporta pré-visualização ou aprovação antes de criar qualquer campanha. Não pressione botões de distribuição ou atualização apenas para testar a interface.
