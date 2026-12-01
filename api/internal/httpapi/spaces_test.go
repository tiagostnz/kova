package httpapi

import (
	"context"
	"net/http"
	"os"
	"testing"

	"financas/api/internal/db"
)

func TestLoginSemTokenOuComTokenFalso(t *testing.T) {
	api := newTestAPI(t)

	req, _ := http.NewRequest("GET", api.srv.URL+"/me", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("sem token: esperava 401, veio %d", res.StatusCode)
	}

	// Assinado com outro segredo: não vale.
	falso := *api
	falso.secret = []byte("outro-segredo-qualquer-com-mais-de-32-letras")
	if code := falso.do("GET", "/me", nil, nil); code != http.StatusUnauthorized {
		t.Errorf("token falso: esperava 401, veio %d", code)
	}

	// Token certo de quem nunca fez o primeiro login.
	novo := *api
	novo.subject = "test:nunca-entrou"
	var e struct {
		Error apiError `json:"error"`
	}
	if code := novo.do("GET", "/me", nil, &e); code != http.StatusUnauthorized || e.Error.Code != "not_registered" {
		t.Errorf("sem cadastro: %d %+v", code, e)
	}

	// O /health continua aberto (monitoramento).
	res, err = http.Get(api.srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Errorf("health: %d", res.StatusCode)
	}
}

func TestCasaCompartilhadaEEspacoPessoal(t *testing.T) {
	tiago := newTestAPI(t)
	ana := tiago.as("Ana")
	bia := tiago.as("Bia")

	// Primeiro login de novo não cria outro espaço pessoal.
	tiago.register("Tiago Borges")
	var me meJSON
	tiago.do("GET", "/me", nil, &me)
	if me.Name != "Tiago Borges" || len(me.Spaces) != 1 || me.Spaces[0].Kind != kindPersonal || me.Spaces[0].Role != roleAdmin {
		t.Fatalf("me: %+v", me)
	}
	pessoal := "/households/" + me.Spaces[0].ID.String()
	tiago.mustCreate(pessoal+"/accounts", map[string]any{"name": "Nubank do Tiago", "kind": "asset"})

	casa := tiago.mustCreate("/households", map[string]any{"name": "Apê", "pay_day": 5})
	t.Cleanup(func() { deleteHousehold(t, casa) })
	base := "/households/" + casa

	// Antes do convite, a Ana não vê nada do Tiago: nem a Casa, nem o pessoal.
	for _, path := range []string{base, base + "/accounts", pessoal, pessoal + "/accounts", pessoal + "/transactions"} {
		if code := ana.do("GET", path, nil, nil); code != http.StatusNotFound {
			t.Errorf("Ana em %s sem convite: esperava 404, veio %d", path, code)
		}
	}
	if code := ana.do("POST", base+"/invites", nil, nil); code != http.StatusNotFound {
		t.Errorf("Ana convidando pra casa dos outros: %d", code)
	}

	// Espaço pessoal não aceita convite.
	var e struct {
		Error apiError `json:"error"`
	}
	if code := tiago.do("POST", pessoal+"/invites", nil, &e); code != 422 || e.Error.Code != "personal_space" {
		t.Errorf("convite no pessoal: %d %+v", code, e)
	}

	var inv inviteJSON
	if code := tiago.do("POST", base+"/invites", nil, &inv); code != http.StatusCreated || len(inv.Token) < 40 {
		t.Fatalf("convite: %d %+v", code, inv)
	}
	var prev invitePreviewJSON
	if code := ana.do("POST", "/invites/preview", map[string]string{"token": inv.Token}, &prev); code != 200 ||
		prev.HouseholdName != "Apê" || prev.InvitedBy == nil || *prev.InvitedBy != "Tiago Borges" {
		t.Fatalf("prévia do convite: %d %+v", code, prev)
	}
	if code := ana.do("POST", "/invites/accept", map[string]string{"token": inv.Token}, &prev); code != 200 {
		t.Fatalf("aceitar: %d", code)
	}

	// Agora a Ana é da Casa (editor): vê e lança. O pessoal do Tiago continua fechado.
	ana.do("GET", "/me", nil, &me)
	if len(me.Spaces) != 2 || me.Spaces[1].ID.String() != casa || me.Spaces[1].Role != roleEditor {
		t.Fatalf("espaços da Ana: %+v", me.Spaces)
	}
	ana.mustCreate(base+"/accounts", map[string]any{"name": "Mercado", "kind": "expense"})
	if code := ana.do("GET", pessoal+"/accounts", nil, nil); code != http.StatusNotFound {
		t.Errorf("Ana no pessoal do Tiago depois de entrar na Casa: %d", code)
	}
	var members []memberJSON
	ana.do("GET", base+"/members", nil, &members)
	if len(members) != 2 || members[0].Name != "Tiago Borges" || members[0].IsMe || !members[1].IsMe {
		t.Errorf("membros: %+v", members)
	}
	if code := ana.do("POST", base+"/invites", nil, &e); code != http.StatusForbidden {
		t.Errorf("editor convidando: %d", code)
	}

	// Dia do pagamento: o dono muda no pessoal; o nome do pessoal não muda; editor não mexe na Casa.
	var sp spaceJSON
	if code := tiago.do("PATCH", pessoal, map[string]any{"pay_day": 10}, &sp); code != 200 || sp.PayDay == nil || *sp.PayDay != 10 || sp.Name != "Meu" {
		t.Errorf("dia do pagamento no pessoal: %d %+v", code, sp)
	}
	if code := tiago.do("PATCH", pessoal, map[string]any{"name": "Outro"}, &e); code != 422 {
		t.Errorf("renomear pessoal: %d", code)
	}
	if code := ana.do("PATCH", base, map[string]any{"pay_day": 1}, &e); code != http.StatusForbidden {
		t.Errorf("editor mudando a Casa: %d", code)
	}
	if code := tiago.do("PATCH", base, map[string]any{"name": "Apê 42"}, &sp); code != 200 || sp.Name != "Apê 42" || sp.PayDay == nil || *sp.PayDay != 5 {
		t.Errorf("renomear Casa: %d %+v", code, sp)
	}

	// Convite vale uma vez.
	if code := bia.do("POST", "/invites/accept", map[string]string{"token": inv.Token}, &e); code != http.StatusGone || e.Error.Code != "invite_used" {
		t.Errorf("convite usado: %d %+v", code, e)
	}
	if code := bia.do("POST", "/invites/accept", map[string]string{"token": "nao-existe"}, &e); code != http.StatusNotFound {
		t.Errorf("convite inventado: %d", code)
	}

	// Convite vencido.
	var inv2 inviteJSON
	tiago.do("POST", base+"/invites", nil, &inv2)
	conn, err := db.Open(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Exec(`UPDATE household_invites SET expires_at = '2026-11-01' WHERE household_id = $1 AND accepted_at IS NULL`, casa); err != nil {
		t.Fatal(err)
	}
	if code := bia.do("POST", "/invites/accept", map[string]string{"token": inv2.Token}, &e); code != http.StatusGone || e.Error.Code != "invite_expired" {
		t.Errorf("convite vencido: %d %+v", code, e)
	}

	// Quem só visualiza não escreve.
	if _, err := conn.Exec(`UPDATE household_members SET role = 'viewer' WHERE household_id = $1 AND role = 'editor'`, casa); err != nil {
		t.Fatal(err)
	}
	if code := ana.do("GET", base+"/accounts", nil, nil); code != http.StatusOK {
		t.Errorf("viewer lendo: %d", code)
	}
	if code := ana.do("POST", base+"/accounts", map[string]any{"name": "Luz", "kind": "expense"}, &e); code != http.StatusForbidden {
		t.Errorf("viewer escrevendo: %d", code)
	}
}
