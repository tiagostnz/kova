package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"os"
	"testing"
)

// upload manda o extrato como o front manda: multipart com conta, arquivo e escolhas.
func (a *testAPI) upload(path, accountID string, file []byte, choices map[string]string, out any) int {
	a.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("account_id", accountID)
	if choices != nil {
		raw, _ := json.Marshal(choices)
		_ = mw.WriteField("choices", string(raw))
	}
	fw, _ := mw.CreateFormFile("file", "extrato.csv")
	_, _ = fw.Write(file)
	_ = mw.Close()

	req, _ := http.NewRequest("POST", a.srv.URL+path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+a.token())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			a.t.Fatalf("POST %s: resposta não é JSON: %v", path, err)
		}
	}
	return res.StatusCode
}

func TestImportacaoNubankConta(t *testing.T) {
	api := newTestAPI(t)
	casa := api.mustCreate("/households", map[string]any{"name": "Casa da importação", "pay_day": 5})
	base := "/households/" + casa
	t.Cleanup(func() { deleteHousehold(t, casa) })

	nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset"})
	cartao := api.mustCreate(base+"/accounts", map[string]any{"name": "Cartão", "kind": "liability"})
	comida := api.mustCreate(base+"/accounts", map[string]any{"name": "Comida", "kind": "expense"})

	file, err := os.ReadFile("../importer/testdata/nubank-conta.csv")
	if err != nil {
		t.Fatal(err)
	}

	// Extrato da conta no cartão: recusado com mensagem que explica.
	var bad struct {
		Error apiError `json:"error"`
	}
	if code := api.upload(base+"/imports/preview", cartao, file, nil, &bad); code != 422 || bad.Error.Code != "wrong_account" {
		t.Fatalf("conta errada: %d %+v", code, bad.Error)
	}

	// Prévia: 4 linhas novas, nada gravado.
	var prev importPreviewJSON
	if code := api.upload(base+"/imports/preview", nubank, file, nil, &prev); code != 200 {
		t.Fatalf("prévia: status %d", code)
	}
	if prev.New != 4 || prev.Duplicates != 0 || prev.Layout != "nubank_conta" {
		t.Fatalf("prévia: %+v", prev)
	}
	padaria, fatura := prev.Rows[1].Key, prev.Rows[3].Key

	// Confirma: padaria em Comida, fatura pulada, o resto "A classificar".
	var res importResultJSON
	choices := map[string]string{padaria: comida, fatura: "skip"}
	if code := api.upload(base+"/imports", nubank, file, choices, &res); code != 201 {
		t.Fatalf("confirmar: status %d", code)
	}
	if res.Imported != 3 || res.SkippedByYou != 1 || res.SkippedExisting != 0 || res.BatchID == nil {
		t.Fatalf("resultado: %+v", res)
	}

	balances := map[string]int64{}
	var accounts []accountJSON
	api.do("GET", base+"/accounts", nil, &accounts)
	for _, a := range accounts {
		balances[a.Name] = a.BalanceCents
		if a.Name == "A classificar" && (a.SystemKey == nil || *a.SystemKey != "unclassified_expense") {
			t.Errorf("A classificar sem system_key: %+v", a)
		}
	}
	// 2.500 entrou, 32,90 padaria, 150 Pix. A fatura (1.014,10) ficou de fora.
	want := map[string]int64{"Nubank": 231710, "Comida": 3290, "A classificar": 15000, "Entradas a classificar": -250000}
	for name, cents := range want {
		if balances[name] != cents {
			t.Errorf("saldo %s = %d, esperava %d", name, balances[name], cents)
		}
	}

	// Importar o mesmo arquivo de novo não duplica: só a linha pulada entra agora.
	if code := api.upload(base+"/imports", nubank, file, nil, &res); code != 201 {
		t.Fatalf("reimportar: status %d", code)
	}
	if res.Imported != 1 || res.SkippedExisting != 3 {
		t.Fatalf("reimportar: %+v", res)
	}
	// E uma terceira vez: nada novo, nenhum lote vazio criado.
	if code := api.upload(base+"/imports", nubank, file, nil, &res); code != 200 || res.Imported != 0 || res.BatchID != nil {
		t.Fatalf("terceira vez: status %d, %+v", code, res)
	}
	if api.upload(base+"/imports/preview", nubank, file, nil, &prev); prev.Duplicates != 4 || prev.New != 0 {
		t.Fatalf("prévia depois de importar: %+v", prev)
	}

	// Mês seguinte: a mesma padaria aparece e já vem sugerida em Comida.
	next := []byte("Data,Valor,Identificador,Descrição\n" +
		"03/12/2026,-12.00,6721a1b0-0000-4000-8000-000000000099,Compra no débito - Padaria Pão Quente\n")
	if code := api.upload(base+"/imports/preview", nubank, next, nil, &prev); code != 200 {
		t.Fatalf("prévia de dezembro: status %d", code)
	}
	if s := prev.Rows[0].SuggestedAccountID; s == nil || s.String() != comida {
		t.Fatalf("sugestão = %v, esperava Comida (%s)", s, comida)
	}

	// Escolha inválida (conta de outra casa / a própria conta) é recusada.
	if code := api.upload(base+"/imports", nubank, next, map[string]string{prev.Rows[0].Key: nubank}, &bad); code != 422 {
		t.Fatalf("escolher a própria conta: esperava 422, veio %d", code)
	}

	// Arquivo que não é extrato: mensagem clara.
	if code := api.upload(base+"/imports/preview", nubank, []byte("a,b\n1,2\n"), nil, &bad); code != 422 || bad.Error.Code != "invalid_file" {
		t.Fatalf("arquivo inválido: %d %+v", code, bad.Error)
	}
}

func TestImportacaoNubankCartaoComEstorno(t *testing.T) {
	api := newTestAPI(t)
	casa := api.mustCreate("/households", map[string]any{"name": "Casa do cartão"})
	base := "/households/" + casa
	t.Cleanup(func() { deleteHousehold(t, casa) })

	cartao := api.mustCreate(base+"/accounts", map[string]any{"name": "Cartão", "kind": "liability"})
	transporte := api.mustCreate(base+"/accounts", map[string]any{"name": "Transporte", "kind": "expense"})
	file, err := os.ReadFile("../importer/testdata/nubank-cartao.csv")
	if err != nil {
		t.Fatal(err)
	}

	var prev importPreviewJSON
	api.upload(base+"/imports/preview", cartao, file, nil, &prev)
	uber, estorno := prev.Rows[1].Key, prev.Rows[5].Key

	var res importResultJSON
	if code := api.upload(base+"/imports", cartao, file, map[string]string{uber: transporte, estorno: transporte}, &res); code != 201 || res.Imported != 7 {
		t.Fatalf("importar fatura: status %d, %+v", code, res)
	}

	// O estorno volta como "refund" (estorno), não como "outro".
	var recent []transactionJSON
	api.do("GET", base+"/transactions/recent?limit=50", nil, &recent)
	types := map[string]string{}
	for _, tx := range recent {
		types[tx.Description] = tx.Type
	}
	if types[`Estorno de "Uber *Trip"`] != "refund" || types["Uber *Trip"] != "expense" {
		t.Errorf("tipos: %v", types)
	}

	var accounts []accountJSON
	api.do("GET", base+"/accounts", nil, &accounts)
	for _, a := range accounts {
		if a.Name == "Transporte" && a.BalanceCents != 0 {
			t.Errorf("Uber estornado: Transporte deveria zerar, ficou %d", a.BalanceCents)
		}
	}
}

func TestReclassificarImportado(t *testing.T) {
	api := newTestAPI(t)
	casa := api.mustCreate("/households", map[string]any{"name": "Casa da reclassificação"})
	base := "/households/" + casa
	t.Cleanup(func() { deleteHousehold(t, casa) })

	nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset"})
	cartao := api.mustCreate(base+"/accounts", map[string]any{"name": "Cartão", "kind": "liability"})
	comida := api.mustCreate(base+"/accounts", map[string]any{"name": "Comida", "kind": "expense"})
	salario := api.mustCreate(base+"/accounts", map[string]any{"name": "Salário", "kind": "income"})

	file, err := os.ReadFile("../importer/testdata/nubank-conta.csv")
	if err != nil {
		t.Fatal(err)
	}
	// Importa sem escolher nada: tudo cai em "A classificar".
	var res importResultJSON
	if code := api.upload(base+"/imports", nubank, file, nil, &res); code != 201 || res.Imported != 4 {
		t.Fatalf("importar: %d %+v", code, res)
	}

	var month []transactionJSON
	api.do("GET", base+"/transactions?month=2026-11", nil, &month)
	byDesc := map[string]transactionJSON{}
	for _, tx := range month {
		byDesc[tx.Description] = tx
		if tx.StatementAccountID == nil || tx.StatementAccountID.String() != nubank {
			t.Errorf("%q sem a conta do extrato: %v", tx.Description, tx.StatementAccountID)
		}
	}
	padaria := byDesc["Compra no débito - Padaria Pão Quente"]
	fatura := byDesc["Pagamento de fatura"]

	patch := func(txID, account string) (int, string) {
		var out struct {
			Error apiError `json:"error"`
		}
		code := api.do("PATCH", base+"/transactions/"+txID, map[string]any{"counterpart_account_id": account}, &out)
		return code, out.Error.Code
	}
	if code, _ := patch(padaria.ID.String(), comida); code != http.StatusNoContent {
		t.Fatalf("padaria -> Comida: status %d", code)
	}
	// Pagamento de fatura vira transferência pro cartão (e abate a dívida).
	if code, _ := patch(fatura.ID.String(), cartao); code != http.StatusNoContent {
		t.Fatalf("fatura -> Cartão: status %d", code)
	}

	api.do("GET", base+"/transactions?month=2026-11", nil, &month)
	for _, tx := range month {
		switch tx.Description {
		case "Compra no débito - Padaria Pão Quente":
			if tx.Type != "expense" || tx.ToAccountID.String() != comida {
				t.Errorf("padaria depois de reclassificar: %+v", tx)
			}
		case "Pagamento de fatura":
			if tx.Type != "transfer" || tx.ToAccountID.String() != cartao || tx.AmountCents != 101410 {
				t.Errorf("fatura depois de reclassificar: %+v", tx)
			}
		}
	}
	balances := map[string]int64{}
	var accounts []accountJSON
	api.do("GET", base+"/accounts", nil, &accounts)
	for _, a := range accounts {
		balances[a.Name] = a.BalanceCents
	}
	// Saldo do Nubank não muda (só o outro lado trocou); Comida e Cartão recebem.
	want := map[string]int64{"Nubank": 130300, "Comida": 3290, "Cartão": 101410, "A classificar": 15000}
	for name, cents := range want {
		if balances[name] != cents {
			t.Errorf("saldo %s = %d, esperava %d", name, balances[name], cents)
		}
	}

	// A próxima importação já aprende com a reclassificação.
	next := []byte("Data,Valor,Identificador,Descrição\n03/12/2026,-12.00,6721a1b0-0000-4000-8000-000000000099,Compra no débito - Padaria Pão Quente\n")
	var prev importPreviewJSON
	api.upload(base+"/imports/preview", nubank, next, nil, &prev)
	if s := prev.Rows[0].SuggestedAccountID; s == nil || s.String() != comida {
		t.Errorf("sugestão depois de reclassificar = %v, esperava Comida", s)
	}

	// Recusas.
	manual := api.mustCreate(base+"/transactions", map[string]any{
		"type": "income", "amount_cents": 1000, "from_account_id": salario, "to_account_id": nubank,
	})
	casos := []struct {
		nome, tx, account string
		status            int
		code              string
	}{
		{"lançado à mão", manual, comida, 422, "not_imported"},
		{"a própria conta do extrato", padaria.ID.String(), nubank, 422, "validation"},
		{"conta que não existe", padaria.ID.String(), "00000000-0000-7000-8000-000000000000", 422, "validation"},
		{"lançamento que não existe", "00000000-0000-7000-8000-000000000000", comida, 404, "not_found"},
	}
	for _, c := range casos {
		if code, errCode := patch(c.tx, c.account); code != c.status || errCode != c.code {
			t.Errorf("%s: esperava %d/%s, veio %d/%s", c.nome, c.status, c.code, code, errCode)
		}
	}
}

// Pagar a fatura aparece nos dois extratos. Seja qual for a ordem de importação, o
// dinheiro só sai da conta uma vez.
func TestPagamentoDeFaturaNosDoisExtratos(t *testing.T) {
	conta, err := os.ReadFile("../importer/testdata/nubank-conta.csv")
	if err != nil {
		t.Fatal(err)
	}
	fatura, err := os.ReadFile("../importer/testdata/nubank-cartao.csv")
	if err != nil {
		t.Fatal(err)
	}
	// Conta: 2.500 − 32,90 − 150 − 1.014,10. Cartão: compras de 224,40, estorno de
	// 12,50 e o pagamento de 1.014,10 (positivo = a dívida diminuiu).
	const wantNubank, wantCartao = 130300, 80220

	checkBalances := func(t *testing.T, api *testAPI, base string) {
		t.Helper()
		var accounts []accountJSON
		api.do("GET", base+"/accounts", nil, &accounts)
		for _, a := range accounts {
			if a.Name == "Nubank" && a.BalanceCents != wantNubank {
				t.Errorf("Nubank = %d, esperava %d (a fatura saiu duas vezes?)", a.BalanceCents, wantNubank)
			}
			if a.Name == "Cartão" && a.BalanceCents != wantCartao {
				t.Errorf("Cartão = %d, esperava %d", a.BalanceCents, wantCartao)
			}
		}
	}
	// A linha da prévia que tem espelho (tem que ser uma só: o pagamento).
	mirrored := func(t *testing.T, prev importPreviewJSON) importRowJSON {
		t.Helper()
		var found []importRowJSON
		for _, r := range prev.Rows {
			if r.Mirror != nil {
				found = append(found, r)
			}
		}
		if len(found) != 1 || prev.Mirrors != 1 {
			t.Fatalf("esperava 1 linha casada, veio %d (mirrors=%d)", len(found), prev.Mirrors)
		}
		return found[0]
	}

	t.Run("conta antes, pagamento a classificar", func(t *testing.T) {
		api := newTestAPI(t)
		casa := api.mustCreate("/households", map[string]any{"name": "Casa dos dois extratos"})
		base := "/households/" + casa
		t.Cleanup(func() { deleteHousehold(t, casa) })
		nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset"})
		cartao := api.mustCreate(base+"/accounts", map[string]any{"name": "Cartão", "kind": "liability"})

		var res importResultJSON
		if code := api.upload(base+"/imports", nubank, conta, nil, &res); code != 201 || res.Imported != 4 {
			t.Fatalf("importar conta: %d %+v", code, res)
		}

		var prev importPreviewJSON
		api.upload(base+"/imports/preview", cartao, fatura, nil, &prev)
		row := mirrored(t, prev)
		if row.Description != "Pagamento recebido" || row.Mirror.AlreadyTransfer ||
			row.Mirror.Description != "Pagamento de fatura" || row.Mirror.StatementAccountID.String() != nubank {
			t.Fatalf("espelho: %+v / %+v", row, row.Mirror)
		}

		if code := api.upload(base+"/imports", cartao, fatura, map[string]string{row.Key: "same"}, &res); code != 201 ||
			res.Imported != 6 || res.Linked != 1 {
			t.Fatalf("importar fatura: %d %+v", code, res)
		}
		checkBalances(t, api, base)

		// Virou UM lançamento: transferência da conta pro cartão, vista nos dois extratos.
		var month []transactionJSON
		api.do("GET", base+"/transactions?month=2026-11", nil, &month)
		var pagamento *transactionJSON
		for i, tx := range month {
			if tx.Description == "Pagamento recebido" {
				t.Errorf("a linha da fatura virou lançamento separado: %+v", tx)
			}
			if tx.Description == "Pagamento de fatura" {
				pagamento = &month[i]
			}
		}
		if pagamento == nil || pagamento.Type != "transfer" || pagamento.ToAccountID.String() != cartao ||
			pagamento.MirrorAccountID == nil || pagamento.MirrorAccountID.String() != cartao {
			t.Fatalf("pagamento: %+v", pagamento)
		}

		// Os dois lados são de banco: não tem categoria pra trocar.
		var out struct {
			Error apiError `json:"error"`
		}
		if code := api.do("PATCH", base+"/transactions/"+pagamento.ID.String(),
			map[string]any{"counterpart_account_id": nubank}, &out); code != 422 || out.Error.Code != "mirrored" {
			t.Errorf("reclassificar casado: %d %+v", code, out.Error)
		}

		// Importar a fatura de novo: a linha casada também conta como "já está no Kova".
		api.upload(base+"/imports/preview", cartao, fatura, nil, &prev)
		if prev.Duplicates != 7 || prev.New != 0 || prev.Mirrors != 0 {
			t.Fatalf("prévia de novo: %+v", prev)
		}
		if code := api.upload(base+"/imports", cartao, fatura, nil, &res); code != 200 || res.SkippedExisting != 7 || res.BatchID != nil {
			t.Fatalf("reimportar: %d %+v", code, res)
		}
		checkBalances(t, api, base)
	})

	t.Run("fatura antes, pagamento já como transferência", func(t *testing.T) {
		api := newTestAPI(t)
		casa := api.mustCreate("/households", map[string]any{"name": "Casa dos dois extratos 2"})
		base := "/households/" + casa
		t.Cleanup(func() { deleteHousehold(t, casa) })
		nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset"})
		cartao := api.mustCreate(base+"/accounts", map[string]any{"name": "Cartão", "kind": "liability"})

		// Na fatura, a pessoa diz que o pagamento veio do Nubank.
		var prev importPreviewJSON
		api.upload(base+"/imports/preview", cartao, fatura, nil, &prev)
		if prev.Mirrors != 0 {
			t.Fatalf("nada pra casar ainda: %+v", prev)
		}
		var res importResultJSON
		if code := api.upload(base+"/imports", cartao, fatura, map[string]string{prev.Rows[6].Key: nubank}, &res); code != 201 {
			t.Fatalf("importar fatura: %d %+v", code, res)
		}

		api.upload(base+"/imports/preview", nubank, conta, nil, &prev)
		row := mirrored(t, prev)
		if row.Description != "Pagamento de fatura" || !row.Mirror.AlreadyTransfer {
			t.Fatalf("espelho: %+v / %+v", row, row.Mirror)
		}

		// "same" numa linha sem espelho: recusado.
		if code := api.upload(base+"/imports", nubank, conta, map[string]string{prev.Rows[1].Key: "same"}, nil); code != 409 {
			t.Fatalf("same sem espelho: esperava 409, veio %d", code)
		}

		if code := api.upload(base+"/imports", nubank, conta, map[string]string{row.Key: "same"}, &res); code != 201 ||
			res.Imported != 3 || res.Linked != 1 {
			t.Fatalf("importar conta: %d %+v", code, res)
		}
		checkBalances(t, api, base)
	})
}
