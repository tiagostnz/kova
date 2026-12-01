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

# 4. (Opcional) Casa de exemplo com contas, caixinhas e lançamentos, pra quem entrar
#    como dev com o nome "Tiago"
go run ./cmd/seed -dono dev:tiago

# 5. API -> http://localhost:4000/health
#    KOVA_API_SECRET: um segredo de 32+ caracteres (openssl rand -base64 48), o mesmo
#    que vai no web/.env.local
KOVA_API_SECRET=... go run ./cmd/api

# 6. Front -> http://localhost:3000
cd ../web
cp .env.example .env.local   # KOVA_API_SECRET (o mesmo), AUTH_SECRET e KOVA_DEV_LOGIN=1
npm run dev
```

Na tela de entrar, use "Entrar como dev" (só existe em desenvolvimento) ou configure o
Google ([docs/login-google.md](docs/login-google.md)). Pra ter dados de exemplo, rode
`go run ./cmd/seed -dono dev:<seu nome>` no lugar do passo 4.

Com `KOVA_MOCK=1` no `web/.env.local`, o front usa dados falsos e não precisa de login,
banco nem API. O front só fala com a API pelo servidor do Next: o navegador nunca chama a
API direto.

## API

Quem chama a API é o servidor do Next, nunca o navegador. Cada chamada leva um token
curto (JWT HS256, assinado com `KOVA_API_SECRET`) que diz quem está logado; a API
confere a assinatura e só abre um espaço pra quem é membro dele. Sem token: 401.
A API só escuta em `localhost`. Valores sempre em centavos; datas em `AAAA-MM-DD`.

Cada pessoa tem um **espaço pessoal** (criado no primeiro login, só dela) e pode
participar de **Casas** (espaços compartilhados, por convite). As rotas
`/households/{id}/...` valem pros dois: o `{id}` é o espaço.

| Método | Rota | O que faz |
|---|---|---|
| `POST` | `/me` | Primeiro login (e os seguintes): cria a pessoa e o espaço pessoal; devolve os espaços |
| `GET` | `/me` | Quem está logado e os espaços dela (pessoal + Casas, com o papel) |
| `POST` | `/households` | Cria uma Casa (`name`, `pay_day`); quem cria é admin |
| `GET` | `/households/{id}` | Nome, tipo (`personal`/`shared`), dia do pagamento e seu papel |
| `PATCH` | `/households/{id}` | Muda o dia do pagamento (e o nome, só da Casa); só admin |
| `GET` | `/households/{id}/members` | Quem é da Casa (só o nome) |
| `POST` | `/households/{id}/invites` | Link de convite pra Casa (só admin; vale 7 dias, uma vez) |
| `POST` | `/invites/preview` | De quem é o convite (`token` no corpo, nunca na URL) |
| `POST` | `/invites/accept` | Entra na Casa como editor e gasta o convite |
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
