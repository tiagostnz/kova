package ledger

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func acc(k Kind) Account { return Account{ID: uuid.New(), Kind: k} }

func sum(ps []Posting) int64 {
	var s int64
	for _, p := range ps {
		s += p.AmountCents
	}
	return s
}

func TestBuildMontaDuasLinhasQueFecham(t *testing.T) {
	nubank, salario, comida, cartao := acc(Asset), acc(IncomeK), acc(ExpenseK), acc(Liability)
	caixinha := Account{ID: uuid.New(), Kind: Asset, IsSavings: true}

	casos := []struct {
		nome     string
		tipo     Type
		from, to Account
	}{
		{"salário entrou no Nubank", Income, salario, nubank},
		{"almoço saiu do Nubank", Expense, nubank, comida},
		{"compra no cartão", Expense, cartao, comida},
		{"guardei na caixinha", Transfer, nubank, caixinha},
		{"paguei a fatura", Transfer, nubank, cartao},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ps, err := Build(c.tipo, 3000, c.from, c.to)
			if err != nil {
				t.Fatal(err)
			}
			if len(ps) != 2 || sum(ps) != 0 {
				t.Fatalf("esperava 2 linhas somando 0, veio %+v", ps)
			}
			if ps[0].AccountID != c.to.ID || ps[0].AmountCents != 3000 {
				t.Fatalf("destino deveria receber +3000, veio %+v", ps[0])
			}
			if ps[1].AccountID != c.from.ID || ps[1].AmountCents != -3000 {
				t.Fatalf("origem deveria perder 3000, veio %+v", ps[1])
			}
		})
	}
}

func TestBuildRecusaCombinacoesSemSentido(t *testing.T) {
	nubank, salario, comida, patrimonio := acc(Asset), acc(IncomeK), acc(ExpenseK), acc(Equity)

	casos := []struct {
		nome     string
		tipo     Type
		from, to Account
	}{
		{"gasto indo pra conta de salário", Expense, nubank, salario},
		{"entrada vindo de uma despesa", Income, comida, nubank},
		{"transferência pra categoria", Transfer, nubank, comida},
		{"mexer no patrimônio pela API", Transfer, patrimonio, nubank},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := Build(c.tipo, 3000, c.from, c.to)
			var kindErr *KindError
			if !errors.As(err, &kindErr) {
				t.Fatalf("esperava KindError, veio %v", err)
			}
		})
	}
}

func TestBuildRecusaValorETipoInvalidos(t *testing.T) {
	nubank, comida := acc(Asset), acc(ExpenseK)

	if _, err := Build(Expense, 0, nubank, comida); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("valor zero: esperava ErrInvalidAmount, veio %v", err)
	}
	if _, err := Build(Expense, -500, nubank, comida); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("valor negativo: esperava ErrInvalidAmount, veio %v", err)
	}
	if _, err := Build("gift", 500, nubank, comida); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("tipo desconhecido: esperava ErrInvalidType, veio %v", err)
	}
	if _, err := Build(Transfer, 500, nubank, nubank); !errors.Is(err, ErrSameAccount) {
		t.Fatalf("mesma conta: esperava ErrSameAccount, veio %v", err)
	}
}

func TestDescribeDesfazOBuild(t *testing.T) {
	nubank, salario, comida := acc(Asset), acc(IncomeK), acc(ExpenseK)
	caixinha := Account{ID: uuid.New(), Kind: Asset, IsSavings: true}
	contas := map[uuid.UUID]Account{nubank.ID: nubank, salario.ID: salario, comida.ID: comida, caixinha.ID: caixinha}

	casos := []struct {
		tipo     Type
		from, to Account
		guardei  bool
	}{
		{Income, salario, nubank, false},
		{Expense, nubank, comida, false},
		{Transfer, nubank, caixinha, true},
	}
	for _, c := range casos {
		ps, err := Build(c.tipo, 4550, c.from, c.to)
		if err != nil {
			t.Fatal(err)
		}
		// Simula o banco devolvendo as linhas em ordem trocada.
		lines := []Line{
			{Account: contas[ps[1].AccountID], AmountCents: ps[1].AmountCents},
			{Account: contas[ps[0].AccountID], AmountCents: ps[0].AmountCents},
		}
		s, ok := Describe(lines)
		if !ok {
			t.Fatalf("%s: Describe não reconheceu", c.tipo)
		}
		if s.Type != c.tipo || s.AmountCents != 4550 || s.From != c.from.ID || s.To != c.to.ID || s.ToSavings != c.guardei {
			t.Fatalf("%s: resumo errado %+v", c.tipo, s)
		}
	}
}

func TestDescribeIgnoraLancamentosComplexos(t *testing.T) {
	nubank, comida, taxa := acc(Asset), acc(ExpenseK), acc(ExpenseK)
	tres := []Line{
		{Account: comida, AmountCents: 3000},
		{Account: taxa, AmountCents: 100},
		{Account: nubank, AmountCents: -3100},
	}
	if _, ok := Describe(tres); ok {
		t.Fatal("lançamento de 3 linhas não deveria virar resumo simples")
	}
}

func TestDescribeSaldoInicialEEstorno(t *testing.T) {
	nubank, cartao, patrimonio, comida := acc(Asset), acc(Liability), acc(Equity), acc(ExpenseK)

	// Dinheiro que já existia: patrimônio -> Nubank.
	s, ok := Describe([]Line{{Account: nubank, AmountCents: 82000}, {Account: patrimonio, AmountCents: -82000}})
	if !ok || s.Type != Opening || s.To != nubank.ID || s.AmountCents != 82000 {
		t.Errorf("saldo inicial de conta: %+v %v", s, ok)
	}
	// Dívida que já existia: cartão -> patrimônio.
	s, ok = Describe([]Line{{Account: cartao, AmountCents: -40000}, {Account: patrimonio, AmountCents: 40000}})
	if !ok || s.Type != Opening || s.From != cartao.ID || s.AmountCents != 40000 {
		t.Errorf("saldo inicial de cartão: %+v %v", s, ok)
	}
	// Estorno: gasto -> cartão.
	s, ok = Describe([]Line{{Account: cartao, AmountCents: 1250}, {Account: comida, AmountCents: -1250}})
	if !ok || s.Type != Refund || s.From != comida.ID {
		t.Errorf("estorno: %+v %v", s, ok)
	}
}
