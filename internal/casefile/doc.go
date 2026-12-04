// Package casefile builds and renders one durable, read-only case file.
//
// The package owns the case-file view model, the single redaction hook, and the
// HTML/PDF renderers. It deliberately does not import internal/api: the API
// imports this package to serve GET /v1/cases/{id}/file, so the dependency runs
// one way. Callers map already-loaded case data into Input; Build is pure and
// never queries a database.
package casefile
