package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type EventRPStat struct {
	ID              int64     `json:"id"`
	EventID         int64     `json:"event_id"`
	EventName       string    `json:"event_name"`
	EventCurrency   string    `json:"event_currency"`
	Name            string    `json:"name"`
	Code            string    `json:"code"`
	Phone           string    `json:"phone"`
	CommissionPct   float64   `json:"commission_pct"`
	Active          bool      `json:"active"`
	OrdersCount     int       `json:"orders_count"`
	TicketsSold     int       `json:"tickets_sold"`
	NetSalesUSD     float64   `json:"net_sales_usd"`
	GrossSalesUSD   float64   `json:"gross_sales_usd"`
	CommissionUSD   float64   `json:"commission_usd"`
	NetSalesEvent   float64   `json:"net_sales_event"`
	GrossSalesEvent float64   `json:"gross_sales_event"`
	CommissionEvent float64   `json:"commission_event"`
	ScannedCount    int       `json:"scanned_count"`
	CreatedAt       time.Time `json:"created_at"`
}

func NormalizeRPCode(raw string) string {
	trimmed := strings.ToUpper(strings.TrimSpace(raw))
	var b strings.Builder
	for _, r := range trimmed {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func verifyEventOrganizerPermission(db *sql.DB, user *AuthUser, eventID int64) (bool, error) {
	if user == nil || eventID <= 0 {
		return false, fmt.Errorf("parámetros inválidos")
	}
	var organizerID int64
	err := db.QueryRow("SELECT organizer_id FROM events WHERE id = $1", eventID).Scan(&organizerID)
	if err != nil {
		return false, err
	}
	if user.Role == "administrador" || organizerID == user.ID {
		return true, nil
	}
	return false, nil
}

func queryRPsWithStats(db *sql.DB, whereSQL string, args ...any) ([]EventRPStat, error) {
	rows, err := db.Query(`
		SELECT
			rp.id,
			rp.event_id,
			e.name as event_name,
			COALESCE(NULLIF(e.currency, ''), 'USD') as event_currency,
			rp.name,
			rp.code,
			COALESCE(rp.phone, ''),
			COALESCE(rp.commission_pct, 0),
			COALESCE(rp.active, true),
			rp.created_at,
			COALESCE((
				SELECT COUNT(*)
				FROM purchases p
				WHERE p.event_id = rp.event_id
				  AND p.status = 'completed'
				  AND COALESCE(p.is_courtesy, false) = false
				  AND (p.rp_id = rp.id OR UPPER(COALESCE(p.rp_code, '')) = UPPER(rp.code))
			), 0) as orders_cnt,
			COALESCE((
				SELECT SUM(pi.quantity)
				FROM purchase_items pi
				JOIN purchases p ON p.id = pi.purchase_id
				WHERE p.event_id = rp.event_id
				  AND p.status = 'completed'
				  AND COALESCE(p.is_courtesy, false) = false
				  AND (p.rp_id = rp.id OR UPPER(COALESCE(p.rp_code, '')) = UPPER(rp.code))
			), 0) as tickets_cnt,
			COALESCE((
				SELECT SUM(COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal))
				FROM purchases p
				WHERE p.event_id = rp.event_id
				  AND p.status = 'completed'
				  AND COALESCE(p.is_courtesy, false) = false
				  AND (p.rp_id = rp.id OR UPPER(COALESCE(p.rp_code, '')) = UPPER(rp.code))
			), 0) as net_usd,
			COALESCE((
				SELECT SUM(COALESCE(NULLIF(p.total_amount_usd, 0), p.total_amount))
				FROM purchases p
				WHERE p.event_id = rp.event_id
				  AND p.status = 'completed'
				  AND COALESCE(p.is_courtesy, false) = false
				  AND (p.rp_id = rp.id OR UPPER(COALESCE(p.rp_code, '')) = UPPER(rp.code))
			), 0) as gross_usd,
			COALESCE((
				SELECT SUM(
					CASE
						WHEN UPPER(COALESCE(p.currency, '')) = UPPER(COALESCE(NULLIF(e.currency, ''), 'USD')) THEN p.subtotal
						WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.subtotal / p.exchange_rate
						ELSE p.subtotal_usd
					END
				)
				FROM purchases p
				WHERE p.event_id = rp.event_id
				  AND p.status = 'completed'
				  AND COALESCE(p.is_courtesy, false) = false
				  AND (p.rp_id = rp.id OR UPPER(COALESCE(p.rp_code, '')) = UPPER(rp.code))
			), 0) as net_event,
			COALESCE((
				SELECT SUM(
					CASE
						WHEN UPPER(COALESCE(p.currency, '')) = UPPER(COALESCE(NULLIF(e.currency, ''), 'USD')) THEN p.total_amount
						WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.total_amount / p.exchange_rate
						ELSE p.total_amount_usd
					END
				)
				FROM purchases p
				WHERE p.event_id = rp.event_id
				  AND p.status = 'completed'
				  AND COALESCE(p.is_courtesy, false) = false
				  AND (p.rp_id = rp.id OR UPPER(COALESCE(p.rp_code, '')) = UPPER(rp.code))
			), 0) as gross_event,
			COALESCE((
				SELECT COUNT(*)
				FROM ticket_scans ts
				JOIN purchases p ON p.order_number = ts.order_number
				WHERE p.event_id = rp.event_id
				  AND p.status = 'completed'
				  AND COALESCE(p.is_courtesy, false) = false
				  AND (p.rp_id = rp.id OR UPPER(COALESCE(p.rp_code, '')) = UPPER(rp.code))
			), 0) as scanned_cnt
		FROM event_rps rp
		JOIN events e ON e.id = rp.event_id
		`+whereSQL+`
		ORDER BY tickets_cnt DESC, net_usd DESC, rp.created_at DESC
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]EventRPStat, 0)
	for rows.Next() {
		var item EventRPStat
		if err := rows.Scan(
			&item.ID, &item.EventID, &item.EventName, &item.EventCurrency, &item.Name, &item.Code,
			&item.Phone, &item.CommissionPct, &item.Active, &item.CreatedAt,
			&item.OrdersCount, &item.TicketsSold, &item.NetSalesUSD, &item.GrossSalesUSD,
			&item.NetSalesEvent, &item.GrossSalesEvent, &item.ScannedCount,
		); err == nil {
			item.CommissionUSD = item.NetSalesUSD * (item.CommissionPct / 100.0)
			item.CommissionEvent = item.NetSalesEvent * (item.CommissionPct / 100.0)
			list = append(list, item)
		}
	}
	return list, nil
}

// EventRPsHandler handles GET (list RPs with sales stats), POST (create/update RP), and DELETE (remove RP)
func EventRPsHandler(db *sql.DB, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := GetAuthenticatedUser(r, db, rdb)
		if err != nil || user == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "sesión no válida"})
			return
		}

		switch r.Method {
		case http.MethodGet:
			eventIDStr := strings.TrimSpace(r.URL.Query().Get("event_id"))
			var whereSQL string
			var args []any
			var hasRPs bool

			if eventIDStr != "" && eventIDStr != "0" && eventIDStr != "all" {
				eventID, err := strconv.ParseInt(eventIDStr, 10, 64)
				if err != nil || eventID <= 0 {
					writeJSON(w, http.StatusBadRequest, map[string]string{"error": "event_id inválido"})
					return
				}
				allowed, errPerm := verifyEventOrganizerPermission(db, user, eventID)
				if errPerm != nil {
					writeJSON(w, http.StatusNotFound, map[string]string{"error": "evento no encontrado"})
					return
				}
				if !allowed {
					writeJSON(w, http.StatusForbidden, map[string]string{"error": "sin permiso para consultar RPs de este evento"})
					return
				}
				_ = db.QueryRow("SELECT COALESCE(has_rps, false) FROM events WHERE id = $1", eventID).Scan(&hasRPs)
				whereSQL = "WHERE rp.event_id = $1"
				args = []any{eventID}
			} else {
				if user.Role == "administrador" {
					whereSQL = ""
				} else {
					whereSQL = "WHERE e.organizer_id = $1"
					args = []any{user.ID}
				}
			}

			rps, err := queryRPsWithStats(db, whereSQL, args...)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al consultar RPs"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"has_rps": hasRPs,
				"rps":     rps,
			})

		case http.MethodPost:
			var req struct {
				ID            int64   `json:"id"`
				EventID       int64   `json:"event_id"`
				Name          string  `json:"name"`
				Code          string  `json:"code"`
				Phone         string  `json:"phone"`
				CommissionPct float64 `json:"commission_pct"`
				Active        *bool   `json:"active"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "datos de RP inválidos"})
				return
			}

			if req.ID > 0 && req.EventID == 0 {
				_ = db.QueryRow("SELECT event_id FROM event_rps WHERE id = $1", req.ID).Scan(&req.EventID)
			}
			if req.EventID <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "selecciona un evento válido"})
				return
			}

			allowed, errPerm := verifyEventOrganizerPermission(db, user, req.EventID)
			if errPerm != nil {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "evento no encontrado"})
				return
			}
			if !allowed {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "no tienes permisos para gestionar RPs en este evento"})
				return
			}

			name := strings.TrimSpace(req.Name)
			code := NormalizeRPCode(req.Code)
			phone := strings.TrimSpace(req.Phone)
			if req.CommissionPct < 0 {
				req.CommissionPct = 0
			}
			if req.CommissionPct > 100 {
				req.CommissionPct = 100
			}

			if name == "" || len(code) < 2 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "el nombre y un código de al menos 2 caracteres alfanuméricos son obligatorios"})
				return
			}

			isActive := true
			if req.Active != nil {
				isActive = *req.Active
			}

			if req.ID > 0 {
				var conflict int
				_ = db.QueryRow("SELECT COUNT(*) FROM event_rps WHERE event_id = $1 AND UPPER(code) = $2 AND id != $3", req.EventID, code, req.ID).Scan(&conflict)
				if conflict > 0 {
					writeJSON(w, http.StatusConflict, map[string]string{"error": fmt.Sprintf("ya existe otro RP con el código '%s' en este evento", code)})
					return
				}

				_, err := db.Exec(`
					UPDATE event_rps
					SET name = $1, code = $2, phone = $3, commission_pct = $4, active = $5
					WHERE id = $6 AND event_id = $7
				`, name, code, phone, req.CommissionPct, isActive, req.ID, req.EventID)
				if err != nil {
					writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al actualizar RP"})
					return
				}
				// Keep historical rp_code aligned if needed; rp_id already links them
				writeJSON(w, http.StatusOK, map[string]any{"success": true, "id": req.ID, "code": code})
				return
			}

			var conflict int
			_ = db.QueryRow("SELECT COUNT(*) FROM event_rps WHERE event_id = $1 AND UPPER(code) = $2", req.EventID, code).Scan(&conflict)
			if conflict > 0 {
				writeJSON(w, http.StatusConflict, map[string]string{"error": fmt.Sprintf("ya existe un RP con el código '%s' en este evento", code)})
				return
			}

			var newID int64
			err = db.QueryRow(`
				INSERT INTO event_rps (event_id, name, code, phone, commission_pct, active)
				VALUES ($1, $2, $3, $4, $5, $6)
				RETURNING id
			`, req.EventID, name, code, phone, req.CommissionPct, isActive).Scan(&newID)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("error al registrar RP: %v", err)})
				return
			}

			// Automatically enable RP sales on the event when registering an RP
			_, _ = db.Exec("UPDATE events SET has_rps = true WHERE id = $1", req.EventID)

			writeJSON(w, http.StatusCreated, map[string]any{
				"success": true,
				"id":      newID,
				"code":    code,
				"has_rps": true,
			})

		case http.MethodDelete:
			rpIDStr := strings.TrimSpace(r.URL.Query().Get("id"))
			rpID, err := strconv.ParseInt(rpIDStr, 10, 64)
			if err != nil || rpID <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id de RP inválido"})
				return
			}

			var eventID int64
			err = db.QueryRow("SELECT event_id FROM event_rps WHERE id = $1", rpID).Scan(&eventID)
			if err != nil {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "RP no encontrado"})
				return
			}

			allowed, errPerm := verifyEventOrganizerPermission(db, user, eventID)
			if errPerm != nil || !allowed {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "no tienes permisos para eliminar este RP"})
				return
			}

			_, err = db.Exec("DELETE FROM event_rps WHERE id = $1", rpID)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al eliminar RP"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"success": true})

		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	}
}

// ToggleEventRPsSettingHandler enables or disables RP code prompt at checkout for a specific event
func ToggleEventRPsSettingHandler(db *sql.DB, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		user, err := GetAuthenticatedUser(r, db, rdb)
		if err != nil || user == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "sesión no válida"})
			return
		}

		var req struct {
			EventID int64 `json:"event_id"`
			HasRPs  bool  `json:"has_rps"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.EventID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "solicitud inválida"})
			return
		}

		allowed, errPerm := verifyEventOrganizerPermission(db, user, req.EventID)
		if errPerm != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "evento no encontrado"})
			return
		}
		if !allowed {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "sin permisos para modificar este evento"})
			return
		}

		if _, err := db.Exec("UPDATE events SET has_rps = $1 WHERE id = $2", req.HasRPs, req.EventID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error al actualizar configuración de RPs"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"success":  true,
			"event_id": req.EventID,
			"has_rps":  req.HasRPs,
		})
	}
}

// PublicValidateRPHandler verifies an RP code during public ticket checkout
func PublicValidateRPHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		eventIDStr := strings.TrimSpace(r.URL.Query().Get("event_id"))
		code := NormalizeRPCode(r.URL.Query().Get("code"))
		eventID, err := strconv.ParseInt(eventIDStr, 10, 64)
		if err != nil || eventID <= 0 || code == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"valid": false,
				"error": "proporciona un código de RP válido",
			})
			return
		}

		var hasRPs bool
		if err := db.QueryRow("SELECT COALESCE(has_rps, false) FROM events WHERE id = $1", eventID).Scan(&hasRPs); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"valid": false, "error": "evento no encontrado"})
			return
		}
		if !hasRPs {
			writeJSON(w, http.StatusBadRequest, map[string]any{"valid": false, "error": "este evento no utiliza códigos de RP"})
			return
		}

		var rpID int64
		var rpName, rpCode string
		var active bool
		err = db.QueryRow(`
			SELECT id, name, code, COALESCE(active, true)
			FROM event_rps
			WHERE event_id = $1 AND UPPER(code) = $2
		`, eventID, code).Scan(&rpID, &rpName, &rpCode, &active)
		if err != nil || !active {
			writeJSON(w, http.StatusNotFound, map[string]any{
				"valid": false,
				"error": "el código de RP no existe o se encuentra inactivo para este evento",
			})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"valid": true,
			"rp_id": rpID,
			"name":  rpName,
			"code":  rpCode,
		})
	}
}
