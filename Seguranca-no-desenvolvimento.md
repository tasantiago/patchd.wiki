# Segurança no desenvolvimento

O patchd pode executar código privilegiado como **SYSTEM** ou **root**. Segurança é parte do requisito, do código e do teste — não uma etapa posterior.

## Modelo de ameaças

Leia primeiro [docs/seguranca.md](https://github.com/tasantiago/patchd/blob/main/docs/seguranca.md). O documento identifica chaves de assinatura, identidade e credencial de máquina, sessão administrativa, banco, segredos de integrações e, para firmware, chaves de criptografia por máquina.

## Regras obrigatórias para contribuidores

1. **Nunca** envie tokens, senhas, certificados privados, dumps de banco, identificadores internos reais ou inventários pessoais num PR público.
2. Nunca implemente execução arbitrária de comandos a partir de payload remoto.
3. Valide tipo, tamanho, intervalo, alvo e esquema de todo payload não confiável.
4. Rejeite origem, permissão, assinatura, prazo ou sequência inválidos em vez de continuar de forma permissiva.
5. Não escreva credenciais nos logs; redija valores sensíveis e retenha apenas metadados necessários.
6. Prepare testes negativos: usuário sem sessão, usuário somente leitura, outra máquina, mensagem adulterada, job expirado, repetido, formato inválido.
7. Evite elevar privilégios desnecessários; não armazene segredo na árvore do projeto.
8. Mudanças em chave de release, chave de jobs, fluxo OIDC, firmware, instalações ou reboot exigem avaliação explícita por mantenedor.

## Antes de mandar PR

- [ ] O código restringe rotas e ações por autorização efetiva no servidor.
- [ ] O agente rejeita ação não reconhecida.
- [ ] Testes mostram rejeição de assinatura inválida e alvo errado onde aplicável.
- [ ] Inputs externos não vão para shell via concatenação.
- [ ] Nenhum log/fixture contém segredo ou dado pessoal.
- [ ] Atualizei o modelo de ameaças se criei nova fronteira, nova rota, novo segredo ou novo job.

## Onde executar testes sensíveis

Use VM descartável e ambiente isolado. **Não execute testes de firmware, senha de BIOS, patching, reboot, rollout ou agentes privilegiados em equipamento de produção.** Testes de firmware devem ter plano de recuperação e autorização do responsável pelo laboratório.

## Rota de referência

A matriz `docs/rotas.md` é gerada a partir do código pelo teste `TestMatrizDeRotas`. Conforme o documento, a atualização é feita com:

```bash
go test ./internal/api -run TestMatrizDeRotas -update
```

Execute apenas ao introduzir alterações pertinentes e revise o diff gerado antes do PR. Confira o comando exato no arquivo atual antes de usá-lo.
