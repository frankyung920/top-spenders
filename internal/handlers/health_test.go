package handlers

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckFileExists(t *testing.T) {
	tempDir := t.TempDir()
	csvPath := filepath.Join(tempDir, "transactions.csv")
	if err := os.WriteFile(csvPath, []byte("header\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	check := CheckFileExists(csvPath)

	if err := check(context.Background()); err != nil {
		t.Fatalf("CheckFileExists() error = %v", err)
	}
}

func TestCheckFileExistsReturnsErrorForMissingFile(t *testing.T) {
	check := CheckFileExists(filepath.Join(t.TempDir(), "missing.csv"))

	if err := check(context.Background()); err == nil {
		t.Fatal("CheckFileExists() error = nil, want error")
	}
}
