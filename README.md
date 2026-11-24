# financas (nome provisório)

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

# 4. API -> http://localhost:8080/health
go run ./cmd/api

# 5. Front -> http://localhost:3000
cd ../web
npm run dev
```

## Testes

As regras do ledger (todo lançamento fecha em zero, nada cruza de casa, importação sem
duplicata...) são garantidas pelo banco e testadas contra um Postgres de verdade:

```bash
cd api
DATABASE_URL="postgres://financas:financas_dev@localhost:5432/financas?sslmode=disable" go test ./...
```

Sem `DATABASE_URL`, os testes de banco são pulados.

## Documentação

- [Modelo de dados](docs/modelo-de-dados.md): o ledger, as tabelas e o porquê de cada decisão.
