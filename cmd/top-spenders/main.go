package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/frankyung/top-spenders/internal/data"
	"github.com/frankyung/top-spenders/internal/topspenders"
)

func main() {
	inputPath := flag.String("input", "./sample-transactions.csv", "path to the transactions CSV file")
	year := flag.Int("year", 0, "year to analyze, for example 2020")
	month := flag.Int("month", 0, "month to analyze, from 1 to 12")
	limit := flag.Int("limit", 5, "number of top spenders to return")
	flag.Parse()

	if *year <= 0 {
		exitWithError("year must be a positive integer")
	}
	if *month < 1 || *month > 12 {
		exitWithError("month must be between 1 and 12")
	}
	if *limit < 0 {
		exitWithError("limit must be zero or a positive integer")
	}

	transactionSource := data.NewCSVTransactionSource(*inputPath)
	topSpendersService := topspenders.NewService(transactionSource)
	requestedMonth := time.Date(*year, time.Month(*month), 1, 0, 0, 0, 0, time.UTC)

	spenders, err := topSpendersService.GetTopSpenders(context.Background(), requestedMonth, *limit)
	if err != nil {
		exitWithError(err.Error())
	}

	response := map[string]any{
		"year":        *year,
		"month":       *month,
		"limit":       *limit,
		"topSpenders": spenders,
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(response); err != nil {
		exitWithError(fmt.Sprintf("write output: %v", err))
	}
}

func exitWithError(message string) {
	fmt.Fprintln(os.Stderr, "error:", message)
	os.Exit(1)
}
