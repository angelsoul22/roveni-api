package handlers

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type TicketCategoryStat struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	PriceUSD          float64 `json:"price_usd"`
	PriceEvent        float64 `json:"price_event"`
	Capacity          int     `json:"capacity"`
	TicketsSold       int     `json:"tickets_sold"`
	TicketsRemaining  int     `json:"tickets_remaining"`
	NetRevenueUSD     float64 `json:"net_revenue_usd"`
	ServiceFeeUSD     float64 `json:"service_fee_usd"`
	GrossRevenueUSD   float64 `json:"gross_revenue_usd"`
	NetRevenueEvent   float64 `json:"net_revenue_event"`
	ServiceFeeEvent   float64 `json:"service_fee_event"`
	GrossRevenueEvent float64 `json:"gross_revenue_event"`
	PercentageSold    float64 `json:"percentage_sold"`
}

type AttendeeRecord struct {
	OrderID          int64     `json:"order_id"`
	OrderNumber      string    `json:"order_number"`
	CustomerName     string    `json:"customer_name"`
	CustomerEmail    string    `json:"customer_email"`
	CustomerPhone    string    `json:"customer_phone"`
	TicketDetails    string    `json:"ticket_details"`
	BaseAmountUSD    float64   `json:"base_amount_usd"`
	ServiceFeeUSD    float64   `json:"service_fee_usd"`
	TotalAmountUSD   float64   `json:"total_amount_usd"`
	BaseAmountEvent  float64   `json:"base_amount_event"`
	ServiceFeeEvent  float64   `json:"service_fee_event"`
	TotalAmountEvent float64   `json:"total_amount_event"`
	Currency         string    `json:"currency"`
	EventCurrency    string    `json:"event_currency"`
	Status           string    `json:"status"`
	Scanned          bool      `json:"scanned"`
	ScannedAt        string    `json:"scanned_at,omitempty"`
	RPCode           string    `json:"rp_code,omitempty"`
	RPName           string    `json:"rp_name,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type EventStatsResponse struct {
	EventID               int64                `json:"event_id"`
	EventName             string               `json:"event_name"`
	EventCurrency         string               `json:"event_currency"`
	EventDate             string               `json:"event_date"`
	VenueAddress          string               `json:"venue_address"`
	City                  string               `json:"city"`
	UserRole              string               `json:"user_role"`
	NetRevenueUSD         float64              `json:"net_revenue_usd"`
	TotalServiceFeeUSD    float64              `json:"total_service_fee_usd"`
	GrossRevenueUSD       float64              `json:"gross_revenue_usd"`
	NetRevenueEvent       float64              `json:"net_revenue_event"`
	TotalServiceFeeEvent  float64              `json:"total_service_fee_event"`
	GrossRevenueEvent     float64              `json:"gross_revenue_event"`
	TotalTicketsCapacity  int                  `json:"total_tickets_capacity"`
	TotalTicketsSold      int                  `json:"total_tickets_sold"`
	TotalTicketsRemaining int                  `json:"total_tickets_remaining"`
	OccupancyPercentage   float64              `json:"occupancy_percentage"`
	TotalOrders           int                  `json:"total_orders"`
	CategoryStats         []TicketCategoryStat `json:"category_stats"`
	Attendees             []AttendeeRecord     `json:"attendees"`
	RPsStats              []EventRPStat        `json:"rps_stats,omitempty"`
	TimeRange             string               `json:"time_range"`
}

type DashboardEventSummary struct {
	ID                  int64   `json:"id"`
	Name                string  `json:"name"`
	Category            string  `json:"category"`
	City                string  `json:"city"`
	EventDate           string  `json:"event_date"`
	ImageURL            string  `json:"image_url"`
	Status              string  `json:"status"`
	Currency            string  `json:"currency"`
	HasRPs              bool    `json:"has_rps"`
	TicketsSold         int     `json:"tickets_sold"`
	PaidTicketsSold     int     `json:"paid_tickets_sold"`
	CourtesyTickets     int     `json:"courtesy_tickets"`
	RPTicketsSold       int     `json:"rp_tickets_sold"`
	RPNetRevenueUSD     float64 `json:"rp_net_revenue_usd"`
	RPNetRevenueEvent   float64 `json:"rp_net_revenue_event"`
	ScannedTickets      int     `json:"scanned_tickets"`
	TicketsCapacity     int     `json:"tickets_capacity"`
	OccupancyPercentage float64 `json:"occupancy_percentage"`
	NetRevenueUSD       float64 `json:"net_revenue_usd"`
	GrossRevenueUSD     float64 `json:"gross_revenue_usd"`
	NetRevenueEvent     float64 `json:"net_revenue_event"`
	GrossRevenueEvent   float64 `json:"gross_revenue_event"`
}

type DashboardRecentTransaction struct {
	OrderNumber      string    `json:"order_number"`
	EventID          int64     `json:"event_id"`
	CustomerName     string    `json:"customer_name"`
	CustomerEmail    string    `json:"customer_email"`
	EventName        string    `json:"event_name"`
	EventCurrency    string    `json:"event_currency"`
	TicketDetails    string    `json:"ticket_details"`
	TicketsCount     int       `json:"tickets_count"`
	IsCourtesy       bool      `json:"is_courtesy"`
	RPCode           string    `json:"rp_code"`
	RPName           string    `json:"rp_name"`
	ScannedCount     int       `json:"scanned_count"`
	BaseAmountUSD    float64   `json:"base_amount_usd"`
	ServiceFeeUSD    float64   `json:"service_fee_usd"`
	TotalAmountUSD   float64   `json:"total_amount_usd"`
	BaseAmountEvent  float64   `json:"base_amount_event"`
	ServiceFeeEvent  float64   `json:"service_fee_event"`
	TotalAmountEvent float64   `json:"total_amount_event"`
	CreatedAt        time.Time `json:"created_at"`
}

type DashboardOrganizerUserSummary struct {
	ID            int64   `json:"id"`
	FullName      string  `json:"full_name"`
	Email         string  `json:"email"`
	Role          string  `json:"role"`
	TypeOrganizer string  `json:"type_organizer"`
	EventsCount   int     `json:"events_count"`
	TotalSalesUSD float64 `json:"total_sales_usd"`
}

type DashboardOverviewResponse struct {
	UserRole              string                          `json:"user_role"`
	UserName              string                          `json:"user_name"`
	UserEmail             string                          `json:"user_email"`
	NetRevenueUSD         float64                         `json:"net_revenue_usd"`
	TotalServiceFeeUSD    float64                         `json:"total_service_fee_usd"`
	GrossRevenueUSD       float64                         `json:"gross_revenue_usd"`
	TotalTicketsSold      int                             `json:"total_tickets_sold"`
	TotalPaidTickets      int                             `json:"total_paid_tickets"`
	TotalCourtesyTickets  int                             `json:"total_courtesy_tickets"`
	TotalRPTickets        int                             `json:"total_rp_tickets"`
	TotalRPNetRevenueUSD  float64                         `json:"total_rp_net_revenue_usd"`
	TotalScannedTickets   int                             `json:"total_scanned_tickets"`
	TotalTicketsCapacity  int                             `json:"total_tickets_capacity"`
	OccupancyPercentage   float64                         `json:"occupancy_percentage"`
	TotalEvents           int                             `json:"total_events"`
	ActiveEvents          int                             `json:"active_events"`
	UpcomingEvents        int                             `json:"upcoming_events"`
	CompletedEvents       int                             `json:"completed_events"`
	TotalUsers            int                             `json:"total_users"`
	TotalOrganizers       int                             `json:"total_organizers"`
	TotalPromoters        int                             `json:"total_promoters"`
	Events                []DashboardEventSummary         `json:"events"`
	RecentTransactions    []DashboardRecentTransaction    `json:"recent_transactions"`
	RPsSummary            []EventRPStat                   `json:"rps_summary"`
	OrganizersSummary     []DashboardOrganizerUserSummary `json:"organizers_summary,omitempty"`
}

// GetDashboardOverviewHandler returns overall executive analytics formatted by user role (admin vs organizer)
func GetDashboardOverviewHandler(db *sql.DB, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		user, err := GetAuthenticatedUser(r, db, rdb)
		if err != nil || user == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}

		currentUserID := user.ID
		currentUserEmail := user.Email
		currentUserName := user.FullName
		userRole := user.Role

		if currentUserName == "" {
			currentUserName = currentUserEmail
		}

		var eventWhereClause string
		if userRole != "administrador" {
			eventWhereClause = fmt.Sprintf(" WHERE e.organizer_id = %d", currentUserID)
		}

		// Query Events for dashboard
		eventRows, err := db.Query(`
			SELECT e.id, e.name, e.category, e.city, e.event_date, COALESCE(e.image_url, ''), COALESCE(e.status, 'Publicado'), COALESCE(NULLIF(e.currency, ''), 'USD'), COALESCE(e.has_rps, false),
				COALESCE((
					SELECT SUM(tc.capacity) FROM ticket_categories tc WHERE tc.event_id = e.id
				), 0) as remaining_capacity,
				COALESCE((
					SELECT SUM(pi.quantity) 
					FROM purchase_items pi
					JOIN purchases p ON p.id = pi.purchase_id
					WHERE p.event_id = e.id AND p.status = 'completed'
				), 0) as sold,
				COALESCE((
					SELECT SUM(pi.quantity)
					FROM purchase_items pi
					JOIN purchases p ON p.id = pi.purchase_id
					WHERE p.event_id = e.id AND p.status = 'completed' AND COALESCE(p.is_courtesy, false) = false
				), 0) as paid_sold,
				COALESCE((
					SELECT SUM(pi.quantity)
					FROM purchase_items pi
					JOIN purchases p ON p.id = pi.purchase_id
					WHERE p.event_id = e.id AND p.status = 'completed' AND COALESCE(p.is_courtesy, false) = true
				), 0) as courtesy_cnt,
				COALESCE((
					SELECT SUM(pi.quantity)
					FROM purchase_items pi
					JOIN purchases p ON p.id = pi.purchase_id
					WHERE p.event_id = e.id AND p.status = 'completed' AND COALESCE(p.is_courtesy, false) = false
					  AND (p.rp_id IS NOT NULL OR COALESCE(p.rp_code, '') != '')
				), 0) as rp_sold,
				COALESCE((
					SELECT SUM(COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal))
					FROM purchases p
					WHERE p.event_id = e.id AND p.status = 'completed' AND COALESCE(p.is_courtesy, false) = false
					  AND (p.rp_id IS NOT NULL OR COALESCE(p.rp_code, '') != '')
				), 0) as rp_net_usd,
				COALESCE((
					SELECT SUM(
						CASE
							WHEN UPPER(COALESCE(p.currency, '')) = UPPER(COALESCE(NULLIF(e.currency, ''), 'USD')) THEN p.subtotal
							WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.subtotal / p.exchange_rate
							ELSE p.subtotal_usd
						END
					)
					FROM purchases p
					WHERE p.event_id = e.id AND p.status = 'completed' AND COALESCE(p.is_courtesy, false) = false
					  AND (p.rp_id IS NOT NULL OR COALESCE(p.rp_code, '') != '')
				), 0) as rp_net_event,
				COALESCE((
					SELECT COUNT(*) FROM ticket_scans ts WHERE ts.event_id = e.id
				), 0) as scanned_cnt,
				COALESCE((
					SELECT SUM(COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal))
					FROM purchases p
					WHERE p.event_id = e.id AND p.status = 'completed'
				), 0) as net_usd,
				COALESCE((
					SELECT SUM(COALESCE(NULLIF(p.service_fee_usd, 0), p.service_fee))
					FROM purchases p
					WHERE p.event_id = e.id AND p.status = 'completed'
				), 0) as fee_usd,
				COALESCE((
					SELECT SUM(
						CASE
							WHEN UPPER(COALESCE(p.currency, '')) = UPPER(COALESCE(NULLIF(e.currency, ''), 'USD')) THEN p.subtotal
							WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.subtotal / p.exchange_rate
							ELSE p.subtotal_usd
						END
					)
					FROM purchases p
					WHERE p.event_id = e.id AND p.status = 'completed'
				), 0) as net_event,
				COALESCE((
					SELECT SUM(
						CASE
							WHEN UPPER(COALESCE(p.currency, '')) = UPPER(COALESCE(NULLIF(e.currency, ''), 'USD')) THEN p.service_fee
							WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.service_fee / p.exchange_rate
							ELSE p.service_fee_usd
						END
					)
					FROM purchases p
					WHERE p.event_id = e.id AND p.status = 'completed'
				), 0) as fee_event
			FROM events e` + eventWhereClause + `
			ORDER BY e.created_at DESC
		`)

		events := make([]DashboardEventSummary, 0)
		var totalCapacitySum, totalSoldSum, totalPaidSum, totalCourtesySum, totalRPSum, totalScannedSum int
		var netRevUSDSum, totalServiceFeeUSD, totalGrossUSD, totalRPNetUSDSum float64
		var activeEvents, upcomingEvents, completedEvents int

		todayStr := time.Now().Format("2006-01-02")

		if err == nil {
			defer eventRows.Close()
			for eventRows.Next() {
				var ev DashboardEventSummary
				var totalCatCapacity int
				var feeUSD, feeEvent float64
				if scanErr := eventRows.Scan(
					&ev.ID, &ev.Name, &ev.Category, &ev.City, &ev.EventDate, &ev.ImageURL, &ev.Status, &ev.Currency, &ev.HasRPs,
					&totalCatCapacity, &ev.TicketsSold, &ev.PaidTicketsSold, &ev.CourtesyTickets,
					&ev.RPTicketsSold, &ev.RPNetRevenueUSD, &ev.RPNetRevenueEvent, &ev.ScannedTickets,
					&ev.NetRevenueUSD, &feeUSD, &ev.NetRevenueEvent, &feeEvent,
				); scanErr == nil {
					ev.TicketsCapacity = totalCatCapacity
					ev.GrossRevenueUSD = ev.NetRevenueUSD + feeUSD
					ev.GrossRevenueEvent = ev.NetRevenueEvent + feeEvent

					if ev.TicketsCapacity > 0 {
						ev.OccupancyPercentage = (float64(ev.TicketsSold) / float64(ev.TicketsCapacity)) * 100.0
					}

					if ev.EventDate < todayStr {
						completedEvents++
					} else {
						activeEvents++
					}

					totalCapacitySum += ev.TicketsCapacity
					totalSoldSum += ev.TicketsSold
					totalPaidSum += ev.PaidTicketsSold
					totalCourtesySum += ev.CourtesyTickets
					totalRPSum += ev.RPTicketsSold
					totalRPNetUSDSum += ev.RPNetRevenueUSD
					totalScannedSum += ev.ScannedTickets

					events = append(events, ev)
				}
			}
		}

		// Calculate actual recorded platform KPIs from purchases
		var purchasesWhere string
		if userRole != "administrador" {
			purchasesWhere = fmt.Sprintf(" WHERE p.event_id IN (SELECT id FROM events WHERE organizer_id = %d) AND p.status = 'completed'", currentUserID)
		} else {
			purchasesWhere = " WHERE p.status = 'completed'"
		}
		_ = db.QueryRow(`
			SELECT COALESCE(SUM(COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal)), 0),
			       COALESCE(SUM(COALESCE(NULLIF(p.service_fee_usd, 0), p.service_fee)), 0),
			       COALESCE(SUM(COALESCE(NULLIF(p.total_amount_usd, 0), p.total_amount)), 0)
			FROM purchases p` + purchasesWhere).Scan(&netRevUSDSum, &totalServiceFeeUSD, &totalGrossUSD)

		var occupancyPercentage float64
		if totalCapacitySum > 0 {
			occupancyPercentage = (float64(totalSoldSum) / float64(totalCapacitySum)) * 100.0
		}

		// Query Recent Transactions Feed
		var purchaseWhereClause string
		if userRole != "administrador" && currentUserID > 0 {
			purchaseWhereClause = fmt.Sprintf(" WHERE p.event_id IN (SELECT id FROM events WHERE organizer_id = %d) AND p.status = 'completed'", currentUserID)
		} else {
			purchaseWhereClause = " WHERE p.status = 'completed'"
		}

		txRows, errTx := db.Query(`
			SELECT p.order_number, p.event_id, p.customer_name, p.customer_email, e.name as event_name, COALESCE(NULLIF(e.currency, ''), 'USD') as event_currency, p.created_at,
				COALESCE((
					SELECT STRING_AGG(pi.quantity || 'x ' || pi.ticket_name, ', ')
					FROM purchase_items pi WHERE pi.purchase_id = p.id
				), 'Boleto General') as ticket_details,
				COALESCE((
					SELECT SUM(pi.quantity)
					FROM purchase_items pi WHERE pi.purchase_id = p.id
				), 1) as tickets_cnt,
				COALESCE(p.is_courtesy, false) as is_courtesy,
				COALESCE(NULLIF(p.rp_code, ''), COALESCE(rp.code, '')) as rp_code,
				COALESCE(rp.name, '') as rp_name,
				COALESCE((
					SELECT COUNT(*) FROM ticket_scans ts WHERE ts.order_number = p.order_number
				), 0) as scanned_cnt,
				COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal) as base_usd,
				COALESCE(NULLIF(p.service_fee_usd, 0), p.service_fee) as fee_usd,
				COALESCE(NULLIF(p.total_amount_usd, 0), p.total_amount) as total_usd,
				CASE
					WHEN UPPER(COALESCE(p.currency, '')) = UPPER(COALESCE(NULLIF(e.currency, ''), 'USD')) THEN p.subtotal
					WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.subtotal / p.exchange_rate
					ELSE p.subtotal_usd
				END as base_event,
				CASE
					WHEN UPPER(COALESCE(p.currency, '')) = UPPER(COALESCE(NULLIF(e.currency, ''), 'USD')) THEN p.service_fee
					WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.service_fee / p.exchange_rate
					ELSE p.service_fee_usd
				END as fee_event,
				CASE
					WHEN UPPER(COALESCE(p.currency, '')) = UPPER(COALESCE(NULLIF(e.currency, ''), 'USD')) THEN p.total_amount
					WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.total_amount / p.exchange_rate
					ELSE p.total_amount_usd
				END as total_event
			FROM purchases p
			JOIN events e ON e.id = p.event_id
			LEFT JOIN event_rps rp ON rp.id = p.rp_id` + purchaseWhereClause + `
			ORDER BY p.created_at DESC
			LIMIT 150
		`)

		recentTxs := make([]DashboardRecentTransaction, 0)
		if errTx == nil {
			defer txRows.Close()
			for txRows.Next() {
				var tx DashboardRecentTransaction
				if errScan := txRows.Scan(
					&tx.OrderNumber, &tx.EventID, &tx.CustomerName, &tx.CustomerEmail, &tx.EventName, &tx.EventCurrency, &tx.CreatedAt,
					&tx.TicketDetails, &tx.TicketsCount, &tx.IsCourtesy, &tx.RPCode, &tx.RPName, &tx.ScannedCount,
					&tx.BaseAmountUSD, &tx.ServiceFeeUSD, &tx.TotalAmountUSD,
					&tx.BaseAmountEvent, &tx.ServiceFeeEvent, &tx.TotalAmountEvent,
				); errScan == nil {
					recentTxs = append(recentTxs, tx)
				}
			}
		}

		// Query RPs performance summary scoped to user role
		var rpWhere string
		var rpArgs []any
		if userRole != "administrador" {
			rpWhere = "WHERE e.organizer_id = $1"
			rpArgs = []any{currentUserID}
		}
		rpsSummary, errRPs := queryRPsWithStats(db, rpWhere, rpArgs...)
		if errRPs != nil || rpsSummary == nil {
			rpsSummary = make([]EventRPStat, 0)
		}

		// Query User/Organizer Counts if Admin
		var totalUsers, totalOrganizers, totalPromoters int
		organizersSummary := make([]DashboardOrganizerUserSummary, 0)

		if userRole == "administrador" {
			_ = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
			_ = db.QueryRow("SELECT COUNT(*) FROM organizer_profiles WHERE type_organizer = 'organizador' OR type_organizer IS NULL").Scan(&totalOrganizers)
			_ = db.QueryRow("SELECT COUNT(*) FROM organizer_profiles WHERE type_organizer = 'promotor'").Scan(&totalPromoters)

			orgRows, errOrg := db.Query(`
				SELECT u.id, COALESCE(op.full_name, u.email), u.email, u.role, COALESCE(op.type_organizer, 'organizador'),
					COALESCE((SELECT COUNT(*) FROM events WHERE organizer_id = u.id), 0) as events_cnt,
					COALESCE((
						SELECT SUM(COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal))
						FROM purchases p
						JOIN events e ON e.id = p.event_id
						WHERE e.organizer_id = u.id AND p.status = 'completed'
					), 0) as total_sales
				FROM users u
				LEFT JOIN organizer_profiles op ON op.user_id = u.id
				WHERE u.role IN ('organizador', 'promotor') OR (op.user_id IS NOT NULL AND u.role != 'cliente')
				ORDER BY total_sales DESC
				LIMIT 20
			`)

			if errOrg == nil {
				defer orgRows.Close()
				for orgRows.Next() {
					var org DashboardOrganizerUserSummary
					if errScan := orgRows.Scan(&org.ID, &org.FullName, &org.Email, &org.Role, &org.TypeOrganizer, &org.EventsCount, &org.TotalSalesUSD); errScan == nil {
						organizersSummary = append(organizersSummary, org)
					}
				}
			}
		}

		resp := DashboardOverviewResponse{
			UserRole:              userRole,
			UserName:              currentUserName,
			UserEmail:             currentUserEmail,
			NetRevenueUSD:         netRevUSDSum,
			TotalServiceFeeUSD:    totalServiceFeeUSD,
			GrossRevenueUSD:       totalGrossUSD,
			TotalTicketsSold:      totalSoldSum,
			TotalPaidTickets:      totalPaidSum,
			TotalCourtesyTickets:  totalCourtesySum,
			TotalRPTickets:        totalRPSum,
			TotalRPNetRevenueUSD:  totalRPNetUSDSum,
			TotalScannedTickets:   totalScannedSum,
			TotalTicketsCapacity:  totalCapacitySum,
			OccupancyPercentage:   occupancyPercentage,
			TotalEvents:           len(events),
			ActiveEvents:          activeEvents,
			UpcomingEvents:        upcomingEvents,
			CompletedEvents:       completedEvents,
			TotalUsers:            totalUsers,
			TotalOrganizers:       totalOrganizers,
			TotalPromoters:        totalPromoters,
			Events:                events,
			RecentTransactions:    recentTxs,
			RPsSummary:            rpsSummary,
			OrganizersSummary:     organizersSummary,
		}

		writeJSON(w, http.StatusOK, resp)
	}
}

// GetOrganizerEventStatsHandler returns full event financial statistics and attendee breakdown in USD.
func GetOrganizerEventStatsHandler(db *sql.DB, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		eventIDStr := r.URL.Query().Get("event_id")
		if eventIDStr == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "se requiere event_id"})
			return
		}

		eventID, err := strconv.ParseInt(eventIDStr, 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "event_id inválido"})
			return
		}

		timeRange := r.URL.Query().Get("time_range")
		if timeRange == "" {
			timeRange = "all"
		}

		// Determine user role and identity from session
		user, errUser := GetAuthenticatedUser(r, db, rdb)
		if errUser != nil || user == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		userRole := user.Role
		userID := user.ID

		// Time range SQL filter clause
		var timeClause string
		switch timeRange {
		case "today":
			timeClause = " AND p.created_at >= NOW() - INTERVAL '24 hours'"
		case "7d":
			timeClause = " AND p.created_at >= NOW() - INTERVAL '7 days'"
		case "30d":
			timeClause = " AND p.created_at >= NOW() - INTERVAL '30 days'"
		default:
			timeClause = ""
		}

		// Query Event Master Details
		var eventName, eventDate, venueAddress, city, eventCurrency string
		var organizerID int64
		var eventFeePercentage float64
		err = db.QueryRow(`
			SELECT name, event_date, venue_address, city, organizer_id, COALESCE(currency, 'USD'), COALESCE(service_fee_percentage, 20.00)
			FROM events
			WHERE id = $1
		`, eventID).Scan(&eventName, &eventDate, &venueAddress, &city, &organizerID, &eventCurrency, &eventFeePercentage)

		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "evento no encontrado"})
			return
		}

		if userRole != "administrador" && organizerID != userID {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "no tienes permisos para consultar métricas de este evento"})
			return
		}

		// Query Ticket Categories Breakdown
		categoryRows, err := db.Query(`
			SELECT tc.id, tc.name, tc.price, tc.capacity,
				COALESCE((
					SELECT SUM(pi.quantity) 
					FROM purchase_items pi
					JOIN purchases p ON p.id = pi.purchase_id
					WHERE pi.ticket_category_id = tc.id AND p.status = 'completed'`+timeClause+`
				), 0) as sold,
				COALESCE((
					SELECT SUM(pi.quantity * COALESCE(NULLIF(pi.price_usd, 0), pi.price))
					FROM purchase_items pi
					JOIN purchases p ON p.id = pi.purchase_id
					WHERE pi.ticket_category_id = tc.id AND p.status = 'completed'`+timeClause+`
				), 0) as net_usd
			FROM ticket_categories tc
			WHERE tc.event_id = $1
			ORDER BY tc.price DESC
		`, eventID)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error consultando categorías"})
			return
		}
		defer categoryRows.Close()

		liveRates := GetLiveRates(rdb)
		eventRate := liveRates[eventCurrency]
		if eventRate <= 0 {
			eventRate = 1.0
		}

		eventFeeRate := eventFeePercentage / 100.0
		categoryStats := make([]TicketCategoryStat, 0)
		var totalCapacity, totalSold int
		var netRevenueUSD, totalServiceFeeUSD, grossRevenueUSD float64

		for categoryRows.Next() {
			var cat TicketCategoryStat
			var totalCatCapacity int
			var catPriceNative, catNetUSD float64
			if err := categoryRows.Scan(&cat.ID, &cat.Name, &catPriceNative, &totalCatCapacity, &cat.TicketsSold, &catNetUSD); err == nil {
				cat.Capacity = totalCatCapacity
				cat.TicketsRemaining = totalCatCapacity - cat.TicketsSold
				if cat.TicketsRemaining < 0 {
					cat.TicketsRemaining = 0
				}

				cat.PriceEvent = catPriceNative
				if strings.EqualFold(eventCurrency, "USD") {
					cat.PriceUSD = catPriceNative
				} else {
					cat.PriceUSD = catPriceNative / eventRate
				}

				cat.NetRevenueUSD = catNetUSD
				if cat.NetRevenueUSD == 0 && cat.TicketsSold > 0 {
					cat.NetRevenueUSD = float64(cat.TicketsSold) * cat.PriceUSD
				}
				cat.ServiceFeeUSD = cat.NetRevenueUSD * eventFeeRate
				cat.GrossRevenueUSD = cat.NetRevenueUSD + cat.ServiceFeeUSD

				cat.NetRevenueEvent = cat.NetRevenueUSD * eventRate
				cat.ServiceFeeEvent = cat.ServiceFeeUSD * eventRate
				cat.GrossRevenueEvent = cat.GrossRevenueUSD * eventRate

				if cat.Capacity > 0 {
					cat.PercentageSold = (float64(cat.TicketsSold) / float64(cat.Capacity)) * 100.0
				}

				totalCapacity += cat.Capacity
				totalSold += cat.TicketsSold
				netRevenueUSD += cat.NetRevenueUSD
				totalServiceFeeUSD += cat.ServiceFeeUSD
				grossRevenueUSD += cat.GrossRevenueUSD

				categoryStats = append(categoryStats, cat)
			}
		}

		var occupancyPercentage float64
		if totalCapacity > 0 {
			occupancyPercentage = (float64(totalSold) / float64(totalCapacity)) * 100.0
		}

		// Calculate actual recorded event totals directly from purchases table
		var netRevenueEvent, totalServiceFeeEvent, grossRevenueEvent float64
		_ = db.QueryRow(`
			SELECT COALESCE(SUM(COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal)), 0),
			       COALESCE(SUM(COALESCE(NULLIF(p.service_fee_usd, 0), p.service_fee)), 0),
			       COALESCE(SUM(COALESCE(NULLIF(p.total_amount_usd, 0), p.total_amount)), 0),
			       COALESCE(SUM(
			           CASE
			               WHEN UPPER(COALESCE(p.currency, '')) = UPPER($2) THEN p.subtotal
			               WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.subtotal / p.exchange_rate
			               ELSE p.subtotal_usd
			           END
			       ), 0),
			       COALESCE(SUM(
			           CASE
			               WHEN UPPER(COALESCE(p.currency, '')) = UPPER($2) THEN p.service_fee
			               WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.service_fee / p.exchange_rate
			               ELSE p.service_fee_usd
			           END
			       ), 0),
			       COALESCE(SUM(
			           CASE
			               WHEN UPPER(COALESCE(p.currency, '')) = UPPER($2) THEN p.total_amount
			               WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.total_amount / p.exchange_rate
			               ELSE p.total_amount_usd
			           END
			       ), 0)
			FROM purchases p
			WHERE p.event_id = $1 AND p.status = 'completed'`+timeClause, eventID, eventCurrency).Scan(
			&netRevenueUSD, &totalServiceFeeUSD, &grossRevenueUSD,
			&netRevenueEvent, &totalServiceFeeEvent, &grossRevenueEvent,
		)

		// Query Attendees & Purchases List reading actual recorded purchase financial amounts directly
		attendeeRows, err := db.Query(`
			SELECT p.id, p.order_number, p.customer_name, p.customer_email, COALESCE(p.customer_phone, ''), 
				COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal) as base_usd,
				COALESCE(NULLIF(p.service_fee_usd, 0), p.service_fee) as fee_usd,
				COALESCE(NULLIF(p.total_amount_usd, 0), p.total_amount) as gross_usd,
				CASE
					WHEN UPPER(COALESCE(p.currency, '')) = UPPER($2) THEN p.subtotal
					WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.subtotal / p.exchange_rate
					ELSE p.subtotal_usd
				END as base_event,
				CASE
					WHEN UPPER(COALESCE(p.currency, '')) = UPPER($2) THEN p.service_fee
					WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.service_fee / p.exchange_rate
					ELSE p.service_fee_usd
				END as fee_event,
				CASE
					WHEN UPPER(COALESCE(p.currency, '')) = UPPER($2) THEN p.total_amount
					WHEN COALESCE(p.exchange_rate, 0) > 0 THEN p.total_amount / p.exchange_rate
					ELSE p.total_amount_usd
				END as gross_event,
				'USD' as currency, 
				p.status, p.created_at,
				COALESCE((
					SELECT STRING_AGG(pi.quantity || 'x ' || pi.ticket_name, ', ')
					FROM purchase_items pi WHERE pi.purchase_id = p.id
				), 'Boleto General') as ticket_details,
				COALESCE(NULLIF(p.rp_code, ''), COALESCE(rp.code, '')) as rp_code,
				COALESCE(rp.name, '') as rp_name
			FROM purchases p
			LEFT JOIN event_rps rp ON rp.id = p.rp_id
			WHERE p.event_id = $1 AND p.status = 'completed'`+timeClause+`
			ORDER BY p.created_at DESC
		`, eventID, eventCurrency)

		attendees := make([]AttendeeRecord, 0)
		totalOrders := 0

		if err == nil {
			defer attendeeRows.Close()
			for attendeeRows.Next() {
				var att AttendeeRecord
				var rawCurrency string

				if err := attendeeRows.Scan(
					&att.OrderID, &att.OrderNumber, &att.CustomerName, &att.CustomerEmail, &att.CustomerPhone,
					&att.BaseAmountUSD, &att.ServiceFeeUSD, &att.TotalAmountUSD,
					&att.BaseAmountEvent, &att.ServiceFeeEvent, &att.TotalAmountEvent,
					&rawCurrency, &att.Status, &att.CreatedAt, &att.TicketDetails,
					&att.RPCode, &att.RPName,
				); err == nil {
					att.Currency = "USD"
					att.EventCurrency = eventCurrency

					// Check if scanned in ticket_scans table
					var scannedAt time.Time
					var scanID int64
					scanErr := db.QueryRow(`
						SELECT id, scanned_at FROM ticket_scans 
						WHERE order_number = $1 OR ticket_serial LIKE $2
						LIMIT 1
					`, att.OrderNumber, att.OrderNumber+"-%").Scan(&scanID, &scannedAt)

					if scanErr == nil {
						att.Scanned = true
						att.ScannedAt = scannedAt.Format("15:04:05 02/01/2006")
					}

					attendees = append(attendees, att)
					totalOrders++
				}
			}
		}

		eventRPsStats, _ := queryRPsWithStats(db, "WHERE rp.event_id = $1", eventID)

		resp := EventStatsResponse{
			EventID:               eventID,
			EventName:             eventName,
			EventCurrency:         eventCurrency,
			EventDate:             eventDate,
			VenueAddress:          venueAddress,
			City:                  city,
			UserRole:              userRole,
			NetRevenueUSD:         netRevenueUSD,
			TotalServiceFeeUSD:    totalServiceFeeUSD,
			GrossRevenueUSD:       grossRevenueUSD,
			NetRevenueEvent:       netRevenueEvent,
			TotalServiceFeeEvent:  totalServiceFeeEvent,
			GrossRevenueEvent:     grossRevenueEvent,
			TotalTicketsCapacity:  totalCapacity,
			TotalTicketsSold:      totalSold,
			TotalTicketsRemaining: totalCapacity - totalSold,
			OccupancyPercentage:   occupancyPercentage,
			TotalOrders:           totalOrders,
			CategoryStats:         categoryStats,
			Attendees:             attendees,
			RPsStats:              eventRPsStats,
			TimeRange:             timeRange,
		}

		writeJSON(w, http.StatusOK, resp)
	}
}

// ExportAttendeesCSVHandler exporta la lista de compradores/asistentes de un evento en formato CSV con soporte UTF-8 BOM para Excel
func ExportAttendeesCSVHandler(db *sql.DB, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}

		// Session check
		user, err := GetAuthenticatedUser(r, db, rdb)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		userID := user.ID

		eventIDStr := r.URL.Query().Get("event_id")
		eventID, err := strconv.ParseInt(eventIDStr, 10, 64)
		if err != nil || eventID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid event_id"})
			return
		}

		// Verify event & role
		var userRole string
		_ = db.QueryRow("SELECT role FROM users WHERE id = $1", userID).Scan(&userRole)

		var eventName string
		var organizerID int64
		err = db.QueryRow("SELECT name, organizer_id FROM events WHERE id = $1", eventID).Scan(&eventName, &organizerID)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "event not found"})
			return
		}

		hasPermission := userRole == "administrador" || organizerID == userID
		if !hasPermission && userRole == "staff_invitaciones" {
			var assignedCount int
			_ = db.QueryRow("SELECT COUNT(*) FROM user_assigned_events WHERE user_id = $1 AND event_id = $2", userID, eventID).Scan(&assignedCount)
			if assignedCount > 0 {
				hasPermission = true
			}
		}

		if !hasPermission {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden: cannot export this event"})
			return
		}

		// Query attendees
		var selectColumn, headerAmount string
		if strings.EqualFold(strings.TrimSpace(userRole), "administrador") {
			selectColumn = "COALESCE(NULLIF(p.total_amount_usd, 0), p.total_amount)"
			headerAmount = "Total Bruto Pagado ($ USD)"
		} else {
			selectColumn = "COALESCE(NULLIF(p.subtotal_usd, 0), p.subtotal)"
			headerAmount = "Monto Neto Recaudado ($ USD)"
		}

		rows, err := db.Query(fmt.Sprintf(`
			SELECT p.id, p.order_number, p.customer_name, p.customer_email, COALESCE(p.customer_phone, ''), 
			       %s as amount_usd, p.status, p.created_at,
			       COALESCE(p.rsvp_status, 'pending') as rsvp_status,
			       p.rsvp_at,
			       COALESCE(p.rsvp_notes, '') as rsvp_notes,
			       COALESCE(p.event_zone, '') as event_zone,
			       COALESCE(NULLIF(p.rp_code, ''), COALESCE(rp.code, '')) as rp_code,
			       COALESCE(rp.name, '') as rp_name
			FROM purchases p
			LEFT JOIN event_rps rp ON rp.id = p.rp_id
			WHERE p.event_id = $1 AND p.status = 'completed'
			ORDER BY p.created_at DESC
		`, selectColumn), eventID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db query error"})
			return
		}
		defer rows.Close()

		var buf bytes.Buffer
		// UTF-8 BOM byte sequence so Microsoft Excel opens special characters correctly
		buf.Write([]byte{0xEF, 0xBB, 0xBF})

		writer := csv.NewWriter(&buf)

		// Header
		_ = writer.Write([]string{
			"Número de Orden",
			"Nombre del Asistente",
			"Correo Electrónico",
			"Teléfono",
			"Zona",
			"Detalle de Boletos",
			"Código RP",
			"Nombre RP",
			headerAmount,
			"Fecha de Emisión",
			"Confirmación RSVP",
			"Fecha Confirmación RSVP",
			"Notas RSVP / Call Center",
			"Estado Escáner / Ingreso",
		})

		for rows.Next() {
			var purID int64
			var orderNum, custName, custEmail, custPhone, status, rsvpStatus, rsvpNotes, eventZone, rpCode, rpName string
			var rsvpAt sql.NullTime
			var amountUSD float64
			var createdAt time.Time

			if err := rows.Scan(&purID, &orderNum, &custName, &custEmail, &custPhone, &amountUSD, &status, &createdAt, &rsvpStatus, &rsvpAt, &rsvpNotes, &eventZone, &rpCode, &rpName); err == nil {
				// Query ticket items
				var itemsStr string
				itemRows, itemErr := db.Query(`
					SELECT ticket_name, quantity 
					FROM purchase_items 
					WHERE purchase_id = $1
				`, purID)
				if itemErr == nil {
					var itemParts []string
					for itemRows.Next() {
						var tName string
						var qty int
						if err := itemRows.Scan(&tName, &qty); err == nil {
							itemParts = append(itemParts, fmt.Sprintf("%s (x%d)", tName, qty))
						}
					}
					itemRows.Close()
					itemsStr = strings.Join(itemParts, " | ")
				}

				// Check scan status
				var scanCount int
				_ = db.QueryRow("SELECT COUNT(*) FROM ticket_scans WHERE order_number = $1 OR ticket_serial LIKE $2", orderNum, orderNum+"-%").Scan(&scanCount)

				scannedLabel := "Pendiente por Ingresar"
				if scanCount > 0 {
					scannedLabel = fmt.Sprintf("Ingresado (%d escaneos)", scanCount)
				}

				rsvpLabel := "Pendiente"
				switch strings.ToLower(rsvpStatus) {
				case "confirmed":
					rsvpLabel = "Confirmado"
				case "declined":
					rsvpLabel = "No Asistirá / Declinado"
				case "no_answer":
					rsvpLabel = "No Contestó / Volver a llamar"
				case "uncertain":
					rsvpLabel = "Por Confirmar / En Duda"
				case "wrong_phone":
					rsvpLabel = "Teléfono Erróneo"
				}

				rsvpDateStr := "-"
				if rsvpAt.Valid {
					rsvpDateStr = rsvpAt.Time.Format("2006-01-02 15:04:05")
				}

				_ = writer.Write([]string{
					orderNum,
					custName,
					custEmail,
					custPhone,
					eventZone,
					itemsStr,
					rpCode,
					rpName,
					fmt.Sprintf("$%.2f", amountUSD),
					createdAt.Format("2006-01-02 15:04:05"),
					rsvpLabel,
					rsvpDateStr,
					rsvpNotes,
					scannedLabel,
				})
			}
		}

		writer.Flush()

		safeFileName := strings.ReplaceAll(eventName, " ", "_")
		safeFileName = strings.ReplaceAll(safeFileName, "/", "_")

		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"Asistentes_%s_%d.csv\"", safeFileName, eventID))
		w.Header().Set("Content-Length", fmt.Sprintf("%d", buf.Len()))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}
}
