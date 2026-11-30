package mirror

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"financas/api/internal/ledger"
)

func day(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }

func TestFaturaPagaCasaComOsDoisLados(t *testing.T) {
	conta := Candidate{TransactionID: uuid.New(), OccurredOn: day(10), AmountCents: 101410, StatementKind: ledger.Asset}

	// A conta foi importada antes e o pagamento ficou "A classificar":
	// a linha "Pagamento recebido" da fatura casa com ele.
	got := Match(ledger.Liability, []Row{{OccurredOn: day(10), AmountCents: 101410}}, []Candidate{conta})
	if got[0].TransactionID != conta.TransactionID {
		t.Fatalf("esperava casar com o pagamento da conta, veio %+v", got)
	}

	// Ao contrário: a fatura veio antes, e a conta chega depois.
	cartao := Candidate{TransactionID: uuid.New(), OccurredOn: day(10), AmountCents: -101410, StatementKind: ledger.Liability}
	got = Match(ledger.Asset, []Row{{OccurredOn: day(11), AmountCents: -101410}}, []Candidate{cartao})
	if got[0].TransactionID != cartao.TransactionID {
		t.Fatalf("esperava casar com o pagamento da fatura, veio %+v", got)
	}
}

func TestNaoCasaValorOuDataDiferente(t *testing.T) {
	c := Candidate{TransactionID: uuid.New(), OccurredOn: day(10), AmountCents: 5000, AlreadyTransfer: true}
	rows := []Row{
		{OccurredOn: day(10), AmountCents: 5001},                  // um centavo a mais
		{OccurredOn: day(10 + WindowDays + 1), AmountCents: 5000}, // longe demais
	}
	if got := Match(ledger.Asset, rows, []Candidate{c}); len(got) != 0 {
		t.Fatalf("não devia casar nada, veio %+v", got)
	}
}

func TestPalpiteNaoCasaCompraNoCartaoComPixRecebido(t *testing.T) {
	// Pix de R$ 45,90 recebido na conta, ainda "A classificar". Uma compra de
	// R$ 45,90 no cartão no mesmo dia NÃO é o mesmo dinheiro.
	pix := Candidate{TransactionID: uuid.New(), OccurredOn: day(1), AmountCents: -4590, StatementKind: ledger.Asset}
	if got := Match(ledger.Liability, []Row{{OccurredOn: day(1), AmountCents: -4590}}, []Candidate{pix}); len(got) != 0 {
		t.Fatalf("compra no cartão não casa com Pix recebido, veio %+v", got)
	}
	// E do outro lado: crédito na conta não casa com compra que ficou a classificar na fatura.
	compra := Candidate{TransactionID: uuid.New(), OccurredOn: day(1), AmountCents: 4590, StatementKind: ledger.Liability}
	if got := Match(ledger.Asset, []Row{{OccurredOn: day(1), AmountCents: 4590}}, []Candidate{compra}); len(got) != 0 {
		t.Fatalf("entrada na conta não casa com compra no cartão, veio %+v", got)
	}
}

func TestCadaLancamentoCasaUmaVezSo(t *testing.T) {
	// Duas transferências iguais de R$ 100 no mesmo dia, e um lançamento só do outro lado:
	// a primeira casa, a segunda vira lançamento novo.
	c := Candidate{TransactionID: uuid.New(), OccurredOn: day(5), AmountCents: 10000, AlreadyTransfer: true}
	rows := []Row{{OccurredOn: day(5), AmountCents: 10000}, {OccurredOn: day(5), AmountCents: 10000}}
	got := Match(ledger.Asset, rows, []Candidate{c})
	if len(got) != 1 || got[0].TransactionID != c.TransactionID {
		t.Fatalf("esperava só a primeira linha casada, veio %+v", got)
	}
}

func TestPrefereTransferenciaEDataMaisPerto(t *testing.T) {
	longe := Candidate{TransactionID: uuid.New(), OccurredOn: day(7), AmountCents: 2000, AlreadyTransfer: true}
	perto := Candidate{TransactionID: uuid.New(), OccurredOn: day(9), AmountCents: 2000, AlreadyTransfer: true}
	palpite := Candidate{TransactionID: uuid.New(), OccurredOn: day(10), AmountCents: 2000, StatementKind: ledger.Asset}
	got := Match(ledger.Asset, []Row{{OccurredOn: day(10), AmountCents: 2000}}, []Candidate{palpite, longe, perto})
	if got[0].TransactionID != perto.TransactionID {
		t.Fatalf("esperava a transferência mais perto, veio %+v", got)
	}
}
