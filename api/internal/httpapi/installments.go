package httpapi

// Compra parcelada no cartão.
//
// Um plano (installment_plans) gera um lançamento por parcela, do cartão pra
// categoria de gasto. A 1ª parcela cai no dia da compra e as outras no mesmo dia dos
// meses seguintes. Parcela com data futura é "prevista": não entra no saldo de hoje
// (ver ListAccountsWithBalance), mas o herói desconta as que vencem antes do próximo
// pagamento (GET .../installments/upcoming).
//
// Desfazer é a compra toda: as parcelas que já caíram ganham estorno (igual a um
// lançamento à mão) e as previstas são apagadas, porque ainda não aconteceram.

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"financas/api/internal/installment"
	"financas/api/internal/ledger"
	"financas/api/internal/store"
)

// Teto do total de uma compra: R$ 10 milhões, igual ao que a tela aceita.
const maxInstallmentTotalCents = 1_000_000_000

func (s *Server) createInstallmentPlan(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	var in struct {
		Description      string    `json:"description"`
		TotalCents       int64     `json:"total_cents"`
		Installments     int       `json:"installments"`
		PurchasedOn      string    `json:"purchased_on"` // opcional; padrão = hoje
		CardAccountID    uuid.UUID `json:"card_account_id"`
		ExpenseAccountID uuid.UUID `json:"expense_account_id"`
		IdempotencyKey   *string   `json:"idempotency_key"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	purchasedOn := s.today()
	if in.PurchasedOn != "" {
		d, err := time.Parse(dateLayout, in.PurchasedOn)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "validation", "data no formato AAAA-MM-DD")
			return
		}
		purchasedOn = d
	}
	description := strings.TrimSpace(in.Description)
	switch {
	case in.Installments < installment.MinCount || in.Installments > installment.MaxCount:
		writeError(w, http.StatusUnprocessableEntity, "validation", "parcelado vai de 2x a 48x")
		return
	case in.TotalCents < int64(in.Installments) || in.TotalCents > maxInstallmentTotalCents:
		writeError(w, http.StatusUnprocessableEntity, "validation", "valor total inválido")
		return
	case purchasedOn.After(s.today()):
		// A compra já aconteceu; o que é futuro são as parcelas.
		writeError(w, http.StatusUnprocessableEntity, "validation", "a data da compra não pode ser depois de hoje")
		return
	case utf8.RuneCountInString(description) > maxDescriptionLen:
		writeError(w, http.StatusUnprocessableEntity, "validation", "descrição muito longa")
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

	found, err := q.GetActiveAccounts(ctx, store.GetActiveAccountsParams{
		HouseholdID: householdID, Ids: []uuid.UUID{in.CardAccountID, in.ExpenseAccountID},
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	accounts := make(map[uuid.UUID]ledger.Account, len(found))
	for _, a := range found {
		accounts[a.ID] = ledger.Account{ID: a.ID, Kind: ledger.Kind(a.Kind), IsSavings: a.IsSavings}
	}
	card, okCard := accounts[in.CardAccountID]
	expense, okExpense := accounts[in.ExpenseAccountID]
	switch {
	case !okCard || !okExpense:
		writeError(w, http.StatusUnprocessableEntity, "validation", "conta não encontrada nesta casa")
		return
	case card.Kind != ledger.Liability:
		writeError(w, http.StatusUnprocessableEntity, "validation", "compra parcelada é no cartão")
		return
	}

	planID, err := q.CreateInstallmentPlan(ctx, store.CreateInstallmentPlanParams{
		HouseholdID:      householdID,
		Description:      description,
		TotalCents:       in.TotalCents,
		Installments:     int16(in.Installments),
		FirstDueOn:       purchasedOn,
		ExpenseAccountID: expense.ID,
		CardAccountID:    card.ID,
		IdempotencyKey:   in.IdempotencyKey,
	})
	if err != nil {
		writeDBError(w, err) // chave repetida vira 409 "duplicate"
		return
	}

	amounts := installment.Split(in.TotalCents, in.Installments)
	for i, due := range installment.DueDates(purchasedOn, in.Installments) {
		// ledger.Build confere os tipos: do cartão (passivo) pra um gasto.
		postings, err := ledger.Build(ledger.Expense, amounts[i], card, expense)
		if err != nil {
			writeLedgerError(w, err)
			return
		}
		number := int16(i + 1)
		id, err := q.CreateInstallment(ctx, store.CreateInstallmentParams{
			HouseholdID:       householdID,
			OccurredOn:        due,
			Description:       description,
			InstallmentPlanID: &planID,
			InstallmentNumber: &number,
			MatchKey:          matchKeyOf(description),
		})
		if err != nil {
			writeDBError(w, err)
			return
		}
		for _, p := range postings {
			err := q.CreatePosting(ctx, store.CreatePostingParams{
				TransactionID: id, HouseholdID: householdID, AccountID: p.AccountID, AmountCents: p.AmountCents,
			})
			if err != nil {
				writeDBError(w, err)
				return
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": planID})
}

type cancelResultJSON struct {
	Reversed int `json:"reversed"` // parcelas que já tinham caído e ganharam estorno
	Deleted  int `json:"deleted"`  // parcelas previstas que foram apagadas
}

func (s *Server) cancelInstallmentPlan(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	planID, err := uuid.Parse(r.PathValue("plan"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "compra não encontrada")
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

	plan, err := q.LockInstallmentPlan(ctx, store.LockInstallmentPlanParams{ID: planID, HouseholdID: householdID})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "compra não encontrada")
		return
	}
	if err != nil {
		writeDBError(w, err)
		return
	}
	switch {
	case plan.CanceledAt != nil:
		writeError(w, http.StatusConflict, "already_reversed", "essa compra já foi desfeita")
		return
	case plan.Matched:
		// A fatura mostrou a parcela: a compra existe no banco. Desfazer aqui deixaria
		// o Kova diferente do cartão.
		writeError(w, http.StatusConflict, "matched",
			"essa compra já apareceu na fatura do cartão, então não dá pra desfazer pelo Kova")
		return
	}

	res := cancelResultJSON{}
	past, err := q.ListPastInstallments(ctx, store.ListPastInstallmentsParams{
		InstallmentPlanID: &planID, HouseholdID: householdID, AsOf: s.today(),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	for _, p := range past {
		if _, err := createReversal(ctx, q, householdID, p.ID, p.OccurredOn, p.Description); err != nil {
			writeDBError(w, err)
			return
		}
		res.Reversed++
	}
	deleted, err := q.DeletePlannedInstallments(ctx, store.DeletePlannedInstallmentsParams{
		InstallmentPlanID: &planID, HouseholdID: householdID, AsOf: s.today(),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	res.Deleted = int(deleted)
	if err := q.CancelInstallmentPlan(ctx, store.CancelInstallmentPlanParams{ID: planID, HouseholdID: householdID}); err != nil {
		writeDBError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

type upcomingInstallmentJSON struct {
	TransactionID     uuid.UUID `json:"transaction_id"`
	OccurredOn        string    `json:"occurred_on"`
	Description       string    `json:"description"`
	InstallmentNumber int32     `json:"installment_number"`
	InstallmentCount  int32     `json:"installment_count"`
	CardAccountID     uuid.UUID `json:"card_account_id"`
	AmountCents       int64     `json:"amount_cents"` // positivo: quanto a parcela vai pesar no cartão
}

// listUpcomingInstallments devolve as parcelas previstas (depois de hoje), em ordem
// de data. O front decide quais caem antes do próximo pagamento.
func (s *Server) listUpcomingInstallments(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	rows, err := store.New(s.pool).ListUpcomingInstallments(r.Context(), store.ListUpcomingInstallmentsParams{
		HouseholdID: householdID, AsOf: s.today(),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	out := make([]upcomingInstallmentJSON, len(rows))
	for i, row := range rows {
		out[i] = upcomingInstallmentJSON{
			TransactionID:     row.TransactionID,
			OccurredOn:        row.OccurredOn.Format(dateLayout),
			Description:       row.Description,
			InstallmentNumber: row.InstallmentNumber,
			InstallmentCount:  row.InstallmentCount,
			CardAccountID:     row.CardAccountID,
			AmountCents:       row.AmountCents,
		}
	}
	writeJSON(w, http.StatusOK, out)
}
