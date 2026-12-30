package database

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq" // Driver de PostgreSQL
	"golang.org/x/crypto/bcrypt"
)

func InitDB() (*sql.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dbUser := os.Getenv("DB_USER")
		dbPassword := os.Getenv("DB_PASSWORD")
		dbName := os.Getenv("DB_NAME")
		dbHost := os.Getenv("DB_HOST")
		if dbHost == "" {
			dbHost = "localhost"
		}
		dbPort := os.Getenv("DB_PORT")
		if dbPort == "" {
			dbPort = "5432"
		}
		if dbUser != "" && dbPassword != "" && dbName != "" {
			dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, dbHost, dbPort, dbName)
		} else {
			return nil, fmt.Errorf("DATABASE_URL environment variable not set and fallback DB credentials incomplete")
		}
	}

	var db *sql.DB
	var err error

	for i := 0; i < 5; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			err = db.Ping()
			if err == nil {
				fmt.Println("¡Conectado exitosamente a PostgreSQL desde Go!")
				// Asegurar tablas existen
				if err := createTables(db); err != nil {
					return nil, fmt.Errorf("error creando tablas: %w", err)
				}
				_ = seedInitialAdmin(db)
				return db, nil
			}
		}
		fmt.Println("Esperando a PostgreSQL...")
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("no se pudo conectar a la base de datos: %w", err)
}

func createTables(db *sql.DB) error {
	// Create users table
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'organizador',
		created_at TIMESTAMPTZ DEFAULT now()
	)
	`); err != nil {
		return fmt.Errorf("error creating users table: %w", err)
	}

	// Add/update role constraint to support administrador, organizador, cliente, and staff_invitaciones
	if _, err := db.Exec(`
	DO $$
	BEGIN
		ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
		ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('administrador','organizador','cliente','staff_invitaciones'));
	END$$
	`); err != nil {
		return fmt.Errorf("error adding role constraint: %w", err)
	}

	// Create user_assigned_events table for staff permissions per event
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS user_assigned_events (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		created_at TIMESTAMPTZ DEFAULT now(),
		UNIQUE (user_id, event_id)
	);
	CREATE INDEX IF NOT EXISTS idx_user_assigned_events_user ON user_assigned_events(user_id);
	CREATE INDEX IF NOT EXISTS idx_user_assigned_events_event ON user_assigned_events(event_id);
	`); err != nil {
		return fmt.Errorf("error creating user_assigned_events table: %w", err)
	}

	// Create user_sessions table for 100% session persistence across server restarts
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS user_sessions (
		id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMPTZ DEFAULT now(),
		expires_at TIMESTAMPTZ NOT NULL
	)
	`); err != nil {
		return fmt.Errorf("error creating user_sessions table: %w", err)
	}

	// Create customer_profiles table for buyers
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS customer_profiles (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		full_name TEXT NOT NULL DEFAULT '',
		phone TEXT DEFAULT '',
		created_at TIMESTAMPTZ DEFAULT now(),
		UNIQUE (user_id)
	)
	`); err != nil {
		return fmt.Errorf("error creating customer_profiles table: %w", err)
	}

	// Create organizer_profiles table
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS organizer_profiles (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		full_name TEXT NOT NULL DEFAULT '',
		phone TEXT,
		email TEXT,
		category TEXT,
		city TEXT,
		type_organizer TEXT DEFAULT 'organizador' CHECK (type_organizer IN ('organizador', 'promotor', 'staff_invitaciones')),
		experience_area TEXT,
		document_id TEXT UNIQUE,
		created_at TIMESTAMPTZ DEFAULT now(),
		UNIQUE (user_id)
	)
	`); err != nil {
		return fmt.Errorf("error creating organizer_profiles table: %w", err)
	}

	// Update type_organizer constraint to include 'staff_invitaciones'
	_, _ = db.Exec(`
		ALTER TABLE organizer_profiles DROP CONSTRAINT IF EXISTS organizer_profiles_type_organizer_check;
		ALTER TABLE organizer_profiles ADD CONSTRAINT organizer_profiles_type_organizer_check CHECK (type_organizer IN ('organizador', 'promotor', 'staff_invitaciones'));
	`)

	// Create events table
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS events (
		id SERIAL PRIMARY KEY,
		organizer_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		category TEXT NOT NULL,
		image_url TEXT,
		country TEXT NOT NULL,
		city TEXT NOT NULL,
		venue_address TEXT NOT NULL,
		event_date TEXT NOT NULL,
		doors_open_time TEXT NOT NULL,
		show_start_time TEXT NOT NULL,
		sale_start_date TEXT NOT NULL,
		sale_start_time TEXT NOT NULL,
		max_tickets_per_user INTEGER DEFAULT 4,
		status TEXT DEFAULT 'Publicado',
		currency TEXT DEFAULT 'USD',
		spotify_url TEXT DEFAULT '',
		apple_music_url TEXT DEFAULT '',
		youtube_url TEXT DEFAULT '',
		instagram_url TEXT DEFAULT '',
		tiktok_url TEXT DEFAULT '',
		created_at TIMESTAMPTZ DEFAULT now()
	);
	ALTER TABLE events ADD COLUMN IF NOT EXISTS status TEXT DEFAULT 'Publicado';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS currency TEXT DEFAULT 'USD';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS spotify_url TEXT DEFAULT '';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS apple_music_url TEXT DEFAULT '';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS youtube_url TEXT DEFAULT '';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS instagram_url TEXT DEFAULT '';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS tiktok_url TEXT DEFAULT '';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS service_fee_percentage NUMERIC(5, 2) DEFAULT 20.00;
	ALTER TABLE events ADD COLUMN IF NOT EXISTS courtesy_quota INTEGER DEFAULT 0;
	ALTER TABLE events ADD COLUMN IF NOT EXISTS is_private BOOLEAN DEFAULT FALSE;
	ALTER TABLE events ADD COLUMN IF NOT EXISTS private_type VARCHAR(20) DEFAULT 'interactivo';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS access_code VARCHAR(100) DEFAULT '';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS ticket_ad_image_url TEXT DEFAULT '';
	ALTER TABLE events ADD COLUMN IF NOT EXISTS has_rps BOOLEAN DEFAULT FALSE;
	`); err != nil {
		return fmt.Errorf("error creating events table: %w", err)
	}

	// Create event_rps table for RP referral tracking per event
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS event_rps (
		id SERIAL PRIMARY KEY,
		event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		code TEXT NOT NULL,
		phone TEXT DEFAULT '',
		commission_pct NUMERIC(5, 2) DEFAULT 0.00,
		active BOOLEAN DEFAULT TRUE,
		created_at TIMESTAMPTZ DEFAULT now(),
		UNIQUE (event_id, code)
	);
	`); err != nil {
		return fmt.Errorf("error creating event_rps table: %w", err)
	}

	// Create ticket_categories table
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS ticket_categories (
		id SERIAL PRIMARY KEY,
		event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		price NUMERIC(10, 2) NOT NULL,
		capacity INTEGER NOT NULL,
		description TEXT DEFAULT '',
		is_2x1 BOOLEAN DEFAULT FALSE
	);
	ALTER TABLE ticket_categories ADD COLUMN IF NOT EXISTS is_2x1 BOOLEAN DEFAULT FALSE;
	`); err != nil {
		return fmt.Errorf("error creating ticket_categories table: %w", err)
	}

	// Create purchases table
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS purchases (
		id SERIAL PRIMARY KEY,
		order_number TEXT NOT NULL UNIQUE,
		event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		customer_name TEXT NOT NULL,
		customer_email TEXT NOT NULL,
		customer_phone TEXT DEFAULT '',
		subtotal NUMERIC(12, 2) DEFAULT 0.00,
		service_fee NUMERIC(12, 2) DEFAULT 0.00,
		total_amount NUMERIC(12, 2) NOT NULL,
		subtotal_usd NUMERIC(12, 2) DEFAULT 0.00,
		service_fee_usd NUMERIC(12, 2) DEFAULT 0.00,
		total_amount_usd NUMERIC(12, 2) DEFAULT 0.00,
		currency TEXT DEFAULT 'USD',
		event_currency TEXT DEFAULT 'USD',
		exchange_rate NUMERIC(12, 6) DEFAULT 1.0,
		stripe_payment_intent_id TEXT DEFAULT '',
		status TEXT NOT NULL DEFAULT 'completed',
		is_courtesy BOOLEAN DEFAULT FALSE,
		courtesy_note TEXT DEFAULT '',
		created_at TIMESTAMPTZ DEFAULT now()
	);
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS subtotal NUMERIC(12, 2) DEFAULT 0.00;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS service_fee NUMERIC(12, 2) DEFAULT 0.00;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS subtotal_usd NUMERIC(12, 2) DEFAULT 0.00;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS service_fee_usd NUMERIC(12, 2) DEFAULT 0.00;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS total_amount_usd NUMERIC(12, 2) DEFAULT 0.00;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS event_currency TEXT DEFAULT 'USD';
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS exchange_rate NUMERIC(12, 6) DEFAULT 1.0;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS is_courtesy BOOLEAN DEFAULT FALSE;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS courtesy_note TEXT DEFAULT '';
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS rsvp_status VARCHAR(20) DEFAULT 'pending';
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS rsvp_at TIMESTAMPTZ NULL;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS rsvp_notes TEXT DEFAULT '';
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS event_zone TEXT DEFAULT '';
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS rp_id INTEGER REFERENCES event_rps(id) ON DELETE SET NULL;
	ALTER TABLE purchases ADD COLUMN IF NOT EXISTS rp_code TEXT DEFAULT '';
	`); err != nil {
		return fmt.Errorf("error creating purchases table: %w", err)
	}

	// Create purchase_items table
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS purchase_items (
		id SERIAL PRIMARY KEY,
		purchase_id INTEGER NOT NULL REFERENCES purchases(id) ON DELETE CASCADE,
		ticket_category_id INTEGER NOT NULL REFERENCES ticket_categories(id) ON DELETE CASCADE,
		ticket_name TEXT NOT NULL,
		price NUMERIC(12, 2) NOT NULL,
		price_usd NUMERIC(12, 2) DEFAULT 0.00,
		price_native NUMERIC(12, 2) DEFAULT 0.00,
		quantity INTEGER NOT NULL
	);
	ALTER TABLE purchase_items ADD COLUMN IF NOT EXISTS price_usd NUMERIC(12, 2) DEFAULT 0.00;
	ALTER TABLE purchase_items ADD COLUMN IF NOT EXISTS price_native NUMERIC(12, 2) DEFAULT 0.00;
	ALTER TABLE purchase_items ADD COLUMN IF NOT EXISTS event_zone TEXT DEFAULT '';
	`); err != nil {
		return fmt.Errorf("error creating purchase_items table: %w", err)
	}

	// Create ticket_scans table for venue scanner validation
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS ticket_scans (
		id SERIAL PRIMARY KEY,
		order_number TEXT NOT NULL,
		ticket_serial TEXT NOT NULL UNIQUE,
		event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		scanned_at TIMESTAMPTZ DEFAULT now(),
		scanned_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
		device_info TEXT DEFAULT ''
	);
	`); err != nil {
		return fmt.Errorf("error creating ticket_scans table: %w", err)
	}

	// Create currency_rates table (admin-configurable static exchange rates in MXN)
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS currency_rates (
		code VARCHAR(10) PRIMARY KEY,
		name TEXT NOT NULL DEFAULT '',
		mxn_rate NUMERIC(14, 6) NOT NULL,
		updated_at TIMESTAMPTZ DEFAULT now()
	);
	INSERT INTO currency_rates (code, name, mxn_rate) VALUES
		('MXN', 'Peso Mexicano', 1.000000),
		('USD', 'Dólar Estadounidense', 21.000000),
		('EUR', 'Euro', 25.000000),
		('GBP', 'Libra Esterlina', 29.500000),
		('CAD', 'Dólar Canadiense', 16.800000),
		('PEN', 'Sol Peruano', 5.600000),
		('BRL', 'Real Brasileño', 3.800000),
		('COP', 'Peso Colombiano', 0.005200),
		('CLP', 'Peso Chileno', 0.022500),
		('ARS', 'Peso Argentino', 0.022000)
	ON CONFLICT (code) DO NOTHING;
	`); err != nil {
		return fmt.Errorf("error creating currency_rates table: %w", err)
	}

	// Update legacy categories: change 'Teatro' or 'Teatro y Artes Escénicas' to 'Arte'
	if _, err := db.Exec(`
		UPDATE events 
		SET category = 'Arte' 
		WHERE category = 'Teatro' OR category = 'Teatro y Artes Escénicas'
	`); err != nil {
		fmt.Printf("Warning: failed to migrate Teatro categories: %v\n", err)
	}

	// Migration: Make purchase_items.ticket_category_id ON DELETE SET NULL to preserve purchases
	_, _ = db.Exec(`
		ALTER TABLE purchase_items DROP CONSTRAINT IF EXISTS purchase_items_ticket_category_id_fkey;
		ALTER TABLE purchase_items ALTER COLUMN ticket_category_id DROP NOT NULL;
		ALTER TABLE purchase_items ADD CONSTRAINT purchase_items_ticket_category_id_fkey FOREIGN KEY (ticket_category_id) REFERENCES ticket_categories(id) ON DELETE SET NULL;
	`)

	// Migration: Restore decremented capacity to total capacity for existing ticket_categories
	_, _ = db.Exec(`
		UPDATE ticket_categories tc
		SET capacity = tc.capacity + sub.total_sold
		FROM (
			SELECT pi.ticket_category_id, SUM(pi.quantity) as total_sold
			FROM purchase_items pi
			JOIN purchases p ON pi.purchase_id = p.id
			WHERE pi.ticket_category_id IS NOT NULL AND p.status = 'completed'
			GROUP BY pi.ticket_category_id
		) sub
		WHERE tc.id = sub.ticket_category_id AND tc.capacity < sub.total_sold;
	`)

	return createSeatsTables(db)
}

func createSeatsTables(db *sql.DB) error {
	// 1. seats table (venue master layout)
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS seats (
		id SERIAL PRIMARY KEY,
		venue_name TEXT NOT NULL DEFAULT 'Auditorio Charles Chaplin',
		row_label TEXT NOT NULL,
		seat_number INTEGER NOT NULL,
		block TEXT NOT NULL DEFAULT 'IZQ',
		is_wheelchair BOOLEAN DEFAULT FALSE,
		UNIQUE (venue_name, row_label, seat_number)
	);
	`); err != nil {
		return fmt.Errorf("error creating seats table: %w", err)
	}

	// 2. event_seats table (seat status per event)
	if _, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS event_seats (
		id SERIAL PRIMARY KEY,
		event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		seat_id INTEGER NOT NULL REFERENCES seats(id) ON DELETE CASCADE,
		ticket_category_id INTEGER REFERENCES ticket_categories(id) ON DELETE SET NULL,
		status TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'held', 'sold')),
		locked_until TIMESTAMPTZ,
		session_id TEXT DEFAULT '',
		purchase_id INTEGER REFERENCES purchases(id) ON DELETE SET NULL,
		created_at TIMESTAMPTZ DEFAULT now(),
		UNIQUE (event_id, seat_id)
	);
	`); err != nil {
		return fmt.Errorf("error creating event_seats table: %w", err)
	}

	// 3. Add seat tracking columns to purchase_items
	_, _ = db.Exec(`
		ALTER TABLE purchase_items ADD COLUMN IF NOT EXISTS seat_id INTEGER REFERENCES seats(id) ON DELETE SET NULL;
		ALTER TABLE purchase_items ADD COLUMN IF NOT EXISTS seat_label TEXT DEFAULT '';
	`)

	// 4. Seed master seating layout for Auditorio Charles Chaplin
	return seedAuditorioCharlesChaplin(db)
}

func seedAuditorioCharlesChaplin(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM seats WHERE venue_name = 'Auditorio Charles Chaplin'").Scan(&count)
	if err == nil && count >= 672 { // 24 rows * 28 seats = 672 seats
		return nil
	}

	fmt.Println("[SEEDS] Generando mapa maestro de asientos para Auditorio Charles Chaplin (Filas A-X, Asientos 1-28)...")
	rows := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X"}
	wheelchairRows := map[string]bool{"F": true, "J": true, "K": true, "O": true, "P": true, "W": true}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO seats (venue_name, row_label, seat_number, block, is_wheelchair)
		VALUES ('Auditorio Charles Chaplin', $1, $2, $3, $4)
		ON CONFLICT (venue_name, row_label, seat_number) DO NOTHING
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, row := range rows {
		isWcRow := wheelchairRows[row]
		for s := 1; s <= 28; s++ {
			block := "IZQ"
			if s > 14 {
				block = "DER"
			}
			isWc := isWcRow && (s == 1 || s == 2 || s == 27 || s == 28)
			if _, err := stmt.Exec(row, s, block, isWc); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func seedInitialAdmin(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	fmt.Println("[SEEDS] Creando usuario administrador inicial (admin@roveni.com)...")
	hash, err := bcrypt.GenerateFromPassword([]byte("Admin1234!"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	var adminID int64
	err = db.QueryRow(`
		INSERT INTO users (email, password_hash, role)
		VALUES ('admin@roveni.com', $1, 'administrador')
		RETURNING id
	`, string(hash)).Scan(&adminID)
	if err != nil {
		return err
	}

	_, _ = db.Exec(`
		INSERT INTO organizer_profiles (user_id, full_name, phone, email, type_organizer)
		VALUES ($1, 'Administrador Roveni', '5512345678', 'admin@roveni.com', 'organizador')
		ON CONFLICT (user_id) DO NOTHING
	`, adminID)

	fmt.Println("¡Usuario administrador inicial creado exitosamente: admin@roveni.com / Admin1234!")
	return nil
}


