# Manual do usuário — 3. Utilização do patchd

[Voltar ao manual](https://github.com/tasantiago/patchd/wiki/Manual-do-usuario)

**Público:** operadores de TI, administradores e usuários finais que tenham acesso às funcionalidades habilitadas. As telas e rótulos abaixo são descritos por **função**, não por um menu cuja existência tenha sido comprovada no commit atual.

## 1. Primeiro acesso ao painel

1. Solicite à administração a URL **oficial HTTPS**, o perfil e o escopo de acesso.
2. Abra a URL fornecida pela organização. Não confie em domínios enviados por terceiros.
3. Autentique-se pelo método configurado (por exemplo, provedor corporativo, **se habilitado**).
4. Confirme sua identidade e se os equipamentos apresentados pertencem ao escopo esperado.
5. Se o painel não estiver disponível, consulte [Diagnóstico](https://github.com/tasantiago/patchd/wiki/Usuario-05-Diagnostico); não tente contornar autenticação.

Não existe URL pública do serviço informada neste manual: `github.com/tasantiago/patchd` é o repositório de **código**, não necessariamente o endereço de acesso à aplicação.

## 2. Como interpretar a situação da frota

Ao consultar um dispositivo, procure **identificação, último contato, fonte dos dados, horário da coleta e estado de avaliação**. Se a interface instalada não expuser todos esses campos, registre como lacuna documental/funcional, sem presumir que estão disponíveis.

| Estado observado | Interpretação prudente | Próxima ação |
| --- | --- | --- |
| Dispositivo aparece | Existe registro no servidor | verificar fonte e frescor |
| Sem contato recente | Agente pode estar offline | conferir conectividade sem concluir que foi desinstalado |
| Inventário antigo | Dados podem estar defasados | aguardar/coordenar coleta autorizada |
| Atualizações disponíveis | Fonte encontrou itens aplicáveis | verificar política e aprovação antes de agir |
| Conformidade desconhecida | Não há evidência suficiente | não classificar como conforme |
| Job “em execução” | Servidor/cliente ainda processa | não criar duplicata automaticamente |
| Job “concluído” | Resultado informado pelo sistema | consultar evidências de efeito, quando disponíveis |

## 3. Pesquisar e filtrar dispositivos

Procedimento conceitual, a ser adaptado aos filtros presentes na versão instalada:

1. Acesse a área de consulta/inventário do painel.
2. Defina um escopo permitido, por exemplo unidade/grupo autorizado.
3. Filtre por identificador, sistema operacional ou estado **somente se o campo estiver disponível**.
4. Confira a data de referência dos resultados.
5. Abra o registro do dispositivo e compare informações de última comunicação e coleta.
6. Não exporte inventário para local não autorizado ou abra Issue pública com dados reais.

**Exemplo de relato interno correto:** “Host de homologação EXEMPLO-01: último contato presente; inventário datado de ontem; verificação de patches não realizada; estado indeterminado.”  
**Exemplo incorreto:** “Agente online, logo todas as atualizações estão instaladas.”

## 4. Consultar atualizações e compliance

Separe a leitura por evidências:

- *Inventário:* versão instalada observada.
- *Descoberta de patches:* atualizações declaradas como disponíveis pela fonte autorizada.
- *Política:* regras de versão, janela, catálogo e exceções.
- *Comprovação:* coleta posterior ou evidência verificável do resultado.

O painel poderá apresentar indicadores, contagens ou dashboards conforme a release. Ao comparar números, confira escopo, período, sistemas não avaliados e versão da regra utilizada. **Um indicador sem origem e data não deve ser tratado como auditoria conclusiva.**

## 5. Consultar um job e seu histórico

Se o perfil permitir consulta de jobs:

1. Identifique o job e o dispositivo-alvo.
2. Confira tipo de operação, solicitante/aprovador e janela autorizada.
3. Consulte os estados e a última evidência registrada.
4. Se houver timeout ou ausência de resposta, não presuma que a operação não ocorreu.
5. Antes de repetir/cancelar, procure a política de idempotência e o estado atual.
6. Escale para o administrador quando houver impacto de software, reinício ou firmware.

**Nunca repita manualmente um job só porque o navegador exibiu erro de rede.** O servidor pode ter persistido a solicitação.

## 6. Acompanhar campanhas (se habilitado)

Uma campanha pode avançar de grupo piloto para grupos maiores sob controle de aprovação. Antes de avaliar o avanço, verifique o universo de dispositivos, resultados comprovados, falhas, hosts sem contato, período e regras de parada. Não confunda execução do instalador com resultado de atualização validado.

## 7. Autoatendimento de software (se disponível)

Os requisitos descrevem uma central para solicitação de programas homologados. **Sua presença no produto instalado deve ser confirmada.** Quando habilitada:

1. Abra a área de catálogo autorizada para sua sessão/equipamento.
2. Selecione apenas o programa/versão disponibilizado pelo servidor.
3. Leia pré-requisitos, impacto e necessidade de aprovação.
4. Envie a solicitação e guarde a identificação retornada.
5. Acompanhe o status; não tente instalar um segundo pedido para “forçar” a primeira execução.
6. Se exigir aprovação, aguarde decisão da TI.
7. Ao terminar, confira resultado exibido e, se necessário, validação posterior.

O usuário não deve receber acesso administrativo ao sistema operacional apenas para usar esse fluxo.

## 8. Orientações por perfil

**Usuário final:** consulte o que lhe foi liberado e registre uma solicitação quando necessário; não edite políticas nem tente modificar agentes.  
**Operador:** acompanhe frota e evidências, utilize filtros, registre incidentes e acione mantenedor nas ações críticas.  
**Administrador:** controle inscrições e permissões, acompanhe falhas de integração, faça mudanças formalmente aprovadas e proteja auditoria/segredos.

## 9. Relatar um problema corretamente

```text
Ambiente: [homologação / produção]
Versão do sistema: [informação fornecida pela equipe]
Meu perfil/escopo: [sem dados pessoais]
Tarefa tentada: [consulta / visualização / solicitação]
Passos para reproduzir: [...]
Esperado: [...]
Obtido: [...]
Horário aproximado: [...]
ID de correlação: [se disponível e não sensível]
Evidência anonimizada: [captura sem inventário real e sem sessão]
```

**Próximo:** [4 — Atualização, backup e manutenção](https://github.com/tasantiago/patchd/wiki/Usuario-04-Manutencao).  
**Relacionados:** [Jobs e campanhas](https://github.com/tasantiago/patchd/wiki/Jobs-e-campanhas), [Autoatendimento](https://github.com/tasantiago/patchd/wiki/Autoatendimento).

## Exemplos práticos de operação

### Exemplo A — interpretar quatro dispositivos de teste

**Dados totalmente fictícios:**

| Equipamento | Última coleta | Fonte | Avaliação observada | Decisão correta |
| --- | --- | --- | --- | --- |
| VM-A | Hoje, 08:10 | Coleta nativa | Conforme, com evidência válida | Pode contar como conforme neste indicador |
| VM-B | Hoje, 08:05 | Coleta nativa | Não conforme, com evidência válida | Investigar atualização pendente |
| VM-C | Há 17 dias | Cache antigo | Desconhecido | Não contar como conforme |
| VM-D | Nunca | Nenhuma | Não avaliado | Diagnosticar agente e fonte |

Neste conjunto, **somente dois dispositivos possuem avaliação válida e atual**, dos quais um é conforme. Portanto, a conformidade entre os avaliados seria `1 ÷ 2 × 100 = 50%`. Se o relatório adotar a frota inteira como denominador, a proporção de conformes observados seria `1 ÷ 4 × 100 = 25%` — **métricas diferentes**. A política do indicador deve definir denominador e critério de frescor, sem confundi-los.

### Exemplo B — acompanhar um job sem executá-lo de novo

```text
ID da tarefa: JOB-EXEMPLO-001 (fictício)
Dispositivo-alvo: VM-A
Estado exibido: "Executado; verificação pendente"
Evidência disponível: código de saída da operação
Evidência faltante: nova coleta confirmando o estado final
Ação do operador: aguardar reconciliação ou investigar o ciclo de confirmação
Ação proibida: reenviar indiscriminadamente a operação
```

**Por quê?** O agente pode ter executado a ação, mas o servidor ainda não ter evidência de resultado. Um reenvio precipitado pode duplicar trabalho ou causar reinício inesperado. O contrato do job real determina o que é permitido.

### Exemplo C — preparar uma consulta de inventário auditável

1. Entre no painel com conta autorizada e confirme o escopo de equipamentos.
2. Escolha um dispositivo piloto conhecido.
3. Registre identificador, data de coleta, origem, plataforma e eventuais erros.
4. Consulte a definição do indicador antes de classificar “conforme”.
5. Exporte um relatório **somente se a release oferecer exportação autorizada**. Caso não exista, abra uma demanda de funcionalidade; não extraia dados por meios não previstos.

**Resultado esperado:** a decisão registrada pode ser reproduzida por outra pessoa com base em dados e horários, sem depender apenas da cor de um badge.

### Exemplo D — conta de usuário com escopo limitado

Se uma conta visualizar um equipamento inesperado, interrompa a consulta e informe o administrador com: URL oficial, horário, identificador anonimizado do item e perfil da conta. Não faça capturas expondo dados pessoais em issues públicas. O servidor, e não apenas o menu da interface, precisa restringir o acesso.
