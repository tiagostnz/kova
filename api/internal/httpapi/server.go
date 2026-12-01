// Package httpapi expõe o ledger por HTTP/JSON.
//
// Quem chama é o servidor do Next, com um token curto que diz quem está logado
// (auth.go). Cada espaço só abre pra quem é membro dele.
package httpapi

import (
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	pool   *pgxpool.Pool
	secret []byte           // KOVA_API_SECRET: confere o token que o Next assina
	loc    *time.Location   // fuso de "hoje": America/Sao_Paulo
	now    func() time.Time // trocável nos testes
}

func New(pool *pgxpool.Pool, loc *time.Location, secret []byte) *Server {
	return &Server{pool: pool, loc: loc, secret: secret, now: time.Now}
}

// today é a data de hoje no fuso do Brasil. Não dá pra usar o CURRENT_DATE do
// banco: o container roda em UTC, e às 22h de Brasília lá já é amanhã.
func (s *Server) today() time.Time {
	y, m, d := s.now().In(s.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /me", s.registerMe)
	mux.HandleFunc("GET /me", s.getMe)
	mux.HandleFunc("POST /households", s.createHousehold)
	mux.HandleFunc("GET /households/{household}", s.getHousehold)
	mux.HandleFunc("PATCH /households/{household}", s.updateHousehold)
	mux.HandleFunc("GET /households/{household}/members", s.listMembers)
	mux.HandleFunc("POST /households/{household}/invites", s.createInvite)
	mux.HandleFunc("POST /invites/preview", s.previewInvite)
	mux.HandleFunc("POST /invites/accept", s.acceptInvite)
	mux.HandleFunc("POST /households/{household}/accounts", s.createAccount)
	mux.HandleFunc("GET /households/{household}/accounts", s.listAccounts)
	mux.HandleFunc("POST /households/{household}/transactions", s.createTransaction)
	mux.HandleFunc("GET /households/{household}/transactions", s.listTransactions)
	mux.HandleFunc("GET /households/{household}/transactions/recent", s.listRecentTransactions)
	mux.HandleFunc("PATCH /households/{household}/transactions/{transaction}", s.recategorizeTransaction)
	mux.HandleFunc("POST /households/{household}/transactions/{transaction}/reversal", s.reverseTransaction)
	mux.HandleFunc("POST /households/{household}/installment-plans", s.createInstallmentPlan)
	mux.HandleFunc("POST /households/{household}/installment-plans/{plan}/cancel", s.cancelInstallmentPlan)
	mux.HandleFunc("GET /households/{household}/installments/upcoming", s.listUpcomingInstallments)
	mux.HandleFunc("POST /households/{household}/imports/preview", s.previewImport)
	mux.HandleFunc("POST /households/{household}/imports", s.confirmImport)
	return logRequests(recoverPanics(s.authenticate(mux)))
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// statusRecorder guarda o status da resposta pro log.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logRequests registra método, caminho, status e tempo. Nunca o corpo:
// descrição de lançamento é dado pessoal e não vai pra log.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic em %s %s: %v", r.Method, r.URL.Path, v)
				writeError(w, http.StatusInternalServerError, "internal", "erro interno")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
