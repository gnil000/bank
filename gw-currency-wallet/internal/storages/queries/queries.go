package queries

import (
	_ "embed"
	"strings"
)

//go:embed wallet/update_exchange_wallet.sql
var UpdateExchangeWallet string

//go:embed wallet/update_deposit_wallet.sql
var UpdateDepositWallet string

//go:embed wallet/update_withdraw_wallet.sql
var UpdateWithdrawWallet string

//go:embed wallet/find_wallet.sql
var FindWallet string

//go:embed wallet/get_wallets.sql
var GetWallets string

//go:embed users/save_user.sql
var SaveUser string

//go:embed users/get_user.sql
var GetUser string

//go:embed currency/get_currency.sql
var GetCurrency string

func ToExpectQuery(query string) string {
	query = strings.ReplaceAll(query, "$", "[$]")
	query = strings.ReplaceAll(query, "(", "\\(")
	query = strings.ReplaceAll(query, ")", "\\)")
	return query
}
