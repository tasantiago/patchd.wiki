# Ambiente de desenvolvimento

> **Primeira vez no projeto?** A [Trilha Júnior](https://github.com/tasantiago/patchd/wiki/Trilha-junior) ensina primeiro o funcionamento do patchd. Esta página é uma referência complementar para preparar o ambiente técnico de desenvolvimento quando necessário.

> Procedimento orientado para **laboratório**, não para implantação. A fonte oficial de comandos é o [README](https://github.com/tasantiago/patchd/blob/main/README.md) e o `docker-compose.yml` da revisão atual.

## 1. Dependências

- Git, Docker e plugin Docker Compose.
- Terminal Linux com `id`, `git` e `docker` no `PATH`.
- Editor para Go; não é obrigatório instalar Go no host, pois o toolchain roda em container.
- Se quiser executar integrações, use apenas um PostgreSQL **descartável de testes**, com credenciais próprias. Não reutilize o banco da produção.

## 2. Clonar e subir o container

```bash
git clone https://github.com/tasantiago/patchd.git
cd patchd
printf 'UID=%s\nGID=%s\n' "$(id -u)" "$(id -g)" > .env
docker compose up -d --build
docker compose exec dev zsh
```

**Atenção à montagem do Git:** o `docker-compose.yml` monta `${HOME}/.gitconfig` no container. No host, verifique se esse caminho é realmente um **arquivo**, não um diretório. Se não existir, configure o Git do host antes de subir o compose. O repositório também monta caminhos de SSH do ambiente local: revise cuidadosamente quais arquivos ficam expostos ao container.

## 3. Compilar e validar

```bash
go version
go build -o bin/ ./cmd/...
go test ./...
go vet ./...
```

`go build` só valida a compilação dos alvos suportados no ambiente em uso. Código específico de Windows e macOS pode requerer validações e VMs/runners nessas plataformas. Testes de integração podem depender de serviços externos ou configurações do laboratório.

## 4. Portas locais de desenvolvimento

O compose observado publica os serviços apenas na interface `127.0.0.1` do host:

| Variável local | Padrão observado | Porta do container |
| --- | --- | --- |
| `PATCHD_DEV_PORT` | `18080` | `8080` |
| `PATCHD_DEV_TLS_PORT` | `18443` | `8443` |

**Essas portas estarem mapeadas não significa que a aplicação já esteja iniciada:** o compose principal sobe o container de trabalho (`dev`); você deve consultar o programa e a configuração pertinente antes de executar o servidor de laboratório.

## 5. Dúvidas comuns

- **Erro ao iniciar Compose:** confira `docker compose config`, permissões e caminhos montados.
- **Sem dependências Go:** teste `go env`, DNS e proxy corporativo do container, sem incluir credenciais no repositório.
- **Porta em uso:** configure `PATCHD_DEV_PORT` e `PATCHD_DEV_TLS_PORT` no `.env` local.
- **Banco indisponível:** descubra a configuração de testes no código; não aponte scripts de desenvolvimento para produção.
- **Certificados corporativos:** o README orienta `.docker/certs/*.crt` para CAs opcionais; não versionar certificados internos de uso restrito ou chaves privadas.

## 6. Encerrar

Saia do shell (`exit`) e use `docker compose down` no host. Não rode `docker compose down -v` sem conhecer os volumes que serão removidos.
