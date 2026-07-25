package booking

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, no cgo required
)

// SQLiteStore is a Store implementation backed by a real SQLite database.
// It satisfies the exact same Store interface as MemoryStore — nothing
// in the API layer needs to know or care which one is in use. This is
// the payoff of designing around an interface from day one: swapping
// persistence is a one-line change in main.go, not a rewrite.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore opens (or creates) a SQLite database at path, creates
// the schema if it doesn't exist yet, and seeds the same default
// services/stylists MemoryStore uses — so the app behaves identically on
// first run regardless of which store backs it.
func NewSQLiteStore(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// SQLite only really supports one writer at a time; capping the pool
	// at 1 connection avoids "database is locked" errors under
	// concurrent requests, trading a little throughput for correctness.
	db.SetMaxOpenConns(1)

	store := &SQLiteStore{db: db}
	if err := store.migrate(); err != nil {
		return nil, err
	}
	if err := store.seed(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *SQLiteStore) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS services (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			duration_minutes INTEGER NOT NULL,
			price_cents INTEGER NOT NULL
		);
		CREATE TABLE IF NOT EXISTS stylists (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS bookings (
			id TEXT PRIMARY KEY,
			customer_name TEXT NOT NULL,
			customer_email TEXT NOT NULL,
			customer_phone TEXT NOT NULL,
			service_id TEXT NOT NULL,
			stylist_id TEXT NOT NULL,
			start_time TEXT NOT NULL,
			end_time TEXT NOT NULL,
			status TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS counters (
			name TEXT PRIMARY KEY,
			value INTEGER NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}
	return nil
}

// seed inserts the default services/stylists only if the tables are
// empty, so restarting the app against an existing database never
// duplicates or resets real data.
func (s *SQLiteStore) seed() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM services`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	defaults := []Service{
		{ID: "svc-haircut", Name: "Haircut", DurationMinutes: 30, PriceCents: 2000},
		{ID: "svc-beard", Name: "Beard trim", DurationMinutes: 15, PriceCents: 1000},
		{ID: "svc-color", Name: "Hair coloring", DurationMinutes: 90, PriceCents: 6000},
	}
	for _, svc := range defaults {
		if _, err := s.db.Exec(
			`INSERT INTO services (id, name, duration_minutes, price_cents) VALUES (?, ?, ?, ?)`,
			svc.ID, svc.Name, svc.DurationMinutes, svc.PriceCents,
		); err != nil {
			return err
		}
	}

	stylists := []Stylist{
		{ID: "sty-alex", Name: "Alex"},
		{ID: "sty-jo", Name: "Jo"},
	}
	for _, sty := range stylists {
		if _, err := s.db.Exec(`INSERT INTO stylists (id, name) VALUES (?, ?)`, sty.ID, sty.Name); err != nil {
			return err
		}
	}

	return nil
}

func (s *SQLiteStore) ListServices() []Service {
	rows, err := s.db.Query(`SELECT id, name, duration_minutes, price_cents FROM services`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []Service
	for rows.Next() {
		var svc Service
		if err := rows.Scan(&svc.ID, &svc.Name, &svc.DurationMinutes, &svc.PriceCents); err == nil {
			out = append(out, svc)
		}
	}
	return out
}

func (s *SQLiteStore) ListStylists() []Stylist {
	rows, err := s.db.Query(`SELECT id, name FROM stylists`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []Stylist
	for rows.Next() {
		var sty Stylist
		if err := rows.Scan(&sty.ID, &sty.Name); err == nil {
			out = append(out, sty)
		}
	}
	return out
}

func (s *SQLiteStore) GetService(id string) (Service, bool) {
	var svc Service
	err := s.db.QueryRow(`SELECT id, name, duration_minutes, price_cents FROM services WHERE id = ?`, id).
		Scan(&svc.ID, &svc.Name, &svc.DurationMinutes, &svc.PriceCents)
	if err != nil {
		return Service{}, false
	}
	return svc, true
}

func (s *SQLiteStore) GetStylist(id string) (Stylist, bool) {
	var sty Stylist
	err := s.db.QueryRow(`SELECT id, name FROM stylists WHERE id = ?`, id).Scan(&sty.ID, &sty.Name)
	if err != nil {
		return Stylist{}, false
	}
	return sty, true
}

// scanBookings is a small shared helper so ListBookingsForStylistOnDay,
// ListAllBookings, and the overlap check in CreateBooking don't each
// repeat the same row-scanning boilerplate.
func scanBookings(rows *sql.Rows) []Booking {
	defer rows.Close()

	var out []Booking
	for rows.Next() {
		var b Booking
		var start, end string
		if err := rows.Scan(&b.ID, &b.CustomerName, &b.CustomerEmail, &b.CustomerPhone,
			&b.ServiceID, &b.StylistID, &start, &end, &b.Status); err != nil {
			continue
		}
		b.StartTime, _ = time.Parse(time.RFC3339, start)
		b.EndTime, _ = time.Parse(time.RFC3339, end)
		out = append(out, b)
	}
	return out
}

func (s *SQLiteStore) ListBookingsForStylistOnDay(stylistID string, day time.Time) []Booking {
	rows, err := s.db.Query(
		`SELECT id, customer_name, customer_email, customer_phone, service_id, stylist_id, start_time, end_time, status
		 FROM bookings WHERE stylist_id = ? AND status = ?`,
		stylistID, StatusConfirmed,
	)
	if err != nil {
		return nil
	}

	var out []Booking
	for _, b := range scanBookings(rows) {
		if sameDay(b.StartTime, day) {
			out = append(out, b)
		}
	}
	return out
}

// CreateBooking re-checks the overlap rule in Go (using the same
// overlaps() helper MemoryStore uses) rather than in SQL — this keeps
// the actual business rule defined in exactly one place regardless of
// which storage backend is active, instead of two copies that could
// silently drift apart.
func (s *SQLiteStore) CreateBooking(b Booking) (Booking, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Booking{}, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(
		`SELECT id, customer_name, customer_email, customer_phone, service_id, stylist_id, start_time, end_time, status
		 FROM bookings WHERE stylist_id = ? AND status = ?`,
		b.StylistID, StatusConfirmed,
	)
	if err != nil {
		return Booking{}, err
	}
	for _, existing := range scanBookings(rows) {
		if overlaps(b.StartTime, b.EndTime, existing.StartTime, existing.EndTime) {
			return Booking{}, ErrOverlap
		}
	}

	if _, err := tx.Exec(
		`INSERT INTO counters (name, value) VALUES ('booking', 1)
		 ON CONFLICT(name) DO UPDATE SET value = value + 1`,
	); err != nil {
		return Booking{}, err
	}
	var next int
	if err := tx.QueryRow(`SELECT value FROM counters WHERE name = 'booking'`).Scan(&next); err != nil {
		return Booking{}, err
	}

	b.ID = fmt.Sprintf("bkg-%d", next)
	b.Status = StatusConfirmed

	if _, err := tx.Exec(
		`INSERT INTO bookings (id, customer_name, customer_email, customer_phone, service_id, stylist_id, start_time, end_time, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.CustomerName, b.CustomerEmail, b.CustomerPhone, b.ServiceID, b.StylistID,
		b.StartTime.Format(time.RFC3339), b.EndTime.Format(time.RFC3339), b.Status,
	); err != nil {
		return Booking{}, err
	}

	if err := tx.Commit(); err != nil {
		return Booking{}, err
	}
	return b, nil
}

func (s *SQLiteStore) ListAllBookings() []Booking {
	rows, err := s.db.Query(
		`SELECT id, customer_name, customer_email, customer_phone, service_id, stylist_id, start_time, end_time, status FROM bookings`,
	)
	if err != nil {
		return nil
	}
	return scanBookings(rows)
}

func (s *SQLiteStore) CancelBooking(id string) error {
	result, err := s.db.Exec(`UPDATE bookings SET status = ? WHERE id = ?`, StatusCancelled, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
