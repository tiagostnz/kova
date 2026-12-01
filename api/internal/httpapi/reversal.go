package httpapi

// Desfazer um lançamento feito à mão.
//
// Ledger não se edita nem se apaga: o Kova grava o lançamento INVERSO (estorno),
// com as mesmas contas e os valores com o sinal trocado. Os dois ficam no histórico
// e se anulam no saldo. O estorno guarda reverses_id = original.
//
// Só vale pra manual: importado tem valor e data do banco (se a categoria está
// errada, reclassifica; ver recategorize.go).

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"financas/api/internal/store"
)

func (s *Server) reverseTransaction(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	txID, err := uuid.Parse(r.PathValue("transaction"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "lançamento não encontrado")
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

	// Trava o original: dois cliques em "Desfazer" ao mesmo tempo não criam dois estornos
	// (e, se criassem, o UNIQUE de reverses_id barrava).
	orig, err := q.LockTransactionForReversal(ctx, store.LockTransactionForReversalParams{ID: txID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "lançamento não encontrado")
		return
	}
	if err != nil {
		writeDBError(w, err)
		return
	}
	switch {
	case orig.Source != "manual":
		writeError(w, http.StatusUnprocessableEntity, "not_manual",
			"só lançamento feito à mão se desfaz; o importado veio do banco (troque a categoria, se for o caso)")
		return
	case orig.ReversesID != nil:
		writeError(w, http.StatusUnprocessableEntity, "is_reversal", "isso já é um estorno; lance de novo do jeito certo")
		return
	case orig.Reversed:
		writeError(w, http.StatusConflict, "already_reversed", "esse lançamento já foi desfeito")
		return
	case orig.InstallmentPlanID != nil:
		writeError(w, http.StatusUnprocessableEntity, "installment",
			"isso é parcela de uma compra parcelada; desfaça a compra toda")
		return
	}

	id, err := createReversal(ctx, q, householdID, txID, orig.OccurredOn, orig.Description)
	if err != nil {
		writeDBError(w, err)
		return
	}
	// O trigger confere aqui que o estorno fecha em zero (fecha: é o original com o sinal trocado).
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

// createReversal grava o estorno de um lançamento: mesma data e descrição, as mesmas
// contas com o sinal trocado. Quem chama já conferiu que pode desfazer.
func createReversal(ctx context.Context, q *store.Queries, householdID, txID uuid.UUID,
	occurredOn time.Time, description string) (uuid.UUID, error) {
	lines, err := q.ListPostingsOfTransaction(ctx, store.ListPostingsOfTransactionParams{TransactionID: txID, HouseholdID: householdID})
	if err != nil {
		return uuid.Nil, err
	}
	id, err := q.CreateReversal(ctx, store.CreateReversalParams{
		HouseholdID: householdID, OccurredOn: occurredOn, Description: description, ReversesID: &txID,
	})
	if err != nil {
		return uuid.Nil, err
	}
	for _, l := range lines {
		err := q.CreatePosting(ctx, store.CreatePostingParams{
			TransactionID: id, HouseholdID: householdID, AccountID: l.AccountID, AmountCents: -l.AmountCents,
		})
		if err != nil {
			return uuid.Nil, err
		}
	}
	return id, nil
}
