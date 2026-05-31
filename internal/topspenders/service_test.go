package topspenders

import (
	"context"
	"testing"
	"time"

	"github.com/frankyung/top-spenders/internal/money"
	"github.com/shopspring/decimal"
)

type fakeTransactionSource struct {
	transactions []Transaction
}

func (s fakeTransactionSource) Transactions(context.Context) ([]Transaction, error) {
	return s.transactions, nil
}

func TestGetTopSpenders(t *testing.T) {
	month := time.Date(2020, time.May, 1, 0, 0, 0, 0, time.UTC)
	source := fakeTransactionSource{
		transactions: []Transaction{
			transaction("Frank", "Yung", "frank@example.com", "CARD SPEND", "100", "GBP", "GBP", "1", time.Date(2020, time.May, 10, 0, 0, 0, 0, time.UTC), "5411"),
			transaction("Frank", "Yung", "frank@example.com", "CARD SPEND", "2", "GGM", "GBP", "50", time.Date(2020, time.May, 11, 0, 0, 0, 0, time.UTC), "5812"),
			transaction("Frank", "Yung", "frank@example.com", "CARD SPEND", "1", "GBP", "GBP", "1", time.Date(2020, time.May, 12, 0, 0, 0, 0, time.UTC), "5411"),
			transaction("Alex", "Smith", "alex@example.com", "CARD SPEND", "175", "GBP", "GGM", "50", time.Date(2020, time.May, 12, 0, 0, 0, 0, time.UTC)),
			transaction("Ignored", "Month", "ignored-month@example.com", "CARD SPEND", "999", "GBP", "GBP", "1", time.Date(2020, time.June, 1, 0, 0, 0, 0, time.UTC)),
			transaction("Ignored", "Type", "ignored-type@example.com", "BUY GOLD", "999", "GBP", "GBP", "1", time.Date(2020, time.May, 1, 0, 0, 0, 0, time.UTC)),
		},
	}

	service := NewService(source)

	spenders, err := service.GetTopSpenders(context.Background(), month, 5)
	if err != nil {
		t.Fatalf("GetTopSpenders() error = %v", err)
	}

	if got, want := len(spenders), 2; got != want {
		t.Fatalf("len(spenders) = %d, want %d", got, want)
	}

	if got, want := spenders[0].Email, "frank@example.com"; got != want {
		t.Errorf("top spender email = %q, want %q", got, want)
	}
	if got, want := spenders[0].Rank, 1; got != want {
		t.Errorf("top spender rank = %d, want %d", got, want)
	}
	if got, want := spenders[0].TotalSpendGBP, decimal.NewFromInt(201); !got.Equal(want) {
		t.Errorf("top spender total = %s, want %s", got, want)
	}
	if got, want := spenders[0].FormattedSpendGBP, money.FormatAmount(decimal.NewFromInt(201)); got != want {
		t.Errorf("top spender formatted total = %q, want %q", got, want)
	}
	if got, want := spenders[0].TransactionCount, 3; got != want {
		t.Errorf("top spender transaction count = %d, want %d", got, want)
	}
	if got, want := spenders[0].MerchantCodes, []string{"5411", "5812"}; !equalStrings(got, want) {
		t.Errorf("top spender merchant codes = %v, want %v", got, want)
	}
	if got, want := spenders[0].Month, "2020-05"; got != want {
		t.Errorf("top spender month = %q, want %q", got, want)
	}

	if got, want := spenders[1].Email, "alex@example.com"; got != want {
		t.Errorf("second spender email = %q, want %q", got, want)
	}
	if got, want := spenders[1].TotalSpendGBP, decimal.NewFromInt(175); !got.Equal(want) {
		t.Errorf("second spender total = %s, want %s", got, want)
	}
}

func TestGetTopSpendersDefaultsToTopFive(t *testing.T) {
	month := time.Date(2020, time.May, 1, 0, 0, 0, 0, time.UTC)
	transactions := []Transaction{}
	for i := 0; i < 6; i++ {
		transactions = append(transactions, transaction("First", "Last", string(rune('a'+i))+"@example.com", "CARD SPEND", decimal.NewFromInt(int64(i+1)).String(), "GBP", "GBP", "1", month))
	}

	service := NewService(fakeTransactionSource{transactions: transactions})

	spenders, err := service.GetTopSpenders(context.Background(), month, 0)
	if err != nil {
		t.Fatalf("GetTopSpenders() error = %v", err)
	}

	if got, want := len(spenders), 5; got != want {
		t.Fatalf("len(spenders) = %d, want %d", got, want)
	}
	if got, want := spenders[0].Email, "f@example.com"; got != want {
		t.Errorf("top spender email = %q, want %q", got, want)
	}
}

func transaction(firstName, lastName, email, description string, amount string, fromCurrency, toCurrency string, rate string, date time.Time, merchantCodes ...string) Transaction {
	merchantCode := "1234"
	if len(merchantCodes) > 0 {
		merchantCode = merchantCodes[0]
	}

	return Transaction{
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		Description:  description,
		MerchantCode: merchantCode,
		Amount:       decimal.RequireFromString(amount),
		FromCurrency: fromCurrency,
		ToCurrency:   toCurrency,
		Rate:         decimal.RequireFromString(rate),
		Date:         date,
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
