package importer

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// Os arquivos em testdata/ são inventados: mesmo formato do Nubank, nenhum dado real.

func parseFile(t *testing.T, name string) (Layout, []Row) {
	t.Helper()
	f, err := os.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	layout, rows, err := Parse(f)
	if err != nil {
		t.Fatalf("Parse(%s): %v", name, err)
	}
	return layout, rows
}

func TestNubankConta(t *testing.T) {
	layout, rows := parseFile(t, "nubank-conta.csv")
	if layout != NubankConta {
		t.Fatalf("layout = %s", layout)
	}
	if len(rows) != 4 {
		t.Fatalf("%d linhas, esperava 4", len(rows))
	}

	salario := rows[0]
	if salario.AmountCents != 250000 || salario.OccurredOn.Format("2006-01-02") != "2026-11-05" {
		t.Errorf("salário errado: %+v", salario)
	}
	if salario.Key != "nubank-conta:6721a1b0-0000-4000-8000-000000000001" {
		t.Errorf("chave = %q", salario.Key)
	}
	if rows[1].AmountCents != -3290 {
		t.Errorf("débito deveria sair negativo da conta: %d", rows[1].AmountCents)
	}

	// LGPD: nada de CPF, agência ou conta de terceiros na descrição.
	pix := rows[2].Description
	for _, leak := range []string{"123.456", "•", "Agência", "9876543"} {
		if strings.Contains(pix, leak) {
			t.Errorf("descrição ainda tem %q: %q", leak, pix)
		}
	}
	if pix != "Transferência enviada pelo Pix - MARIA EXEMPLO - NU PAGAMENTOS - IP (0260)" {
		t.Errorf("descrição limpa = %q", pix)
	}
	// CNPJ é de empresa (não é dado pessoal) e o hífen dele não é separador.
	if salario.Description != "Transferência recebida pelo Pix - EMPRESA EXEMPLO LTDA - 12.345.678/0001-90 - BANCO EXEMPLO S.A. (0999)" {
		t.Errorf("descrição do salário = %q", salario.Description)
	}
}

func TestCleanMantemHifenColado(t *testing.T) {
	if got := Clean("Wi-Fi do Café -  - Loja"); got != "Wi-Fi do Café - Loja" {
		t.Errorf("Clean = %q", got)
	}
}

func TestNubankCartao(t *testing.T) {
	layout, rows := parseFile(t, "nubank-cartao.csv")
	if layout != NubankCartao {
		t.Fatalf("layout = %s", layout)
	}
	if len(rows) != 7 {
		t.Fatalf("%d linhas, esperava 7", len(rows))
	}

	// Compra (positiva na fatura) vira dívida: negativa na conta do cartão.
	if rows[0].AmountCents != -4590 {
		t.Errorf("compra = %d, esperava -4590", rows[0].AmountCents)
	}
	// Estorno e pagamento (negativos na fatura) diminuem a dívida.
	if rows[5].AmountCents != 1250 || rows[6].AmountCents != 101410 {
		t.Errorf("estorno/pagamento = %d/%d", rows[5].AmountCents, rows[6].AmountCents)
	}

	// Dois cafés iguais no mesmo dia: chaves diferentes.
	if rows[2].Key == rows[3].Key {
		t.Error("compras idênticas no mesmo dia ganharam a mesma chave")
	}

	// A mesma fatura lida de novo gera exatamente as mesmas chaves.
	_, again := parseFile(t, "nubank-cartao.csv")
	for i := range rows {
		if rows[i].Key != again[i].Key {
			t.Fatalf("chave da linha %d mudou entre leituras", i)
		}
	}
}

func TestChaveDoCartaoNaoDependeDoRestoDoArquivo(t *testing.T) {
	// Exportações diferentes (períodos que se sobrepõem) têm que concordar na chave
	// da mesma compra, senão importar de novo duplicaria.
	full := "date,title,amount\n2026-11-01,Mercado,10.00\n2026-11-02,Cafe,8.00\n"
	partial := "date,title,amount\n2026-11-02,Cafe,8.00\n"
	_, a, err := Parse(strings.NewReader(full))
	if err != nil {
		t.Fatal(err)
	}
	_, b, err := Parse(strings.NewReader(partial))
	if err != nil {
		t.Fatal(err)
	}
	if a[1].Key != b[0].Key {
		t.Error("a mesma compra ganhou chaves diferentes em arquivos diferentes")
	}
}

func TestFormatosRecusados(t *testing.T) {
	cases := map[string]struct {
		in   string
		want error
	}{
		"cabeçalho desconhecido": {"foo,bar\n1,2\n", ErrUnknownFormat},
		"só cabeçalho":           {"date,title,amount\n", ErrEmpty},
		"vazio":                  {"", ErrUnknownFormat},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Parse(strings.NewReader(c.in)); !errors.Is(err, c.want) {
				t.Fatalf("erro = %v, esperava %v", err, c.want)
			}
		})
	}

	_, _, err := Parse(strings.NewReader("date,title,amount\n2026-11-01,X,abc\n"))
	var le *LineError
	if !errors.As(err, &le) || le.Line != 2 {
		t.Fatalf("valor inválido: erro = %v, esperava LineError na linha 2", err)
	}
}

func TestParseCents(t *testing.T) {
	ok := map[string]int64{
		"32.90": 3290, "-32.9": -3290, "1234": 123400, "1.234,56": 123456,
		"R$ 1.234,56": 123456, "-0,01": -1, "+5": 500, "0.5": 50,
	}
	for in, want := range ok {
		if got, err := ParseCents(in); err != nil || got != want {
			t.Errorf("ParseCents(%q) = %d, %v; esperava %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "1.234", "0", "1,234,5", "12.345.678"} {
		if got, err := ParseCents(in); err == nil {
			t.Errorf("ParseCents(%q) = %d, esperava erro", in, got)
		}
	}
}

func TestMatchKey(t *testing.T) {
	a := MatchKey("IFOOD *Restaurante Sabor 123 - Parcela 2/3")
	b := MatchKey("Ifood *Restaurante Sabor 77")
	if a != b || a != "ifood restaurante sabor" {
		t.Errorf("chaves diferentes: %q / %q", a, b)
	}
	if MatchKey("Pão de Açúcar") != "pao de acucar" {
		t.Errorf("acento: %q", MatchKey("Pão de Açúcar"))
	}
}

func TestInstallmentOf(t *testing.T) {
	cases := []struct {
		in       string
		n, count int
		ok       bool
	}{
		{"Loja Fone - Parcela 2/3", 2, 3, true},
		{"MAGALU PARCELA 10 / 12", 10, 12, true},
		{"Ifood *Restaurante Sabor", 0, 0, false},
		{"Loja - Parcela 4/3", 0, 0, false},
		{"Loja - Parcela 0/3", 0, 0, false},
	}
	for _, c := range cases {
		n, count, ok := InstallmentOf(c.in)
		if n != c.n || count != c.count || ok != c.ok {
			t.Errorf("InstallmentOf(%q) = %d, %d, %v", c.in, n, count, ok)
		}
	}
}
