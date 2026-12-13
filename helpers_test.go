package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRoundDownToPrecision(t *testing.T) {
	for _, tc := range []struct {
		value  float64
		digits int
		want   float64
	}{
		{12.39, 1, 12.3}, {0.09, 1, 0}, {9.99, 0, 9}, {1.25, 2, 1.25},
	} {
		if got := roundDownToPrecision(tc.value, tc.digits); got != tc.want {
			t.Errorf("roundDownToPrecision(%v, %d) = %v, want %v", tc.value, tc.digits, got, tc.want)
		}
	}
}

func TestLoadAccounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")
	if _, err := LoadAccounts(path); err == nil {
		t.Fatal("missing file accepted")
	}
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("[")
	if _, err := LoadAccounts(path); err == nil {
		t.Fatal("malformed JSON accepted")
	}
	write(`[{"Token":"dummy","UserAgent":"test"},{"Proxy":"http://example.invalid"}]`)
	got, err := LoadAccounts(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (AccountConfig{Token: "dummy", UserAgent: "test"}) || got[1].Proxy != "http://example.invalid" {
		t.Fatal("unexpected account fields")
	}
}
