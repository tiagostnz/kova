// Package mirror acha, numa importação, as linhas que são o MESMO dinheiro de um
// lançamento que já veio de outro extrato.
//
// Exemplo: pagar a fatura aparece no extrato da conta (−R$ 1.014,10) e na fatura
// do cartão (+R$ 1.014,10). Se as duas linhas virassem lançamentos, a conta perderia
// o dinheiro duas vezes. Então a segunda linha é "casada" com o lançamento da
// primeira em vez de criar outro.
//
// Função pura (sem banco): a API busca os candidatos e esta regra escolhe.
package mirror

import (
	"time"

	"github.com/google/uuid"

	"financas/api/internal/ledger"
)

// WindowDays é a diferença máxima de datas entre os dois lados. O Nubank costuma
// mostrar o pagamento no mesmo dia nos dois extratos; 3 dias cobre fim de semana
// e transferência entre bancos que compensa no dia útil seguinte.
const WindowDays = 3

// Row é uma linha nova do extrato que está sendo importado.
type Row struct {
	OccurredOn  time.Time
	AmountCents int64 // do ponto de vista da conta importada
}

// Candidate é um lançamento de outro extrato que pode ser o mesmo dinheiro.
type Candidate struct {
	TransactionID uuid.UUID
	OccurredOn    time.Time
	// O valor que a linha deste extrato teria que ter (o inverso do outro extrato).
	AmountCents int64
	// true: a pessoa já disse que foi transferência pra esta conta (casamento certo).
	// false: o outro lado ainda está "A classificar" (casamento provável).
	AlreadyTransfer bool
	// Tipo da conta do outro extrato (conta ou cartão).
	StatementKind ledger.Kind
}

// Match devolve, por índice da linha, o lançamento com que ela casa. Cada
// lançamento casa com uma linha só. Rows na ordem do arquivo; candidates em
// qualquer ordem estável (empate fica com o primeiro).
//
// Preferência: o que já é transferência pra esta conta vem antes do que está
// "A classificar"; depois, a data mais perto.
func Match(importedKind ledger.Kind, rows []Row, candidates []Candidate) map[int]Candidate {
	used := make([]bool, len(candidates))
	out := map[int]Candidate{}
	for i, row := range rows {
		best := -1
		for j, c := range candidates {
			if used[j] || !fits(importedKind, row, c) {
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

func fits(importedKind ledger.Kind, row Row, c Candidate) bool {
	if row.AmountCents != c.AmountCents || daysApart(row.OccurredOn, c.OccurredOn) > WindowDays {
		return false
	}
	if c.AlreadyTransfer {
		return true
	}
	// "A classificar" é palpite, então só no sentido que faz sentido entre suas
	// contas: com cartão no meio, o cartão é o lado que RECEBE (pagamento da fatura).
	// Sem isso, uma compra de R$ 45,90 no cartão casaria com um Pix de R$ 45,90
	// recebido na conta no mesmo dia.
	if importedKind == ledger.Liability && row.AmountCents < 0 {
		return false
	}
	if c.StatementKind == ledger.Liability && row.AmountCents > 0 {
		return false
	}
	return true
}

func better(row Row, a, b Candidate) bool {
	if a.AlreadyTransfer != b.AlreadyTransfer {
		return a.AlreadyTransfer
	}
	return daysApart(row.OccurredOn, a.OccurredOn) < daysApart(row.OccurredOn, b.OccurredOn)
}

func daysApart(a, b time.Time) int {
	d := int(a.Sub(b).Hours() / 24)
	if d < 0 {
		return -d
	}
	return d
}
