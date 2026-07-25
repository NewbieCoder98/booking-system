package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"booking-system/internal/booking"
)

func (s *Server) handleListServices(w http.ResponseWriter, r *http.Request) {
	services := s.store.ListServices()
	dtos := make([]ServiceDTO, len(services))
	for i, svc := range services {
		dtos[i] = toServiceDTO(svc)
	}
	writeJSON(w, http.StatusOK, dtos)
}

func (s *Server) handleListStylists(w http.ResponseWriter, r *http.Request) {
	stylists := s.store.ListStylists()
	dtos := make([]StylistDTO, len(stylists))
	for i, sty := range stylists {
		dtos[i] = toStylistDTO(sty)
	}
	writeJSON(w, http.StatusOK, dtos)
}

// handleAvailability answers "what times can I book?" for a given
// stylist + service + day. Expects query params: stylist_id, service_id,
// date (YYYY-MM-DD).
func (s *Server) handleAvailability(w http.ResponseWriter, r *http.Request) {
	stylistID := r.URL.Query().Get("stylist_id")
	serviceID := r.URL.Query().Get("service_id")
	dateStr := r.URL.Query().Get("date")

	stylist, ok := s.store.GetStylist(stylistID)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown stylist_id")
		return
	}
	service, ok := s.store.GetService(serviceID)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown service_id")
		return
	}

	day, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be in YYYY-MM-DD format")
		return
	}

	existing := s.store.ListBookingsForStylistOnDay(stylist.ID, day)
	duration := time.Duration(service.DurationMinutes) * time.Minute
	slots := booking.AvailableSlots(day, duration, existing)

	slotStrings := make([]string, len(slots))
	for i, t := range slots {
		slotStrings[i] = t.Format(time.RFC3339)
	}

	writeJSON(w, http.StatusOK, AvailabilityResponse{Slots: slotStrings})
}

// handleCreateBooking is the endpoint the public booking form submits to.
func (s *Server) handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	var req CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// Validate required fields explicitly and return a specific message
	// per field — a generic "bad request" is frustrating for whoever's
	// building the frontend against this API (including future you).
	if strings.TrimSpace(req.CustomerName) == "" {
		writeError(w, http.StatusBadRequest, "customer_name is required")
		return
	}
	if strings.TrimSpace(req.CustomerEmail) == "" {
		writeError(w, http.StatusBadRequest, "customer_email is required")
		return
	}

	service, ok := s.store.GetService(req.ServiceID)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown service_id")
		return
	}
	if _, ok := s.store.GetStylist(req.StylistID); !ok {
		writeError(w, http.StatusNotFound, "unknown stylist_id")
		return
	}

	start, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		writeError(w, http.StatusBadRequest, "start_time must be RFC3339, e.g. 2026-08-01T10:00:00Z")
		return
	}
	end := start.Add(time.Duration(service.DurationMinutes) * time.Minute)

	created, err := s.store.CreateBooking(booking.Booking{
		CustomerName:  req.CustomerName,
		CustomerEmail: req.CustomerEmail,
		CustomerPhone: req.CustomerPhone,
		ServiceID:     req.ServiceID,
		StylistID:     req.StylistID,
		StartTime:     start,
		EndTime:       end,
	})
	if err != nil {
		if errors.Is(err, booking.ErrOverlap) {
			writeError(w, http.StatusConflict, "that slot was just taken, please pick another")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not create booking")
		return
	}

	writeJSON(w, http.StatusCreated, toBookingDTO(created))
}

func (s *Server) handleAdminListBookings(w http.ResponseWriter, r *http.Request) {
	bookings := s.store.ListAllBookings()

	// Sort by start time so the admin view reads chronologically —
	// ListAllBookings makes no ordering guarantee (it's backed by a map).
	sort.Slice(bookings, func(i, j int) bool {
		return bookings[i].StartTime.Before(bookings[j].StartTime)
	})

	dtos := make([]BookingDTO, len(bookings))
	for i, b := range bookings {
		dtos[i] = toBookingDTO(b)
	}
	writeJSON(w, http.StatusOK, dtos)
}

func (s *Server) handleAdminCancelBooking(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := s.store.CancelBooking(id); err != nil {
		if errors.Is(err, booking.ErrNotFound) {
			writeError(w, http.StatusNotFound, "booking not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not cancel booking")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
