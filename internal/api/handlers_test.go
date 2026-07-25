package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"booking-system/internal/booking"
)

func newTestServer() *Server {
	return NewServer(booking.NewMemoryStore(), "admin", "secret")
}

// testRoutes builds the routes with an empty in-memory filesystem for
// static assets — these tests only exercise /api/... endpoints, so there
// are no real frontend files to serve.
func testRoutes(s *Server) http.Handler {
	return s.Routes(fstest.MapFS{})
}

func TestListServices(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/services", nil)
	rec := httptest.NewRecorder()

	testRoutes(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var services []ServiceDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &services); err != nil {
		t.Fatalf("bad JSON response: %v", err)
	}
	if len(services) != 3 {
		t.Fatalf("got %d services, want 3 (the seeded ones)", len(services))
	}
}

func TestCreateBooking_HappyPath(t *testing.T) {
	srv := newTestServer()

	body, _ := json.Marshal(CreateBookingRequest{
		CustomerName:  "Michalis",
		CustomerEmail: "mixaliszervinis@gmail.com",
		ServiceID:     "svc-haircut",
		StylistID:     "sty-alex",
		StartTime:     "2026-08-01T10:00:00Z",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	testRoutes(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	var created BookingDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON response: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected created booking to have a non-empty ID")
	}
}

func TestCreateBooking_ConflictOnDoubleBooking(t *testing.T) {
	srv := newTestServer()

	makeRequest := func() *httptest.ResponseRecorder {
		body, _ := json.Marshal(CreateBookingRequest{
			CustomerName:  "Michalis",
			CustomerEmail: "mixaliszervinis@gmail.com",
			ServiceID:     "svc-haircut",
			StylistID:     "sty-alex",
			StartTime:     "2026-08-01T10:00:00Z",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		testRoutes(srv).ServeHTTP(rec, req)
		return rec
	}

	first := makeRequest()
	if first.Code != http.StatusCreated {
		t.Fatalf("first booking: status = %d, want %d", first.Code, http.StatusCreated)
	}

	second := makeRequest()
	if second.Code != http.StatusConflict {
		t.Fatalf("second (conflicting) booking: status = %d, want %d", second.Code, http.StatusConflict)
	}
}

func TestAdminBookings_RequiresAuth(t *testing.T) {
	srv := newTestServer()

	req := httptest.NewRequest(http.MethodGet, "/api/admin/bookings", nil)
	rec := httptest.NewRecorder()
	testRoutes(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("no credentials: status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/admin/bookings", nil)
	req2.SetBasicAuth("admin", "secret")
	rec2 := httptest.NewRecorder()
	testRoutes(srv).ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("correct credentials: status = %d, want %d", rec2.Code, http.StatusOK)
	}
}
