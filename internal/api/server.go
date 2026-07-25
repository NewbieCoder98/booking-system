package api

import (
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"net/http"

	"booking-system/internal/booking"
)

// Server holds everything the HTTP layer needs. It depends on the Store
// interface, not a concrete implementation — the handlers below have no
// idea (and don't need to know) whether bookings live in memory or in a
// real database.
type Server struct {
	store         booking.Store
	adminUser     string
	adminPassword string
}

func NewServer(store booking.Store, adminUser, adminPassword string) *Server {
	return &Server{store: store, adminUser: adminUser, adminPassword: adminPassword}
}

// Routes builds the full set of HTTP routes. Uses Go 1.22's method-aware
// ServeMux patterns ("GET /path") so we don't need a third-party router
// just to dispatch on HTTP method — one less dependency to worry about
// in an environment with no network access to fetch one.
//
// static serves the frontend (HTML/CSS/JS). It's passed in rather than
// hardcoded here so this package doesn't need to know whether those files
// come from disk, an embed.FS, or anything else.
func (s *Server) Routes(static fs.FS) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/services", s.handleListServices)
	mux.HandleFunc("GET /api/stylists", s.handleListStylists)
	mux.HandleFunc("GET /api/availability", s.handleAvailability)
	mux.HandleFunc("POST /api/bookings", s.handleCreateBooking)

	mux.Handle("GET /api/admin/bookings", s.requireAdmin(http.HandlerFunc(s.handleAdminListBookings)))
	mux.Handle("POST /api/admin/bookings/{id}/cancel", s.requireAdmin(http.HandlerFunc(s.handleAdminCancelBooking)))

	mux.Handle("/", http.FileServer(http.FS(static)))

	return mux
}

// requireAdmin wraps a handler with HTTP Basic Auth. Using
// crypto/subtle.ConstantTimeCompare instead of "==" matters here: a plain
// string comparison returns as soon as it finds a mismatched byte, which
// means comparison time leaks information about how many leading
// characters were correct — a real (if narrow) timing attack. Constant-time
// comparison always takes the same time regardless of where the mismatch is.
func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()

		userOK := subtle.ConstantTimeCompare([]byte(user), []byte(s.adminUser)) == 1
		passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(s.adminPassword)) == 1

		if !ok || !userOK || !passOK {
			w.Header().Set("WWW-Authenticate", `Basic realm="admin"`)
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// Encoding errors here would mean we already started writing the
	// response; there's nothing meaningful left to do but this keeps
	// vet/lint happy about the ignored error rather than silently
	// swallowing it with no acknowledgment at all.
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
