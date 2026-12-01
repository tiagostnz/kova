// Package installment tem as regras da compra parcelada no cartão, sem banco:
// dividir o valor, dar a data de cada parcela e reconhecer, numa fatura importada,
// a linha "Parcela 2/3" que é uma parcela já lançada à mão.
package installment

import (
	"time"

	"github.com/google/uuid"
)

// Quantas parcelas uma compra pode ter. Cartão no Brasil costuma ir até 12x ou 24x;
// 48 cobre os casos raros sem virar financiamento.
const (
	MinCount = 2
	MaxCount = 48
)

// Split divide o total em n parcelas iguais. Os centavos que sobram vão na última,
// pra soma bater exatamente com o total (R$ 100,00 em 3x = 33,33 + 33,33 + 33,34).
func Split(totalCents int64, n int) []int64 {
	each := totalCents / int64(n)
	out := make([]int64, n)
	for i := range out {
		out[i] = each
	}
	out[n-1] += totalCents - each*int64(n)
	return out
}

// DueDates dá a data de cada parcela: a 1ª no dia da compra, as outras no mesmo dia
// dos meses seguintes. Em mês mais curto cai no último dia (compra no dia 31 tem
// parcela em 28/02), sem escorregar pro mês seguinte como o AddDate faria.
func DueDates(first time.Time, n int) []time.Time {
	y, m, d := first.Date()
	out := make([]time.Time, n)
	for i := range out {
		month := time.Date(y, m+time.Month(i), 1, 0, 0, 0, 0, time.UTC)
		last := month.AddDate(0, 1, -1).Day()
		out[i] = time.Date(month.Year(), month.Month(), min(d, last), 0, 0, 0, 0, time.UTC)
	}
	return out
}

// Janelas de data pra reconhecer a parcela na fatura. Não se sabe ao certo que data
// o banco põe numa parcela: a do mês em que ela caiu ou a da compra. Então vale as
// duas: até WindowDays da data prevista da parcela, ou até PurchaseWindowDays da
// data da compra.
const (
	WindowDays         = 40
	PurchaseWindowDays = 3
)

// Row é uma linha nova da fatura que diz "Parcela n/N".
type Row struct {
	OccurredOn  time.Time
	AmountCents int64 // valor da parcela, positivo
	Number      int
	Count       int
}

// Candidate é uma parcela lançada à mão, neste cartão, ainda não vista na fatura.
type Candidate struct {
	TransactionID uuid.UUID
	OccurredOn    time.Time // data prevista da parcela
	PurchasedOn   time.Time // data da compra (1ª parcela)
	AmountCents   int64     // valor da parcela, positivo
	Number        int
	Count         int
}

// Match devolve, por índice da linha, a parcela com que ela casa. Cada parcela casa
// com uma linha só. Precisa ter o mesmo número e o mesmo total de parcelas, e o
// valor pode diferir só pelo arredondamento (até 1 centavo por parcela: o banco pode
// pôr o centavo que sobra em outra parcela). Na dúvida, fica com o valor mais perto
// e depois com a data mais perto.
func Match(rows []Row, candidates []Candidate) map[int]Candidate {
	used := make([]bool, len(candidates))
	out := map[int]Candidate{}
	for i, row := range rows {
		best := -1
		for j, c := range candidates {
			if used[j] || !fits(row, c) {
				continue
			}
			if best == -1 || better(row, c, candidates[best]) {
				best = j
			}
		}
		if best >= 0 {
			used[best] = true
			out[i] = candidates[best]
		}
	}
	return out
}

func fits(row Row, c Candidate) bool {
	if row.Number != c.Number || row.Count != c.Count {
		return false
	}
	if abs(row.AmountCents-c.AmountCents) > int64(c.Count) {
		return false
	}
	return daysApart(row.OccurredOn, c.OccurredOn) <= WindowDays ||
		daysApart(row.OccurredOn, c.PurchasedOn) <= PurchaseWindowDays
}

func better(row Row, a, b Candidate) bool {
	da, db := abs(row.AmountCents-a.AmountCents), abs(row.AmountCents-b.AmountCents)
	if da != db {
		return da < db
	}
	return distance(row, a) < distance(row, b)
}

// distance é a data mais perto das duas que valem (parcela ou compra).
func distance(row Row, c Candidate) int {
	return min(daysApart(row.OccurredOn, c.OccurredOn), daysApart(row.OccurredOn, c.PurchasedOn))
}

func daysApart(a, b time.Time) int {
	d := int(a.Sub(b).Hours() / 24)
	if d < 0 {
		return -d
	}
	return d
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
