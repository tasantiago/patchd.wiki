# Manual do usuário — 1. Instalação do servidor e dos agentes

[Voltar ao manual](https://github.com/tasantiago/patchd/wiki/Manual-do-usuario)

## Quem deve executar esta etapa?

**Administrador da plataforma**, com acesso autorizado a host/VM, armazenamento e configuração de rede. Quem apenas utiliza o painel não precisa instalar o servidor nem um agente.

**Limitação de verificação:** não foi possível confirmar a existência de releases publicados, nome de instaladores, comandos de instalação ou imagens oficiais da revisão atual. Portanto este guia descreve o procedimento verificável de implantação e contém comandos de **inspeção**, não uma receita de produção inventada. Os comandos efetivos devem ser extraídos de `docs/operacao.md`/`deploy/` e da release escolhida.

## 1. Antes de instalar: levantamento de requisitos

Registre em um documento interno de mudança:

| Item | Preencher com o valor do seu ambiente |
| --- | --- |
| Versão/revisão do patchd | Tag de release ou commit imutável |
| Ambiente | Homologação / produção |
| Host do servidor | Máquina/VM sob gestão da equipe |
| Sistema operacional | Versão suportada pela release |
| Banco PostgreSQL | Instância/versão suportada, local ou remota |
| DNS e TLS | FQDN, certificado, cadeia de confiança e HTTPS |
| Rede | Regras de acesso entre agentes, servidor e banco |
| Identidade e acesso | Fonte de identidade, OIDC/roles se usados na release |
| Segredos | Armazenamento protegido, rotação e responsáveis |
| Retenção e backups | Política, local protegido, teste de restauração |
| Plano de reversão | Como parar o serviço e recuperar versão/dados |

Não conecte agentes reais antes de confirmar a identidade do servidor, certificados e regras de autorização.

## 2. Identificar a versão e o método de implantação suportado

Em Linux/WSL, para **inspecionar** o checkout:

```bash
git clone https://github.com/tasantiago/patchd.git
cd patchd
git rev-parse --short HEAD
ls -la README.md docs/operacao.md docs/requisitos.md
find deploy -maxdepth 3 -type f -print 2>/dev/null | sort | head -100
find . -maxdepth 3 \( -iname '*install*' -o -iname '*compose*' -o -iname '*systemd*' -o -iname '*.service' \) -print | head -100
```

Em uma implantação estável, **prefira a tag/release aprovada**, não necessariamente `main`. Leia os arquivos de implantação encontrados; confirme se usam Compose, binários, um serviço systemd ou outro método. Não execute scripts desconhecidos automaticamente.

### Desenvolvimento não é produção

A documentação anterior confirma um `docker-compose.yml` com serviço de desenvolvimento `dev` e portas de desenvolvimento em loopback. **Não use `docker compose up -d dev` como procedimento de instalação do servidor de produção.** Compilar o código no container de desenvolvimento também não instala os serviços operacionais.

## 3. Preparação do banco de dados

A persistência do servidor é documentada com PostgreSQL. Antes de subir o servidor:

1. Confirme a versão de PostgreSQL suportada pela release.
2. Provisione banco e conta de serviço **específicos**, com permissões mínimas.
3. Defina TLS/transporte protegido conforme arquitetura e política interna.
4. Verifique quem executará migrations e qual é a política de backup pré-migração.
5. Proteja conexões: não publique a porta do PostgreSQL para a internet.
6. Faça um teste de conexão por canal autorizado, usando cliente e credenciais protegidas.
7. Registre versão do schema/migrations aplicadas sem publicar credenciais.

**Não use um SQL fictício como migration oficial:** as tabelas, roles e comandos devem vir do código da release.

## 4. Configuração pré-inicialização do servidor

Consulte os parâmetros da release em `README.md`, `docs/operacao.md`, exemplos de configuração e manifests de implantação. Organize-os por categoria:

- URL pública do servidor e interfaces de escuta;
- cadeia de certificado TLS e política de confiança;
- conexão segura com o PostgreSQL;
- segredo/identidade do servidor e credenciais de serviço;
- provedor de identidade, se configurado;
- limites de registro de agentes, jobs e campanhas;
- logs, métricas, retenção e backup.

**Exemplo de ficha, não arquivo `.env` executável:**

```text
SERVIDOR_URL = [endereço confirmado, com HTTPS]
BANCO_HOST = [host aprovado]
BANCO_NOME = [nome aprovado]
AUTENTICACAO = [método realmente suportado pela versão]
CA_TRUST = [cadeia confiável instalada pelo procedimento correto]
LOGS = [destino e retenção]
```

Não presuma que esses rótulos correspondam a variáveis reais do programa.

## 5. Instalar e iniciar o servidor

Siga os comandos **exatos** documentados para a release. Antes de executar, confira:

- usuário de serviço, diretórios e permissões de arquivos;
- origem e assinatura/checksum dos artefatos oficiais;
- presença de backup e rollback;
- migrações, se necessárias;
- portas expostas e políticas de rede;
- logs e health checks disponibilizados pela release.

Depois do início, valide a unidade/contêiner conforme o método empregado. **Exemplos genéricos de inspeção** (use apenas os compatíveis com seu método):

```bash
# Se a instalação aprovada usar Docker Compose:
docker compose ps
# Se a instalação aprovada usar systemd:
systemctl list-units --type=service | grep -i patchd
# Teste de TLS somente se você já tiver a URL aprovada:
curl -I https://SEU-FQDN-VALIDADO/
```

Um `HTTP 401/403` pode mostrar que o serviço responde e protege a rota; não equivale a comprovar que a aplicação está funcional. Verifique o health check documentado pela própria release e um fluxo autenticado de homologação.

## 6. Instalar o patchd-agent

A instalação do agente tem potencial de criar serviços com permissões elevadas. Use exclusivamente artefatos aprovados e parâmetros da release; **não há comandos de instalação confirmados nesta Wiki**.

### Windows

1. Confirme SO e arquitetura suportados.
2. Verifique autenticidade do pacote e o método de instalação homologado (MSI, EXE ou serviço, conforme versão).
3. Confirme URL HTTPS, confiança na CA e método de enrollment previstos.
4. Execute a instalação por ferramenta de distribuição autorizada e em janela de homologação.
5. Verifique registro do serviço pelo nome efetivo encontrado no instalador/documentação.
6. Confirme check-in e **uma coleta somente de leitura** no servidor.

Inspeção sem modificação do host:

```powershell
Get-Service | Where-Object { $_.Name -match 'patchd' -or $_.DisplayName -match 'patchd' }
```

### Linux

1. Confirme distribuição/versão suportada e arquitetura.
2. Identifique se a versão oferece pacote, binário ou service unit.
3. Provisione arquivo de configuração e cadeia TLS com permissões restritas.
4. Instale conforme mecanismo oficial e valide seu serviço.
5. Confira logs **sanitizados**, check-in e inventário de leitura.

Inspeção sem modificação:

```bash
systemctl list-unit-files | grep -i patchd || true
ps -ef | grep '[p]atchd' || true
```

### macOS

1. Confirme versão suportada e arquitetura (Intel/Apple Silicon conforme release).
2. Identifique assinatura, distribuição do pacote e política de permissões.
3. Valide cadeia de confiança e processo de enrollment.
4. Verifique o mecanismo de serviço previsto (quando aplicável) e comunicação com o servidor.
5. Não contorne Gatekeeper, controles de privacidade ou proteção do sistema para “forçar a instalação”.

Inspeção sem modificação:

```bash
launchctl list | grep -i patchd || true
```

## 7. Critérios de instalação concluída

- [ ] A release foi identificada e artefatos foram verificados.
- [ ] Servidor iniciou com TLS adequado e banco validado.
- [ ] Login/autorização foram testados com perfis restritos.
- [ ] Um agente de homologação registrou-se de forma autorizada.
- [ ] Último contato e coleta possuem fonte/horário reais.
- [ ] Nenhuma instalação de patch, reboot ou job privilegiado foi executado nesta validação inicial.
- [ ] Backup e plano de recuperação foram documentados.

**Próximo:** [2 — Configuração inicial](https://github.com/tasantiago/patchd/wiki/Usuario-02-Configuracao).  
**Referências:** [Documentação operacional do patchd](https://github.com/tasantiago/patchd/blob/main/docs/operacao.md), [Documentação do Docker Compose](https://docs.docker.com/compose/), [PostgreSQL](https://www.postgresql.org/docs/).

## Exemplos práticos de instalação sem assumir a release

### Exemplo A — descobrir como esta revisão é instalada

Na raiz da cópia local do projeto, execute **somente consultas**:

```bash
git rev-parse HEAD
git ls-files | grep -Ei '(^|/)(deploy|install|packaging|scripts)/|compose\.ya?ml$|docker-compose\.ya?ml$|Dockerfile|\.service$|\.ps1$|\.sh$' | head -100
git grep -n -i -e 'install' -e 'enroll' -e 'postgres' -- README.md docs 2>/dev/null | head -80
```

**Resultado esperado:** caminhos de arquivos de implantação e trechos que expliquem a versão analisada. Se não encontrar instalador, **não improvise** `go install`, `sc create` ou `systemctl enable` em máquinas de usuários; registre a lacuna e solicite uma forma de distribuição homologada.

### Exemplo B — verificar um Compose, se existir e fizer parte da release

```bash
# Rode na pasta onde se encontra o arquivo Compose oficial.
docker compose version
docker compose config --quiet
docker compose config --services
```

**Resultado esperado:** a validação termina sem erro e `--services` apresenta nomes reais definidos no Compose. Se aparecer `no configuration file provided`, descubra o diretório/arquivo oficial; não crie serviços inventados. Se `config` acusar variável obrigatória ausente, obtenha-a pelo processo interno de segredos; não copie valores de produção para Issue pública.

`docker compose config` pode expandir segredos; por isso, preferimos `--quiet`/`--services` e **não anexamos o resultado integral da configuração** em chamados públicos. [Referência do Docker Compose](https://docs.docker.com/reference/cli/docker/compose/config/).

### Exemplo C — validar DNS e TLS antes de registrar agentes

```bash
# Substitua o domínio ilustrativo pelo FQDN oficialmente implantado.
HOST='patchd.exemplo.invalid'
getent hosts "$HOST"                 # Linux: consulta de resolução, se getent disponível
openssl s_client -connect "$HOST:443" -servername "$HOST" </dev/null
```

**Interpretação:** `Name or service not known` sugere problema de DNS; `connection refused` indica que a conexão TCP foi recusada; falha de certificado aponta para cadeia/nome/validade. A URL acima é **fictícia** e propositalmente não funcionará. Não resolva falhas TLS desativando verificação de certificados.

### Exemplo D — verificar instalação do agente sem alterar a estação

**Windows PowerShell (somente leitura):**

```powershell
# Identifique o nome REAL do serviço ou executável pela release.
Get-CimInstance Win32_Service |
  Where-Object { $_.Name -match 'patchd' -or $_.DisplayName -match 'patchd' } |
  Select-Object Name, State, StartMode, PathName

# Caso haja instalador assinado, confira a assinatura antes de executar:
# Get-AuthenticodeSignature -FilePath 'CAMINHO_DO_INSTALADOR_OFICIAL.exe'
```

**Linux (somente leitura):**

```bash
systemctl list-unit-files --type=service | grep -i patchd || true
# Se o nome oficial for encontrado:
# systemctl status NOME_CONFIRMADO.service --no-pager
```

**macOS (somente leitura):**

```bash
pkgutil --pkgs | grep -i patchd || true
# Para um arquivo de instalador obtido da origem oficial:
# pkgutil --check-signature CAMINHO_DO_INSTALADOR_OFICIAL.pkg
```

**Resultado esperado:** identificação do serviço/pacote real, seu estado e sua origem. A ausência de ocorrência **não prova** que nenhum agente exista; pode haver outro nome ou outro método de implantação. Não instale agentes em massa a partir desses exemplos.

### Ficha de aceite da instalação — exemplo de preenchimento

| Verificação | Exemplo de registro (não é resultado real) |
| --- | --- |
| Release imutável | `commit: <hash de 40 caracteres>` |
| Serviço servidor | `ativo; nome confirmado no compose/systemd` |
| Banco | `conexão autenticada com conta de menor privilégio` |
| HTTPS | `DNS correto; cadeia confiável; nome compatível` |
| Agente piloto | `instalado em VM de homologação` |
| Envio de inventário | `primeira coleta recebida e identificada` |
| Segurança | `token não aparece em logs; ações remotas desabilitadas durante validação` |
