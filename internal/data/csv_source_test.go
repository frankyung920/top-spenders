package data

import (
	"context"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
)

func TestReadTransactions(t *testing.T) {
	input := strings.NewReader(`First name,Last name,Email,Description,Merchant code,Amount,From Currency,To Currency,Rate,Date
Niyah,Singleton,niyah.singleton@mailinator.com,CARD SPEND,5462,68.5819483,GBP,GBP,1,12/05/2020 08:22
Ebrahim,Pickett,ebrahim.pickett@mailinator.com,SELL GOLD,,0.9928468,GGM,GBP,47.7494,17/02/2020 19:17
`)

	transactions, err := readTransactions(context.Background(), input)
	if err != nil {
		t.Fatalf("readTransactions() error = %v", err)
	}

	if got, want := len(transactions), 2; got != want {
		t.Fatalf("len(transactions) = %d, want %d", got, want)
	}

	first := transactions[0]
	if first.FirstName != "Niyah" {
		t.Errorf("FirstName = %q, want %q", first.FirstName, "Niyah")
	}
	if first.Email != "niyah.singleton@mailinator.com" {
		t.Errorf("Email = %q, want %q", first.Email, "niyah.singleton@mailinator.com")
	}
	if first.Description != "CARD SPEND" {
		t.Errorf("Description = %q, want %q", first.Description, "CARD SPEND")
	}
	if first.MerchantCode != "5462" {
		t.Errorf("MerchantCode = %q, want %q", first.MerchantCode, "5462")
	}
	if got, want := first.Amount, decimal.RequireFromString("68.5819483"); !got.Equal(want) {
		t.Errorf("Amount = %s, want %s", got, want)
	}
	if first.FromCurrency != "GBP" {
		t.Errorf("FromCurrency = %q, want %q", first.FromCurrency, "GBP")
	}
	if first.ToCurrency != "GBP" {
		t.Errorf("ToCurrency = %q, want %q", first.ToCurrency, "GBP")
	}
	if got, want := first.Rate, decimal.NewFromInt(1); !got.Equal(want) {
		t.Errorf("Rate = %s, want %s", got, want)
	}
	if got, want := first.Date.Format(dateTimeFormat), "12/05/2020 08:22"; got != want {
		t.Errorf("Date = %q, want %q", got, want)
	}
}

func TestReadTransactionsReturnsLineNumberForInvalidAmount(t *testing.T) {
	input := strings.NewReader(`First name,Last name,Email,Description,Merchant code,Amount,From Currency,To Currency,Rate,Date
Niyah,Singleton,niyah.singleton@mailinator.com,CARD SPEND,5462,not-a-number,GBP,GBP,1,12/05/2020 08:22
`)

	_, err := readTransactions(context.Background(), input)
	if err == nil {
		t.Fatal("readTransactions() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("error = %q, want line number", err.Error())
	}
}
