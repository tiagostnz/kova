# Modelo de dados

> Passo 2. As decisões tomadas estão no fim, com o motivo de cada uma.

## A ideia em uma frase

Todo dinheiro mora numa **conta**, e todo movimento é um **lançamento** que tira de uma
conta e põe em outra. A soma de cada lançamento é sempre zero: dinheiro não aparece nem
some, só muda de lugar.

## Contas: o que a pessoa vê vs. o que o banco guarda

O ledger tem 5 tipos de conta. A pessoa nunca vê esses nomes.

| Tipo (`kind`) | Na tela aparece como | Exemplos |
|---|---|---|
| `asset` (ativo) | "Meu dinheiro", caixinhas | Nubank, Inter, carteira, caixinha "Viagem 🏖️" |
| `liability` (passivo) | "Cartões" | Cartão Nubank |
| `income` (receita) | categorias de entrada | Salário, Freela, Pix recebido |
| `expense` (despesa) | categorias de gasto | Comida, Transporte, Assinaturas |
| `equity` (patrimônio) | nunca aparece | "Saldo inicial", usado só quando a conta é criada |

**Categoria é uma conta.** "Comida" é uma conta de despesa. Isso deixa os relatórios
triviais: "quanto gastei com comida" é o saldo da conta Comida no período.

## Como cada ação vira lançamento

Valores em centavos. Positivo = débito, negativo = crédito. A soma de cada lançamento é 0.

**"Entrou": salário de R$ 2.000 no Nubank**

| Conta | Valor |
|---|---|
| Nubank (ativo) | +200000 |
| Salário (receita) | −200000 |

**"Saiu": almoço de R$ 30 no débito**

| Conta | Valor |
|---|---|
| Comida (despesa) | +3000 |
| Nubank (ativo) | −3000 |

**"Guardei": R$ 100 na caixinha Viagem**

| Conta | Valor |
|---|---|
| Caixinha Viagem (ativo) | +10000 |
| Nubank (ativo) | −10000 |

Repara que "guardei" não é gasto: o dinheiro continua seu, só mudou de lugar.
É o mesmo formato de uma transferência entre bancos, e isso resolve o problema de
contar o Pix Nubank → Inter duas vezes.

**Compra no cartão e pagamento da fatura**

| Conta | Valor | |
|---|---|---|
| Comida (despesa) | +5000 | compra de R$ 50 |
| Cartão Nubank (passivo) | −5000 | |
| Cartão Nubank (passivo) | +5000 | pagamento da fatura |
| Nubank (ativo) | −5000 | |

O gasto é contado uma vez só, na compra. Pagar a fatura é só quitar uma dívida.

## Diagrama

```mermaid
erDiagram
    users ||--o{ household_members : "participa"
    households ||--o{ household_members : "tem"
    households ||--o{ household_invites : "convida"
    users ||--o{ user_features : "libera"
    households ||--o{ accounts : "tem"
    households ||--o{ transactions : "tem"
    transactions ||--|{ postings : "2 ou mais"
    accounts ||--o{ postings : "recebe"
    households ||--o{ import_batches : "tem"
    import_batches ||--o{ transactions : "gerou"
    households ||--o{ installment_plans : "tem"
    installment_plans ||--|{ transactions : "gera as parcelas"

    users {
        uuid id PK
        text auth_subject UK "id no provedor de login; nulo pro visitante"
        text name
        text email
        timestamptz created_at
    }
    user_features {
        uuid user_id PK,FK
        text feature PK "ex.: agent, pluggy_live"
    }
    households {
        uuid id PK
        text name
        smallint pay_day "dia do pagamento, pro herói"
        text kind "personal | shared (Casa)"
        uuid owner_user_id FK,UK "dono do espaço pessoal"
        boolean is_demo
        timestamptz expires_at "só casas de visitante"
    }
    household_members {
        uuid household_id PK,FK
        uuid user_id PK,FK
        text role "admin | editor | viewer"
    }
    household_invites {
        uuid id PK
        uuid household_id FK
        bytea token_hash UK "sha256 do código do link"
        timestamptz expires_at
        timestamptz accepted_at "vale uma vez"
    }
    accounts {
        uuid id PK
        uuid household_id FK
        text name
        text kind "asset | liability | income | expense | equity"
        boolean is_savings "true = caixinha"
        text icon "chave do ícone, ex.: food"
        bigint goal_cents "só caixinhas"
        timestamptz archived_at
    }
    transactions {
        uuid id PK
        uuid household_id FK
        date occurred_on
        text description
        text source "manual | import | pluggy | demo"
        text idempotency_key UK "por casa"
        uuid import_batch_id FK
        text mirror_key UK "linha do outro extrato casada com este"
        uuid mirror_batch_id FK
        uuid reverses_id FK,UK "estorno: desfaz este lançamento"
        uuid installment_plan_id FK
        smallint installment_number "1 de 10, 2 de 10..."
        uuid created_by FK
    }
    installment_plans {
        uuid id PK
        uuid household_id FK
        text description
        bigint total_cents
        smallint installments
        date first_due_on "dia da compra = 1ª parcela"
        uuid expense_account_id FK "categoria"
        uuid card_account_id FK "cartão"
        text idempotency_key UK "clique duplo não cria duas"
        timestamptz canceled_at "compra desfeita"
    }
    postings {
        uuid id PK
        uuid household_id FK
        uuid transaction_id FK
        uuid account_id FK
        bigint amount_cents "nunca zero"
    }
    import_batches {
        uuid id PK
        uuid household_id FK
        uuid account_id FK
        text format "csv | ofx"
        text layout "nubank_conta | nubank_cartao"
        int row_count
    }
```

## As garantias que ficam no banco (não só no código)

1. **Lançamento sempre fecha em zero.** Um `CHECK` só enxerga uma linha por vez, então
   isso vira um *constraint trigger* `DEFERRABLE INITIALLY DEFERRED`: o Postgres confere a
   soma no `COMMIT`, depois que todas as linhas do lançamento foram inseridas.
2. **Mínimo de 2 linhas por lançamento.** Verificado no mesmo trigger.
3. **Nada cruza de casa.** `postings` guarda `household_id` e usa chave estrangeira
   composta `(account_id, household_id)` → `accounts(id, household_id)`. Assim é
   impossível, pelo banco, um lançamento da casa A mexer numa conta da casa B.
4. **Sem duplicata na importação.** `UNIQUE (household_id, idempotency_key)`. Importar o
   mesmo extrato duas vezes não cria nada novo.
5. **Dinheiro é inteiro.** `bigint` em centavos, `amount_cents <> 0`. Nunca float.
6. **Apagar casa apaga tudo dela.** `ON DELETE CASCADE` a partir de `households`: é o que
   faz a exclusão de conta e a limpeza das casas de visitante serem de verdade.
7. **Conta com histórico não se apaga, se arquiva.** As chaves que apontam pra `accounts`
   bloqueiam a exclusão. Elas são `DEFERRABLE INITIALLY DEFERRED` (conferidas no
   `COMMIT`): sem isso, apagar uma casa falhava, porque o Postgres podia apagar as contas
   antes dos lançamentos que apontam pra elas. O teste de exclusão pegou esse bug.

Todas essas regras têm teste em `api/internal/db/schema_test.go`, rodando contra um
Postgres de verdade.

## Detalhes de implementação

- IDs em **UUID v7** (`uuidv7()` do Postgres 18): únicos como UUID, mas ordenados por
  tempo, o que é melhor pros índices.
- Saldo de uma conta = `SUM(amount_cents)` das suas linhas. Sem coluna de saldo
  guardada, pra não ter dois lugares dizendo coisas diferentes. Se ficar lento, cache depois.
- Datas de lançamento em `date` (o dia importa, a hora não). Datas de sistema em
  `timestamptz`.
- `household_id` em toda tabela de dados: é o que permite, mais tarde, ligar o
  Row Level Security do Postgres.

## O herói: "quanto ainda posso gastar até o próximo pagamento"

```
saldo das contas do dia a dia (ativos que não são caixinha)
− fatura do cartão que vence antes do pagamento
− contas fixas previstas até o pagamento
− parcelas que vencem até o pagamento
− quanto planeja guardar nas caixinhas este mês
```

Hoje o Kova calcula as três primeiras linhas que não dependem de recorrência: o saldo, o
cartão e as parcelas. Contas fixas e o plano das caixinhas vêm depois.

- **Fatura**: o saldo devido nos cartões hoje (simplificação: tudo vence antes do pagamento).
- **Parcelas**: as previstas (data depois de hoje) que caem **até o dia do pagamento,
  inclusive**. As dos meses seguintes não entram na conta: aparecem embaixo como
  "comprometido nos próximos meses". Descontar a compra inteira já derrubaria o herói por
  um ano numa compra em 12x.
- Quando a data de uma parcela chega, ela passa a contar no saldo do cartão. Como já
  estava descontada como prevista, o herói não pula.
- Sem dia do pagamento não tem ciclo: nenhuma parcela é descontada, todas são comprometido.

A conta fica no front (`web/src/lib/hero.ts`, com teste), com as contas e
`GET .../installments/upcoming`.

## Importação de extrato

Código em `api/internal/importer` (leitura do arquivo) e `api/internal/httpapi/imports.go`
(prévia e gravação). Por enquanto: CSV da conta e da fatura do Nubank.

- **Cada linha vira um lançamento de duas linhas**: a conta importada recebe o valor do
  extrato (negativo = saiu dela) e o outro lado recebe o inverso. O outro lado é a
  categoria escolhida na prévia, outra conta sua (transferência, pagamento de fatura) ou
  "A classificar".
- **Sem duplicata**: cada linha tem uma chave estável (`idempotency_key`). Na conta, é o
  identificador que o próprio Nubank dá. Na fatura, que não tem identificador, é um hash
  de data + descrição + valor + ordem entre compras idênticas no mesmo dia. Importar o
  mesmo arquivo, ou um período que se sobrepõe, não duplica nada.
- **Prévia sem estado**: a prévia não grava nada; na confirmação o front manda o mesmo
  arquivo de novo com as escolhas. Como a leitura é determinística, não precisa de
  tabela temporária, e o extrato não fica guardado em lugar nenhum.
- **Sugestão de categoria**: `transactions.match_key` guarda a descrição "achatada"
  (`ifood restaurante sabor`). Na prévia, cada linha sugere a conta usada no lançamento
  mais recente com a mesma chave.
- **"A classificar"**: duas contas criadas pelo sistema na primeira importação (uma de
  gasto, uma de entrada), achadas por `accounts.system_key` e não pelo nome.
- **Estorno**: compra estornada no cartão vira um lançamento do gasto pra conta. A API
  devolve como `type: "refund"`.
- **LGPD**: a descrição perde CPF, agência e número de conta de terceiros antes de ser
  gravada (o Pix do Nubank traz isso). CNPJ fica: é de empresa, não de pessoa.
- **Importado é espelho do banco** (decidido em [pluggy.md](pluggy.md)): quando a fonte
  corrigir uma linha, o Kova acompanha. Lançamento manual continua imutável.
- **Reclassificar**: `PATCH /households/{id}/transactions/{tx}` troca só o outro lado de um
  importado (a linha que não é da conta do extrato, achada por `import_batches.account_id`).
  O valor não muda, então o lançamento continua fechando em zero. Lançamento manual é
  recusado (`not_imported`): se corrige com estorno. Ao reclassificar, a próxima importação
  já sugere a categoria nova, porque a sugestão olha o lançamento mais recente.
- **Saldo inicial**: lançamento contra a conta de patrimônio (`equity`) volta como
  `type: "opening"`.

### O mesmo dinheiro em dois extratos

Pagar a fatura aparece no extrato da conta ("Pagamento de fatura", −R$ 1.014,10) **e** na
fatura ("Pagamento recebido", +R$ 1.014,10). Se as duas linhas virassem lançamentos, a
conta perderia o dinheiro duas vezes. Então a segunda linha que chega é **casada** com o
lançamento da primeira, em vez de criar outro. Vale também pra Pix entre dois bancos seus,
quando os dois tiverem extrato.

- **Quem é candidato** (`MirrorCandidates`): lançamento importado de **outro** extrato, de
  duas linhas, ainda sem espelho, até 3 dias de diferença, com o valor exatamente inverso.
  E o outro lado dele tem que ser esta conta (a pessoa já disse que foi transferência) ou
  "A classificar".
- **A regra que escolhe** fica em `api/internal/mirror` (função pura, com teste): prefere
  o que já é transferência, depois a data mais perto, e cada lançamento casa com uma linha
  só. Quando o outro lado está "A classificar" é palpite, então só vale no sentido que faz
  sentido com cartão no meio: o cartão é quem **recebe** (pagamento). Assim uma compra de
  R$ 45,90 no cartão não casa com um Pix de R$ 45,90 recebido na conta.
- **A pessoa confirma**: na prévia a linha vem com `mirror` e começa em "É o mesmo
  dinheiro" (escolha `same`). Sem essa escolha, a linha é importada normal.
- **Casar não cria nada**: se lá estava "A classificar", o outro lado vira esta conta (a
  transferência que é de verdade). E a chave da linha fica em `transactions.mirror_key`
  (com `mirror_batch_id`), pra importar de novo continuar pulando. `UNIQUE (household_id,
  mirror_key)` impede a mesma linha de casar duas vezes.
- **Uma transferência tem duas pontas, então no máximo dois extratos**: o que criou
  (`idempotency_key`) e o espelho (`mirror_key`). Por isso uma coluna basta, sem tabela nova.
- **Casado não troca de categoria**: os dois lados vieram de banco. O `PATCH` recusa com
  `mirrored`, e a API devolve `mirror_account_id` pro front saber.

Ainda não faz: importar OFX, e casar lançamento **manual** com linha de extrato
(conciliação). Hoje casa importado com importado e, na fatura, a parcela lançada à mão
(ver abaixo).

## Login, espaço pessoal e Casa

Cada pessoa tem dois tipos de espaço, e os dois são uma `household` no banco:

- **Pessoal** (`kind = 'personal'`): nasce no primeiro login (`POST /me`), com
  `owner_user_id` = a pessoa. `UNIQUE (owner_user_id)`: um por pessoa. Não aceita
  convite. Apagar a pessoa apaga o espaço pessoal dela (LGPD).
- **Casa** (`kind = 'shared'`): quem cria é admin e chama os outros por link de convite.
  Quem entra é editor (lança e corrige); viewer só vê.

**Por que dois espaços, e não "contas pessoais dentro da Casa":** a privacidade fica na
estrutura. Toda tabela de dados tem `household_id`, nada cruza de espaço (chave
estrangeira composta) e a API só abre um espaço pra quem é membro. Pra alguém da Casa
ver um gasto pessoal, teria que ser membro do espaço pessoal, e isso o banco não deixa
acontecer. Com contas marcadas "minha" dentro de um espaço só, bastaria uma consulta
esquecer um filtro pra vazar.

- **Quem é quem**: o login (Google) fica no Next. A cada chamada, o servidor do Next
  assina um JWT de 5 minutos (`iss kova-web`, `aud kova-api`, HS256 com
  `KOVA_API_SECRET`) com `sub` = id no provedor (`google:1234`). A API confere e acha a
  pessoa em `users.auth_subject`. O navegador nunca vê esse token.
- **Fora do espaço = 404**, igual a um id que não existe: não dá pra descobrir que o
  espaço de outra pessoa existe. Viewer tentando escrever recebe 403.
- **Convite** (`household_invites`): 32 bytes aleatórios no link; o banco guarda só o
  `sha256` do código. Vale 7 dias e uma vez (`accepted_at`). O código vai no corpo da
  requisição, nunca na URL da API (URL aparece em log).
- **O que um vê do outro na Casa**: só o nome (`GET .../members`). O e-mail fica com
  cada um.

## Compra parcelada no cartão

Na aba "Saiu" do Lançar, quando a origem é um cartão, aparece "Em quantas vezes". De 2x
pra cima (até 24x na tela; a API aceita até 48x), vira uma compra parcelada:

- `POST /households/{id}/installment-plans` grava o plano (`installment_plans`) e **um
  lançamento por parcela**, do cartão pra categoria, com `installment_plan_id` e
  `installment_number`. A pessoa digita o valor total; os centavos que sobram vão na
  última parcela (`api/internal/installment`, com teste).
- **Datas**: a 1ª parcela cai no dia da compra, as outras no mesmo dia dos meses
  seguintes. Compra no dia 31 tem parcela em 28/02: o dia é limitado ao fim do mês, sem
  escorregar pro mês seguinte.
- **Prevista**: parcela com data depois de hoje não entra no saldo nem nos totais do
  Extrato. Na lista ela aparece mais clara, "prevista", e o mês mostra "mais R$ X em
  parcelas previstas".
- **Na fatura**: a linha "Loja Fone - Parcela 2/3" é reconhecida (`InstallmentOf`) e casa
  com a parcela 2 de uma compra em 3x **neste cartão**. O valor pode diferir até 1 centavo
  por parcela (arredondamento do banco), e aí vale o da fatura. Não se sabe ao certo que
  data o banco põe na parcela, então vale até 40 dias da data prevista ou até 3 dias da
  data da compra. A prévia começa em "É a parcela que já lancei"; casar guarda a chave da
  linha em `mirror_key`, igual ao espelho, e importar de novo continua pulando.
- **Desfazer**: `POST .../installment-plans/{plan}/cancel` desfaz **a compra toda**. As
  parcelas que já caíram ganham estorno (como um lançamento à mão) e as previstas são
  apagadas, porque ainda não aconteceram. Parcela solta não se desfaz (`installment`).
  Se a fatura já mostrou alguma parcela, a compra existe no banco e o Kova recusa
  (`matched`).
- Ainda não faz: compra parcelada que só aparece na fatura (sem ter sido lançada à mão)
  não vira plano; cada parcela entra como um gasto normal no mês dela.

## Desfazer um lançamento feito à mão

Ledger não se edita nem se apaga. Pra corrigir um lançamento manual, o Kova grava o
**estorno**: as mesmas contas, com os valores de sinal trocado. O saldo volta ao que era
e os dois ficam no histórico, como num banco de verdade.

- `POST /households/{id}/transactions/{tx}/reversal`. O estorno guarda `reverses_id` (o
  original), com `UNIQUE`: cada lançamento só se desfaz uma vez, mesmo com dois cliques ao
  mesmo tempo.
- **Mesma data do original**, de propósito: o total do mês em que o erro aconteceu volta a
  bater. Quando foi desfeito fica em `created_at`.
- **Só manual.** Importado veio do banco (reclassifica; ver acima). Estorno não se desfaz
  (`is_reversal`): errou de novo, lança de novo.
- Na API, o original vem com `reversed: true` e o estorno com `type: "reversal"`, que
  descreve o original (mesmo from/to e valor). A tela não mostra o estorno como linha: mostra
  o original riscado, "desfeito", fora dos totais.
- O que foi desfeito **não ensina sugestão de categoria** na importação: foi erro.

## Decisões tomadas

| Decisão | Escolha | Por quê |
|---|---|---|
| Caixinha | Conta de ativo própria, marcada com `is_savings`, com `goal_cents` e `icon` | "Guardei" vira transferência: o saldo do dia a dia cai na hora e nenhuma tela precisa descontar nada à parte. |
| Parcelas | `installment_plans` gera um lançamento por parcela, com data futura | "Comprometido nos próximos meses" é a soma dos lançamentos futuros. Editar ou cancelar a compra mexe no plano, não em linhas soltas. |
| Moeda | Só reais (BRL), sem coluna de moeda | Sem cotação nem conversão. Se um dia precisar, entra com uma migration. |
| Dia do pagamento | Um por casa (`households.pay_day`) | Pra quem mora sozinho é o mesmo que por pessoa, e o herói fica simples. |

Consequência das parcelas: **lançamento com data futura é "previsto"**. Saldo de hoje
soma só `occurred_on <= hoje`; o que é futuro aparece como comprometido.
Quando o total não divide certinho (R$ 100,00 em 3x = 33,33 + 33,33 + 33,34), os
centavos que sobram vão na última parcela, pra soma bater exatamente com `total_cents`.
