package httpapi

// Teste de ponta a ponta: HTTP de verdade, banco de verdade.
// Sem DATABASE_URL é pulado (veja o README).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"financas/api/internal/db"
)

type testAPI struct {
	t   *testing.T
	srv *httptest.Server
	// Quem está "logado" nas chamadas (o sub do token) e com que segredo assinar.
	subject string
	secret  []byte
	now     func() time.Time
}

// testNow é o "agora" fixo da API nos testes: 24/11/2026 às 23h em Brasília (já é
// dia 25 em UTC).
func testNow() time.Time { return time.Date(2026, 11, 25, 2, 0, 0, 0, time.UTC) }

// token assina o que o servidor do Next mandaria pra essa pessoa.
func (a *testAPI) token() string {
	now := a.now()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   a.subject,
		Issuer:    tokenIssuer,
		Audience:  jwt.ClaimStrings{tokenAudience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
	})
	s, err := tok.SignedString(a.secret)
	if err != nil {
		a.t.Fatal(err)
	}
	return s
}

// as faz login como outra pessoa (nova a cada chamada), no mesmo servidor. Ela já
// passa pelo primeiro login (POST /me) e ganha o espaço pessoal.
func (a *testAPI) as(name string) *testAPI {
	a.t.Helper()
	other := *a
	other.subject = "test:" + uuid.NewString()
	other.register(name)
	return &other
}

// register é o primeiro login. Apagar a pessoa no fim apaga o espaço pessoal dela.
func (a *testAPI) register(name string) meJSON {
	a.t.Helper()
	var me meJSON
	if code := a.do("POST", "/me", map[string]any{"name": name}, &me); code != http.StatusOK {
		a.t.Fatalf("POST /me: status %d", code)
	}
	a.t.Cleanup(func() { deleteUser(a.t, me.ID.String()) })
	return me
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL não definida; pulando testes de API")
	}
	ctx := context.Background()

	conn, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, conn, "up"); err != nil {
		t.Fatal(err)
	}
	conn.Close()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	loc, _ := time.LoadLocation("America/Sao_Paulo")
	secret := []byte(uuid.NewString() + uuid.NewString())
	s := New(pool, loc, secret)
	s.now = testNow

	srv := httptest.NewServer(s.Routes())
	t.Cleanup(srv.Close)
	api := &testAPI{t: t, srv: srv, subject: "test:" + uuid.NewString(), secret: secret, now: testNow}
	api.register("Tiago")
	return api
}

// do faz a requisição e decodifica a resposta em out (se não for nil).
func (a *testAPI) do(method, path string, body any, out any) int {
	a.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			a.t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, a.srv.URL+path, &buf)
	if err != nil {
		a.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+a.token())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil && res.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			a.t.Fatalf("%s %s: resposta não é JSON: %v", method, path, err)
		}
	}
	return res.StatusCode
}

func (a *testAPI) mustCreate(path string, body any) string {
	a.t.Helper()
	var out struct {
		ID string `json:"id"`
	}
	if code := a.do("POST", path, body, &out); code != http.StatusCreated {
		a.t.Fatalf("POST %s: status %d", path, code)
	}
	return out.ID
}

func TestFluxoCompletoDoMes(t *testing.T) {
	api := newTestAPI(t)

	casa := api.mustCreate("/households", map[string]any{"name": "Casa do Tiago", "pay_day": 5})
	base := "/households/" + casa
	t.Cleanup(func() { deleteHousehold(t, casa) })

	nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset", "icon": "bank"})
	salario := api.mustCreate(base+"/accounts", map[string]any{"name": "Salário", "kind": "income"})
	comida := api.mustCreate(base+"/accounts", map[string]any{"name": "Comida", "kind": "expense", "icon": "food"})
	viagem := api.mustCreate(base+"/accounts", map[string]any{
		"name": "Viagem", "kind": "asset", "is_savings": true, "icon": "plane", "goal_cents": 300000,
	})

	tx := func(body map[string]any) int { return api.do("POST", base+"/transactions", body, nil) }

	// Entrou R$ 2.000, saiu R$ 30, guardei R$ 100.
	steps := []map[string]any{
		{"type": "income", "amount_cents": 200000, "from_account_id": salario, "to_account_id": nubank, "occurred_on": "2026-11-05", "description": "Salário"},
		{"type": "expense", "amount_cents": 3000, "from_account_id": nubank, "to_account_id": comida, "description": "Almoço"},
		{"type": "transfer", "amount_cents": 10000, "from_account_id": nubank, "to_account_id": viagem, "occurred_on": "2026-11-10"},
	}
	for _, s := range steps {
		if code := tx(s); code != http.StatusCreated {
			t.Fatalf("lançamento %v: status %d", s, code)
		}
	}
	// Previsto: parcela em dezembro não entra no saldo de hoje.
	if code := tx(map[string]any{"type": "expense", "amount_cents": 5000, "from_account_id": nubank, "to_account_id": comida, "occurred_on": "2026-12-10"}); code != http.StatusCreated {
		t.Fatalf("lançamento futuro: status %d", code)
	}

	var accounts []accountJSON
	if code := api.do("GET", base+"/accounts", nil, &accounts); code != http.StatusOK {
		t.Fatalf("listar contas: status %d", code)
	}
	balances := map[string]int64{}
	for _, a := range accounts {
		balances[a.Name] = a.BalanceCents
	}
	want := map[string]int64{"Nubank": 187000, "Viagem": 10000, "Comida": 3000, "Salário": -200000}
	for name, cents := range want {
		if balances[name] != cents {
			t.Errorf("saldo %s = %d, esperava %d", name, balances[name], cents)
		}
	}

	// O almoço foi sem data: tem que cair em 24/11 (Brasília), não 25/11 (UTC).
	var list []transactionJSON
	if code := api.do("GET", base+"/transactions?month=2026-11", nil, &list); code != http.StatusOK {
		t.Fatalf("listar lançamentos: status %d", code)
	}
	if len(list) != 3 {
		t.Fatalf("esperava 3 lançamentos em novembro, veio %d", len(list))
	}
	got := map[string]transactionJSON{}
	for _, l := range list {
		got[l.Description] = l
	}
	if a := got["Almoço"]; a.OccurredOn != "2026-11-24" || a.Type != "expense" || a.AmountCents != 3000 {
		t.Errorf("almoço errado: %+v", a)
	}
	if s := got["Salário"]; s.Type != "income" || s.ToAccountID.String() != nubank {
		t.Errorf("salário errado: %+v", s)
	}
	if g := got[""]; g.Type != "transfer" || !g.ToSavings {
		t.Errorf("guardei errado: %+v", g)
	}
}

// O que a tela inicial busca: a casa (dia do pagamento) e os últimos lançamentos.
func TestDadosDaTelaInicial(t *testing.T) {
	api := newTestAPI(t)

	casa := api.mustCreate("/households", map[string]any{"name": "Casa do Tiago", "pay_day": 5})
	base := "/households/" + casa
	t.Cleanup(func() { deleteHousehold(t, casa) })

	var h spaceJSON
	if code := api.do("GET", base, nil, &h); code != http.StatusOK || h.Name != "Casa do Tiago" || h.PayDay == nil || *h.PayDay != 5 {
		t.Fatalf("buscar casa: status %d, %+v", code, h)
	}
	if code := api.do("GET", "/households/00000000-0000-7000-8000-000000000000", nil, &struct{}{}); code != http.StatusNotFound {
		t.Fatalf("casa inexistente: esperava 404, veio %d", code)
	}

	nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset"})
	comida := api.mustCreate(base+"/accounts", map[string]any{"name": "Comida", "kind": "expense"})
	gasto := func(day, desc string) {
		body := map[string]any{"type": "expense", "amount_cents": 1000, "from_account_id": nubank, "to_account_id": comida, "occurred_on": day, "description": desc}
		if code := api.do("POST", base+"/transactions", body, nil); code != http.StatusCreated {
			t.Fatalf("lançamento %s: status %d", desc, code)
		}
	}
	// Mês passado também conta: "recentes" não olha o mês.
	gasto("2026-10-30", "outubro")
	gasto("2026-11-20", "dia 20")
	gasto("2026-11-24", "hoje")
	gasto("2026-12-10", "parcela futura") // previsto: não aparece

	var recent []transactionJSON
	if code := api.do("GET", base+"/transactions/recent?limit=2", nil, &recent); code != http.StatusOK {
		t.Fatalf("recentes: status %d", code)
	}
	if len(recent) != 2 || recent[0].Description != "hoje" || recent[1].Description != "dia 20" {
		t.Fatalf("recentes com limit=2: %+v", recent)
	}
	if recent[0].Type != "expense" || recent[0].AmountCents != 1000 {
		t.Errorf("lançamento traduzido errado: %+v", recent[0])
	}

	if code := api.do("GET", base+"/transactions/recent", nil, &recent); code != http.StatusOK || len(recent) != 3 {
		t.Fatalf("recentes sem limit: status %d, %d itens (esperava 3, sem a parcela futura)", code, len(recent))
	}

	var bad struct {
		Error apiError `json:"error"`
	}
	if code := api.do("GET", base+"/transactions/recent?limit=999", nil, &bad); code != http.StatusUnprocessableEntity {
		t.Fatalf("limit alto: esperava 422, veio %d", code)
	}
}

func TestRegrasDeValidacao(t *testing.T) {
	api := newTestAPI(t)

	casa := api.mustCreate("/households", map[string]any{"name": "Casa A"})
	outra := api.mustCreate("/households", map[string]any{"name": "Casa B"})
	t.Cleanup(func() { deleteHousehold(t, casa); deleteHousehold(t, outra) })
	base := "/households/" + casa

	nubank := api.mustCreate(base+"/accounts", map[string]any{"name": "Nubank", "kind": "asset"})
	comida := api.mustCreate(base+"/accounts", map[string]any{"name": "Comida", "kind": "expense"})
	comidaDaOutra := api.mustCreate("/households/"+outra+"/accounts", map[string]any{"name": "Comida", "kind": "expense"})

	casos := []struct {
		nome   string
		path   string
		body   map[string]any
		status int
		code   string
	}{
		{"valor zero", base + "/transactions",
			map[string]any{"type": "expense", "amount_cents": 0, "from_account_id": nubank, "to_account_id": comida}, 422, "validation"},
		{"gasto indo pro Nubank", base + "/transactions",
			map[string]any{"type": "expense", "amount_cents": 100, "from_account_id": comida, "to_account_id": nubank}, 422, "validation"},
		{"conta de outra casa", base + "/transactions",
			map[string]any{"type": "expense", "amount_cents": 100, "from_account_id": nubank, "to_account_id": comidaDaOutra}, 422, "validation"},
		{"campo desconhecido", base + "/transactions",
			map[string]any{"type": "expense", "amount_cents": 100, "from_account_id": nubank, "to_account_id": comida, "valor": 1}, 400, "invalid_json"},
		{"data inválida", base + "/transactions",
			map[string]any{"type": "expense", "amount_cents": 100, "from_account_id": nubank, "to_account_id": comida, "occurred_on": "24/11/2026"}, 422, "validation"},
		{"conta duplicada", base + "/accounts",
			map[string]any{"name": "comida", "kind": "expense"}, 409, "duplicate"},
		{"caixinha que não é dinheiro", base + "/accounts",
			map[string]any{"name": "X", "kind": "expense", "is_savings": true}, 422, "validation"},
		{"emoji no lugar do ícone", base + "/accounts",
			map[string]any{"name": "Lanche", "kind": "expense", "icon": "🍔"}, 422, "validation"},
		{"casa que não existe", "/households/00000000-0000-7000-8000-000000000000/accounts",
			map[string]any{"name": "X", "kind": "asset"}, 404, "not_found"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var out struct {
				Error apiError `json:"error"`
			}
			if status := api.do("POST", c.path, c.body, &out); status != c.status || out.Error.Code != c.code {
				t.Fatalf("esperava %d/%s, veio %d/%s (%s)", c.status, c.code, status, out.Error.Code, out.Error.Message)
			}
		})
	}

	// Idempotência: mesma chave duas vezes = 409 na segunda, nada duplicado.
	body := map[string]any{"type": "expense", "amount_cents": 100, "from_account_id": nubank, "to_account_id": comida, "idempotency_key": "teste-1"}
	if code := api.do("POST", base+"/transactions", body, nil); code != http.StatusCreated {
		t.Fatalf("primeira vez: status %d", code)
	}
	if code := api.do("POST", base+"/transactions", body, nil); code != http.StatusConflict {
		t.Fatalf("segunda vez: esperava 409, veio %d", code)
	}
}

func deleteHousehold(t *testing.T, id string) {
	t.Helper()
	conn, err := db.Open(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Log(err)
		return
	}
	defer conn.Close()
	if _, err := conn.Exec(`DELETE FROM households WHERE id = $1`, id); err != nil {
		t.Log(fmt.Errorf("limpar casa %s: %w", id, err))
	}
}

// deleteUser apaga a pessoa de teste; o espaço pessoal dela vai junto (cascade).
func deleteUser(t *testing.T, id string) {
	t.Helper()
	conn, err := db.Open(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Log(err)
		return
	}
	defer conn.Close()
	if _, err := conn.Exec(`DELETE FROM users WHERE id = $1`, id); err != nil {
		t.Log(fmt.Errorf("limpar pessoa %s: %w", id, err))
	}
}
