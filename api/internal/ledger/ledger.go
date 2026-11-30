// Package ledger traduz o que a pessoa faz ("entrou", "saiu", "transferi")
// em linhas de partidas dobradas, e o caminho de volta.
//
// A regra é uma só: o dinheiro SAI de uma conta (From) e VAI pra outra (To).
// Isso sempre vira duas linhas: To recebe +valor, From recebe −valor.
// O que muda entre os tipos é só quais contas são permitidas em cada ponta:
//
//	income   (entrou)    From = receita (Salário)        → To = Nubank / cartão (estorno)
//	expense  (saiu)      From = Nubank / cartão          → To = despesa (Comida)
//	transfer (transferi) From = Nubank / caixinha / cartão → To = outra dessas
//
// "Guardei" é um transfer cujo destino é uma caixinha; pagar a fatura é um
// transfer do Nubank pro cartão.
package ledger

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Type é o tipo de lançamento do ponto de vista da pessoa.
type Type string

const (
	Income   Type = "income"
	Expense  Type = "expense"
	Transfer Type = "transfer"
	// Refund (estorno) só aparece no Describe: o dinheiro volta de uma categoria
	// de gasto pra conta (ex.: compra estornada no cartão). Vem de importação;
	// a pessoa não lança estorno à mão, então o Build não aceita.
	Refund Type = "refund"
	// Opening (saldo inicial) também só aparece no Describe: o dinheiro que a pessoa
	// já tinha (ou a dívida que já existia) quando a conta entrou no Kova. O outro
	// lado é a conta de patrimônio ("equity"), que a pessoa nunca vê.
	Opening Type = "opening"
)

// Kind é o tipo contábil da conta (coluna accounts.kind).
type Kind string

const (
	Asset     Kind = "asset"
	Liability Kind = "liability"
	IncomeK   Kind = "income"
	ExpenseK  Kind = "expense"
	Equity    Kind = "equity"
)

// Account é o mínimo que o ledger precisa saber de uma conta.
type Account struct {
	ID        uuid.UUID
	Kind      Kind
	IsSavings bool
}

// Posting é uma linha do lançamento. Positivo = débito, negativo = crédito.
type Posting struct {
	AccountID   uuid.UUID
	AmountCents int64
}

// Erros de validação: a API devolve a mensagem pra pessoa, então são em português.
var (
	ErrInvalidType   = errors.New("tipo de lançamento inválido")
	ErrInvalidAmount = errors.New("o valor precisa ser maior que zero")
	ErrSameAccount   = errors.New("origem e destino precisam ser contas diferentes")
)

// KindError explica qual conta não serve pra qual ponta do lançamento.
type KindError struct {
	Side string // "origem" ou "destino"
	Type Type
	Got  Kind
}

func (e *KindError) Error() string {
	return fmt.Sprintf("conta de %s do tipo %q não serve para um lançamento %q", e.Side, e.Got, e.Type)
}

// Quais tipos de conta cada ponta aceita, por tipo de lançamento.
var allowed = map[Type]struct{ from, to []Kind }{
	Income:   {from: []Kind{IncomeK}, to: []Kind{Asset, Liability}},
	Expense:  {from: []Kind{Asset, Liability}, to: []Kind{ExpenseK}},
	Transfer: {from: []Kind{Asset, Liability}, to: []Kind{Asset, Liability}},
}

func contains(kinds []Kind, k Kind) bool {
	for _, x := range kinds {
		if x == k {
			return true
		}
	}
	return false
}

// Build valida o pedido e devolve as linhas do lançamento.
// A soma das linhas é sempre zero: o banco confere de novo no COMMIT.
func Build(t Type, amountCents int64, from, to Account) ([]Posting, error) {
	rule, ok := allowed[t]
	if !ok {
		return nil, ErrInvalidType
	}
	if amountCents <= 0 {
		return nil, ErrInvalidAmount
	}
	if from.ID == to.ID {
		return nil, ErrSameAccount
	}
	if !contains(rule.from, from.Kind) {
		return nil, &KindError{Side: "origem", Type: t, Got: from.Kind}
	}
	if !contains(rule.to, to.Kind) {
		return nil, &KindError{Side: "destino", Type: t, Got: to.Kind}
	}
	return []Posting{
		{AccountID: to.ID, AmountCents: amountCents},
		{AccountID: from.ID, AmountCents: -amountCents},
	}, nil
}

// Line é uma linha já gravada, com o tipo da conta (vinda do banco).
type Line struct {
	Account     Account
	AmountCents int64
}

// Summary é o lançamento traduzido de volta pro jeito da pessoa.
type Summary struct {
	Type        Type
	AmountCents int64
	From        uuid.UUID
	To          uuid.UUID
	ToSavings   bool // true = "guardei"
}

// Describe faz o caminho inverso do Build: olha as linhas e diz o que foi.
// Funciona para lançamentos de duas linhas (o que a API cria). Lançamentos
// com mais linhas (ex.: importação com taxa) voltam com ok = false.
func Describe(lines []Line) (s Summary, ok bool) {
	if len(lines) != 2 {
		return Summary{}, false
	}
	to, from := lines[0], lines[1]
	if to.AmountCents < 0 {
		to, from = from, to
	}
	if to.AmountCents <= 0 || to.AmountCents != -from.AmountCents {
		return Summary{}, false
	}

	s = Summary{
		AmountCents: to.AmountCents,
		From:        from.Account.ID,
		To:          to.Account.ID,
		ToSavings:   to.Account.IsSavings,
	}
	switch {
	case from.Account.Kind == IncomeK:
		s.Type = Income
	case to.Account.Kind == ExpenseK:
		s.Type = Expense
	case from.Account.Kind == ExpenseK && contains([]Kind{Asset, Liability}, to.Account.Kind):
		s.Type = Refund
	case from.Account.Kind == Equity || to.Account.Kind == Equity:
		s.Type = Opening
	case contains([]Kind{Asset, Liability}, from.Account.Kind) &&
		contains([]Kind{Asset, Liability}, to.Account.Kind):
		s.Type = Transfer
	default:
		return Summary{}, false
	}
	return s, true
}
