package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

const maxBodyBytes = 1 << 20 // 1 MB

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("erro ao escrever resposta: %v", err)
	}
}

// Todo erro sai no mesmo formato: {"error": {"code": "...", "message": "..."}}.
// "code" é pro front decidir o que fazer; "message" pode ir direto pra tela.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]apiError{"error": {Code: code, Message: message}})
}

// readJSON lê o corpo recusando campos desconhecidos (pega erro de digitação
// no front) e corpo gigante.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "corpo da requisição inválido: "+err.Error())
		return false
	}
	return true
}

// Mensagens amigáveis pras regras que o banco garante, pelo nome da constraint.
var uniqueMessages = map[string]string{
	"transactions_idempotency":      "esse lançamento já foi registrado",
	"installment_plans_idempotency": "essa compra já foi registrada",
	"accounts_name_unique":          "já existe uma conta com esse nome",
}

// writeDBError traduz erro do Postgres em resposta HTTP. O que não for regra
// conhecida vira 500, e o detalhe fica só no log do servidor.
func writeDBError(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			msg, ok := uniqueMessages[pgErr.ConstraintName]
			if !ok {
				msg = "registro duplicado"
			}
			writeError(w, http.StatusConflict, "duplicate", msg)
			return
		case "23514", "23503": // check_violation, foreign_key_violation
			writeError(w, http.StatusUnprocessableEntity, "constraint", "os dados não passaram nas regras do banco")
			return
		}
	}
	log.Printf("erro de banco: %v", err)
	writeError(w, http.StatusInternalServerError, "internal", "erro interno")
}
