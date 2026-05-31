package money

import "github.com/shopspring/decimal"

const amountScale int32 = 7

func FormatAmount(amount decimal.Decimal) string {
	return amount.StringFixed(amountScale)
}
