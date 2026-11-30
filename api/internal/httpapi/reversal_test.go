package httpapi

import (
	"os"
	"testing"
)

func TestDesfazerLancamentoManual(t *testing.T) {
	api := newTestAPI(t)
	casa := api.mustCreate("/households", map[string]any{"name": "Casa do desfazer"})
	base := "/households/" + casa
	t.Cleanup(func() { deleteHousehold(t, casa) })

	nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset"})
	comida := api.mustCreate(base+"/accounts", map[string]any{"name": "Comida", "kind": "expense"})
	salario := api.mustCreate(base+"/accounts", map[string]any{"name": "Salário", "kind": "income"})

	entrou := api.mustCreate(base+"/transactions", map[string]any{
		"type": "income", "amount_cents": 200000, "from_account_id": salario, "to_account_id": nubank,
		"occurred_on": "2026-11-05",
	})
	// Era R$ 50, não R$ 500: desfaz e lança de novo.
	errado := api.mustCreate(base+"/transactions", map[string]any{
		"type": "expense", "amount_cents": 50000, "from_account_id": nubank, "to_account_id": comida,
		"occurred_on": "2026-11-20", "description": "Compra no débito - Padaria Pão Quente",
	})

	var created struct {
		ID string `json:"id"`
	}
	if code := api.do("POST", base+"/transactions/"+errado+"/reversal", nil, &created); code != 201 || created.ID == "" {
		t.Fatalf("desfazer: status %d %+v", code, created)
	}

	balances := map[string]int64{}
	var accounts []accountJSON
	api.do("GET", base+"/accounts", nil, &accounts)
	for _, a := range accounts {
		balances[a.Name] = a.BalanceCents
	}
	if balances["Nubank"] != 200000 || balances["Comida"] != 0 {
		t.Fatalf("saldos depois de desfazer: %v", balances)
	}

	// No mês: o original marcado como desfeito e o estorno descrevendo o original,
	// na mesma data (o total do mês volta a bater).
	var month []transactionJSON
	api.do("GET", base+"/transactions?month=2026-11", nil, &month)
	var orig, estorno *transactionJSON
	for i, tx := range month {
		switch tx.ID.String() {
		case errado:
			orig = &month[i]
		case created.ID:
			estorno = &month[i]
		}
	}
	if orig == nil || !orig.Reversed || orig.Type != "expense" {
		t.Fatalf("original: %+v", orig)
	}
	if estorno == nil || estorno.Type != "reversal" || estorno.ReversesID == nil || estorno.ReversesID.String() != errado ||
		estorno.FromAccountID.String() != nubank || estorno.ToAccountID.String() != comida ||
		estorno.AmountCents != 50000 || estorno.OccurredOn != "2026-11-20" {
		t.Fatalf("estorno: %+v", estorno)
	}

	// Entrada também se desfaz (o estorno dela não é nenhum dos tipos normais).
	var estornoEntrada struct {
		ID string `json:"id"`
	}
	if code := api.do("POST", base+"/transactions/"+entrou+"/reversal", nil, &estornoEntrada); code != 201 {
		t.Fatalf("desfazer entrada: status %d", code)
	}
	api.do("GET", base+"/transactions?month=2026-11", nil, &month)
	for _, tx := range month {
		if tx.ID.String() == estornoEntrada.ID &&
			(tx.Type != "reversal" || tx.FromAccountID.String() != salario || tx.AmountCents != 200000) {
			t.Errorf("estorno da entrada: %+v", tx)
		}
	}

	// O que foi desfeito não ensina sugestão de categoria.
	file, err := os.ReadFile("../importer/testdata/nubank-conta.csv")
	if err != nil {
		t.Fatal(err)
	}
	var prev importPreviewJSON
	api.upload(base+"/imports/preview", nubank, file, nil, &prev)
	if s := prev.Rows[1].SuggestedAccountID; s != nil {
		t.Errorf("padaria desfeita não devia sugerir categoria, veio %v", s)
	}

	// Recusas.
	var res importResultJSON
	api.upload(base+"/imports", nubank, file, nil, &res)
	api.do("GET", base+"/transactions?month=2026-11", nil, &month)
	var importado string
	for _, tx := range month {
		if tx.Source == "import" {
			importado = tx.ID.String()
			break
		}
	}
	casos := []struct {
		nome, tx string
		status   int
		code     string
	}{
		{"desfazer de novo", errado, 409, "already_reversed"},
		{"desfazer o estorno", created.ID, 422, "is_reversal"},
		{"importado", importado, 422, "not_manual"},
		{"não existe", "00000000-0000-7000-8000-000000000000", 404, "not_found"},
	}
	for _, c := range casos {
		var out struct {
			Error apiError `json:"error"`
		}
		if code := api.do("POST", base+"/transactions/"+c.tx+"/reversal", nil, &out); code != c.status || out.Error.Code != c.code {
			t.Errorf("%s: esperava %d/%s, veio %d/%s", c.nome, c.status, c.code, code, out.Error.Code)
		}
	}
}
