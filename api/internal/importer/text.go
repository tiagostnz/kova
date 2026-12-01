package importer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ParseCents lê um valor em reais sem passar por float (float erra centavo).
// Aceita "32.90", "-32.9", "1234", "1.234,56" e "R$ 1.234,56".
func ParseCents(s string) (int64, error) {
	orig := s
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "R$")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, fmt.Errorf("valor vazio")
	}

	neg := false
	if s[0] == '-' || s[0] == '+' {
		neg = s[0] == '-'
		s = s[1:]
	}

	// Com vírgula, é formato brasileiro: ponto separa milhar, vírgula os centavos.
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	}

	whole, frac, _ := strings.Cut(s, ".")
	if len(frac) > 2 || whole == "" && frac == "" {
		return 0, fmt.Errorf("valor inválido %q", orig)
	}
	frac = (frac + "00")[:2]

	reais, err := strconv.ParseInt(nonEmpty(whole), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido %q", orig)
	}
	cents, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido %q", orig)
	}
	v := reais*100 + cents
	if v == 0 {
		return 0, fmt.Errorf("valor zerado")
	}
	if neg {
		v = -v
	}
	return v, nil
}

func nonEmpty(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

var (
	// CPF inteiro ou mascarado do jeito que os bancos mostram (•••.123.456-•• / ***.123.456-**).
	cpfPattern = regexp.MustCompile(`(?:[•*]{3}|\d{3})\.\d{3}\.\d{3}-(?:[•*]{2}|\d{2})`)
	// "Agência: 0001 Conta: 12345-6" e variações.
	bankAccountPattern = regexp.MustCompile(`(?i)ag[êe]ncia:?\s*\d+[\d-]*\s*(?:conta:?\s*[\d.-]+)?`)
	// Separador " - " (com espaço de pelo menos um lado). Hífen colado, como em
	// CNPJ "0001-90" ou "Wi-Fi", não é separador e fica como está.
	separators = regexp.MustCompile(`(?:\s+-\s*|\s*-\s+)+`)
	spaces     = regexp.MustCompile(`\s+`)
)

// Clean tira da descrição o que é dado pessoal de outra pessoa (CPF, agência,
// número de conta). O extrato do Nubank traz isso em todo Pix; o Kova não
// precisa e, pela LGPD, não deve guardar.
func Clean(s string) string {
	s = cpfPattern.ReplaceAllString(s, "")
	s = bankAccountPattern.ReplaceAllString(s, "")
	s = spaces.ReplaceAllString(s, " ")
	s = separators.ReplaceAllString(s, " - ")
	s = strings.Trim(s, " -")
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200])
	}
	return s
}

var (
	installment      = regexp.MustCompile(`parcela\s*\d+\s*/\s*\d+`)
	installmentParts = regexp.MustCompile(`(?i)parcela\s*(\d{1,3})\s*/\s*(\d{1,3})`)
	notLetters       = regexp.MustCompile(`[^a-z]+`)
)

// InstallmentOf lê o "Parcela 2/3" que a fatura põe na descrição de compra
// parcelada. ok = false se não tem, ou se os números não fazem sentido (0/3, 4/3).
func InstallmentOf(desc string) (number, count int, ok bool) {
	m := installmentParts.FindStringSubmatch(desc)
	if m == nil {
		return 0, 0, false
	}
	number, _ = strconv.Atoi(m[1])
	count, _ = strconv.Atoi(m[2])
	if number < 1 || count < 2 || number > count {
		return 0, 0, false
	}
	return number, count, true
}

// MatchKey "achata" a descrição pra reconhecer o mesmo estabelecimento em
// meses diferentes: "IFOOD *Rest. Sabor 123 - Parcela 2/3" e "Ifood *Rest Sabor 77"
// viram a mesma chave. É com ela que a importação sugere a categoria que você
// já usou antes.
func MatchKey(desc string) string {
	s := strings.ToLower(fold(desc))
	s = installment.ReplaceAllString(s, " ")
	s = notLetters.ReplaceAllString(s, " ")
	return strings.TrimSpace(spaces.ReplaceAllString(s, " "))
}

// fold tira acento e espaço das pontas: "Descrição " vira "descricao".
func fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		out = s
	}
	return strings.ToLower(strings.TrimSpace(out))
}
