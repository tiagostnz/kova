package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"financas/api/internal/ledger"
	"financas/api/internal/store"
)

const dateLayout = "2006-01-02"

// Ícone é uma chave ("food", "plane"), não emoji. Quais chaves existem é decisão
// do front (web/src/lib/icons.ts); a API só garante o formato, igual ao CHECK do banco.
var iconKey = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

// ---------------------------------------------------------------------------
// Casas
// ---------------------------------------------------------------------------

type householdJSON struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	PayDay *int16    `json:"pay_day"`
}

func (s *Server) createHousehold(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name   string `json:"name"`
		PayDay *int16 `json:"pay_day"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if msg := validateName(name); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", msg)
		return
	}
	if in.PayDay != nil && (*in.PayDay < 1 || *in.PayDay > 31) {
		writeError(w, http.StatusUnprocessableEntity, "validation", "o dia do pagamento vai de 1 a 31")
		return
	}

	h, err := store.New(s.pool).CreateHousehold(r.Context(), store.CreateHouseholdParams{Name: name, PayDay: in.PayDay})
	if err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, householdJSON{ID: h.ID, Name: h.Name, PayDay: h.PayDay})
}

func (s *Server) getHousehold(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("household"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "casa não encontrada")
		return
	}
	h, err := store.New(s.pool).GetHousehold(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "casa não encontrada")
		return
	}
	if err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, householdJSON{ID: h.ID, Name: h.Name, PayDay: h.PayDay})
}

// householdFromPath lê o id da casa na URL e confere que ela existe.
func (s *Server) householdFromPath(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("household"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "casa não encontrada")
		return uuid.Nil, false
	}
	exists, err := store.New(s.pool).HouseholdExists(r.Context(), id)
	if err != nil {
		writeDBError(w, err)
		return uuid.Nil, false
	}
	if !exists {
		writeError(w, http.StatusNotFound, "not_found", "casa não encontrada")
		return uuid.Nil, false
	}
	return id, true
}

// ---------------------------------------------------------------------------
// Contas
// ---------------------------------------------------------------------------

type accountJSON struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	IsSavings bool      `json:"is_savings"`
	Icon      *string   `json:"icon"` // chave do ícone (web/src/lib/icons.ts)
	GoalCents *int64    `json:"goal_cents"`
	// Conta criada pelo sistema ("unclassified_expense" = A classificar). Null nas da pessoa.
	SystemKey    *string `json:"system_key"`
	BalanceCents int64   `json:"balance_cents"`
}

// Pela API só se criam esses tipos; "equity" é uso interno (saldo inicial).
var creatableKinds = map[string]bool{"asset": true, "liability": true, "income": true, "expense": true}

func (s *Server) createAccount(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	var in struct {
		Name      string  `json:"name"`
		Kind      string  `json:"kind"`
		IsSavings bool    `json:"is_savings"`
		Icon      *string `json:"icon"`
		GoalCents *int64  `json:"goal_cents"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	switch {
	case validateName(name) != "":
		writeError(w, http.StatusUnprocessableEntity, "validation", validateName(name))
		return
	case !creatableKinds[in.Kind]:
		writeError(w, http.StatusUnprocessableEntity, "validation", "tipo de conta inválido")
		return
	case in.IsSavings && in.Kind != "asset":
		writeError(w, http.StatusUnprocessableEntity, "validation", "caixinha precisa ser uma conta de dinheiro (asset)")
		return
	case in.GoalCents != nil && (!in.IsSavings || *in.GoalCents <= 0):
		writeError(w, http.StatusUnprocessableEntity, "validation", "meta só vale pra caixinha e precisa ser maior que zero")
		return
	case in.Icon != nil && !iconKey.MatchString(*in.Icon):
		writeError(w, http.StatusUnprocessableEntity, "validation", "ícone inválido")
		return
	}

	a, err := store.New(s.pool).CreateAccount(r.Context(), store.CreateAccountParams{
		HouseholdID: householdID,
		Name:        name,
		Kind:        in.Kind,
		IsSavings:   in.IsSavings,
		Icon:        in.Icon,
		GoalCents:   in.GoalCents,
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, accountJSON{
		ID: a.ID, Name: a.Name, Kind: a.Kind, IsSavings: a.IsSavings, Icon: a.Icon, GoalCents: a.GoalCents,
	})
}

func (s *Server) listAccounts(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	rows, err := store.New(s.pool).ListAccountsWithBalance(r.Context(), store.ListAccountsWithBalanceParams{
		HouseholdID: householdID,
		AsOf:        s.today(),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	out := make([]accountJSON, 0, len(rows))
	for _, a := range rows {
		out = append(out, accountJSON{
			ID: a.ID, Name: a.Name, Kind: a.Kind, IsSavings: a.IsSavings,
			Icon: a.Icon, GoalCents: a.GoalCents, BalanceCents: a.BalanceCents, SystemKey: a.SystemKey,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// ---------------------------------------------------------------------------
// Lançamentos
// ---------------------------------------------------------------------------

type transactionJSON struct {
	ID            uuid.UUID `json:"id"`
	OccurredOn    string    `json:"occurred_on"`
	Description   string    `json:"description"`
	Type          string    `json:"type"`
	AmountCents   int64     `json:"amount_cents"`
	FromAccountID uuid.UUID `json:"from_account_id"`
	ToAccountID   uuid.UUID `json:"to_account_id"`
	ToSavings     bool      `json:"to_savings"` // true = "guardei"
	Source        string    `json:"source"`
	// Conta do extrato de onde o lançamento veio (só importados). O outro lado é a
	// categoria, e é ele que dá pra trocar (PATCH .../transactions/{id}).
	StatementAccountID *uuid.UUID `json:"statement_account_id"`
	// Outra conta sua cujo extrato mostrou o mesmo dinheiro (ex.: pagamento de fatura
	// visto na conta e no cartão). Os dois lados vêm de banco, então não tem categoria
	// pra trocar.
	MirrorAccountID *uuid.UUID `json:"mirror_account_id"`
	// Estorno: desfaz o lançamento com este id (POST .../transactions/{id}/reversal).
	// O tipo vem como "reversal".
	ReversesID *uuid.UUID `json:"reverses_id"`
	// Lançamento à mão que foi desfeito: continua no histórico, mas não conta mais.
	Reversed bool `json:"reversed"`
	// Parcela de compra parcelada: de qual compra, qual parcela e de quantas. Data
	// futura = prevista (ainda não caiu no cartão).
	InstallmentPlanID *uuid.UUID `json:"installment_plan_id"`
	InstallmentNumber *int16     `json:"installment_number"`
	InstallmentCount  *int16     `json:"installment_count"`
}

const maxDescriptionLen = 200

func (s *Server) createTransaction(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	var in struct {
		Type           string    `json:"type"`
		AmountCents    int64     `json:"amount_cents"`
		FromAccountID  uuid.UUID `json:"from_account_id"`
		ToAccountID    uuid.UUID `json:"to_account_id"`
		OccurredOn     string    `json:"occurred_on"` // opcional; padrão = hoje
		Description    string    `json:"description"`
		IdempotencyKey *string   `json:"idempotency_key"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	occurredOn := s.today()
	if in.OccurredOn != "" {
		d, err := time.Parse(dateLayout, in.OccurredOn)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "validation", "data no formato AAAA-MM-DD")
			return
		}
		occurredOn = d
	}
	description := strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(description) > maxDescriptionLen {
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

	// As contas precisam existir, estar ativas e ser DESTA casa.
	found, err := q.GetActiveAccounts(ctx, store.GetActiveAccountsParams{
		HouseholdID: householdID,
		Ids:         []uuid.UUID{in.FromAccountID, in.ToAccountID},
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	accounts := make(map[uuid.UUID]ledger.Account, len(found))
	for _, a := range found {
		accounts[a.ID] = ledger.Account{ID: a.ID, Kind: ledger.Kind(a.Kind), IsSavings: a.IsSavings}
	}
	from, okFrom := accounts[in.FromAccountID]
	to, okTo := accounts[in.ToAccountID]
	if !okFrom || !okTo {
		writeError(w, http.StatusUnprocessableEntity, "validation", "conta não encontrada nesta casa")
		return
	}

	postings, err := ledger.Build(ledger.Type(in.Type), in.AmountCents, from, to)
	if err != nil {
		writeLedgerError(w, err)
		return
	}

	t, err := q.CreateTransaction(ctx, store.CreateTransactionParams{
		HouseholdID:    householdID,
		OccurredOn:     occurredOn,
		Description:    description,
		Source:         "manual",
		IdempotencyKey: in.IdempotencyKey,
		MatchKey:       matchKeyOf(description),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	for _, p := range postings {
		err := q.CreatePosting(ctx, store.CreatePostingParams{
			TransactionID: t.ID,
			HouseholdID:   householdID,
			AccountID:     p.AccountID,
			AmountCents:   p.AmountCents,
		})
		if err != nil {
			writeDBError(w, err)
			return
		}
	}
	// É aqui que o trigger confere que o lançamento fecha em zero.
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, transactionJSON{
		ID:            t.ID,
		OccurredOn:    t.OccurredOn.Format(dateLayout),
		Description:   t.Description,
		Type:          in.Type,
		AmountCents:   in.AmountCents,
		FromAccountID: from.ID,
		ToAccountID:   to.ID,
		ToSavings:     to.IsSavings,
		Source:        t.Source,
	})
}

func writeLedgerError(w http.ResponseWriter, err error) {
	var kindErr *ledger.KindError
	switch {
	case errors.As(err, &kindErr),
		errors.Is(err, ledger.ErrInvalidType),
		errors.Is(err, ledger.ErrInvalidAmount),
		errors.Is(err, ledger.ErrSameAccount):
		writeError(w, http.StatusUnprocessableEntity, "validation", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal", "erro interno")
	}
}

// listTransactions devolve os lançamentos de um mês (?month=AAAA-MM; padrão =
// mês atual), traduzidos de volta pra "entrou / saiu / transferi".
func (s *Server) listTransactions(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	start := s.today().AddDate(0, 0, 1-s.today().Day()) // dia 1 do mês atual
	if m := r.URL.Query().Get("month"); m != "" {
		d, err := time.Parse("2006-01", m)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "validation", "mês no formato AAAA-MM")
			return
		}
		start = d
	}

	rows, err := store.New(s.pool).ListPostingsInPeriod(r.Context(), store.ListPostingsInPeriodParams{
		HouseholdID: householdID,
		FromDate:    start,
		ToDate:      start.AddDate(0, 1, 0),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	lines := make([]postingRow, len(rows))
	for i, r := range rows {
		lines[i] = postingRow(r)
	}
	writeJSON(w, http.StatusOK, groupTransactions(lines))
}

const (
	defaultRecentLimit = 10
	maxRecentLimit     = 50
)

// listRecentTransactions devolve os últimos lançamentos até hoje (?limit=N,
// padrão 10), sem olhar o mês: no dia 1 a tela inicial não fica vazia.
func (s *Server) listRecentTransactions(w http.ResponseWriter, r *http.Request) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	limit := defaultRecentLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxRecentLimit {
			writeError(w, http.StatusUnprocessableEntity, "validation", fmt.Sprintf("limit vai de 1 a %d", maxRecentLimit))
			return
		}
		limit = n
	}

	rows, err := store.New(s.pool).ListRecentPostings(r.Context(), store.ListRecentPostingsParams{
		HouseholdID: householdID,
		AsOf:        s.today(),
		Lim:         int32(limit),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	lines := make([]postingRow, len(rows))
	for i, r := range rows {
		lines[i] = postingRow(r)
	}
	writeJSON(w, http.StatusOK, groupTransactions(lines))
}

// postingRow é uma linha de lançamento com o tipo da conta. As duas consultas
// (por mês e recentes) devolvem exatamente essas colunas; o sqlc gera um tipo
// pra cada, e a conversão postingRow(r) só compila se elas continuarem iguais.
type postingRow struct {
	TransactionID    uuid.UUID `json:"transaction_id"`
	OccurredOn       time.Time `json:"occurred_on"`
	Description      string    `json:"description"`
	Source           string    `json:"source"`
	AccountID        uuid.UUID `json:"account_id"`
	AmountCents      int64     `json:"amount_cents"`
	AccountKind      string    `json:"account_kind"`
	AccountIsSavings bool      `json:"account_is_savings"`
	// Conta do extrato (se veio de importação).
	StatementAccountID *uuid.UUID `json:"statement_account_id"`
	// O outro extrato que mostrou o mesmo dinheiro (se foi casado).
	MirrorAccountID *uuid.UUID `json:"mirror_account_id"`
	// Este é o estorno de qual lançamento (se for um).
	ReversesID *uuid.UUID `json:"reverses_id"`
	// Já foi desfeito por um estorno.
	Reversed bool `json:"reversed"`
	// Parcela de compra parcelada (se for uma).
	InstallmentPlanID *uuid.UUID `json:"installment_plan_id"`
	InstallmentNumber *int16     `json:"installment_number"`
	InstallmentCount  *int16     `json:"installment_count"`
}

// groupTransactions junta as linhas de cada lançamento (vêm ordenadas por
// lançamento) e traduz de volta pra "entrou / saiu / transferi".
func groupTransactions(rows []postingRow) []transactionJSON {
	out := []transactionJSON{}
	for i := 0; i < len(rows); {
		j := i
		var lines []ledger.Line
		for ; j < len(rows) && rows[j].TransactionID == rows[i].TransactionID; j++ {
			lines = append(lines, ledger.Line{
				Account:     ledger.Account{ID: rows[j].AccountID, Kind: ledger.Kind(rows[j].AccountKind), IsSavings: rows[j].AccountIsSavings},
				AmountCents: rows[j].AmountCents,
			})
		}
		head := rows[i]
		item := transactionJSON{
			ID:          head.TransactionID,
			OccurredOn:  head.OccurredOn.Format(dateLayout),
			Description: head.Description,
			Source:      head.Source,
			Type:        "other", // lançamento com mais de 2 linhas (ex.: importação com taxa)

			StatementAccountID: head.StatementAccountID,
			MirrorAccountID:    head.MirrorAccountID,
			ReversesID:         head.ReversesID,
			Reversed:           head.Reversed,
			InstallmentPlanID:  head.InstallmentPlanID,
			InstallmentNumber:  head.InstallmentNumber,
			InstallmentCount:   head.InstallmentCount,
		}
		if head.ReversesID != nil {
			// Estorno: descreve o original que ele desfaz (as linhas com o sinal de volta),
			// então from/to/valor são os do original e o tipo é "reversal".
			for k := range lines {
				lines[k].AmountCents = -lines[k].AmountCents
			}
		}
		if sum, ok := ledger.Describe(lines); ok {
			item.Type = string(sum.Type)
			item.AmountCents = sum.AmountCents
			item.FromAccountID = sum.From
			item.ToAccountID = sum.To
			item.ToSavings = sum.ToSavings
		}
		if head.ReversesID != nil {
			item.Type = "reversal"
		}
		out = append(out, item)
		i = j
	}
	return out
}

// ---------------------------------------------------------------------------

func validateName(name string) string {
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return "o nome não pode ficar vazio"
	case n > 60:
		return "nome muito longo (máximo 60 caracteres)"
	}
	return ""
}
