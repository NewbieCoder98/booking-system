package api

import (
	"time"

	"booking-system/internal/booking"
)

// These DTO ("data transfer object") types exist so the JSON shape sent
// over the wire is decoupled from the internal domain models in the
// booking package. That separation matters in practice: it means you can
// rename or restructure internal fields later without silently breaking
// every client that depends on the API's JSON shape.

type ServiceDTO struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	DurationMinutes int    `json:"duration_minutes"`
	PriceCents      int    `json:"price_cents"`
}

func toServiceDTO(s booking.Service) ServiceDTO {
	return ServiceDTO{
		ID:              s.ID,
		Name:            s.Name,
		DurationMinutes: s.DurationMinutes,
		PriceCents:      s.PriceCents,
	}
}

type StylistDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func toStylistDTO(s booking.Stylist) StylistDTO {
	return StylistDTO{ID: s.ID, Name: s.Name}
}

type BookingDTO struct {
	ID            string `json:"id"`
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email"`
	CustomerPhone string `json:"customer_phone"`
	ServiceID     string `json:"service_id"`
	StylistID     string `json:"stylist_id"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	Status        string `json:"status"`
}

func toBookingDTO(b booking.Booking) BookingDTO {
	return BookingDTO{
		ID:            b.ID,
		CustomerName:  b.CustomerName,
		CustomerEmail: b.CustomerEmail,
		CustomerPhone: b.CustomerPhone,
		ServiceID:     b.ServiceID,
		StylistID:     b.StylistID,
		StartTime:     b.StartTime.Format(time.RFC3339),
		EndTime:       b.EndTime.Format(time.RFC3339),
		Status:        string(b.Status),
	}
}

// CreateBookingRequest is the expected JSON body for POST /api/bookings.
type CreateBookingRequest struct {
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email"`
	CustomerPhone string `json:"customer_phone"`
	ServiceID     string `json:"service_id"`
	StylistID     string `json:"stylist_id"`
	StartTime     string `json:"start_time"` // RFC3339, e.g. "2026-08-01T10:00:00Z"
}

type AvailabilityResponse struct {
	Slots []string `json:"slots"`
}

type errorResponse struct {
	Error string `json:"error"`
}
