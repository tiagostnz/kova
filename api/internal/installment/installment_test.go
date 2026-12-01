package installment

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func day(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestSplitPoeOsCentavosNaUltima(t *testing.T) {
	cases := []struct {
		total int64
		n     int
		want  []int64
	}{
		{10000, 3, []int64{3333, 3333, 3334}},
		{120000, 12, []int64{10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000, 10000}},
		{5, 2, []int64{2, 3}},
	}
	for _, c := range cases {
		got := Split(c.total, c.n)
		var sum int64
		for i, v := range got {
			sum += v
			if v != c.want[i] {
				t.Errorf("Split(%d, %d) = %v, queria %v", c.total, c.n, got, c.want)
				break
			}
		}
		if sum != c.total {
			t.Errorf("Split(%d, %d) soma %d", c.total, c.n, sum)
		}
	}
}

func TestDueDatesMesmoDiaEUltimoDiaEmMesCurto(t *testing.T) {
	got := DueDates(day("2026-12-31"), 4)
	want := []string{"2026-12-31", "2027-01-31", "2027-02-28", "2027-03-31"}
	for i, d := range got {
		if d.Format("2006-01-02") != want[i] {
			t.Fatalf("DueDates = %v, queria %v", got, want)
		}
	}
	if got := DueDates(day("2026-11-15"), 2); got[1].Format("2006-01-02") != "2026-12-15" {
		t.Errorf("2ª parcela de 15/11: %v", got[1])
	}
}

func TestMatchAchaAParcelaCerta(t *testing.T) {
	fone := func(n int, due string) Candidate {
		return Candidate{
			TransactionID: uuid.New(), OccurredOn: day(due), PurchasedOn: day("2026-10-03"),
			AmountCents: 15000, Number: n, Count: 3,
		}
	}
	p1, p2, p3 := fone(1, "2026-10-03"), fone(2, "2026-11-03"), fone(3, "2026-12-03")
	cands := []Candidate{p1, p2, p3}

	// Banco põe a data do mês da parcela.
	got := Match([]Row{{OccurredOn: day("2026-11-05"), AmountCents: 15000, Number: 2, Count: 3}}, cands)
	if got[0].TransactionID != p2.TransactionID {
		t.Errorf("data do mês: casou %v", got)
	}
	// Banco repete a data da compra em todas as parcelas.
	got = Match([]Row{{OccurredOn: day("2026-10-03"), AmountCents: 15000, Number: 3, Count: 3}}, cands)
	if got[0].TransactionID != p3.TransactionID {
		t.Errorf("data da compra: casou %v", got)
	}
	// Centavo de arredondamento em outra parcela ainda casa.
	if got := Match([]Row{{OccurredOn: day("2026-11-03"), AmountCents: 15001, Number: 2, Count: 3}}, cands); len(got) != 1 {
		t.Errorf("centavo de diferença não casou")
	}
}

func TestMatchRecusaOQueNaoEAParcela(t *testing.T) {
	c := Candidate{
		TransactionID: uuid.New(), OccurredOn: day("2026-11-03"), PurchasedOn: day("2026-10-03"),
		AmountCents: 15000, Number: 2, Count: 3,
	}
	rows := []Row{
		{OccurredOn: day("2026-11-03"), AmountCents: 15000, Number: 2, Count: 4}, // outro total de parcelas
		{OccurredOn: day("2026-11-03"), AmountCents: 15000, Number: 1, Count: 3}, // outra parcela
		{OccurredOn: day("2026-11-03"), AmountCents: 16000, Number: 2, Count: 3}, // outro valor
		{OccurredOn: day("2027-03-03"), AmountCents: 15000, Number: 2, Count: 3}, // longe demais
	}
	if got := Match(rows, []Candidate{c}); len(got) != 0 {
		t.Errorf("não devia casar nada: %v", got)
	}
}

func TestMatchCadaParcelaCasaUmaVez(t *testing.T) {
	c := Candidate{
		TransactionID: uuid.New(), OccurredOn: day("2026-11-03"), PurchasedOn: day("2026-10-03"),
		AmountCents: 15000, Number: 2, Count: 3,
	}
	row := Row{OccurredOn: day("2026-11-03"), AmountCents: 15000, Number: 2, Count: 3}
	// Duas compras iguais na fatura e só uma lançada à mão: a segunda entra normal.
	got := Match([]Row{row, row}, []Candidate{c})
	if len(got) != 1 {
		t.Errorf("casou %d linhas", len(got))
	}
}
