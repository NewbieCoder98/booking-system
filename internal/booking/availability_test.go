package booking

import (
	"testing"
	"time"
)

func day(t *testing.T, s string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", s)
	if err != nil {
		t.Fatalf("bad test day %q: %v", s, err)
	}
	return parsed
}

func TestAvailableSlotsNoExistingBookings(t *testing.T) {
	slots := AvailableSlots(day(t, "2026-08-01"), 30*time.Minute, nil)

	if len(slots) == 0 {
		t.Fatal("expected some slots on an empty day, got none")
	}

	first := slots[0]
	if first.Hour() != OpenHour || first.Minute() != 0 {
		t.Fatalf("expected first slot at opening time (%d:00), got %s", OpenHour, first.Format("15:04"))
	}

	last := slots[len(slots)-1]
	lastEnd := last.Add(30 * time.Minute)
	if lastEnd.Hour() > CloseHour || (lastEnd.Hour() == CloseHour && lastEnd.Minute() > 0) {
		t.Fatalf("last slot %s would end after closing time", last.Format("15:04"))
	}
}

func TestAvailableSlotsExcludesBookedWindow(t *testing.T) {
	d := day(t, "2026-08-01")
	existing := []Booking{
		{
			Status:    StatusConfirmed,
			StartTime: time.Date(2026, 8, 1, 10, 0, 0, 0, d.Location()),
			EndTime:   time.Date(2026, 8, 1, 10, 30, 0, 0, d.Location()),
		},
	}

	slots := AvailableSlots(d, 30*time.Minute, existing)

	for _, s := range slots {
		if s.Hour() == 10 && s.Minute() == 0 {
			t.Fatalf("expected 10:00 slot to be excluded (already booked), but it was offered")
		}
	}
}

func TestAvailableSlotsIgnoresCancelledBookings(t *testing.T) {
	// A cancelled booking must not block the slot it used to occupy —
	// same rule as the store-level test, checked again here because
	// AvailableSlots has its own (separate) filtering logic.
	d := day(t, "2026-08-01")
	existing := []Booking{
		{
			Status:    StatusCancelled,
			StartTime: time.Date(2026, 8, 1, 10, 0, 0, 0, d.Location()),
			EndTime:   time.Date(2026, 8, 1, 10, 30, 0, 0, d.Location()),
		},
	}

	slots := AvailableSlots(d, 30*time.Minute, existing)

	found := false
	for _, s := range slots {
		if s.Hour() == 10 && s.Minute() == 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("expected 10:00 slot to still be offered since the conflicting booking was cancelled")
	}
}
