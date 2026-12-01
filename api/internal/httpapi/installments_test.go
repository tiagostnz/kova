package httpapi

import (
	"os"
	"strings"
	"testing"
)

func TestCompraParcelada(t *testing.T) {
	api := newTestAPI(t) // hoje = 24/11/2026
	casa := api.mustCreate("/households", map[string]any{"name": "Casa do parcelado", "pay_day": 5})
	base := "/households/" + casa
	t.Cleanup(func() { deleteHousehold(t, casa) })

	nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset"})
	cartao := api.mustCreate(base+"/accounts", map[string]any{"name": "Cartão", "kind": "liability"})
	eletronicos := api.mustCreate(base+"/accounts", map[string]any{"name": "Eletrônicos", "kind": "expense"})

	balances := func() map[string]int64 {
		var accounts []accountJSON
		api.do("GET", base+"/accounts", nil, &accounts)
		out := map[string]int64{}
		for _, a := range accounts {
			out[a.Name] = a.BalanceCents
		}
		return out
	}
	type erro struct {
		Error apiError `json:"error"`
	}

	// Fone em 3x de R$ 150, comprado em 03/10: parcelas em 03/10, 03/11 e 03/12.
	fone := map[string]any{
		"description": "Fone", "total_cents": 45000, "installments": 3, "purchased_on": "2026-10-03",
		"card_account_id": cartao, "expense_account_id": eletronicos, "idempotency_key": "manual:fone",
	}
	plano := api.mustCreate(base+"/installment-plans", fone)

	// Clique duplo: a mesma chave não cria outra compra.
	var dup erro
	if code := api.do("POST", base+"/installment-plans", fone, &dup); code != 409 || dup.Error.Code != "duplicate" {
		t.Fatalf("compra repetida: %d %+v", code, dup)
	}

	// Hoje só contam as duas parcelas que já caíram; a terceira é prevista.
	if b := balances(); b["Cartão"] != -30000 || b["Eletrônicos"] != 30000 {
		t.Fatalf("saldos com 2 de 3 parcelas: %v", b)
	}
	var upcoming []upcomingInstallmentJSON
	api.do("GET", base+"/installments/upcoming", nil, &upcoming)
	if len(upcoming) != 1 || upcoming[0].OccurredOn != "2026-12-03" || upcoming[0].AmountCents != 15000 ||
		upcoming[0].InstallmentNumber != 3 || upcoming[0].InstallmentCount != 3 || upcoming[0].CardAccountID.String() != cartao {
		t.Fatalf("previstas: %+v", upcoming)
	}

	// No mês, a parcela vem como gasto do cartão, dizendo qual é.
	var month []transactionJSON
	api.do("GET", base+"/transactions?month=2026-11", nil, &month)
	if len(month) != 1 || month[0].Type != "expense" || month[0].InstallmentNumber == nil || *month[0].InstallmentNumber != 2 ||
		month[0].InstallmentCount == nil || *month[0].InstallmentCount != 3 || month[0].InstallmentPlanID == nil ||
		month[0].InstallmentPlanID.String() != plano || month[0].FromAccountID.String() != cartao {
		t.Fatalf("parcela no mês: %+v", month)
	}
	parcela2 := month[0].ID.String()

	// Parcela não se desfaz sozinha.
	var e erro
	if code := api.do("POST", base+"/transactions/"+parcela2+"/reversal", nil, &e); code != 422 || e.Error.Code != "installment" {
		t.Errorf("desfazer parcela solta: %d %+v", code, e)
	}

	// A fatura traz "Loja Fone - Parcela 2/3": casa com a parcela, não duplica.
	file, err := os.ReadFile("../importer/testdata/nubank-cartao.csv")
	if err != nil {
		t.Fatal(err)
	}
	var prev importPreviewJSON
	api.upload(base+"/imports/preview", cartao, file, nil, &prev)
	var key string
	for _, row := range prev.Rows {
		if strings.Contains(row.Description, "Parcela 2/3") {
			key = row.Key
			if row.Installment == nil || row.Installment.TransactionID.String() != parcela2 ||
				row.Installment.Description != "Fone" || row.Installment.InstallmentNumber != 2 {
				t.Fatalf("prévia da parcela: %+v", row.Installment)
			}
		} else if row.Installment != nil {
			t.Errorf("%q não é parcela do Fone", row.Description)
		}
	}
	if prev.Installments != 1 {
		t.Fatalf("prévia: %d parcelas", prev.Installments)
	}
	var res importResultJSON
	if code := api.upload(base+"/imports", cartao, file, map[string]string{key: choiceSame}, &res); code != 201 || res.Linked != 1 {
		t.Fatalf("importar: %d %+v", code, res)
	}
	if b := balances(); b["Eletrônicos"] != 30000 {
		t.Errorf("a parcela casada não pode duplicar o gasto: %v", b)
	}
	api.do("GET", base+"/transactions?month=2026-11", nil, &month)
	for _, tx := range month {
		if tx.ID.String() == parcela2 && (tx.MirrorAccountID == nil || tx.MirrorAccountID.String() != cartao) {
			t.Errorf("parcela casada sem a fatura: %+v", tx)
		}
	}
	api.upload(base+"/imports/preview", cartao, file, nil, &prev)
	for _, row := range prev.Rows {
		if row.Key == key && !row.Duplicate {
			t.Errorf("reimportar: a parcela casada devia vir como já importada")
		}
	}

	// A fatura mostrou a compra: não dá mais pra desfazer pelo Kova.
	if code := api.do("POST", base+"/installment-plans/"+plano+"/cancel", nil, &e); code != 409 || e.Error.Code != "matched" {
		t.Errorf("desfazer compra vista na fatura: %d %+v", code, e)
	}

	// Tênis de R$ 100 em 3x, comprado hoje, lançado errado: desfaz a compra toda.
	antes := balances()
	tenis := api.mustCreate(base+"/installment-plans", map[string]any{
		"description": "Tênis", "total_cents": 10000, "installments": 3,
		"card_account_id": cartao, "expense_account_id": eletronicos,
	})
	api.do("GET", base+"/installments/upcoming", nil, &upcoming)
	if len(upcoming) != 3 || upcoming[1].OccurredOn != "2026-12-24" || upcoming[2].AmountCents != 3334 {
		t.Fatalf("previstas com o tênis: %+v", upcoming)
	}
	var cancel cancelResultJSON
	if code := api.do("POST", base+"/installment-plans/"+tenis+"/cancel", nil, &cancel); code != 200 ||
		cancel.Reversed != 1 || cancel.Deleted != 2 {
		t.Fatalf("desfazer tênis: %d %+v", code, cancel)
	}
	if b := balances(); b["Cartão"] != antes["Cartão"] || b["Eletrônicos"] != antes["Eletrônicos"] {
		t.Errorf("depois de desfazer o tênis: %v, antes %v", b, antes)
	}
	api.do("GET", base+"/installments/upcoming", nil, &upcoming)
	if len(upcoming) != 1 {
		t.Errorf("previstas depois de desfazer: %+v", upcoming)
	}
	if code := api.do("POST", base+"/installment-plans/"+tenis+"/cancel", nil, &e); code != 409 || e.Error.Code != "already_reversed" {
		t.Errorf("desfazer de novo: %d %+v", code, e)
	}

	// Recusas na criação.
	casos := []struct {
		nome string
		body map[string]any
	}{
		{"à vista", map[string]any{"total_cents": 1000, "installments": 1, "card_account_id": cartao, "expense_account_id": eletronicos}},
		{"49x", map[string]any{"total_cents": 100000, "installments": 49, "card_account_id": cartao, "expense_account_id": eletronicos}},
		{"centavo por parcela", map[string]any{"total_cents": 2, "installments": 3, "card_account_id": cartao, "expense_account_id": eletronicos}},
		{"compra no futuro", map[string]any{"total_cents": 1000, "installments": 2, "purchased_on": "2026-11-25", "card_account_id": cartao, "expense_account_id": eletronicos}},
		{"no débito", map[string]any{"total_cents": 1000, "installments": 2, "card_account_id": nubank, "expense_account_id": eletronicos}},
		{"pra conta", map[string]any{"total_cents": 1000, "installments": 2, "card_account_id": cartao, "expense_account_id": nubank}},
	}
	for _, c := range casos {
		if code := api.do("POST", base+"/installment-plans", c.body, &e); code != 422 {
			t.Errorf("%s: esperava 422, veio %d %+v", c.nome, code, e)
		}
	}
}
