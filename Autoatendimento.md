# Autoatendimento de software

Os requisitos atuais descrevem uma Central de software para que o usuário solicite **instalação ou atualização de programas homologados**, acompanhe pedidos e, em situações previstas, aguarde aprovação da TI. A oferta respeita o equipamento, as regras de acesso e a disponibilidade aprovada pelo servidor.

## Como pensar nesse fluxo

1. O servidor define programas e versões autorizados.
2. O usuário, a partir da sua sessão local, consulta as ofertas aplicáveis.
3. O pedido associa identidade, máquina, programa e ação autorizada.
4. Se houver aprovação, a TI decide antes de criar/entregar a instalação.
5. O agente executa um job tipado e registra evidência de resultado.
6. A Central exibe o andamento e a situação final do pedido.

**Não confundir** o usuário poder pedir com o usuário ganhar privilégios. O serviço do agente pode operar com privilégios altos; por isso o canal local, a identidade da sessão, a lista de programas, os parâmetros e a aprovação devem resistir a adulteração.

## Onde estudar

- `RF-31` a `RF-36` em [docs/requisitos.md](https://github.com/tasantiago/patchd/blob/main/docs/requisitos.md).
- Testes do canal local do Windows e da API do self-service.
- Auditoria, limites por usuário, checagem de autorização e revalidação no momento da aprovação.

## Mudanças de baixo risco

Textos de interface, estados de pedido com cobertura de teste, documentação de decisões e fixtures sem dados reais. Ações que mudem quem pode instalar ou qual binário será executado são de alta criticidade.
