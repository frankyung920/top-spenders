package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/frankyung/top-spenders/internal/money"
	"github.com/frankyung/top-spenders/internal/topspenders"
	"github.com/shopspring/decimal"
)

type fakeTopSpendersSource struct {
	transactions []topspenders.Transaction
}

func (s fakeTopSpendersSource) Transactions(context.Context) ([]topspenders.Transaction, error) {
	return s.transactions, nil
}

func TestTopSpendersHandlerGetTopSpenders(t *testing.T) {
	handler := &TopSpendersHandler{
		topSenderService: topspenders.NewService(fakeTopSpendersSource{
			transactions: []topspenders.Transaction{
				transaction("Frank", "Yung", "frank@example.com", "CARD SPEND", "100", "GBP", "GBP", "1", time.Date(2020, time.May, 10, 0, 0, 0, 0, time.UTC)),
				transaction("Alex", "Smith", "alex@example.com", "CARD SPEND", "50", "GBP", "GBP", "1", time.Date(2020, time.May, 11, 0, 0, 0, 0, time.UTC)),
				transaction("Ignored", "Month", "ignored@example.com", "CARD SPEND", "999", "GBP", "GBP", "1", time.Date(2020, time.June, 1, 0, 0, 0, 0, time.UTC)),
			},
		}),
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/top-spenders?year=2020&month=5", nil)
	response := httptest.NewRecorder()

	handler.GetTopSpenders(response, request)

	if got, want := response.Code, http.StatusOK; got != want {
		t.Fatalf("status = %d, want %d, body = %s", got, want, response.Body.String())
	}

	var body struct {
		Year        int `json:"year"`
		Month       int `json:"month"`
		TopSpenders []struct {
			Rank              int      `json:"rank"`
			Email             string   `json:"email"`
			MerchantCodes     []string `json:"merchantCodes"`
			FormattedSpendGBP string   `json:"formattedSpendGBP"`
			TransactionCount  int      `json:"transactionCount"`
			Month             string   `json:"month"`
		} `json:"topSpenders"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if got, want := body.Year, 2020; got != want {
		t.Errorf("year = %d, want %d", got, want)
	}
	if got, want := body.Month, 5; got != want {
		t.Errorf("month = %d, want %d", got, want)
	}
	if got, want := len(body.TopSpenders), 2; got != want {
		t.Fatalf("len(topSpenders) = %d, want %d", got, want)
	}
	if got, want := body.TopSpenders[0].Email, "frank@example.com"; got != want {
		t.Errorf("top spender email = %q, want %q", got, want)
	}
	if got, want := body.TopSpenders[0].Rank, 1; got != want {
		t.Errorf("top spender rank = %d, want %d", got, want)
	}
	if got, want := body.TopSpenders[0].FormattedSpendGBP, money.FormatAmount(decimal.NewFromInt(100)); got != want {
		t.Errorf("top spender formatted spend = %q, want %q", got, want)
	}
	if got, want := body.TopSpenders[0].MerchantCodes, []string{"1234"}; !equalStrings(got, want) {
		t.Errorf("top spender merchant codes = %v, want %v", got, want)
	}
}

func TestTopSpendersHandlerGetTopSpendersUsesLimit(t *testing.T) {
	handler := &TopSpendersHandler{
		topSenderService: topspenders.NewService(fakeTopSpendersSource{
			transactions: []topspenders.Transaction{
				transaction("A", "User", "a@example.com", "CARD SPEND", "100", "GBP", "GBP", "1", time.Date(2020, time.May, 10, 0, 0, 0, 0, time.UTC)),
				transaction("B", "User", "b@example.com", "CARD SPEND", "90", "GBP", "GBP", "1", time.Date(2020, time.May, 11, 0, 0, 0, 0, time.UTC)),
			},
		}),
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/top-spenders?year=2020&month=5&limit=1", nil)
	response := httptest.NewRecorder()

	handler.GetTopSpenders(response, request)

	if got, want := response.Code, http.StatusOK; got != want {
		t.Fatalf("status = %d, want %d, body = %s", got, want, response.Body.String())
	}

	var body struct {
		TopSpenders []topspenders.Spender `json:"topSpenders"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got, want := len(body.TopSpenders), 1; got != want {
		t.Fatalf("len(topSpenders) = %d, want %d", got, want)
	}
}

func TestTopSpendersHandlerGetTopSpendersValidation(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "missing year",
			url:  "/api/v1/top-spenders?month=5",
		},
		{
			name: "missing month",
			url:  "/api/v1/top-spenders?year=2020",
		},
		{
			name: "invalid month",
			url:  "/api/v1/top-spenders?year=2020&month=13",
		},
		{
			name: "invalid limit",
			url:  "/api/v1/top-spenders?year=2020&month=5&limit=0",
		},
	}

	handler := &TopSpendersHandler{topSenderService: topspenders.NewService(fakeTopSpendersSource{})}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.url, nil)
			response := httptest.NewRecorder()

			handler.GetTopSpenders(response, request)

			if got, want := response.Code, http.StatusBadRequest; got != want {
				t.Fatalf("status = %d, want %d, body = %s", got, want, response.Body.String())
			}
		})
	}
}

func transaction(firstName, lastName, email, description string, amount string, fromCurrency, toCurrency string, rate string, date time.Time) topspenders.Transaction {
	return topspenders.Transaction{
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		Description:  description,
		MerchantCode: "1234",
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
