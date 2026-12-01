package httpapi

// Pessoas, espaços e convites.
//
// Cada pessoa tem um espaço pessoal (só dela, criado no primeiro login) e pode
// participar de Casas (espaços compartilhados). Quem entra numa Casa vê tudo DA CASA,
// e nada do espaço pessoal dos outros: cada espaço só abre pros membros dele
// (householdFromPath, em auth.go).

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"financas/api/internal/store"
)

const (
	kindPersonal = "personal"
	kindShared   = "shared"

	// Convite vale uma vez, por uma semana.
	inviteTTL = 7 * 24 * time.Hour
)

type spaceJSON struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Kind   string    `json:"kind"` // "personal" | "shared"
	PayDay *int16    `json:"pay_day"`
	Role   string    `json:"role"` // "admin" | "editor" | "viewer"
}

type meJSON struct {
	ID     uuid.UUID   `json:"id"`
	Name   string      `json:"name"`
	Email  *string     `json:"email"`
	Spaces []spaceJSON `json:"spaces"`
}

// registerMe é chamado pelo Next a cada login: cria a pessoa na primeira vez (com o
// espaço pessoal dela) e atualiza nome e e-mail nas outras. Devolve os espaços.
func (s *Server) registerMe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name  string  `json:"name"`
		Email *string `json:"email"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if msg := validateName(name); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", msg)
		return
	}
	if in.Email != nil {
		if _, err := mail.ParseAddress(*in.Email); err != nil || utf8.RuneCountInString(*in.Email) > 254 {
			writeError(w, http.StatusUnprocessableEntity, "validation", "e-mail inválido")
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

	user, err := q.UpsertUser(ctx, store.UpsertUserParams{AuthSubject: ptr(subjectOf(r)), Name: name, Email: in.Email})
	if err != nil {
		writeDBError(w, err)
		return
	}
	personal, err := q.CreatePersonalHousehold(ctx, store.CreatePersonalHouseholdParams{Name: "Meu", OwnerUserID: &user.ID})
	switch {
	case err == nil: // primeiro login: o espaço pessoal acabou de nascer
		if _, err := q.AddMember(ctx, store.AddMemberParams{HouseholdID: personal, UserID: user.ID, Role: roleAdmin}); err != nil {
			writeDBError(w, err)
			return
		}
	case !errors.Is(err, pgx.ErrNoRows): // ErrNoRows = já existia
		writeDBError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}
	s.writeMe(w, r, user.ID, user.Name, user.Email)
}

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) {
	user, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	s.writeMe(w, r, user.ID, user.Name, user.Email)
}

func (s *Server) writeMe(w http.ResponseWriter, r *http.Request, id uuid.UUID, name string, email *string) {
	rows, err := store.New(s.pool).ListMyHouseholds(r.Context(), id)
	if err != nil {
		writeDBError(w, err)
		return
	}
	out := meJSON{ID: id, Name: name, Email: email, Spaces: make([]spaceJSON, len(rows))}
	for i, h := range rows {
		out.Spaces[i] = spaceJSON{ID: h.ID, Name: h.Name, Kind: h.Kind, PayDay: h.PayDay, Role: h.Role}
	}
	writeJSON(w, http.StatusOK, out)
}

// createHousehold cria uma Casa (espaço compartilhado). Quem cria é admin.
func (s *Server) createHousehold(w http.ResponseWriter, r *http.Request) {
	user, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	var in struct {
		Name   string `json:"name"`
		PayDay *int16 `json:"pay_day"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if msg := validateName(name); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", msg)
		return
	}
	if in.PayDay != nil && (*in.PayDay < 1 || *in.PayDay > 31) {
		writeError(w, http.StatusUnprocessableEntity, "validation", "o dia do pagamento vai de 1 a 31")
		return
	}

	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	q := store.New(tx)
	h, err := q.CreateHousehold(ctx, store.CreateHouseholdParams{Name: name, PayDay: in.PayDay})
	if err != nil {
		writeDBError(w, err)
		return
	}
	if _, err := q.AddMember(ctx, store.AddMemberParams{HouseholdID: h.ID, UserID: user.ID, Role: roleAdmin}); err != nil {
		writeDBError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, spaceJSON{ID: h.ID, Name: h.Name, Kind: h.Kind, PayDay: h.PayDay, Role: roleAdmin})
}

func (s *Server) getHousehold(w http.ResponseWriter, r *http.Request) {
	id, m, ok := s.membershipOf(w, r)
	if !ok {
		return
	}
	h, err := store.New(s.pool).GetHousehold(r.Context(), id)
	if err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, spaceJSON{ID: h.ID, Name: h.Name, Kind: h.Kind, PayDay: h.PayDay, Role: m.Role})
}

// updateHousehold troca o nome (só da Casa) e o dia do pagamento. Só admin: no
// espaço pessoal, a própria pessoa; na Casa, quem administra.
func (s *Server) updateHousehold(w http.ResponseWriter, r *http.Request) {
	id, m, ok := s.membershipOf(w, r)
	if !ok {
		return
	}
	if m.Role != roleAdmin {
		writeError(w, http.StatusForbidden, "forbidden", "só quem administra a Casa muda isso")
		return
	}
	var in struct {
		Name   *string `json:"name"`
		PayDay *int16  `json:"pay_day"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.PayDay != nil && (*in.PayDay < 1 || *in.PayDay > 31) {
		writeError(w, http.StatusUnprocessableEntity, "validation", "o dia do pagamento vai de 1 a 31")
		return
	}
	q := store.New(s.pool)
	h, err := q.GetHousehold(r.Context(), id)
	if err != nil {
		writeDBError(w, err)
		return
	}
	name := h.Name
	if in.Name != nil {
		if m.Kind == kindPersonal {
			writeError(w, http.StatusUnprocessableEntity, "personal_space", "o espaço pessoal não muda de nome")
			return
		}
		name = strings.TrimSpace(*in.Name)
		if msg := validateName(name); msg != "" {
			writeError(w, http.StatusUnprocessableEntity, "validation", msg)
			return
		}
	}
	// PATCH: o que não veio continua como estava (dia do pagamento não se apaga por aqui).
	payDay := h.PayDay
	if in.PayDay != nil {
		payDay = in.PayDay
	}
	u, err := q.UpdateHousehold(r.Context(), store.UpdateHouseholdParams{Name: name, PayDay: payDay, ID: id})
	if err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, spaceJSON{ID: u.ID, Name: u.Name, Kind: u.Kind, PayDay: u.PayDay, Role: m.Role})
}

type memberJSON struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Role string    `json:"role"`
	IsMe bool      `json:"is_me"`
}

func (s *Server) listMembers(w http.ResponseWriter, r *http.Request) {
	id, ok := s.householdFromPath(w, r)
	if !ok {
		return
	}
	user, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	rows, err := store.New(s.pool).ListMembers(r.Context(), id)
	if err != nil {
		writeDBError(w, err)
		return
	}
	out := make([]memberJSON, len(rows))
	for i, m := range rows {
		out[i] = memberJSON{ID: m.ID, Name: m.Name, Role: m.Role, IsMe: m.ID == user.ID}
	}
	writeJSON(w, http.StatusOK, out)
}

type inviteJSON struct {
	// O código vai no link (/convite/<token>). Só aparece aqui, na criação: o banco
	// guarda o hash dele.
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

// createInvite gera um link de convite pra Casa. Só admin, e só em Casa: o espaço
// pessoal é de uma pessoa só.
func (s *Server) createInvite(w http.ResponseWriter, r *http.Request) {
	id, m, ok := s.membershipOf(w, r)
	if !ok {
		return
	}
	switch {
	case m.Kind == kindPersonal:
		writeError(w, http.StatusUnprocessableEntity, "personal_space", "o espaço pessoal é só seu; crie uma Casa pra convidar alguém")
		return
	case m.Role != roleAdmin:
		writeError(w, http.StatusForbidden, "forbidden", "só quem administra a Casa pode convidar")
		return
	}
	user, ok := s.currentUser(w, r)
	if !ok {
		return
	}

	raw := make([]byte, 32) // 256 bits: impossível de adivinhar
	if _, err := rand.Read(raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "erro interno")
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	inv, err := store.New(s.pool).CreateInvite(r.Context(), store.CreateInviteParams{
		HouseholdID: id, TokenHash: hash[:], CreatedBy: &user.ID, ExpiresAt: s.now().Add(inviteTTL),
	})
	if err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, inviteJSON{Token: token, ExpiresAt: inv.ExpiresAt.UTC().Format(time.RFC3339)})
}

type invitePreviewJSON struct {
	HouseholdID   uuid.UUID `json:"household_id"`
	HouseholdName string    `json:"household_name"`
	InvitedBy     *string   `json:"invited_by"`
}

// O código vai no corpo, nunca na URL: URL aparece em log (logRequests) e no
// histórico do navegador.
type inviteTokenIn struct {
	Token string `json:"token"`
}

// previewInvite mostra de quem é o convite antes de aceitar.
func (s *Server) previewInvite(w http.ResponseWriter, r *http.Request) {
	s.useInvite(w, r, false)
}

// acceptInvite põe a pessoa na Casa (como editor) e gasta o convite.
func (s *Server) acceptInvite(w http.ResponseWriter, r *http.Request) {
	s.useInvite(w, r, true)
}

func (s *Server) useInvite(w http.ResponseWriter, r *http.Request, accept bool) {
	user, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	var in inviteTokenIn
	if !readJSON(w, r, &in) {
		return
	}
	hash := sha256.Sum256([]byte(in.Token))

	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		writeDBError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	q := store.New(tx)

	inv, err := q.LockInvite(ctx, hash[:])
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "invite_not_found", "convite não encontrado; peça um link novo")
		return
	case err != nil:
		writeDBError(w, err)
		return
	}
	// Já é da casa (inclusive quem convidou abrindo o próprio link): só mostra a casa.
	_, err = q.GetMembership(ctx, store.GetMembershipParams{HouseholdID: inv.HouseholdID, UserID: user.ID})
	alreadyMember := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		writeDBError(w, err)
		return
	}
	preview := invitePreviewJSON{HouseholdID: inv.HouseholdID, HouseholdName: inv.HouseholdName, InvitedBy: inv.InvitedBy}
	if alreadyMember {
		writeJSON(w, http.StatusOK, preview)
		return
	}
	switch {
	case inv.AcceptedAt != nil:
		writeError(w, http.StatusGone, "invite_used", "esse convite já foi usado; peça um link novo")
		return
	case !s.now().Before(inv.ExpiresAt):
		writeError(w, http.StatusGone, "invite_expired", "esse convite venceu; peça um link novo")
		return
	}
	if !accept {
		writeJSON(w, http.StatusOK, preview)
		return
	}
	if _, err := q.AddMember(ctx, store.AddMemberParams{HouseholdID: inv.HouseholdID, UserID: user.ID, Role: roleEditor}); err != nil {
		writeDBError(w, err)
		return
	}
	if err := q.AcceptInvite(ctx, store.AcceptInviteParams{AcceptedBy: &user.ID, ID: inv.ID}); err != nil {
		writeDBError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeDBError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func ptr[T any](v T) *T { return &v }
