package topspenders

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/frankyung/top-spenders/internal/money"
	"github.com/shopspring/decimal"
)

const (
	cardSpendDescription = "CARD SPEND"
	defaultLimit         = 5
)

type Transaction struct {
	FirstName    string
	LastName     string
	Email        string
	Description  string
	MerchantCode string
	Amount       decimal.Decimal
	FromCurrency string
	ToCurrency   string
	Rate         decimal.Decimal
	Date         time.Time
}

type TransactionSource interface {
	Transactions(ctx context.Context) ([]Transaction, error)
}

type Service struct {
	source TransactionSource
}

func NewService(source TransactionSource) *Service {
	return &Service{
		source: source,
	}
}

type Spender struct {
	Rank              int             `json:"rank"`
	FirstName         string          `json:"firstName"`
	LastName          string          `json:"lastName"`
	Email             string          `json:"email"`
	MerchantCodes     []string        `json:"merchantCodes"`
	TotalSpendGBP     decimal.Decimal `json:"totalSpendGBPRaw"`
	FormattedSpendGBP string          `json:"formattedSpendGBP"`
	TransactionCount  int             `json:"transactionCount"`
	Month             string          `json:"month"`
}

func (s *Service) GetTopSpenders(ctx context.Context, month time.Time, limit int) ([]Spender, error) {
	transactions, err := s.source.Transactions(ctx)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = defaultLimit
	}

	spenders := map[string]*Spender{}
	merchantCodesByEmail := map[string]map[string]struct{}{} // using struct{} for de-dup
	monthKey := month.Format("2006-01")

	// Iterate over all transactions
	for _, transaction := range transactions {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// CARD SPEND transactions on given month only
		if !isCardSpendForMonth(transaction, month) {
			continue
		}

		// Convert the amount to GBP
		spendGBP, err := spendAmountInGBP(transaction)
		if err != nil {
			return nil, err
		}

		email := strings.ToLower(transaction.Email)
		spender, ok := spenders[email]
		if !ok {
			// Create a new spender
			spender = newSpender(transaction, monthKey)
			spenders[email] = spender
		}

		addMerchantCode(spender, merchantCodesByEmail, email, transaction.MerchantCode)
		spender.TotalSpendGBP = spender.TotalSpendGBP.Add(spendGBP)
		spender.TransactionCount++
	}

	results := make([]Spender, 0, len(spenders))
	// Convert the map to a slice
	for _, spender := range spenders {
		results = append(results, *spender)
	}

	// Sort by total spend descending, then email
	sort.Slice(results, func(i, j int) bool {
		if results[i].TotalSpendGBP.Equal(results[j].TotalSpendGBP) {
			return results[i].Email < results[j].Email
		}

		return results[i].TotalSpendGBP.GreaterThan(results[j].TotalSpendGBP)
	})

	// Truncate the slice to the limit
	if len(results) > limit {
		results = results[:limit]
	}

	for i := range results {
		results[i].Rank = i + 1
		sort.Strings(results[i].MerchantCodes)
		results[i].FormattedSpendGBP = money.FormatAmount(results[i].TotalSpendGBP)
	}

	return results, nil
}

func isCardSpendForMonth(transaction Transaction, month time.Time) bool {
	return transaction.Description == cardSpendDescription &&
		transaction.Date.Year() == month.Year() &&
		transaction.Date.Month() == month.Month()
}

func newSpender(transaction Transaction, monthKey string) *Spender {
	return &Spender{
		FirstName: transaction.FirstName,
		LastName:  transaction.LastName,
		Email:     transaction.Email,
		Month:     monthKey,
	}
}

func addMerchantCode(spender *Spender, merchantCodesByEmail map[string]map[string]struct{}, email string, merchantCode string) {
	if merchantCode == "" {
		return
	}

	merchantCodes, ok := merchantCodesByEmail[email]
	if !ok {
		merchantCodes = map[string]struct{}{}
		merchantCodesByEmail[email] = merchantCodes
	}
	if _, ok := merchantCodes[merchantCode]; ok {
		return
	}

	merchantCodes[merchantCode] = struct{}{}
	spender.MerchantCodes = append(spender.MerchantCodes, merchantCode)
}

func spendAmountInGBP(transaction Transaction) (decimal.Decimal, error) {
	switch {
	case transaction.FromCurrency == "GBP":
		return transaction.Amount, nil
	case transaction.FromCurrency == "GGM" && transaction.ToCurrency == "GBP":
		return transaction.Amount.Mul(transaction.Rate), nil
	default:
		return decimal.Zero, fmt.Errorf("unsupported card spend currency conversion: %s to %s", transaction.FromCurrency, transaction.ToCurrency)
	}
}
