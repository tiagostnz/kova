package httpapi

// Importação de extrato em dois passos, sem guardar nada entre eles:
//
//  1. POST .../imports/preview: lê o arquivo e devolve as linhas, marcando o que
//     já foi importado e sugerindo a categoria de cada uma. Não grava nada.
//  2. POST .../imports: o front manda O MESMO arquivo de novo, junto com as
//     escolhas da pessoa (categoria de cada linha ou "pular"). A API lê de novo
//     e grava tudo numa transação só.
//
// Por que mandar o arquivo duas vezes em vez de guardar a prévia no servidor:
// a leitura é determinística (mesmo arquivo = mesmas linhas e mesmas chaves),
// então não precisa de tabela temporária, nem de faxina de prévia abandonada,
// e o extrato não fica guardado em lugar nenhum além dos lançamentos (LGPD).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"financas/api/internal/importer"
	"financas/api/internal/ledger"
	"financas/api/internal/store"
)

const (
	maxImportFileBytes = 2 << 20 // 2 MB: um ano de extrato tem bem menos
	maxImportBodyBytes = 6 << 20 // arquivo + escolhas (uma por linha)

	choiceSkip = "skip"
)

type importRowJSON struct {
	Key                string     `json:"key"`
	OccurredOn         string     `json:"occurred_on"`
	Description        string     `json:"description"`
	AmountCents        int64      `json:"amount_cents"` // do ponto de vista da conta importada
	Duplicate          bool       `json:"duplicate"`    // já importado antes: vai ser pulado
	SuggestedAccountID *uuid.UUID `json:"suggested_account_id"`
}

type importPreviewJSON struct {
	Layout     string          `json:"layout"`
	AccountID  uuid.UUID       `json:"account_id"`
	Rows       []importRowJSON `json:"rows"`
	New        int             `json:"new"`
	Duplicates int             `json:"duplicates"`
}

type importResultJSON struct {
	BatchID         *uuid.UUID `json:"batch_id"` // null quando nada novo entrou
	Imported        int        `json:"imported"`
	SkippedExisting int        `json:"skipped_existing"` // já estavam no Kova
	SkippedByYou    int        `json:"skipped_by_you"`
}

// O arquivo diz se é conta ou cartão; a conta escolhida tem que bater.
var layoutKinds = map[importer.Layout]ledger.Kind{
	importer.NubankConta:  ledger.Asset,
	importer.NubankCartao: ledger.Liability,
}

var layoutMismatch = map[importer.Layout]string{
	importer.NubankConta:  "esse arquivo é o extrato da conta; escolha uma conta de dinheiro (não o cartão)",
	importer.NubankCartao: "esse arquivo é a fatura do cartão; escolha a conta do cartão",
}

type parsedImport struct {
	householdID uuid.UUID
	account     ledger.Account
	layout      importer.Layout
	rows        []importer.Row
	keys        []string // chave completa de cada linha (mesma ordem de rows)
}

// readImport valida a casa, a conta e o arquivo. Usado pelos dois passos.
func (s *Server) readImport(w http.ResponseWriter, r *http.Request) (*parsedImport, bool) {
	householdID, ok := s.householdFromPath(w, r)
	if !ok {
		return nil, false
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxImportBodyBytes)
	if err := r.ParseMultipartForm(maxImportBodyBytes); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_form", "envie o extrato como multipart/form-data (até 2 MB)")
		return nil, false
	}

	accountID, err := uuid.Parse(r.FormValue("account_id"))
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation", "escolha a conta do extrato")
		return nil, false
	}
	found, err := store.New(s.pool).GetActiveAccounts(r.Context(), store.GetActiveAccountsParams{
		HouseholdID: householdID, Ids: []uuid.UUID{accountID},
	})
	if err != nil {
		writeDBError(w, err)
		return nil, false
	}
	if len(found) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "conta não encontrada nesta casa")
		return nil, false
	}
	account := ledger.Account{ID: found[0].ID, Kind: ledger.Kind(found[0].Kind), IsSavings: found[0].IsSavings}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation", "envie o arquivo do extrato")
		return nil, false
	}
	defer file.Close()
	if header.Size > maxImportFileBytes {
		writeError(w, http.StatusUnprocessableEntity, "validation", "arquivo grande demais (máximo 2 MB)")
		return nil, false
	}

	layout, rows, err := importer.Parse(file)
	if err != nil {
		// Mensagem do leitor vai pra pessoa (diz a linha); nunca o conteúdo do arquivo pro log.
		writeError(w, http.StatusUnprocessableEntity, "invalid_file", err.Error())
		return nil, false
	}
	if account.Kind != layoutKinds[layout] || account.IsSavings {
		writeError(w, http.StatusUnprocessableEntity, "wrong_account", layoutMismatch[layout])
		return nil, false
	}

	keys := make([]string, len(rows))
	for i, row := range rows {
		// A conta entra na chave: o mesmo arquivo importado em outra conta não colide.
		keys[i] = fmt.Sprintf("imp:%s:%s", account.ID, row.Key)
	}
	return &parsedImport{householdID: householdID, account: account, layout: layout, rows: rows, keys: keys}, true
}

func (s *Server) previewImport(w http.ResponseWriter, r *http.Request) {
	in, ok := s.readImport(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	q := store.New(s.pool)

	existing, err := q.ExistingIdempotencyKeys(ctx, store.ExistingIdempotencyKeysParams{
		HouseholdID: in.householdID, Keys: in.keys,
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	isExisting := make(map[string]bool, len(existing))
	for _, k := range existing {
		isExisting[k] = true
	}

	suggestions, err := s.suggestions(r, in)
	if err != nil {
		writeDBError(w, err)
		return
	}

	out := importPreviewJSON{Layout: string(in.layout), AccountID: in.account.ID, Rows: make([]importRowJSON, len(in.rows))}
	for i, row := range in.rows {
		item := importRowJSON{
			Key:         in.keys[i],
			OccurredOn:  row.OccurredOn.Format(dateLayout),
			Description: row.Description,
			AmountCents: row.AmountCents,
			Duplicate:   isExisting[in.keys[i]],
		}
		if id, ok := suggestions[row.MatchKey]; ok {
			item.SuggestedAccountID = &id
		}
		if item.Duplicate {
			out.Duplicates++
		} else {
			out.New++
		}
		out.Rows[i] = item
	}
	writeJSON(w, http.StatusOK, out)
}

// suggestions devolve, por descrição achatada, a conta que a pessoa usou da última vez.
func (s *Server) suggestions(r *http.Request, in *parsedImport) (map[string]uuid.UUID, error) {
	seen := map[string]bool{}
	var matchKeys []string
	for _, row := range in.rows {
		if row.MatchKey != "" && !seen[row.MatchKey] {
			seen[row.MatchKey] = true
			matchKeys = append(matchKeys, row.MatchKey)
		}
	}
	rows, err := store.New(s.pool).SuggestCounterparts(r.Context(), store.SuggestCounterpartsParams{
		HouseholdID: in.householdID, MatchKeys: matchKeys, ImportedAccountID: in.account.ID,
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]uuid.UUID, len(rows))
	for _, sug := range rows {
		out[sug.MatchKey] = sug.AccountID
	}
	return out, nil
}

func (s *Server) confirmImport(w http.ResponseWriter, r *http.Request) {
	in, ok := s.readImport(w, r)
	if !ok {
		return
	}

	// Escolhas: {"<chave da linha>": "<id da conta>" | "skip"}. Linha sem escolha
	// vai pra "A classificar" (de saída ou de entrada, conforme o sinal).
	choices := map[string]string{}
	if raw := r.FormValue("choices"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &choices); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_json", "escolhas em formato inválido")
			return
		}
	}

	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(ctx) // sem efeito depois do Commit
	q := store.New(tx)

	// Confere de uma vez todas as contas escolhidas: desta casa, ativas, e não
	// "patrimônio" nem a própria conta importada.
	chosen := map[uuid.UUID]bool{}
	for _, c := range choices {
		if c == choiceSkip {
			continue
		}
		id, err := uuid.Parse(c)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "validation", "categoria inválida em uma das linhas")
			return
		}
		chosen[id] = true
	}
	if len(chosen) > 0 {
		ids := make([]uuid.UUID, 0, len(chosen))
		for id := range chosen {
			ids = append(ids, id)
		}
		found, err := q.GetActiveAccounts(ctx, store.GetActiveAccountsParams{HouseholdID: in.householdID, Ids: ids})
		if err != nil {
			writeDBError(w, err)
			return
		}
		valid := map[uuid.UUID]bool{}
		for _, a := range found {
			valid[a.ID] = a.Kind != string(ledger.Equity) && a.ID != in.account.ID
		}
		for _, id := range ids {
			if !valid[id] {
				writeError(w, http.StatusUnprocessableEntity, "validation", "uma das categorias escolhidas não pode ser usada")
				return
			}
		}
	}

	batchID, err := q.CreateImportBatch(ctx, store.CreateImportBatchParams{
		HouseholdID: in.householdID, AccountID: in.account.ID, Layout: string(in.layout),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}

	unclassified := map[bool]uuid.UUID{} // true = saída, false = entrada; criadas só se precisar
	res := importResultJSON{}
	for i, row := range in.rows {
		key := in.keys[i]
		var counterpart uuid.UUID
		switch c := choices[key]; c {
		case choiceSkip:
			res.SkippedByYou++
			continue
		case "":
			out := row.AmountCents < 0
			if _, ok := unclassified[out]; !ok {
				id, err := ensureUnclassified(ctx, q, in.householdID, out)
				if err != nil {
					writeDBError(w, err)
					return
				}
				unclassified[out] = id
			}
			counterpart = unclassified[out]
		default:
			counterpart = uuid.MustParse(c) // já validado acima
		}

		desc, mk := row.Description, row.MatchKey
		t, err := q.CreateImportedTransaction(ctx, store.CreateImportedTransactionParams{
			HouseholdID:    in.householdID,
			OccurredOn:     row.OccurredOn,
			Description:    desc,
			IdempotencyKey: &key,
			ImportBatchID:  &batchID,
			MatchKey:       nonEmptyPtr(mk),
		})
		if errors.Is(err, pgx.ErrNoRows) { // mesma chave já existe: importado antes
			res.SkippedExisting++
			continue
		}
		if err != nil {
			writeDBError(w, err)
			return
		}

		// Conta importada recebe o valor do extrato; o outro lado, o inverso.
		for _, p := range []ledger.Posting{
			{AccountID: in.account.ID, AmountCents: row.AmountCents},
			{AccountID: counterpart, AmountCents: -row.AmountCents},
		} {
			err := q.CreatePosting(ctx, store.CreatePostingParams{
				TransactionID: t, HouseholdID: in.householdID, AccountID: p.AccountID, AmountCents: p.AmountCents,
			})
			if err != nil {
				writeDBError(w, err)
				return
			}
		}
		res.Imported++
	}

	if res.Imported == 0 {
		// Nada novo: não deixa lote vazio pra trás.
		writeJSON(w, http.StatusOK, res)
		return
	}
	if err := q.SetImportBatchRowCount(ctx, store.SetImportBatchRowCountParams{RowCount: int32(res.Imported), ID: batchID}); err != nil {
		writeDBError(w, err)
		return
	}
	// O trigger confere aqui que cada lançamento fecha em zero.
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}
	res.BatchID = &batchID
	writeJSON(w, http.StatusCreated, res)
}

func ensureUnclassified(ctx context.Context, q *store.Queries, householdID uuid.UUID, out bool) (uuid.UUID, error) {
	name, kind, key := "Entradas a classificar", "income", "unclassified_income"
	if out {
		name, kind, key = "A classificar", "expense", "unclassified_expense"
	}
	return q.EnsureSystemAccount(ctx, store.EnsureSystemAccountParams{
		HouseholdID: householdID, Name: name, Kind: kind, SystemKey: &key,
	})
}

func nonEmptyPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func matchKeyOf(description string) *string {
	return nonEmptyPtr(importer.MatchKey(description))
}
