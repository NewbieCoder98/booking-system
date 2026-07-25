package booking

import (
	"fmt"
	"sync/atomic"
	"testing"
)

var testDBCounter int64

// newTestSQLiteStore opens a fresh in-memory SQLite database per test.
// "cache=shared" keeps the single connection (see SetMaxOpenConns(1) in
// sqlite_store.go) pointed at the same in-memory database rather than
// each connection getting its own throwaway copy — but an unqualified
// "file::memory:" name is process-global in SQLite's shared-cache mode,
// so every test would silently share (and pollute) the same database.
// Giving each store its own name avoids that cross-test leakage.
func newTestSQLiteStore(t *testing.T) *SQLiteStore {
	t.Helper()
	id := atomic.AddInt64(&testDBCounter, 1)
	dsn := fmt.Sprintf("file:testdb%d?mode=memory&cache=shared", id)
	store, err := NewSQLiteStore(dsn)
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	return store
}

// These mirror the MemoryStore tests in store_test.go — the same
// business rules (double-booking prevention, correct seeding) must hold
// no matter which Store implementation is behind the API.

func TestSQLiteStore_SeedsDefaults(t *testing.T) {
	store := newTestSQLiteStore(t)

	services := store.ListServices()
	if len(services) != 3 {
		t.Fatalf("got %d seeded services, want 3", len(services))
	}
	stylists := store.ListStylists()
	if len(stylists) != 2 {
		t.Fatalf("got %d seeded stylists, want 2", len(stylists))
	}
}

func TestSQLiteStore_CreateBooking_PreventsOverlap(t *testing.T) {
	store := newTestSQLiteStore(t)

	first := Booking{
		StylistID:     "sty-alex",
		CustomerName:  "Jane",
		CustomerEmail: "jane@example.com",
		StartTime:     mustTime(t, "2026-08-01T10:00:00Z"),
		EndTime:       mustTime(t, "2026-08-01T10:30:00Z"),
	}
	if _, err := store.CreateBooking(first); err != nil {
		t.Fatalf("first booking: %v", err)
	}

	overlapping := first
	overlapping.StartTime = mustTime(t, "2026-08-01T10:15:00Z")
	overlapping.EndTime = mustTime(t, "2026-08-01T10:45:00Z")
	if _, err := store.CreateBooking(overlapping); err != ErrOverlap {
		t.Fatalf("expected ErrOverlap, got %v", err)
	}
}

func TestSQLiteStore_CancelBooking(t *testing.T) {
	store := newTestSQLiteStore(t)

	created, err := store.CreateBooking(Booking{
		StylistID:     "sty-alex",
		CustomerName:  "Jane",
		CustomerEmail: "jane@example.com",
		StartTime:     mustTime(t, "2026-08-01T10:00:00Z"),
		EndTime:       mustTime(t, "2026-08-01T10:30:00Z"),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := store.CancelBooking(created.ID); err != nil {
		t.Fatalf("cancel: %v", err)
	}

	// Cancelled bookings must free up the slot, same rule as MemoryStore.
	if _, err := store.CreateBooking(Booking{
		StylistID:     "sty-alex",
		CustomerName:  "Bob",
		CustomerEmail: "bob@example.com",
		StartTime:     mustTime(t, "2026-08-01T10:00:00Z"),
		EndTime:       mustTime(t, "2026-08-01T10:30:00Z"),
	}); err != nil {
		t.Fatalf("expected rebooking the freed slot to succeed, got: %v", err)
	}
}

func TestSQLiteStore_CancelBooking_NotFound(t *testing.T) {
	store := newTestSQLiteStore(t)
	if err := store.CancelBooking("does-not-exist"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
