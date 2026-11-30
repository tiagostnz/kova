package db

// Testes de integração: provam que as regras do ledger estão no BANCO,
// não só no código. Rodam contra um Postgres de verdade.
//
//	docker compose up -d
//	$env:DATABASE_URL = "postgres://financas:financas_dev@localhost:5432/financas?sslmode=disable"
//	go test ./...
//
// Sem DATABASE_URL os testes são pulados. Cada teste cria a própria casa
// e apaga no fim, então dá pra rodar no banco de dev sem sujar nada.

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL não definida; pulando testes de banco")
	}
	ctx := context.Background()
	conn, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := Migrate(ctx, conn, "up"); err != nil {
		t.Fatal(err)
	}
	return conn
}

// newHousehold cria uma casa de teste e agenda a exclusão dela (que, pelo
// ON DELETE CASCADE, leva junto contas e lançamentos).
func newHousehold(t *testing.T, conn *sql.DB) string {
	t.Helper()
	var id string
	err := conn.QueryRow(`INSERT INTO households (name) VALUES ('Casa de teste') RETURNING id`).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Exec(`DELETE FROM households WHERE id = $1`, id) })
	return id
}

func newAccount(t *testing.T, conn *sql.DB, household, name, kind string) string {
	t.Helper()
	var id string
	err := conn.QueryRow(
		`INSERT INTO accounts (household_id, name, kind) VALUES ($1, $2, $3) RETURNING id`,
		household, name, kind,
	).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

type line struct {
	account string
	cents   int64
}

// postTransaction grava um lançamento com as linhas dadas numa única
// transação SQL e devolve o erro do COMMIT, que é onde o trigger confere a soma.
func postTransaction(conn *sql.DB, household, key string, lines ...line) error {
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var keyArg any
	if key != "" {
		keyArg = key
	}
	var txID string
	err = tx.QueryRow(
		`INSERT INTO transactions (household_id, occurred_on, source, idempotency_key)
		 VALUES ($1, CURRENT_DATE, 'manual', $2) RETURNING id`,
		household, keyArg,
	).Scan(&txID)
	if err != nil {
		return err
	}
	for _, l := range lines {
		_, err := tx.Exec(
			`INSERT INTO postings (transaction_id, household_id, account_id, amount_cents)
			 VALUES ($1, $2, $3, $4)`,
			txID, household, l.account, l.cents,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func balance(t *testing.T, conn *sql.DB, account string) int64 {
	t.Helper()
	var cents int64
	err := conn.QueryRow(
		`SELECT coalesce(sum(amount_cents), 0) FROM postings WHERE account_id = $1`, account,
	).Scan(&cents)
	if err != nil {
		t.Fatal(err)
	}
	return cents
}

func expectError(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil {
		t.Fatalf("esperava erro contendo %q, mas gravou", contains)
	}
	if !strings.Contains(err.Error(), contains) {
		t.Fatalf("esperava erro contendo %q, veio: %v", contains, err)
	}
}

func TestLancamentoQueFechaEGravado(t *testing.T) {
	conn := testDB(t)
	casa := newHousehold(t, conn)
	nubank := newAccount(t, conn, casa, "Nubank", "asset")
	comida := newAccount(t, conn, casa, "Comida", "expense")

	// Almoço de R$ 30: entra em Comida, sai do Nubank.
	if err := postTransaction(conn, casa, "", line{comida, 3000}, line{nubank, -3000}); err != nil {
		t.Fatal(err)
	}
	if got := balance(t, conn, nubank); got != -3000 {
		t.Fatalf("saldo Nubank = %d, esperava -3000", got)
	}
}

func TestLancamentoQueNaoFechaERecusado(t *testing.T) {
	conn := testDB(t)
	casa := newHousehold(t, conn)
	nubank := newAccount(t, conn, casa, "Nubank", "asset")
	comida := newAccount(t, conn, casa, "Comida", "expense")

	err := postTransaction(conn, casa, "", line{comida, 3000}, line{nubank, -2999})
	expectError(t, err, "não fecha")

	if got := balance(t, conn, comida); got != 0 {
		t.Fatalf("nada deveria ter sido gravado, saldo Comida = %d", got)
	}
}

func TestLancamentoComUmaLinhaERecusado(t *testing.T) {
	conn := testDB(t)
	casa := newHousehold(t, conn)
	nubank := newAccount(t, conn, casa, "Nubank", "asset")

	expectError(t, postTransaction(conn, casa, "", line{nubank, 1000}), "pelo menos 2 linhas")
}

func TestLancamentoSemLinhasERecusado(t *testing.T) {
	conn := testDB(t)
	casa := newHousehold(t, conn)

	expectError(t, postTransaction(conn, casa, ""), "pelo menos 2 linhas")
}

func TestLancamentoNaoMexeEmContaDeOutraCasa(t *testing.T) {
	conn := testDB(t)
	casaA := newHousehold(t, conn)
	casaB := newHousehold(t, conn)
	nubankA := newAccount(t, conn, casaA, "Nubank", "asset")
	comidaB := newAccount(t, conn, casaB, "Comida", "expense")

	err := postTransaction(conn, casaA, "", line{comidaB, 3000}, line{nubankA, -3000})
	expectError(t, err, "foreign key")
}

func TestImportarDuasVezesNaoDuplica(t *testing.T) {
	conn := testDB(t)
	casa := newHousehold(t, conn)
	nubank := newAccount(t, conn, casa, "Nubank", "asset")
	comida := newAccount(t, conn, casa, "Comida", "expense")

	if err := postTransaction(conn, casa, "ofx:123", line{comida, 3000}, line{nubank, -3000}); err != nil {
		t.Fatal(err)
	}
	err := postTransaction(conn, casa, "ofx:123", line{comida, 3000}, line{nubank, -3000})
	expectError(t, err, "transactions_idempotency")
}

func TestContaComHistoricoNaoPodeSerApagada(t *testing.T) {
	conn := testDB(t)
	casa := newHousehold(t, conn)
	nubank := newAccount(t, conn, casa, "Nubank", "asset")
	comida := newAccount(t, conn, casa, "Comida", "expense")
	if err := postTransaction(conn, casa, "", line{comida, 3000}, line{nubank, -3000}); err != nil {
		t.Fatal(err)
	}

	// Conta com lançamentos se arquiva (archived_at), nunca se apaga.
	_, err := conn.Exec(`DELETE FROM accounts WHERE id = $1`, comida)
	expectError(t, err, "foreign key")
}

func TestApagarCasaApagaTudo(t *testing.T) {
	conn := testDB(t)
	casa := newHousehold(t, conn)
	nubank := newAccount(t, conn, casa, "Nubank", "asset")
	comida := newAccount(t, conn, casa, "Comida", "expense")
	cartao := newAccount(t, conn, casa, "Cartão", "liability")
	if err := postTransaction(conn, casa, "", line{comida, 3000}, line{nubank, -3000}); err != nil {
		t.Fatal(err)
	}
	// Também um plano de parcelas e um lote de importação apontando pras contas.
	_, err := conn.Exec(
		`INSERT INTO installment_plans
		   (household_id, description, total_cents, installments, first_due_on, expense_account_id, card_account_id)
		 VALUES ($1, 'Tênis', 30000, 3, CURRENT_DATE, $2, $3)`,
		casa, comida, cartao,
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(`INSERT INTO import_batches (household_id, account_id, format, layout) VALUES ($1, $2, 'csv', 'nubank_conta')`, casa, nubank)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := conn.Exec(`DELETE FROM households WHERE id = $1`, casa); err != nil {
		t.Fatal(err)
	}

	var restantes int
	err = conn.QueryRow(`SELECT count(*) FROM postings WHERE household_id = $1`, casa).Scan(&restantes)
	if err != nil {
		t.Fatal(err)
	}
	if restantes != 0 {
		t.Fatalf("sobraram %d linhas de lançamento depois de apagar a casa", restantes)
	}
}
