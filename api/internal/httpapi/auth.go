package httpapi

// Quem está chamando.
//
// O login (Google) acontece no Next, não aqui. A cada chamada, o servidor do Next
// assina um token curto (JWT HS256, 5 minutos) com um segredo que só ele e a API
// conhecem (KOVA_API_SECRET). O token diz QUEM é (sub = id no provedor de login, ex.:
// "google:1234"); a API confere a assinatura e, a partir daí, o que essa pessoa pode
// ver é decidido aqui, pelo banco (household_members), nunca pelo que o front manda.
//
// O navegador nunca vê esse token: só o servidor do Next fala com a API.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"financas/api/internal/store"
)

const (
	tokenIssuer   = "kova-web"
	tokenAudience = "kova-api"
	// MinSecretLen: segredo curto demais dá pra adivinhar na força bruta.
	MinSecretLen = 32
)

type ctxKey int

const subjectKey ctxKey = 0

// authenticate confere o token de toda rota, menos /health. Sem token válido: 401.
// Põe o "sub" no contexto; quem é a pessoa no banco fica pra currentUser.
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || raw == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "faça login")
			return
		}
		claims := jwt.RegisteredClaims{}
		_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return s.secret, nil },
			// Só HS256: recusa "alg: none" e troca de algoritmo.
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(tokenIssuer),
			jwt.WithAudience(tokenAudience),
			jwt.WithExpirationRequired(),
			jwt.WithLeeway(30*time.Second),
			jwt.WithTimeFunc(s.now),
		)
		if err != nil || claims.Subject == "" || len(claims.Subject) > 200 {
			// O motivo exato não vai pra resposta nem pro log (o token é credencial).
			writeError(w, http.StatusUnauthorized, "unauthorized", "faça login de novo")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), subjectKey, claims.Subject)))
	})
}

func subjectOf(r *http.Request) string {
	sub, _ := r.Context().Value(subjectKey).(string)
	return sub
}

// currentUser acha a pessoa do token no banco. Quem tem token mas nunca passou por
// POST /me (o primeiro login) recebe 401 "not_registered".
func (s *Server) currentUser(w http.ResponseWriter, r *http.Request) (store.GetUserBySubjectRow, bool) {
	u, err := store.New(s.pool).GetUserBySubject(r.Context(), ptr(subjectOf(r)))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusUnauthorized, "not_registered", "faça login de novo")
		return u, false
	}
	if err != nil {
		writeDBError(w, err)
		return u, false
	}
	return u, true
}

// householdFromPath lê o espaço da URL e confere que a pessoa é membro dele. Quem
// não é membro recebe 404, igual a um id que não existe: não dá pra descobrir que o
// espaço existe. Quem só visualiza (viewer) não escreve: 403 em tudo que não é GET.
func (s *Server) householdFromPath(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, _, ok := s.membershipOf(w, r)
	return id, ok
}

// membershipOf é o householdFromPath que também devolve o papel e o tipo do espaço.
func (s *Server) membershipOf(w http.ResponseWriter, r *http.Request) (uuid.UUID, store.GetMembershipRow, bool) {
	var none store.GetMembershipRow
	id, err := uuid.Parse(r.PathValue("household"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "espaço não encontrado")
		return uuid.Nil, none, false
	}
	user, ok := s.currentUser(w, r)
	if !ok {
		return uuid.Nil, none, false
	}
	m, err := store.New(s.pool).GetMembership(r.Context(), store.GetMembershipParams{HouseholdID: id, UserID: user.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found", "espaço não encontrado")
		return uuid.Nil, none, false
	}
	if err != nil {
		writeDBError(w, err)
		return uuid.Nil, none, false
	}
	if m.Role == roleViewer && r.Method != http.MethodGet {
		writeError(w, http.StatusForbidden, "forbidden", "você só pode ver este espaço")
		return uuid.Nil, none, false
	}
	return id, m, true
}

const (
	roleAdmin  = "admin"
	roleEditor = "editor"
	roleViewer = "viewer"
)
