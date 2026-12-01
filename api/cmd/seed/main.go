// Cria uma Casa de exemplo com contas, caixinhas e lançamentos, pra ter o que
// mostrar sem precisar lançar tudo à mão.
//
//	go run ./cmd/seed -dono dev:tiago
//
// -dono é quem vai ver a Casa: o "subject" do login ("dev:<nome>" no "Entrar como
// dev", "google:<id>" no Google). Ela vira admin. Sem -dono, a Casa nasce sem
// ninguém e não aparece pra ninguém. Cada execução cria uma Casa NOVA. Tudo roda numa
// transação só: ou a Casa nasce inteira, ou nada.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"
	_ "time/tzdata"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"financas/api/internal/db"
	"financas/api/internal/ledger"
	"financas/api/internal/store"
)

const payDay = 5

type account struct {
	name      string
	kind      string
	isSavings bool
	icon      string
	goalCents int64
	opening   int64 // saldo inicial; dívida de cartão é negativa
}

// Mesmas contas dos dados falsos do front (web/src/lib/data/mock.ts).
var accounts = []account{
	{name: "Nubank", kind: "asset", icon: "bank", opening: 82000},
	{name: "Inter", kind: "asset", icon: "bank", opening: 32000},
	{name: "Carteira", kind: "asset", icon: "wallet", opening: 4500},
	{name: "Cartão Nubank", kind: "liability", icon: "card", opening: -40000},
	{name: "Viagem", kind: "asset", isSavings: true, icon: "plane", goalCents: 300000, opening: 110000},
	{name: "Reserva", kind: "asset", isSavings: true, icon: "shield", goalCents: 500000, opening: 80000},
	{name: "Show", kind: "asset", isSavings: true, icon: "ticket", goalCents: 40000, opening: 31000},
	{name: "Salário", kind: "income", icon: "briefcase"},
	{name: "Freela", kind: "income", icon: "laptop"},
	{name: "Comida", kind: "expense", icon: "food"},
	{name: "Transporte", kind: "expense", icon: "bus"},
	{name: "Assinaturas", kind: "expense", icon: "tv"},
	{name: "Lazer", kind: "expense", icon: "game"},
}

type entry struct {
	daysAgo     int // relativo a hoje; -1 = no dia do último pagamento
	typ         ledger.Type
	cents       int64
	from, to    string
	description string
}

const onPayday = -1

var entries = []entry{
	{onPayday, ledger.Income, 250000, "Salário", "Nubank", "Salário"},
	{15, ledger.Expense, 41250, "Nubank", "Comida", "Mercado do mês"},
	{12, ledger.Expense, 21250, "Cartão Nubank", "Transporte", "Recarga do bilhete"},
	{10, ledger.Transfer, 30000, "Nubank", "Reserva", ""},
	{8, ledger.Expense, 3990, "Cartão Nubank", "Assinaturas", "Netflix"},
	{6, ledger.Expense, 9800, "Cartão Nubank", "Lazer", "Stand-up"},
	{4, ledger.Expense, 12750, "Nubank", "Comida", "Mercado"},
	{3, ledger.Expense, 5490, "Cartão Nubank", "Lazer", "Cinema"},
	{2, ledger.Income, 40000, "Freela", "Nubank", "Site da padaria"},
	{1, ledger.Expense, 2190, "Cartão Nubank", "Assinaturas", "Spotify"},
	{1, ledger.Transfer, 10000, "Nubank", "Viagem", ""},
	{0, ledger.Expense, 880, "Cartão Nubank", "Transporte", "Uber"},
	{0, ledger.Expense, 3290, "Nubank", "Comida", "Almoço"},
}

func main() {
	owner := flag.String("dono", "", `quem administra a Casa, ex.: "dev:tiago"`)
	ownerName := flag.String("nome", "Tiago", "nome da pessoa, se ela ainda não entrou nenhuma vez")
	flag.Parse()

	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		log.Fatal(err)
	}
	y, m, d := time.Now().In(loc).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

	// Último dia de pagamento até hoje (hoje mesmo, se for dia 5).
	payday := time.Date(y, m, payDay, 0, 0, 0, 0, time.UTC)
	if payday.After(today) {
		payday = payday.AddDate(0, -1, 0)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, db.URL())
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	id, err := seed(ctx, pool, today, payday, *owner, *ownerName)
	if err != nil {
		log.Fatalf("seed: %v", err)
	}
	fmt.Printf("Casa de exemplo criada: %s\n", id)
	if *owner == "" {
		fmt.Println("Ninguém é membro dela: rode de novo com -dono dev:<seu nome> pra ver no app.")
	}
}

func seed(ctx context.Context, pool *pgxpool.Pool, today, payday time.Time, owner, ownerName string) (uuid.UUID, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx) // sem efeito depois do Commit
	q := store.New(tx)

	pd := int16(payDay)
	h, err := q.CreateHousehold(ctx, store.CreateHouseholdParams{Name: "Casa de exemplo", PayDay: &pd})
	if err != nil {
		return uuid.Nil, fmt.Errorf("casa: %w", err)
	}
	if owner != "" {
		// Se a pessoa ainda não entrou, ela nasce aqui; o espaço pessoal vem no primeiro login.
		user, err := q.UpsertUser(ctx, store.UpsertUserParams{AuthSubject: &owner, Name: ownerName})
		if err != nil {
			return uuid.Nil, fmt.Errorf("dono: %w", err)
		}
		if _, err := q.AddMember(ctx, store.AddMemberParams{HouseholdID: h.ID, UserID: user.ID, Role: "admin"}); err != nil {
			return uuid.Nil, fmt.Errorf("dono: %w", err)
		}
	}

	// Saldo inicial sai de uma conta de patrimônio ("equity"): é o dinheiro que a
	// pessoa já tinha antes de começar a usar o app. A API não cria esse tipo;
	// aqui é o próprio back montando a casa.
	equity, err := q.CreateAccount(ctx, store.CreateAccountParams{HouseholdID: h.ID, Name: "Saldo inicial", Kind: "equity"})
	if err != nil {
		return uuid.Nil, fmt.Errorf("saldo inicial: %w", err)
	}

	byName := map[string]ledger.Account{}
	openedOn := payday.AddDate(0, 0, -3)
	for _, a := range accounts {
		params := store.CreateAccountParams{
			HouseholdID: h.ID, Name: a.name, Kind: a.kind, IsSavings: a.isSavings, Icon: &a.icon,
		}
		if a.goalCents > 0 {
			params.GoalCents = &a.goalCents
		}
		row, err := q.CreateAccount(ctx, params)
		if err != nil {
			return uuid.Nil, fmt.Errorf("conta %s: %w", a.name, err)
		}
		byName[a.name] = ledger.Account{ID: row.ID, Kind: ledger.Kind(row.Kind), IsSavings: row.IsSavings}

		if a.opening != 0 {
			// Conta +saldo, patrimônio −saldo: fecha em zero, como todo lançamento.
			lines := []ledger.Posting{
				{AccountID: row.ID, AmountCents: a.opening},
				{AccountID: equity.ID, AmountCents: -a.opening},
			}
			if err := insert(ctx, q, h.ID, openedOn, "Saldo inicial", lines); err != nil {
				return uuid.Nil, fmt.Errorf("saldo inicial de %s: %w", a.name, err)
			}
		}
	}

	for _, e := range entries {
		on := today.AddDate(0, 0, -e.daysAgo)
		if e.daysAgo == onPayday {
			on = payday
		}
		lines, err := ledger.Build(e.typ, e.cents, byName[e.from], byName[e.to])
		if err != nil {
			return uuid.Nil, fmt.Errorf("%s → %s: %w", e.from, e.to, err)
		}
		if err := insert(ctx, q, h.ID, on, e.description, lines); err != nil {
			return uuid.Nil, fmt.Errorf("%q: %w", e.description, err)
		}
	}

	// É no Commit que o banco confere que cada lançamento fecha em zero.
	return h.ID, tx.Commit(ctx)
}

func insert(ctx context.Context, q *store.Queries, household uuid.UUID, on time.Time, description string, lines []ledger.Posting) error {
	t, err := q.CreateTransaction(ctx, store.CreateTransactionParams{
		HouseholdID: household, OccurredOn: on, Description: description, Source: "demo", // dado inventado, não da pessoa
	})
	if err != nil {
		return err
	}
	for _, p := range lines {
		err := q.CreatePosting(ctx, store.CreatePostingParams{
			TransactionID: t.ID, HouseholdID: household, AccountID: p.AccountID, AmountCents: p.AmountCents,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
