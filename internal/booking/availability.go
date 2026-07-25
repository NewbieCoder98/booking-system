package booking

import "time"

// Business hours. Hardcoded for now — a real version would make this
// per-business (or per-stylist) configuration, but that's scope creep
// for a showcase project.
const (
	OpenHour        = 9
	CloseHour       = 18
	SlotStepMinutes = 15
)

// AvailableSlots returns every start time, on the given day, at which a
// service of the given duration could be booked — i.e. it fits inside
// business hours and doesn't collide with any existing confirmed booking.
func AvailableSlots(day time.Time, duration time.Duration, existing []Booking) []time.Time {
	loc := day.Location()
	y, m, d := day.Date()
	open := time.Date(y, m, d, OpenHour, 0, 0, 0, loc)
	close_ := time.Date(y, m, d, CloseHour, 0, 0, 0, loc)

	var slots []time.Time
	for start := open; !start.Add(duration).After(close_); start = start.Add(SlotStepMinutes * time.Minute) {
		end := start.Add(duration)
		if isFree(existing, start, end) {
			slots = append(slots, start)
		}
	}
	return slots
}

func isFree(existing []Booking, start, end time.Time) bool {
	for _, b := range existing {
		if b.Status != StatusConfirmed {
			continue
		}
		if overlaps(start, end, b.StartTime, b.EndTime) {
			return false
		}
	}
	return true
}
