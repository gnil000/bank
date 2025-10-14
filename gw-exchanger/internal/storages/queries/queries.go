package queries

import (
	_ "embed"
	"strings"
)

//go:embed get_currency.sql
var GetCurrency string

func ToExpectQuery(query string) string {
	query = strings.ReplaceAll(query, "$", "[$]")
	query = strings.ReplaceAll(query, "(", "\\(")
	query = strings.ReplaceAll(query, ")", "\\)")
	return query
}
