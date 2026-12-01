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
	"maps"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"financas/api/internal/importer"
	"financas/api/internal/installment"
	"financas/api/internal/ledger"
	"financas/api/internal/mirror"
	"financas/api/internal/store"
)

const (
	maxImportFileBytes = 2 << 20 // 2 MB: um ano de extrato tem bem menos
	maxImportBodyBytes = 6 << 20 // arquivo + escolhas (uma por linha)

	choiceSkip = "skip"
	// A linha é o mesmo dinheiro de um lançamento que já está no Kova: de outro
	// extrato (ver internal/mirror) ou uma parcela lançada à mão (ver
	// internal/installment). Casa com ele em vez de criar outro. Só vale pra linha
	// que veio com "mirror" ou "installment" na prévia, e só se a pessoa escolher:
	// sem escolha, a linha vai pra "A classificar" como qualquer outra.
	choiceSame = "same"
)

type importRowJSON struct {
	Key                string     `json:"key"`
	OccurredOn         string     `json:"occurred_on"`
	Description        string     `json:"description"`
	AmountCents        int64      `json:"amount_cents"` // do ponto de vista da conta importada
	Duplicate          bool       `json:"duplicate"`    // já importado antes: vai ser pulado
	SuggestedAccountID *uuid.UUID `json:"suggested_account_id"`
	// Lançamento de outro extrato que parece ser o mesmo dinheiro (null = nenhum).
	Mirror *mirrorJSON `json:"mirror"`
	// Parcela lançada à mão que é esta linha "Parcela n/N" da fatura (null = nenhuma).
	Installment *installmentMatchJSON `json:"installment"`
}

type installmentMatchJSON struct {
	TransactionID     uuid.UUID `json:"transaction_id"`
	Description       string    `json:"description"` // da compra, como foi lançada
	PurchasedOn       string    `json:"purchased_on"`
	InstallmentNumber int32     `json:"installment_number"`
	InstallmentCount  int32     `json:"installment_count"`
}

type mirrorJSON struct {
	TransactionID      uuid.UUID `json:"transaction_id"`
	OccurredOn         string    `json:"occurred_on"`
	Description        string    `json:"description"`
	StatementAccountID uuid.UUID `json:"statement_account_id"` // de qual extrato ele veio
	// true: lá já está como transferência pra esta conta. false: lá está "A
	// classificar", e casar transforma em transferência.
	AlreadyTransfer bool `json:"already_transfer"`
}

type importPreviewJSON struct {
	Layout     string          `json:"layout"`
	AccountID  uuid.UUID       `json:"account_id"`
	Rows       []importRowJSON `json:"rows"`
	New        int             `json:"new"`
	Duplicates int             `json:"duplicates"`
	Mirrors    int             `json:"mirrors"` // das novas, quantas parecem estar em outro extrato
	// Das novas, quantas são parcela de compra lançada à mão.
	Installments int `json:"installments"`
}

type importResultJSON struct {
	BatchID         *uuid.UUID `json:"batch_id"` // null quando nada entrou nem casou
	Imported        int        `json:"imported"`
	Linked          int        `json:"linked"`           // casadas com lançamento que já estava no Kova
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

	isExisting, err := existingKeys(ctx, q, in)
	if err != nil {
		writeDBError(w, err)
		return
	}
	installments, mirrors, err := findLinks(ctx, q, in, isExisting)
	if err != nil {
		writeDBError(w, err)
		return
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
		if m, ok := mirrors[i]; ok {
			item.Mirror = &mirrorJSON{
				TransactionID:      m.TransactionID,
				OccurredOn:         m.OccurredOn.Format(dateLayout),
				Description:        m.Description,
				StatementAccountID: m.StatementAccountID,
				AlreadyTransfer:    m.AlreadyTransfer,
			}
			out.Mirrors++
		}
		if c, ok := installments[i]; ok {
			item.Installment = &installmentMatchJSON{
				TransactionID:     c.TransactionID,
				Description:       c.Description,
				PurchasedOn:       c.FirstDueOn.Format(dateLayout),
				InstallmentNumber: c.InstallmentNumber,
				InstallmentCount:  c.InstallmentCount,
			}
			out.Installments++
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

// existingKeys diz quais linhas já estão no Kova (importadas ou casadas antes).
func existingKeys(ctx context.Context, q *store.Queries, in *parsedImport) (map[string]bool, error) {
	keys, err := q.ExistingIdempotencyKeys(ctx, store.ExistingIdempotencyKeysParams{
		HouseholdID: in.householdID, Keys: in.keys,
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(keys))
	for _, k := range keys {
		out[k] = true
	}
	return out, nil
}

// findLinks acha as linhas que são o mesmo dinheiro de algo que já está no Kova:
// primeiro as parcelas lançadas à mão, depois (nas que sobraram) o outro extrato.
func findLinks(ctx context.Context, q *store.Queries, in *parsedImport, existing map[string]bool) (
	map[int]store.InstallmentCandidatesRow, map[int]store.MirrorCandidatesRow, error) {
	installments, err := findInstallments(ctx, q, in, existing)
	if err != nil {
		return nil, nil, err
	}
	skip := maps.Clone(existing)
	for i := range installments {
		skip[in.keys[i]] = true
	}
	mirrors, err := findMirrors(ctx, q, in, skip)
	if err != nil {
		return nil, nil, err
	}
	return installments, mirrors, nil
}

// findInstallments acha, por índice da linha, a parcela lançada à mão que é esta
// linha "Parcela n/N" da fatura (regra em internal/installment). Só na fatura.
func findInstallments(ctx context.Context, q *store.Queries, in *parsedImport, existing map[string]bool) (
	map[int]store.InstallmentCandidatesRow, error) {
	out := map[int]store.InstallmentCandidatesRow{}
	if in.account.Kind != ledger.Liability {
		return out, nil
	}
	var index []int
	var rows []installment.Row
	for i, row := range in.rows {
		// Compra no cartão vem negativa (dívida); estorno e pagamento ficam de fora.
		if existing[in.keys[i]] || row.InstallmentNumber == 0 || row.AmountCents >= 0 {
			continue
		}
		index = append(index, i)
		rows = append(rows, installment.Row{
			OccurredOn: row.OccurredOn, AmountCents: -row.AmountCents,
			Number: row.InstallmentNumber, Count: row.InstallmentCount,
		})
	}
	if len(rows) == 0 {
		return out, nil
	}
	found, err := q.InstallmentCandidates(ctx, store.InstallmentCandidatesParams{
		HouseholdID: in.householdID, CardAccountID: in.account.ID,
	})
	if err != nil {
		return nil, err
	}
	candidates := make([]installment.Candidate, len(found))
	byID := make(map[uuid.UUID]store.InstallmentCandidatesRow, len(found))
	for j, c := range found {
		candidates[j] = installment.Candidate{
			TransactionID: c.TransactionID, OccurredOn: c.OccurredOn, PurchasedOn: c.FirstDueOn,
			AmountCents: c.AmountCents, Number: int(c.InstallmentNumber), Count: int(c.InstallmentCount),
		}
		byID[c.TransactionID] = c
	}
	for k, c := range installment.Match(rows, candidates) {
		out[index[k]] = byID[c.TransactionID]
	}
	return out, nil
}

// findMirrors acha, por índice da linha, o lançamento de outro extrato que é o
// mesmo dinheiro (regra em internal/mirror). Linhas que já estão no Kova ficam de
// fora. Prévia e confirmação chamam com o mesmo arquivo e chegam no mesmo resultado.
func findMirrors(ctx context.Context, q *store.Queries, in *parsedImport, existing map[string]bool) (map[int]store.MirrorCandidatesRow, error) {
	var index []int
	var rows []mirror.Row
	var first, last time.Time
	for i, row := range in.rows {
		if existing[in.keys[i]] {
			continue
		}
		if len(rows) == 0 || row.OccurredOn.Before(first) {
			first = row.OccurredOn
		}
		if len(rows) == 0 || row.OccurredOn.After(last) {
			last = row.OccurredOn
		}
		index = append(index, i)
		rows = append(rows, mirror.Row{OccurredOn: row.OccurredOn, AmountCents: row.AmountCents})
	}
	out := map[int]store.MirrorCandidatesRow{}
	if len(rows) == 0 {
		return out, nil
	}

	window := mirror.WindowDays * 24 * time.Hour
	found, err := q.MirrorCandidates(ctx, store.MirrorCandidatesParams{
		AccountID: in.account.ID, HouseholdID: in.householdID,
		FromDate: first.Add(-window), ToDate: last.Add(window),
	})
	if err != nil {
		return nil, err
	}
	candidates := make([]mirror.Candidate, len(found))
	byID := make(map[uuid.UUID]store.MirrorCandidatesRow, len(found))
	for j, c := range found {
		candidates[j] = mirror.Candidate{
			TransactionID:   c.TransactionID,
			OccurredOn:      c.OccurredOn,
			AmountCents:     c.AmountCents,
			AlreadyTransfer: c.AlreadyTransfer,
			StatementKind:   ledger.Kind(c.StatementAccountKind),
		}
		byID[c.TransactionID] = c
	}
	for k, c := range mirror.Match(in.account.Kind, rows, candidates) {
		out[index[k]] = byID[c.TransactionID]
	}
	return out, nil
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

	// Escolhas: {"<chave da linha>": "<id da conta>" | "skip" | "same"}. Linha sem
	// escolha vai pra "A classificar" (de saída ou de entrada, conforme o sinal).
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
		if c == choiceSkip || c == choiceSame {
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

	// Mesma conta que a prévia fez, agora dentro da transação.
	existing, err := existingKeys(ctx, q, in)
	if err != nil {
		writeDBError(w, err)
		return
	}
	installments, mirrors, err := findLinks(ctx, q, in, existing)
	if err != nil {
		writeDBError(w, err)
		return
	}
	for i, key := range in.keys {
		_, isMirror := mirrors[i]
		_, isInstallment := installments[i]
		if choices[key] == choiceSame && !isMirror && !isInstallment && !existing[key] {
			// Entre a prévia e a confirmação o outro lado sumiu ou já foi casado.
			writeError(w, http.StatusConflict, "mirror_changed",
				"o lançamento do outro extrato mudou desde a prévia; veja a prévia de novo")
			return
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
		if existing[key] {
			res.SkippedExisting++
			continue
		}
		var counterpart uuid.UUID
		switch c := choices[key]; c {
		case choiceSkip:
			res.SkippedByYou++
			continue
		case choiceSame:
			var linked bool
			if c, ok := installments[i]; ok {
				linked = linkInstallment(ctx, w, q, in, c, -row.AmountCents, key, batchID)
			} else {
				linked = linkMirror(ctx, w, q, in, mirrors[i], key, batchID)
			}
			if !linked {
				return
			}
			res.Linked++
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

	if res.Imported+res.Linked == 0 {
		// Nada novo: não deixa lote vazio pra trás.
		writeJSON(w, http.StatusOK, res)
		return
	}
	rowCount := int32(res.Imported + res.Linked)
	if err := q.SetImportBatchRowCount(ctx, store.SetImportBatchRowCountParams{RowCount: rowCount, ID: batchID}); err != nil {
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

// linkMirror casa a linha com o lançamento do outro extrato, sem criar nada:
//   - se lá estava "A classificar", o outro lado passa a ser esta conta (vira a
//     transferência que é de verdade);
//   - a chave desta linha fica guardada no lançamento (mirror_key), pra importar
//     de novo continuar pulando.
//
// Escreve o erro e devolve false se não deu.
func linkMirror(ctx context.Context, w http.ResponseWriter, q *store.Queries, in *parsedImport,
	m store.MirrorCandidatesRow, key string, batchID uuid.UUID) bool {
	n, err := q.SetMirror(ctx, store.SetMirrorParams{
		MirrorKey: &key, MirrorBatchID: &batchID, ID: m.TransactionID, HouseholdID: in.householdID,
	})
	if err != nil {
		writeDBError(w, err)
		return false
	}
	if n != 1 { // outra importação casou primeiro
		writeError(w, http.StatusConflict, "mirror_changed",
			"o lançamento do outro extrato mudou desde a prévia; veja a prévia de novo")
		return false
	}
	if m.AlreadyTransfer {
		return true
	}
	n, err = q.SetCounterpartAccount(ctx, store.SetCounterpartAccountParams{
		NewAccountID: in.account.ID, TransactionID: m.TransactionID, HouseholdID: in.householdID,
		StatementAccountID: m.StatementAccountID,
	})
	if err != nil {
		writeDBError(w, err)
		return false
	}
	if n != 1 {
		writeError(w, http.StatusConflict, "mirror_changed",
			"o lançamento do outro extrato mudou desde a prévia; veja a prévia de novo")
		return false
	}
	return true
}

// linkInstallment casa a linha "Parcela n/N" da fatura com a parcela lançada à mão,
// sem criar nada: a chave da linha fica na parcela (mirror_key, pra importar de novo
// continuar pulando) e, se o valor difere por arredondamento, vale o da fatura.
//
// Escreve o erro e devolve false se não deu.
func linkInstallment(ctx context.Context, w http.ResponseWriter, q *store.Queries, in *parsedImport,
	c store.InstallmentCandidatesRow, amountCents int64, key string, batchID uuid.UUID) bool {
	n, err := q.SetMirror(ctx, store.SetMirrorParams{
		MirrorKey: &key, MirrorBatchID: &batchID, ID: c.TransactionID, HouseholdID: in.householdID,
	})
	if err != nil {
		writeDBError(w, err)
		return false
	}
	if n != 1 { // outra importação casou primeiro
		writeError(w, http.StatusConflict, "mirror_changed", "a parcela mudou desde a prévia; veja a prévia de novo")
		return false
	}
	if amountCents == c.AmountCents {
		return true
	}
	if _, err := q.SetInstallmentAmount(ctx, store.SetInstallmentAmountParams{
		AmountCents: amountCents, TransactionID: c.TransactionID, HouseholdID: in.householdID,
	}); err != nil {
		writeDBError(w, err)
		return false
	}
	return true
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
