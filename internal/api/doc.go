// Package api implements the HTTP surface of the reconciliation service: the
// chi router, request-ID/trace middleware, bearer-key authentication and role
// checks, strict JSON and multipart decoding, the case/proposal read model, the
// audited switch write service, the proposal decision route, and the period
// list/close/reopen routes.
//
// Handlers depend on small interfaces (IngestService, MatchService,
// CaseService, readers, SwitchService, DecisionService, PeriodService) so they
// can be tested without a database. cmd/api wires the real ingest, match,
// cases, Postgres, approval, and period implementations through Options.
package api
