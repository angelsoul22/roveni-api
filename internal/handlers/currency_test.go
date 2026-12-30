package handlers

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.01
}

func TestConvertEventAmountAdminMXNRates(t *testing.T) {
	// USD = 21.00 MXN, EUR = 25.00 MXN, MXN = 1.00 MXN
	rates := buildUSDRatesFromMXN(map[string]float64{
		"MXN": 1.00,
		"USD": 21.00,
		"EUR": 25.00,
	})

	// 1. Same currency -> exact native amount
	usd, tgt := ConvertEventAmount(1000, "MXN", "MXN", rates)
	if !almostEqual(usd, 1000.0/21.0) || !almostEqual(tgt, 1000.0) {
		t.Fatalf("MXN->MXN got (%v, %v), want exact 1000.0", usd, tgt)
	}

	// 2. USD event -> MXN checkout ($100 USD * 21.00 = $2,100 MXN)
	usd2, tgt2 := ConvertEventAmount(100, "USD", "MXN", rates)
	if !almostEqual(usd2, 100.0) || !almostEqual(tgt2, 2100.0) {
		t.Fatalf("USD->MXN got (%v, %v), want (100, 2100)", usd2, tgt2)
	}

	// 3. EUR event -> MXN checkout (€100 EUR * 25.00 = $2,500 MXN)
	_, tgt3 := ConvertEventAmount(100, "EUR", "MXN", rates)
	if !almostEqual(tgt3, 2500.0) {
		t.Fatalf("EUR->MXN got %v, want 2500", tgt3)
	}

	// 4. MXN event -> USD checkout ($2,100 MXN / 21.00 = $100 USD)
	usd4, tgt4 := ConvertEventAmount(2100, "MXN", "USD", rates)
	if !almostEqual(usd4, 100.0) || !almostEqual(tgt4, 100.0) {
		t.Fatalf("MXN->USD got (%v, %v), want (100, 100)", usd4, tgt4)
	}
}
