package data

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/frankyung/top-spenders/internal/topspenders"
	"github.com/shopspring/decimal"
)

const dateTimeFormat = "02/01/2006 15:04"

type CSVTransactionSource struct {
	path string
}

func NewCSVTransactionSource(path string) *CSVTransactionSource {
	return &CSVTransactionSource{
		path: path,
	}
}

func (s *CSVTransactionSource) Transactions(ctx context.Context) ([]topspenders.Transaction, error) {
	file, err := os.Open(s.path)
	if err != nil {
		return nil, fmt.Errorf("open transactions csv: %w", err)
	}
	defer file.Close()

	return readTransactions(ctx, file)
}

func readTransactions(ctx context.Context, reader io.Reader) ([]topspenders.Transaction, error) {
	csvReader := csv.NewReader(reader)
	csvReader.FieldsPerRecord = 10
	csvReader.TrimLeadingSpace = true

	if _, err := csvReader.Read(); err != nil {
		return nil, fmt.Errorf("read transactions csv header: %w", err)
	}

	var transactions []topspenders.Transaction
	line := 1

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line++
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read transactions csv line %d: %w", line, err)
		}

		transaction, err := parseTransaction(record)
		if err != nil {
			return nil, fmt.Errorf("parse transactions csv line %d: %w", line, err)
		}

		transactions = append(transactions, transaction)
	}

	return transactions, nil
}

func parseTransaction(record []string) (topspenders.Transaction, error) {
	amount, err := decimal.NewFromString(record[5])
	if err != nil {
		return topspenders.Transaction{}, fmt.Errorf("amount: %w", err)
	}

	rate, err := decimal.NewFromString(record[8])
	if err != nil {
		return topspenders.Transaction{}, fmt.Errorf("rate: %w", err)
	}

	date, err := time.Parse(dateTimeFormat, record[9])
	if err != nil {
		return topspenders.Transaction{}, fmt.Errorf("date: %w", err)
	}

	return topspenders.Transaction{
		FirstName:    record[0],
		LastName:     record[1],
		Email:        record[2],
		Description:  record[3],
		MerchantCode: record[4],
		Amount:       amount,
		FromCurrency: record[6],
		ToCurrency:   record[7],
		Rate:         rate,
		Date:         date,
	}, nil
}
