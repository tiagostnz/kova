package httpapi

// Trocar a categoria de um lançamento importado.
//
// Regra (docs/pluggy.md, "importado é espelho do banco"):
//   - o que veio de extrato pode trocar de categoria: o valor e a data são do banco,
//     mas pra onde o dinheiro foi é decisão da pessoa;
//   - o que foi lançado à mão não muda: se errou, corrige com estorno (ledger
//     imutável). Por isso a rota recusa lançamento manual.
//
// Só o "outro lado" muda (a linha que não é da conta do extrato), e o valor fica
// igual: o lançamento continua fechando em zero e o trigger confere de novo.

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"financas/api/internal/ledger"
	"financas/api/internal/store"
)

func (s *Server) recategorizeTransaction(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	txID, err := uuid.Parse(r.PathValue("transaction"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "lançamento não encontrado")
		return
	}
	var in struct {
		// A nova categoria, ou outra conta sua (transferência, pagamento de fatura).
		CounterpartAccountID uuid.UUID `json:"counterpart_account_id"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(ctx) // sem efeito depois do Commit
	q := store.New(tx)

	locked, err := q.LockTransactionForRecategorize(ctx, store.LockTransactionForRecategorizeParams{ID: txID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "lançamento não encontrado")
		return
	}
	if err != nil {
		writeDBError(w, err)
		return
	}
	if locked.StatementAccountID == nil {
		writeError(w, http.StatusUnprocessableEntity, "not_imported",
			"só lançamento importado troca de categoria; o lançado à mão se corrige com um estorno")
		return
	}
	if locked.Mirrored {
		// Os dois lados vieram de extrato (ex.: pagamento de fatura visto na conta e no
		// cartão): é uma transferência entre contas suas, não tem categoria pra trocar.
		writeError(w, http.StatusUnprocessableEntity, "mirrored",
			"esse lançamento aparece nos extratos das duas contas; é uma transferência entre elas")
		return
	}
	statement := *locked.StatementAccountID

	found, err := q.GetActiveAccounts(ctx, store.GetActiveAccountsParams{HouseholdID: householdID, Ids: []uuid.UUID{in.CounterpartAccountID}})
	if err != nil {
		writeDBError(w, err)
		return
	}
	if len(found) == 0 || found[0].Kind == string(ledger.Equity) || found[0].ID == statement {
		writeError(w, http.StatusUnprocessableEntity, "validation", "essa categoria não pode ser usada aqui")
		return
	}

	n, err := q.SetCounterpartAccount(ctx, store.SetCounterpartAccountParams{
		NewAccountID: in.CounterpartAccountID, TransactionID: txID, HouseholdID: householdID, StatementAccountID: statement,
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	if n != 1 {
		// Importação sempre grava duas linhas; mais que isso não sabemos qual trocar.
		writeError(w, http.StatusUnprocessableEntity, "validation", "esse lançamento não dá pra reclassificar")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
