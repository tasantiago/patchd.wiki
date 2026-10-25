# Manual do usuário — 5. Solução de problemas

[Voltar ao manual](https://github.com/tasantiago/patchd/wiki/Manual-do-usuario)

## 1. Primeira pergunta: em qual camada está o problema?

```mermaid
flowchart TD
  A[Erro percebido] --> B{O painel responde?}
  B -- Não --> C[DNS, TLS, rede, servidor]
  B -- Sim --> D{Login permitido?}
  D -- Não --> E[Identidade, sessão, permissões]
  D -- Sim --> F{Dados atualizados?}
  F -- Não --> G[Agente, coleta, banco, fontes]
  F -- Sim --> H{Job com problema?}
  H -- Sim --> I[Autorização, estado, evidência, fila]
  H -- Não --> J[Analisar tela e contrato de dados]
```

Um erro visual não prova problema de rede; uma máquina “online” não prova inventário atualizado; timeout de job não prova falha de execução.

## 2. Sintomas frequentes

| Sintoma | Verificar | O que não fazer |
| --- | --- | --- |
| Página não abre | URL oficial, DNS, certificado, serviço e firewall | desativar TLS para contornar erro |
| Login falha | provedor, sessão, claims, permissões e relógio dos sistemas | criar conta admin irrestrita como paliativo |
| 403 em recurso | escopo/role autorizado no servidor | ocultar erro ou manipular payload |
| Máquina sem contato | serviço do agente, rede, TLS, token e URL | recriar registro e gerar duplicata sem diagnóstico |
| Inventário antigo | última coleta, erros da fonte, horário do endpoint | marcar como conforme |
| Patches não aparecem | mecanismo nativo do SO, política do SO, catálogo | concluir que tudo está atualizado |
| Job travado/duplicado | estado, lease, confirmação e idempotência | reenviar às cegas |
| Erro após upgrade | compatibilidade, schema, configuração, logs | aplicar downgrade sem analisar banco |
| Tabela vazia | filtros, permissões, erro HTTP, dados ausentes | assumir que não há equipamentos |

## 3. Diagnóstico do painel (usuário/operador)

1. Anote data/hora e tarefa executada.
2. Confirme que a URL é a oficial, com HTTPS válido.
3. Teste outra consulta que seu perfil já tem permissão para realizar.
4. Revise os filtros e se a tela apresenta erro/ausência de dados.
5. Se autorizado, inspecione o status HTTP sem salvar tokens ou cookies em evidências.
6. Registre chamado com descrição e evidência sintética/anonimizada.

**Não envie exportações de rede (HAR) sem revisão**, pois podem incluir tokens, cabeçalhos e dados de dispositivos.

## 4. Diagnóstico do agente (administrador)

Identifique SO, versão e método de instalação antes de executar comandos. Exemplos de inspeção não destrutiva:

**Windows / PowerShell**

```powershell
Get-Service | Where-Object { $_.Name -match 'patchd' -or $_.DisplayName -match 'patchd' }
Get-Date
```

**Linux / Bash**

```bash
systemctl list-unit-files | grep -i patchd || true
date -Is
```

**macOS / Terminal**

```bash
launchctl list | grep -i patchd || true
date -u
```

Esses comandos podem retornar vazio se o nome real não contiver “patchd” ou o processo usar outra forma de execução. Consulte o instalador real e logs de seu mecanismo de serviço. Evite abrir regras de firewall ou desabilitar a validação TLS por tentativa e erro.

## 5. Diagnóstico do servidor (administrador)

Confirme método de implantação antes de investigar:

- `systemd`: identificar unidade real e verificar `systemctl status NOME_REAL`.
- Docker Compose: usar o arquivo **da implantação aprovada**, executar `docker compose ps` e logs do serviço real.
- PostgreSQL: conexões, bloqueios, disponibilidade de disco, backups e migrations.
- API: códigos e IDs de correlação, sem revelar payloads sensíveis.
- Identidade: correspondência entre claim, perfil e escopo de autorização.

Não copie exemplos de nomes de serviço ou URLs que não foram verificados na instalação atual.

## 6. Como distinguir quatro tipos de falha

| Tipo | Evidência | Consequência |
| --- | --- | --- |
| Transporte | timeout, DNS, TLS, conexão encerrada | resultado da operação pode ser desconhecido |
| Autenticação | credencial/token inválido | operação não autorizada; não deve “tentar sem autenticar” |
| Autorização | autenticado, mas sem permissão/escopo | negar operação no servidor |
| Execução/regra | job reconhecido, mas falha na ação | registrar estado e evidência do efeito |

## 7. Modelo de chamado ou Issue

```text
Versão/commit: _____________
Ambiente: homologação / produção
Componente: painel / server / agent / banco / identidade
SO/arquitetura do alvo (se relevante): _____________
Fluxo: _____________
Esperado: _____________
Obtido: _____________
Hora aproximada e fuso: _____________
Status do último contato/coleta: _____________
ID do evento (se puder ser divulgado): _____________
Testes seguros realizados: _____________
Credenciais e dados pessoais removidos: sim / não
```

## 8. Quando interromper a investigação e escalar

Escalone antes de qualquer ação que altere certificados, permissões administrativas, banco de dados, dados de inventário histórico, remova registros, reinstale agentes em massa ou execute/reenvie jobs potencialmente destrutivos.

**Referências:** [Diagnóstico para desenvolvedores](https://github.com/tasantiago/patchd/wiki/Diagnostico-e-depuracao), [Operação](https://github.com/tasantiago/patchd/blob/main/docs/operacao.md), [Segurança](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md).

## Exemplos práticos de diagnóstico em camadas

### Caso A — o painel não abre

**Linux/macOS, sem ignorar certificados:**

```bash
HOST='patchd.exemplo.invalid'  # Trocar por host OFICIAL
getent hosts "$HOST"           # Linux; em macOS utilize ferramenta DNS da plataforma
curl --head --max-time 10 "https://${HOST}/"
```

**Windows PowerShell:**

```powershell
$HostPatchd = 'patchd.exemplo.invalid' # Substituir pelo FQDN oficial
Resolve-DnsName $HostPatchd
Test-NetConnection $HostPatchd -Port 443
```

**Como interpretar:** sem resolução DNS → investigar DNS; TCP 443 inacessível → rota/firewall/servidor; conexão estabelecida com erro TLS → nome, validade e CA; HTTP 401/403 → servidor está respondendo, mas acesso foi negado; HTTP 503 → investigar disponibilidade do serviço e dependências. Nem todo painel usa porta 443 ou rota raiz, portanto confirme a topologia real antes de concluir.

### Caso B — agente aparece, mas o inventário está desatualizado

```text
1. Registro do dispositivo existe? Sim.
2. Último check-in: recente? Sim.
3. Última coleta de INVENTÁRIO: recente? Não.
4. Fonte de dados: disponível? Não confirmado.
5. Hipótese: transporte funciona, mas a coleta ou persistência falha.
6. Próximo passo: consultar logs de coleta e fonte nativa; não recriar identidade.
```

**Windows:** consulte o serviço real via `Get-CimInstance Win32_Service` (veja instalação). **Linux:** use `journalctl -u NOME_REAL.service --since '30 minutes ago'` somente depois de identificar a unidade. **macOS:** identifique processo/pacote por documentação da release. Jamais cole logs com tokens, endereços internos ou informações pessoais em Issue pública.

### Caso C — 401, 403 e 500 não são a mesma coisa

| Sintoma | Verificação inicial | Encaminhamento |
| --- | --- | --- |
| HTTP 401 | sessão, token, provedor de identidade | renovar autenticação pelos meios oficiais |
| HTTP 403 | perfil, escopo, autorização por objeto | pedir revisão de permissão; não forçar URL |
| HTTP 500 | logs de aplicação correlacionados pelo horário | abrir incidente técnico sem divulgar segredos |
| HTTP 200 com lista vazia | filtros e corpo retornado | confirmar se é ausência de resultados, não erro mascarado |
| Timeout em operação remota | registro de aceitação e evidência do job | consultar estado antes de reenviar |

### Ficha de chamado bem preenchida (fictícia)

```text
Ambiente: homologação
Problema: tela não carrega inventário
Data/hora: 2026-10-25T13:20:00Z (exemplo)
Navegador: <versão>
Revisão servidor: <commit ou tag>
HTTP observado: 503
Último estado correto: <momento>
Serviços consultados: <nomes reais>
ID de correlação: <somente se presente; não inventar>
Dados confidenciais removidos: sim
Tentativas realizadas: DNS, TLS e leitura de logs
Próximo responsável: equipe de aplicação
```
