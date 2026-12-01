// Package importer lê extratos exportados pelos bancos e devolve linhas
// normalizadas, prontas pra virar lançamentos no ledger.
//
// Cada linha sai com:
//   - o valor do ponto de vista da CONTA importada (negativo = saiu dela);
//   - uma chave estável (Key) que identifica a mesma transação em qualquer
//     exportação futura, pra importar de novo sem duplicar;
//   - a descrição limpa de dados pessoais de terceiros (CPF, agência, conta).
//
// Formatos aceitos hoje (detectados pelo cabeçalho):
//   - Nubank conta:  Data,Valor,Identificador,Descrição   (data dd/mm/aaaa, valor com sinal)
//   - Nubank cartão: date,title,amount                    (data aaaa-mm-dd, compra positiva)
package importer

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

type Layout string

const (
	NubankConta  Layout = "nubank_conta"
	NubankCartao Layout = "nubank_cartao"
)

// MaxRows limita o tamanho de um extrato. Um ano de conta movimentada fica
// bem abaixo disso; muito acima, provavelmente é o arquivo errado.
const MaxRows = 5000

type Row struct {
	Line        int       // linha no arquivo (pra mensagens de erro)
	Key         string    // estável entre exportações; ver keyFor
	OccurredOn  time.Time // só a data, em UTC
	Description string    // já limpa (ver Clean)
	MatchKey    string    // forma "achatada" da descrição, pra sugerir categoria
	AmountCents int64     // do ponto de vista da conta importada
	// Compra parcelada na fatura ("Parcela 2/3"): 2 e 3. Zero quando não é parcela.
	InstallmentNumber int
	InstallmentCount  int
}

var (
	ErrUnknownFormat = errors.New("formato de extrato não reconhecido (aceitamos o CSV da conta e o da fatura do Nubank)")
	ErrEmpty         = errors.New("o extrato não tem nenhum lançamento")
	ErrTooManyRows   = fmt.Errorf("extrato grande demais (máximo de %d lançamentos)", MaxRows)
)

// LineError aponta a linha do arquivo que não deu pra ler.
type LineError struct {
	Line int
	Msg  string
}

func (e *LineError) Error() string { return fmt.Sprintf("linha %d: %s", e.Line, e.Msg) }

// Parse detecta o formato pelo cabeçalho e lê todas as linhas.
func Parse(r io.Reader) (Layout, []Row, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", nil, err
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")) // BOM do Excel

	first, _, _ := bufio.NewReader(bytes.NewReader(data)).ReadLine()
	cr := csv.NewReader(bytes.NewReader(data))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.TrimLeadingSpace = true
	if strings.Count(string(first), ";") > strings.Count(string(first), ",") {
		cr.Comma = ';'
	}

	records, err := cr.ReadAll()
	if err != nil {
		return "", nil, fmt.Errorf("não deu pra ler o CSV: %w", err)
	}
	if len(records) == 0 {
		return "", nil, ErrUnknownFormat
	}

	header := make([]string, len(records[0]))
	for i, h := range records[0] {
		header[i] = fold(h)
	}
	body := records[1:]
	if len(body) > MaxRows {
		return "", nil, ErrTooManyRows
	}

	var (
		layout Layout
		rows   []Row
	)
	switch {
	case hasColumns(header, "data", "valor", "identificador", "descricao"):
		layout = NubankConta
		rows, err = parseConta(index(header), body)
	case hasColumns(header, "date", "title", "amount"):
		layout = NubankCartao
		rows, err = parseCartao(index(header), body)
	default:
		return "", nil, ErrUnknownFormat
	}
	if err != nil {
		return "", nil, err
	}
	if len(rows) == 0 {
		return "", nil, ErrEmpty
	}
	return layout, rows, nil
}

// Conta: o próprio Nubank dá um identificador único por transação.
func parseConta(col map[string]int, body [][]string) ([]Row, error) {
	rows := make([]Row, 0, len(body))
	for i, rec := range body {
		line := i + 2 // +1 do cabeçalho, +1 porque linha começa em 1
		if blank(rec) {
			continue
		}
		get := func(name string) string { return field(rec, col[name]) }

		day, err := parseDate(get("data"))
		if err != nil {
			return nil, &LineError{line, err.Error()}
		}
		cents, err := ParseCents(get("valor"))
		if err != nil {
			return nil, &LineError{line, err.Error()}
		}
		id := strings.TrimSpace(get("identificador"))
		if id == "" {
			return nil, &LineError{line, "sem identificador"}
		}
		desc := Clean(get("descricao"))
		rows = append(rows, Row{
			Line: line, Key: "nubank-conta:" + id, OccurredOn: day,
			Description: desc, MatchKey: MatchKey(desc), AmountCents: cents,
		})
	}
	return rows, nil
}

// Cartão: não tem identificador, então a chave é um hash dos dados da linha.
// Duas compras idênticas no mesmo dia (dois cafés de R$ 8) se diferenciam
// pela ordem em que aparecem: a 1ª e a 2ª ocorrência viram chaves diferentes,
// e numa exportação futura que contenha as duas, as chaves se repetem.
func parseCartao(col map[string]int, body [][]string) ([]Row, error) {
	rows := make([]Row, 0, len(body))
	seen := map[string]int{}
	for i, rec := range body {
		line := i + 2
		if blank(rec) {
			continue
		}
		get := func(name string) string { return field(rec, col[name]) }

		day, err := parseDate(get("date"))
		if err != nil {
			return nil, &LineError{line, err.Error()}
		}
		cents, err := ParseCents(get("amount"))
		if err != nil {
			return nil, &LineError{line, err.Error()}
		}
		raw := strings.TrimSpace(get("title"))
		desc := Clean(raw)

		base := fmt.Sprintf("%s|%s|%d", day.Format("2006-01-02"), raw, cents)
		seen[base]++
		sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d", base, seen[base])))

		row := Row{
			Line: line, Key: "nubank-cartao:" + hex.EncodeToString(sum[:16]), OccurredOn: day,
			Description: desc, MatchKey: MatchKey(desc),
			// Na fatura a compra vem positiva; pra conta do cartão ela é dívida (negativa).
			AmountCents: -cents,
		}
		row.InstallmentNumber, row.InstallmentCount, _ = InstallmentOf(desc)
		rows = append(rows, row)
	}
	return rows, nil
}

func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"02/01/2006", "2006-01-02"} {
		if d, err := time.Parse(layout, s); err == nil {
			return d, nil
		}
	}
	return time.Time{}, fmt.Errorf("data inválida %q", s)
}

func hasColumns(header []string, names ...string) bool {
	idx := index(header)
	for _, n := range names {
		if _, ok := idx[n]; !ok {
			return false
		}
	}
	return true
}

func index(header []string) map[string]int {
	m := make(map[string]int, len(header))
	for i, h := range header {
		m[h] = i
	}
	return m
}

func field(rec []string, i int) string {
	if i < len(rec) {
		return rec[i]
	}
	return ""
}

func blank(rec []string) bool {
	for _, f := range rec {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}
