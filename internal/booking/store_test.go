package booking

import (
	"errors"
	"testing"
	"time"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("bad test time %q: %v", s, err)
	}
	return parsed
}

func TestCreateBooking(t *testing.T) {
	tests := []struct {
		name        string
		existing    Booking // pre-created before the test's real attempt
		attempt     Booking
		wantErr     error
	}{
		{
			name: "no existing bookings, slot is free",
			attempt: Booking{
				StylistID: "sty-alex",
				StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
				EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
			},
			wantErr: nil,
		},
		{
			name: "exact same slot, same stylist, must reject",
			existing: Booking{
				StylistID: "sty-alex",
				StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
				EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
			},
			attempt: Booking{
				StylistID: "sty-alex",
				StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
				EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
			},
			wantErr: ErrOverlap,
		},
		{
			name: "partial overlap, same stylist, must reject",
			existing: Booking{
				StylistID: "sty-alex",
				StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
				EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
			},
			attempt: Booking{
				StylistID: "sty-alex",
				StartTime: mustTime(t, "2026-08-01T10:15:00Z"), // starts mid-way through
				EndTime:   mustTime(t, "2026-08-01T10:45:00Z"),
			},
			wantErr: ErrOverlap,
		},
		{
			name: "back-to-back slots (no gap) must be allowed",
			existing: Booking{
				StylistID: "sty-alex",
				StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
				EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
			},
			attempt: Booking{
				StylistID: "sty-alex",
				StartTime: mustTime(t, "2026-08-01T10:30:00Z"), // starts exactly when the other ends
				EndTime:   mustTime(t, "2026-08-01T11:00:00Z"),
			},
			wantErr: nil,
		},
		{
			name: "same time slot, different stylist, must be allowed",
			existing: Booking{
				StylistID: "sty-alex",
				StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
				EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
			},
			attempt: Booking{
				StylistID: "sty-jo", // different stylist
				StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
				EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewMemoryStore()

			if tt.existing.StylistID != "" {
				if _, err := store.CreateBooking(tt.existing); err != nil {
					t.Fatalf("setup: failed to create existing booking: %v", err)
				}
			}

			_, err := store.CreateBooking(tt.attempt)

			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestCancelBookingFreesUpTheSlot(t *testing.T) {
	// A cancelled booking must not block a new booking in the same slot —
	// otherwise every cancellation would permanently waste that time.
	store := NewMemoryStore()

	first, err := store.CreateBooking(Booking{
		StylistID: "sty-alex",
		StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
		EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
	})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	if err := store.CancelBooking(first.ID); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	_, err = store.CreateBooking(Booking{
		StylistID: "sty-alex",
		StartTime: mustTime(t, "2026-08-01T10:00:00Z"),
		EndTime:   mustTime(t, "2026-08-01T10:30:00Z"),
	})
	if err != nil {
		t.Fatalf("expected rebooking the freed slot to succeed, got: %v", err)
	}
}

func TestCancelBookingNotFound(t *testing.T) {
	store := NewMemoryStore()
	err := store.CancelBooking("does-not-exist")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
