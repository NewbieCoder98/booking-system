package booking

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrOverlap is returned when a booking would collide with an existing
// one for the same stylist. Defined as a sentinel error (rather than a
// plain string) so callers can check for this specific case with
// errors.Is instead of parsing error message text.
var ErrOverlap = errors.New("stylist is already booked in that time window")

// ErrNotFound is returned when a lookup (e.g. cancelling a booking) can't
// find the thing it was asked for.
var ErrNotFound = errors.New("not found")

// Store is everything the API layer needs from persistence. It knows
// nothing about HTTP, JSON, or how it's actually implemented — today
// that's an in-memory map, but a Postgres-backed implementation could
// satisfy this exact same interface with zero changes anywhere else.
type Store interface {
	ListServices() []Service
	ListStylists() []Stylist
	GetService(id string) (Service, bool)
	GetStylist(id string) (Stylist, bool)
	ListBookingsForStylistOnDay(stylistID string, day time.Time) []Booking
	CreateBooking(b Booking) (Booking, error)
	ListAllBookings() []Booking
	CancelBooking(id string) error
}

// MemoryStore is a Store implementation that keeps everything in memory,
// guarded by a mutex since multiple HTTP requests can arrive concurrently.
// Nothing here survives a restart — that's the trade-off for having zero
// external dependencies in an environment with no network access to fetch
// a database driver.
type MemoryStore struct {
	mu        sync.Mutex
	services  []Service
	stylists  []Stylist
	bookings  map[string]Booking
	nextID    int
}

// NewMemoryStore builds a store pre-seeded with a small, realistic set of
// services and stylists so the app is immediately demoable without any
// setup step.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		services: []Service{
			{ID: "svc-haircut", Name: "Haircut", DurationMinutes: 30, PriceCents: 2000},
			{ID: "svc-beard", Name: "Beard trim", DurationMinutes: 15, PriceCents: 1000},
			{ID: "svc-color", Name: "Hair coloring", DurationMinutes: 90, PriceCents: 6000},
		},
		stylists: []Stylist{
			{ID: "sty-alex", Name: "Alex"},
			{ID: "sty-jo", Name: "Jo"},
		},
		bookings: make(map[string]Booking),
	}
}

func (s *MemoryStore) ListServices() []Service {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Return a copy, not the internal slice — callers mutating the
	// returned slice must never be able to corrupt our internal state.
	out := make([]Service, len(s.services))
	copy(out, s.services)
	return out
}

func (s *MemoryStore) ListStylists() []Stylist {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Stylist, len(s.stylists))
	copy(out, s.stylists)
	return out
}

func (s *MemoryStore) GetService(id string) (Service, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, svc := range s.services {
		if svc.ID == id {
			return svc, true
		}
	}
	return Service{}, false
}

func (s *MemoryStore) GetStylist(id string) (Stylist, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sty := range s.stylists {
		if sty.ID == id {
			return sty, true
		}
	}
	return Stylist{}, false
}

func (s *MemoryStore) ListBookingsForStylistOnDay(stylistID string, day time.Time) []Booking {
	s.mu.Lock()
	defer s.mu.Unlock()

	var out []Booking
	for _, b := range s.bookings {
		if b.StylistID == stylistID && b.Status == StatusConfirmed && sameDay(b.StartTime, day) {
			out = append(out, b)
		}
	}
	return out
}

// CreateBooking validates that the requested slot doesn't overlap an
// existing confirmed booking for the same stylist, then stores it.
func (s *MemoryStore) CreateBooking(b Booking) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.bookings {
		if existing.StylistID != b.StylistID || existing.Status != StatusConfirmed {
			continue
		}
		if overlaps(b.StartTime, b.EndTime, existing.StartTime, existing.EndTime) {
			return Booking{}, ErrOverlap
		}
	}

	s.nextID++
	b.ID = fmt.Sprintf("bkg-%d", s.nextID)
	b.Status = StatusConfirmed
	s.bookings[b.ID] = b
	return b, nil
}

func (s *MemoryStore) ListAllBookings() []Booking {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]Booking, 0, len(s.bookings))
	for _, b := range s.bookings {
		out = append(out, b)
	}
	return out
}

func (s *MemoryStore) CancelBooking(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	b, ok := s.bookings[id]
	if !ok {
		return ErrNotFound
	}
	b.Status = StatusCancelled
	s.bookings[id] = b
	return nil
}

// overlaps reports whether time windows [aStart, aEnd) and [bStart, bEnd)
// share any moment in time. This is the classic interval-overlap check:
// two ranges overlap unless one ends before the other starts.
func overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
