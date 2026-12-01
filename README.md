# Kova

App de finanças pessoais para quem está começando a ganhar dinheiro.
Por baixo, um ledger de partidas dobradas; por cima, só "entrou, saiu, guardei".

> Projeto pessoal, sem garantias. Em construção.

## Estrutura

```
financas/
├── web/   front-end: Next.js + TypeScript + Tailwind
└── api/   back-end: Go
```

## Rodando local

Pré-requisitos: Node 20+, Go 1.22+ e Docker.

```bash
# 1. Configuração local (uma vez só)
cp .env.example .env

# 2. Banco: Postgres 18 no Docker
docker compose up -d

# 3. Cria as tabelas
cd api
go run ./cmd/migrate

# 4. Casa de exemplo (contas, caixinhas e lançamentos); imprime o id dela
go run ./cmd/seed

# 5. API -> http://localhost:4000/health
go run ./cmd/api

# 6. Front -> http://localhost:3000
cd ../web
cp .env.example .env.local   # e cole o id da casa em KOVA_HOUSEHOLD_ID
npm run dev
```

Sem `KOVA_HOUSEHOLD_ID`, o front usa dados falsos e não precisa de banco nem de API.
O front só fala com a API pelo servidor do Next: o navegador nunca chama a API direto.

## API

Ainda sem login (entra na fase 1b): a casa vai na URL e a API só escuta em `localhost`.
Valores sempre em centavos; datas em `AAAA-MM-DD`.

| Método | Rota | O que faz |
|---|---|---|
| `POST` | `/households` | Cria uma casa (`name`, `pay_day`) |
| `GET` | `/households/{id}` | Nome e dia do pagamento da casa |
| `POST` | `/households/{id}/accounts` | Cria conta, categoria ou caixinha |
| `GET` | `/households/{id}/accounts` | Contas com saldo de hoje (lançamento futuro fica de fora) |
| `POST` | `/households/{id}/transactions` | Registra "entrou", "saiu" ou "transferi" |
| `GET` | `/households/{id}/transactions?month=AAAA-MM` | Lançamentos do mês |
| `GET` | `/households/{id}/transactions/recent?limit=N` | Últimos N lançamentos até hoje (padrão 10, máximo 50) |
| `POST` | `/households/{id}/transactions/{tx}/reversal` | Desfaz um lançamento feito à mão: grava o estorno (o inverso), e os dois se anulam |
| `POST` | `/households/{id}/installment-plans` | Compra parcelada no cartão: grava uma parcela por mês (as futuras ficam previstas) |
| `POST` | `/households/{id}/installment-plans/{plan}/cancel` | Desfaz a compra parcelada toda: estorna as parcelas que caíram e apaga as previstas |
| `GET` | `/households/{id}/installments/upcoming` | Parcelas previstas (data depois de hoje), pro herói |
| `PATCH` | `/households/{id}/transactions/{tx}` | Troca a categoria de um importado (`counterpart_account_id`); manual e casado com outro extrato são recusados |
| `POST` | `/households/{id}/imports/preview` | Lê um extrato (multipart: `account_id`, `file`) e mostra a prévia, sem gravar; marca o que já está em outro extrato (`mirror`) e a parcela já lançada à mão (`installment`) |
| `POST` | `/households/{id}/imports` | Importa o extrato (mesmo arquivo + `choices`: categoria, `"skip"` ou `"same"` por linha) |

O front nunca fala em débito e crédito. Ele manda o lançamento do jeito da pessoa:

```json
{ "type": "expense", "amount_cents": 3000, "from_account_id": "<Nubank>", "to_account_id": "<Comida>", "description": "Almoço" }
```

e o back (`internal/ledger`) transforma isso nas linhas de partidas dobradas.
`type` é `income` (entrou), `expense` (saiu) ou `transfer` (transferi; "guardei" é
transferir pra uma caixinha). Erros sempre vêm como
`{"error": {"code": "...", "message": "..."}}`.

### Código gerado (sqlc)

As consultas ficam em SQL puro em `api/internal/store/queries/`, e o
[sqlc](https://sqlc.dev) gera as funções Go tipadas. Depois de mudar uma consulta ou
migration:

```bash
cd api
docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc:1.31.1 generate
```

## Testes

As regras do ledger (todo lançamento fecha em zero, nada cruza de casa, importação sem
duplicata...) são garantidas pelo banco e testadas contra um Postgres de verdade, junto
com a API de ponta a ponta:

```bash
cd api
DATABASE_URL="postgres://financas:financas_dev@localhost:5432/financas?sslmode=disable" go test ./...
```

Sem `DATABASE_URL`, só os testes que não precisam de banco rodam (`internal/ledger`).

No front (formatação em reais, datas no fuso de Brasília e o cálculo do herói):

```bash
cd web
npm test
```

## Documentação

- [Modelo de dados](docs/modelo-de-dados.md): o ledger, as tabelas e o porquê de cada decisão.
- [Front](docs/front.md): tokens de design, onde mexer no visual e como ver cada estado da tela.
