# Pluggy: como os bancos entram no Annona

Pesquisa feita em 24/11/2026 na documentação pública do Pluggy. Nada disso está
implementado ainda. Este documento é o plano e as decisões em aberto.

## O que é o Pluggy (e o Meu Pluggy)

Pra ler extrato pelo **Open Finance Brasil** é preciso ser instituição autorizada pelo
Banco Central. O Pluggy é um agregador que já é, e expõe tudo numa API REST.

O caminho pago custa a partir de uns R$ 2.500 por mês. Pra **ler os próprios dados**
existe o **Meu Pluggy**, gratuito:

1. Criar conta em [meu.pluggy.ai](https://meu.pluggy.ai) e conectar os bancos **lá**
   (a autorização do Open Finance acontece no Meu Pluggy, não no Annona).
2. Criar conta no [dashboard.pluggy.ai](https://dashboard.pluggy.ai) e adicionar o
   conector **MeuPluggy** na lista de conectores (aba Customization).
3. Criar uma aplicação de **Development**: ela dá `client_id` e `client_secret`.
4. Na aplicação Demo, autorizar o Meu Pluggy via OAuth, **uma vez por banco**. Isso cria
   um **item** (uma conexão) dentro da nossa aplicação.
5. A API em Go usa os itens com `client_id`/`client_secret`.

O que isso significa pra nós:

- **Não precisa do widget do Pluggy no Annona** pras suas contas: a conexão nasce no Meu
  Pluggy. O Annona só guarda os ids dos itens.
- **Guardar os ids dos itens é obrigação nossa**: no plano pessoal a listagem de itens
  (`GET /v2/items`) é bloqueada (403).
- **Ninguém digita senha de banco no Annona.** Nem o CPF passa por aqui.

## "Tempo real": o que dá e o que não dá

| Fonte | Quando o gasto aparece |
|---|---|
| Meu Pluggy | O Meu Pluggy atualiza as conexões **uma vez a cada 24h**. O item na nossa aplicação segue essa atualização e **não pode ser forçado** pela API (sem `PATCH /items`). |
| Open Finance em geral | Transação recente pode levar até um dia pra existir na rede, e o cartão só fecha as compras na fatura fechada. |
| Atalhos do iPhone (ideia complementar) | Na hora, mas só o que for pago por aproximação com o iPhone. |

Conclusão: o Pluggy dá um **extrato que se mantém sozinho, com atraso de até um dia**.
Pra "gastei agora, já aparece", o complemento é a automação **Transação** do app Atalhos
(a Wallet dispara o atalho a cada compra com Apple Pay, com valor e loja). O atalho manda
pra API um lançamento **provisório**. Quando a transação oficial chega pelo Pluggy, a API
casa as duas (mesmo cartão, valor e data próximos) e fica só a oficial. Detalhes em
[Atalho do iPhone + Pluggy](#atalho-do-iphone--pluggy).

## Como a API conversa com o Pluggy

**Autenticação.** `POST /auth` com `clientId`/`clientSecret` devolve uma `apiKey` que vale
2 horas, enviada no cabeçalho `X-API-KEY`. A API em Go guarda a chave em memória e renova
antes de vencer. `client_id`/`client_secret` ficam só no `.env` da API, nunca no front.

**Contas.** Cada conta do Pluggy vira uma conta do ledger:

| Pluggy | Annona |
|---|---|
| `BANK` / `CHECKING_ACCOUNT` | `asset` (dinheiro do dia a dia) |
| `CREDIT` / `CREDIT_CARD` | `liability` (cartão) |

**Transações.** Usar o endpoint novo `GET /v2/transactions` (o antigo, com `page`, é
desligado em 31/12/2026). Paginação por cursor, 500 por página, filtrando por
`accountId` e `createdAtFrom`. A documentação insiste: transação nova pode ter data
antiga, então se busca pelo **quando foi criada**, não pela data da compra.

Cada transação vira um lançamento com:

- `source = 'pluggy'` e `idempotency_key = 'pluggy:<id>'`: a mesma transação nunca
  entra duas vezes (o banco já garante isso).
- Direção pelo campo `type` (`DEBIT` saiu, `CREDIT` entrou) e o `amount` como valor
  absoluto. O sinal do `amount` muda entre conta e cartão, e a própria documentação se
  contradiz num exemplo.
- `amount` vem em reais com casas decimais. Converter pra centavos arredondando, nunca
  truncando.
- A outra ponta é uma categoria provisória ("A classificar") até a regra de categoria
  decidir.

**Atualizações.** O `id` do Pluggy é estável: quando uma compra sai de `PENDING` pra
`POSTED`, chega como **atualização** do mesmo `id`. Se o Pluggy não conseguir casar,
manda **apagar** a antiga e **criar** uma nova. Apagada pode reaparecer depois, então
tudo precisa ser idempotente.

## Sincronizar: puxar primeiro, webhook depois

O Pluggy avisa por **webhook** (`transactions/created`, `transactions/updated`,
`transactions/deleted`, `item/updated`, `item/error`...). Só que webhook exige URL
pública com HTTPS (localhost não é aceito), e a nossa API ainda só escuta na máquina.

1. **Fase A, puxar.** Um botão "Sincronizar" (e/ou rotina diária) chama a API, que busca
   tudo criado desde a última sincronização (`createdAtFrom`). Como o Meu Pluggy só
   atualiza a cada 24h, puxar uma vez por dia não perde nada. Funciona em localhost.
2. **Fase B, webhook.** Quando a API estiver publicada (com login, fase 1b), entra
   `POST /webhooks/pluggy`:
   - confere a assinatura `X-Pluggy-Signature` (HMAC-SHA256 de `"<t>.<corpo cru>"` com o
     segredo `whsec_...`, recusa `t` com mais de 5 minutos, comparação em tempo
     constante);
   - responde 2xx em menos de 10s e processa depois;
   - guarda o `eventId` pra não processar o mesmo evento duas vezes (o Pluggy tenta de
     novo em 15 minutos e em 2 horas).

## Atalho do iPhone + Pluggy

Os dois se completam: o atalho dá **velocidade** (o gasto aparece no segundo em que você
paga) e o Pluggy dá **a verdade** (valor e data oficiais, e cobre o que o atalho não vê:
Pix, cartão físico, compra online). Cada gasto passa por duas fases.

### O fluxo

1. **Pagou com Apple Pay.** No app Atalhos, uma automação do tipo **Transação** dispara
   sozinha (configurada pra rodar sem perguntar) e recebe valor, loja e nome do cartão.
2. **O atalho chama a API** ("Obter conteúdo do URL"): `POST` com valor, loja e cartão.
3. **A API grava um lançamento provisório.** Descobre a conta pelo nome do cartão
   ("Nubank Crédito" → Cartão Nubank), sugere a categoria pela loja, e o herói já
   desconta na hora.
4. **No dia seguinte o Pluggy traz a transação oficial.** Antes de criar um lançamento
   novo, a API procura um provisório que **case**: mesmo cartão, valor igual ou muito
   próximo, data com até uns 2 dias de diferença, nome da loja parecido.
5. **Casou: o provisório vira o oficial.** Valor, data e id passam a ser os do Pluggy, e
   **a categoria que a pessoa escolheu fica** (a mesma regra do espelho). Esse é o ganho:
   classificar no momento da compra, quando ainda se lembra do que foi.
6. **Não casou em alguns dias:** o provisório fica "não confirmado" e o app pergunta se
   aquilo aconteceu mesmo (compra recusada ou cancelada). Não está confirmado se o
   atalho dispara em compra recusada, então esse caso precisa existir de qualquer jeito.

### O que precisa existir

- **API alcançável pelo celular.** Hoje ela só escuta no computador. Pra testar, um
  túnel (Cloudflare Tunnel ou ngrok); pra valer, depois de publicada (fase 1b).
- **Token pessoal no atalho**, criado no app e enviado no cabeçalho. Ele só pode **criar
  lançamento provisório**: não lê extrato nem apaga nada. Perdeu o celular, revoga o
  token.
- **Mudança no schema:**
  - `source` ganha `atalho` (hoje aceita `manual`, `import`, `pluggy`, `demo`);
  - o lançamento ganha um estado `provisório` / `confirmado` / `não confirmado`.
- **Valor chega como texto** ("R$ 32,90"). Quem converte pra centavos é a API, não o
  atalho: regra de dinheiro num lugar só.

### Casos chatos

- **Valor oficial diferente do provisório:** gorjeta, posto que pré-autoriza um valor,
  compra em moeda estrangeira com IOF. O casamento aceita uma tolerância; diferença
  grande, a API pergunta em vez de decidir.
- **Duas compras iguais no mesmo dia** (dois cafés de R$ 8): casa pela ordem de horário.
  Ainda ambíguo, pergunta.
- **Cartão de débito:** o provisório sai da conta corrente e o Pluggy traz a mesma saída
  depois. Mesmo casamento, só muda a conta.

## Problemas do domínio que a importação precisa resolver

- **Transferência entre as suas contas.** Nubank → Inter aparece como saída num banco e
  entrada no outro. Sem tratar, vira um gasto e uma renda falsos e o herói erra. A API
  precisa casar as duas e gravar um "transferi".
- **Pagamento de fatura.** Igual: sai da conta (`operationType = PAGAMENTO_FATURA`) e
  abate no cartão. É transferência, não gasto. O gasto já foi contado em cada compra.
- **Juros e IOF do cartão** podem vir como transação **e** no resumo da fatura
  (`financeCharges`). Gravar só a transação, senão conta duas vezes.
- **Parcelas.** Normalmente chega a parcela do mês. As futuras às vezes vêm como
  `PENDING` (`creditCardMetadata.installmentNumber` / `totalInstallments`). Dá pra ligar
  isso no `installment_plans`.
- **Data.** O Pluggy manda `date` em UTC (`2026-11-24T00:00:00.000Z`) e diz pra converter
  pra horário de Brasília. Só que meia-noite UTC convertida vira o **dia anterior**.
  Conferir com transações reais antes de decidir; provavelmente o certo é usar só a
  parte da data.
- **Reconectar um banco** cria um item novo com ids novos. O Pluggy não remove
  duplicatas entre itens: quem casa somos nós.

## Limites conhecidos

- Rede do Open Finance, por CPF, banco e produto: 240 buscas de transações recentes por
  mês (umas 8 por dia). Com uma conexão por banco não chega perto.
- Histórico: até 12 meses na primeira conexão.
- Aplicação de Development: até 100 itens.
- Sandbox (banco de mentira pra testar): usuário `user-ok`, senha `password-ok`,
  código `123456`. Sempre devolve uma conta corrente e um cartão. Serve pros testes
  automáticos e talvez pro modo visitante.

## Em aberto (confirmar com o suporte do Pluggy antes de construir)

- O README do Meu Pluggy fala em **teste de 15 dias** no dashboard; o guia do Meu Pluggy
  diz que o teste **não vence** pro uso pessoal. Qual vale?
- O limite de 100 itens da aplicação de Development vale pros itens do Meu Pluggy?
- Uso não comercial: a documentação descreve o caminho como "ler os seus próprios dados",
  mas não encontrei termos de uso específicos.
- A aplicação de Development enxerga o conector Sandbox, pra usar no modo visitante?

## Decisões

### Decidido: importado é espelho do banco (24/11/2026)

Ledger costuma ser imutável: erro se corrige com estorno. Aqui a regra muda conforme a
origem:

| Origem | Pode mudar depois? |
|---|---|
| A pessoa lançou (`manual`) | Não. Correção vira estorno + lançamento novo. |
| Veio do banco (`pluggy`, `import`) | Sim. É um **espelho**: quando o Pluggy atualiza ou apaga, o Annona acompanha. |

Por quê: o lançamento importado não é uma decisão da pessoa, é uma cópia do que o banco
diz. Se o banco corrigiu o valor ou a compra saiu de `PENDING` pra `POSTED`, estornar
geraria três lançamentos pra uma compra só, e o extrato ficaria ilegível.

Como fica no código:

- Atualizar = apagar as linhas antigas e gravar as novas **numa única transação do
  banco**. O trigger confere de novo no COMMIT que tudo fecha em zero.
- Apagar (o Pluggy mandou `transactions/deleted`) = remover o lançamento. Se ele voltar
  depois, a chave `pluggy:<id>` faz ele entrar de novo, sem duplicar.
- **O que a pessoa escolheu sobrevive ao espelho.** Categoria e descrição editadas no
  Annona não são sobrescritas pela atualização do banco: só valor, data e status vêm de
  lá.

### Em aberto

1. **Ordem.** Sugestão: importação CSV/OFX (fase 1b) primeiro, porque monta o mesmo
   encanamento (lote, chave anti-duplicata, categoria, casar lançamentos). Depois o
   Pluggy vira só mais uma fonte, e por último o atalho do iPhone.

## Fontes

- [Meu Pluggy (README)](https://github.com/pluggyai/meu-pluggy) e
  [guia da API do Meu Pluggy](https://meu.pluggy.ai/api-guide)
- [Item](https://docs.pluggy.ai/en/docs/connections/item),
  [Consentimentos](https://docs.pluggy.ai/en/docs/connections/consents),
  [FAQ](https://docs.pluggy.ai/en/docs/get-started/faq),
  [Sincronização](https://docs.pluggy.ai/en/docs/integration-checklist/data-sync)
- [Transações](https://docs.pluggy.ai/en/docs/products/transactions),
  [listagem por cursor](https://docs.pluggy.ai/en/reference/transactions-list-by-cursor),
  [Contas](https://docs.pluggy.ai/en/docs/products/accounts),
  [Faturas](https://docs.pluggy.ai/en/docs/products/credit-card-bills)
- [Webhooks](https://docs.pluggy.ai/en/docs/developer-tools/webhooks-ref),
  [segurança dos webhooks](https://docs.pluggy.ai/en/docs/developer-tools/webhook-security)
- [Limites do Open Finance](https://docs.pluggy.ai/en/docs/open-finance/rate-limits),
  [Considerações](https://docs.pluggy.ai/en/docs/open-finance/considerations-faq),
  [Sandbox](https://docs.pluggy.ai/en/docs/guides/sandbox)
