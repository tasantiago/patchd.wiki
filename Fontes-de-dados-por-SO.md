# Fontes de dados por sistema operacional

O objetivo desta página é ensinar **onde procurar e o que testar**. As fontes exatas, prioridades e exceções estão em [docs/fontes-de-verdade.md](https://github.com/tasantiago/patchd/blob/main/docs/fontes-de-verdade.md), que prevalece sobre este resumo.

| Dado | Windows | Ubuntu / Debian-like | Fedora / RPM | macOS |
| --- | --- | --- | --- | --- |
| Versão do SO | Registro (build/UBR) | `os-release` | `os-release` | `SystemVersion.plist` |
| Software | Registry Uninstall | `dpkg-query` | `rpm` | `system_profiler` e `pkgutil` |
| Atualizações | Windows Update Agent / política WSUS | APT e fontes de segurança compatíveis | DNF/advisories | `softwareupdate` e dados do SO |
| Reboot | Fontes próprias do Windows | Estado do kernel/sistema | Estado do kernel/sistema | Sinais disponíveis no macOS |

**Importante:** o resumo indica famílias de fonte. Não assuma que um comando em texto livre é contrato de integração. Em particular, comparações de versão devem usar a semântica de cada plataforma (UBR numérico, dpkg, rpm), e não uma comparação lexicográfica simples.

## Checklist para um novo coletor

- [ ] Identifica a fonte primária e uma alternativa, quando pertinente.
- [ ] Trata indisponibilidade e permissões insuficientes.
- [ ] Não depende do idioma do SO ou da data formatada para humanos.
- [ ] Registra fonte e horário de coleta.
- [ ] Possui fixtures de sucesso, saída vazia, formato inesperado e erro.
- [ ] Não inclui nome real de máquina/usuário, token, domínio ou dados pessoais na fixture.
- [ ] Mantém comportamento útil quando está offline.

## Escopo de testes

**Windows:** valide em VM, inclusive arquitetura do registro 32/64 bits quando tocar software instalado. **Linux:** considere diferenças APT × DNF e casos sem rede. **macOS:** execute testes em sistema compatível quando depender de APIs do SO; cross-compilation não prova comportamento de runtime.

## Aprofundamento — Trilha pleno

Leia [Módulo 6 — Integração multiplataforma e fontes de verdade](https://github.com/tasantiago/patchd/wiki/Trilha-pleno-06-Integracao-multiplataforma-e-fontes-de-verdade) para investigar coletores nativos, proveniência, dados parciais, versões e compatibilidade sem executar jobs reais.
