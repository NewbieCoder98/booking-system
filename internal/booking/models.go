package booking

import "time"

// Service is something a customer can book (e.g. "Haircut", 30 minutes).
type Service struct {
	ID              string
	Name            string
	DurationMinutes int
	PriceCents      int
}

// Stylist is a staff member who performs services. Kept separate from
// Service so the same service can be offered by multiple stylists, and
// availability is checked per-stylist (two stylists can be booked at the
// same time; the same stylist can't).
type Stylist struct {
	ID   string
	Name string
}

// BookingStatus is a small closed set of valid states, using a defined
// type instead of a bare string so the compiler catches typos like
// "Confirmd" at build time instead of a client discovering it at runtime.
type BookingStatus string

const (
	StatusConfirmed BookingStatus = "confirmed"
	StatusCancelled BookingStatus = "cancelled"
)

// Booking is one reservation: a customer, a service, a stylist, and a
// time window. No customer account is attached on purpose — this project
// intentionally skips booker login, matching how most real-world booking
// widgets work (you don't make people create an account just to book a
// haircut).
type Booking struct {
	ID            string
	CustomerName  string
	CustomerEmail string
	CustomerPhone string
	ServiceID     string
	StylistID     string
	StartTime     time.Time
	EndTime       time.Time
	Status        BookingStatus
}
