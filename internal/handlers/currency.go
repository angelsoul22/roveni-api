package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type CurrencyRateRecord struct {
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	MXNRate   float64   `json:"mxn_rate"`
	UpdatedAt time.Time `json:"updated_at"`
}

// defaultMXNRates holds fallback values (1 unit of currency in MXN) if DB is unavailable.
var defaultMXNRates = map[string]float64{
	"MXN": 1.00,
	"USD": 21.00,
	"EUR": 25.00,
	"GBP": 29.50,
	"CAD": 16.80,
	"PEN": 5.60,
	"BRL": 3.80,
	"COP": 0.0052,
	"CLP": 0.0225,
	"ARS": 0.0220,
}

var (
	currencyRatesCache map[string]float64
	currencyRatesAt    time.Time
	currencyRatesMu    sync.RWMutex
)

// countryToCurrency maps 2-letter ISO country code to currency code
var countryToCurrency = map[string]string{
	"MX": "MXN",
	"CO": "COP",
	"AR": "ARS",
	"CL": "CLP",
	"PE": "PEN",
	"BR": "BRL",
	"ES": "EUR",
	"FR": "EUR",
	"DE": "EUR",
	"IT": "EUR",
	"PT": "EUR",
	"NL": "EUR",
	"BE": "EUR",
	"AT": "EUR",
	"GB": "GBP",
	"CA": "CAD",
	"US": "USD",
}

func invalidateCurrencyRatesCache() {
	currencyRatesMu.Lock()
	currencyRatesCache = nil
	currencyRatesAt = time.Time{}
	currencyRatesMu.Unlock()
}

func buildUSDRatesFromMXN(mxnMap map[string]float64) map[string]float64 {
	usdMXN := mxnMap["USD"]
	if usdMXN <= 0 {
		usdMXN = defaultMXNRates["USD"]
	}
	out := make(map[string]float64, len(mxnMap))
	for code, mxnVal := range mxnMap {
		if mxnVal > 0 {
			out[code] = usdMXN / mxnVal
		}
	}
	out["USD"] = 1.0
	return out
}

// GetLiveRates returns currency rates relative to USD = 1.0, loaded from PostgreSQL currency_rates (cached 5m, invalidated on admin update).
func GetLiveRates(_ *redis.Client) map[string]float64 {
	currencyRatesMu.RLock()
	if currencyRatesCache != nil && time.Since(currencyRatesAt) < 5*time.Minute {
		out := make(map[string]float64, len(currencyRatesCache))
		for k, v := range currencyRatesCache {
			out[k] = v
		}
		currencyRatesMu.RUnlock()
		return out
	}
	currencyRatesMu.RUnlock()

	mxnMap := make(map[string]float64, len(defaultMXNRates))
	for k, v := range defaultMXNRates {
		mxnMap[k] = v
	}

	if globalDB != nil {
		rows, err := globalDB.Query("SELECT code, mxn_rate FROM currency_rates")
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var code string
				var mxnRate float64
				if errScan := rows.Scan(&code, &mxnRate); errScan == nil && mxnRate > 0 {
					mxnMap[strings.ToUpper(strings.TrimSpace(code))] = mxnRate
				}
			}
		}
	}

	usdRates := buildUSDRatesFromMXN(mxnMap)

	currencyRatesMu.Lock()
	currencyRatesCache = usdRates
	currencyRatesAt = time.Now()
	currencyRatesMu.Unlock()

	out := make(map[string]float64, len(usdRates))
	for k, v := range usdRates {
		out[k] = v
	}
	return out
}

// ConvertEventAmount converts a native event price to USD (for internal accounting) and to targetCurrency
// using the admin-configured static rates (which already include the MXN buffer).
func ConvertEventAmount(amountNative float64, eventCurrency, targetCurrency string, rates map[string]float64) (amountUSD float64, amountTarget float64) {
	evCurr := strings.ToUpper(strings.TrimSpace(eventCurrency))
	if evCurr == "" {
		evCurr = "USD"
	}
	tgtCurr := strings.ToUpper(strings.TrimSpace(targetCurrency))
	if tgtCurr == "" {
		tgtCurr = "USD"
	}

	evRate := rates[evCurr]
	if evRate <= 0 {
		evRate = 1.0
	}
	tgtRate := rates[tgtCurr]
	if tgtRate <= 0 {
		tgtRate = 1.0
	}

	if evCurr == "USD" {
		amountUSD = amountNative
	} else {
		amountUSD = amountNative / evRate
	}

	if evCurr == tgtCurr {
		amountTarget = amountNative
		return amountUSD, amountTarget
	}

	if tgtCurr == "USD" {
		amountTarget = amountUSD
	} else {
		amountTarget = amountUSD * tgtRate
	}
	return amountUSD, amountTarget
}

// AdminCurrencyRatesHandler allows administrators to view and update currency_rates in PostgreSQL without restarting the server.
func AdminCurrencyRatesHandler(db *sql.DB, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := GetAuthenticatedUser(r, db, rdb)
		if err != nil || user == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "sesión no válida"})
			return
		}
		if user.Role != "administrador" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "solo los administradores pueden gestionar tasas de cambio"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			rows, err := db.Query(`
				SELECT code, COALESCE(name, code), mxn_rate, updated_at
				FROM currency_rates
				ORDER BY CASE code
					WHEN 'USD' THEN 1
					WHEN 'EUR' THEN 2
					WHEN 'MXN' THEN 3
					WHEN 'GBP' THEN 4
					WHEN 'CAD' THEN 5
					WHEN 'PEN' THEN 6
					WHEN 'BRL' THEN 7
					WHEN 'COP' THEN 8
					WHEN 'CLP' THEN 9
					WHEN 'ARS' THEN 10
					ELSE 99
				END, code ASC
			`)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al consultar tasas de cambio"})
				return
			}
			defer rows.Close()

			list := make([]CurrencyRateRecord, 0)
			for rows.Next() {
				var rec CurrencyRateRecord
				if errScan := rows.Scan(&rec.Code, &rec.Name, &rec.MXNRate, &rec.UpdatedAt); errScan == nil {
					list = append(list, rec)
				}
			}
			writeJSON(w, http.StatusOK, map[string]any{"rates": list})

		case http.MethodPost, http.MethodPut:
			var req struct {
				Rates []struct {
					Code    string  `json:"code"`
					Name    string  `json:"name"`
					MXNRate float64 `json:"mxn_rate"`
				} `json:"rates"`
				Code    string  `json:"code"`
				MXNRate float64 `json:"mxn_rate"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
				return
			}

			items := req.Rates
			if len(items) == 0 && strings.TrimSpace(req.Code) != "" {
				items = append(items, struct {
					Code    string  `json:"code"`
					Name    string  `json:"name"`
					MXNRate float64 `json:"mxn_rate"`
				}{Code: req.Code, MXNRate: req.MXNRate})
			}

			if len(items) == 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "debe proporcionar al menos una tasa de cambio"})
				return
			}

			tx, err := db.BeginTx(r.Context(), nil)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error de transacción"})
				return
			}
			defer tx.Rollback()

			for _, item := range items {
				code := strings.ToUpper(strings.TrimSpace(item.Code))
				if code == "" {
					continue
				}
				if code == "MXN" {
					// MXN base is always 1.00 MXN
					_, _ = tx.Exec("UPDATE currency_rates SET mxn_rate = 1.0, updated_at = NOW() WHERE code = 'MXN'")
					continue
				}
				if item.MXNRate <= 0 {
					writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("la tasa para %s debe ser mayor a 0", code)})
					return
				}

				res, errExec := tx.Exec(`
					UPDATE currency_rates
					SET mxn_rate = $1, updated_at = NOW()
					WHERE code = $2
				`, item.MXNRate, code)
				if errExec != nil {
					writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("error al actualizar %s", code)})
					return
				}
				affected, _ := res.RowsAffected()
				if affected == 0 {
					name := strings.TrimSpace(item.Name)
					if name == "" {
						name = code
					}
					_, _ = tx.Exec(`
						INSERT INTO currency_rates (code, name, mxn_rate, updated_at)
						VALUES ($1, $2, $3, NOW())
					`, code, name, item.MXNRate)
				}
			}

			if errCommit := tx.Commit(); errCommit != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al guardar tasas de cambio"})
				return
			}

			invalidateCurrencyRatesCache()
			writeJSON(w, http.StatusOK, map[string]any{
				"success": true,
				"message": "Tasas de cambio actualizadas en tiempo real.",
				"rates":   GetLiveRates(rdb),
			})

		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	}
}

// GetGeoCurrencyHandler returns client's detected currency based on IP, CF headers, and configured exchange rates
func GetGeoCurrencyHandler(db interface{}, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		clientIP := r.Header.Get("CF-Connecting-IP")
		if clientIP == "" {
			clientIP = r.Header.Get("X-Forwarded-For")
			if clientIP != "" {
				clientIP = strings.TrimSpace(strings.Split(clientIP, ",")[0])
			}
		}
		if clientIP == "" {
			clientIP = r.Header.Get("X-Real-IP")
		}
		if clientIP == "" {
			clientIP = strings.Split(r.RemoteAddr, ":")[0]
		}

		countryCode := strings.ToUpper(strings.TrimSpace(r.Header.Get("CF-IPCountry")))
		currency := "USD"

		if countryCode != "" && countryCode != "XX" && countryCode != "T1" {
			if curr, ok := countryToCurrency[countryCode]; ok {
				currency = curr
			}
		} else {
			// Query external GeoIP service if IP is public
			if clientIP != "" && clientIP != "127.0.0.1" && clientIP != "::1" && !strings.HasPrefix(clientIP, "192.168.") && !strings.HasPrefix(clientIP, "10.") {
				client := &http.Client{Timeout: 2 * time.Second}
				geoResp, err := client.Get(fmt.Sprintf("https://ipapi.co/%s/json/", clientIP))
				if err == nil && geoResp.StatusCode == http.StatusOK {
					var geoData struct {
						Country  string `json:"country"`
						Currency string `json:"currency"`
					}
					if errDecode := json.NewDecoder(geoResp.Body).Decode(&geoData); errDecode == nil && geoData.Currency != "" {
						currency = geoData.Currency
						if geoData.Country != "" {
							countryCode = geoData.Country
						}
					}
					geoResp.Body.Close()
				}
			}
		}

		rates := GetLiveRates(rdb)

		writeJSON(w, http.StatusOK, map[string]any{
			"ip":        clientIP,
			"country":   countryCode,
			"currency":  currency,
			"rates":     rates,
			"timestamp": time.Now().Unix(),
		})
	}
}
