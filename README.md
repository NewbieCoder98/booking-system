# Booking System — showcase project

A booking/reservation system for a barber/salon-style business. Customers
pick a service and stylist, see real available time slots, and book
without needing an account. An admin can view and cancel bookings.

Built as a freelance portfolio piece — the goal is to demonstrate the
exact shape of one of the most commonly requested small-business freelance
jobs, not just an abstract coding exercise.

**Live demo:** https://booking-system-wfzr.onrender.com

## Status

Backend and frontend both done: models, storage (with double-booking
prevention), availability calculation, a tested REST API, a public booking
page, and a password-protected admin page for viewing/cancelling bookings.

## Running it

```
go run ./cmd/server
```

By default this uses in-memory storage (nothing survives a restart). To
persist data to a real SQLite database instead:

```
DB_PATH=data.db go run ./cmd/server
```

Then open:
- http://localhost:8080/ — public booking page
- http://localhost:8080/admin.html — admin page (default credentials:
  `admin` / `changeme`, override via `ADMIN_USER` / `ADMIN_PASSWORD` env vars)

## Live demo

The public booking page needs no login — book a slot directly. To also
try the admin page (view/cancel bookings), use:

- URL: https://booking-system-wfzr.onrender.com/admin.html
- Username: `demo`
- Password: `demo1234`

(Deliberately public, low-stakes credentials — this is a portfolio demo
with no real customer data behind it.)

## Architecture decisions

- **Storage is built behind a `Store` interface**
  (`internal/booking/store.go`), with two implementations: `MemoryStore`
  for quick local runs and tests, and `SQLiteStore`
  (`internal/booking/sqlite_store.go`) for real persistence. Both satisfy
  the exact same interface, so the API layer and every handler are
  completely unaware which one is active — swapping is a one-line change
  in `main.go`, not a rewrite.
- **The overlap-prevention business rule is defined once**, not
  duplicated per storage backend — `SQLiteStore.CreateBooking` fetches
  the relevant rows and reuses the same `overlaps()` check `MemoryStore`
  uses, instead of re-implementing the same logic as a second, divergent
  copy in SQL.
- **No login for customers booking a slot** — matches how real booking
  widgets usually work. Only name/email/phone are collected per booking.
- **Overlap prevention is a core business rule, not an afterthought** —
  two bookings for the *same stylist* can never overlap in time; different
  stylists can be booked at the same time with no conflict.

## Deploying (Render)

1. Push this repo to GitHub.
2. On Render: New → Web Service → connect the repo.
3. Build command: `go build -o app ./cmd/server`
4. Start command: `./app`
5. Environment variables: `DB_PATH=data.db`, `ADMIN_USER=demo`,
   `ADMIN_PASSWORD=demo1234` (or your own — just keep the README's Live
   demo section in sync). Render sets `PORT` automatically — the app
   already reads it.

Note: Render's free tier disk is ephemeral on redeploy, so `data.db`
resets then — fine for a portfolio demo, not for real production data
without a persistent disk add-on.

## Running the tests

```
go test ./... -v
```
