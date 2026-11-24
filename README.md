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

Pré-requisitos: Node 20+, Go 1.22+ e (a partir do banco) Docker.

```bash
# API -> http://localhost:8080/health
cd api
go run ./cmd/api

# Front -> http://localhost:3000
cd web
npm run dev
```
