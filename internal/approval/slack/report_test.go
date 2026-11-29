package slack

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/outbox"
	"github.com/TamasGorgics/recon-agent/internal/reports"
)

const dailyReportMessageID = "7a1b2c3d-4e5f-6789-abcd-ef0123456789"

func dailyReportPayload(t *testing.T) []byte {
	t.Helper()
	return dailyReportPayloadWithAging(t, 8, 4100)
}

func dailyReportPayloadWithAging(t *testing.T, agingTotal, agingAmountMinor int64) []byte {
	t.Helper()
	rate := int64(8462)
	payload, err := json.Marshal(reports.DailyReportPayload{
		Date: "2026-11-27",
		Totals: reports.SlackTotals{
			LedgerCandidates: 150, ExternalCandidates: 130, Matched: 110,
			UnmatchedExternal: 20, UnmatchedLedger: 40,
		},
		MatchRateBPS: &rate,
		TopCauses: []reports.SlackCause{
			{Side: reports.SideLedgerOnly, Detected: 2},
			{Side: reports.SideAmountMismatch, Detected: 1},
		},
		AgingTotal: agingTotal, AgingAmountMinor: agingAmountMinor, IntegrityStatus: "passed",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return payload
}

func TestHandleDailyReportPostsBoundedSummary(t *testing.T) {
	type recordedRequest struct {
		path string
		body []byte
	}
	requests := make(chan recordedRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- recordedRequest{path: r.URL.Path, body: body}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"ts":"1732041600.123456","channel":"C0123456789"}`)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{
		BaseURL:  server.URL,
		BotToken: "xoxb-test-token",
		Clock:    clock.Real{},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	handlers := &Handlers{
		client:    client,
		channelID: "C0123456789",
		logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	err = handlers.HandleDailyReport(context.Background(), outbox.Message{
		ID:      dailyReportMessageID,
		Topic:   reports.TopicDailyReport,
		Payload: dailyReportPayload(t),
	})
	if err != nil {
		t.Fatalf("HandleDailyReport: %v", err)
	}

	recorded := <-requests
	if recorded.path != "/chat.postMessage" {
		t.Fatalf("Slack path = %q", recorded.path)
	}
	var body struct {
		Channel     string            `json:"channel"`
		Text        string            `json:"text"`
		Blocks      []json.RawMessage `json:"blocks"`
		ClientMsgID string            `json:"client_msg_id"`
	}
	if err := json.Unmarshal(recorded.body, &body); err != nil {
		t.Fatalf("decode Slack request: %v", err)
	}
	if body.ClientMsgID != dailyReportMessageID {
		t.Fatalf("client_msg_id = %q, want outbox row UUID %q", body.ClientMsgID, dailyReportMessageID)
	}
	if len(body.Blocks) != 0 {
		t.Fatalf("daily report has %d blocks; want plain text only", len(body.Blocks))
	}
	for _, want := range []string{
		"Daily reconciliation report — 2026-11-27",
		"ledger_candidates: 150, external_candidates: 130, matched: 110",
		"unmatched_external: 20, unmatched_ledger: 40",
		"match_rate: 84.62%",
		"top causes: ledger_only=2 amount_mismatch=1",
		"aging: 8 breaks, 4100 minor",
		"integrity: passed",
		"--date 2026-11-27",
	} {
		if !strings.Contains(body.Text, want) {
			t.Fatalf("Slack text is missing %q:\n%s", want, body.Text)
		}
	}
	if strings.Contains(body.Text, "4111") || strings.Contains(body.Text, "memo") {
		t.Fatalf("Slack text contains untrusted text:\n%s", body.Text)
	}
	if len(body.Text) > 4000 {
		t.Fatalf("Slack text length = %d, want <= 4000", len(body.Text))
	}
}

func TestHandleDailyReportPostsNegativeAgingAmount(t *testing.T) {
	requests := make(chan []byte, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- body
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"ts":"1732041600.123456","channel":"C0123456789"}`)
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{
		BaseURL:  server.URL,
		BotToken: "xoxb-test-token",
		Clock:    clock.Real{},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	handlers := &Handlers{
		client:    client,
		channelID: "C0123456789",
		logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	err = handlers.HandleDailyReport(context.Background(), outbox.Message{
		ID:      dailyReportMessageID,
		Topic:   reports.TopicDailyReport,
		Payload: dailyReportPayloadWithAging(t, 8, -125),
	})
	if err != nil {
		t.Fatalf("HandleDailyReport with net-negative aging: %v", err)
	}

	var body struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(<-requests, &body); err != nil {
		t.Fatalf("decode Slack request: %v", err)
	}
	if !strings.Contains(body.Text, "aging: 8 breaks, -125 minor") {
		t.Fatalf("Slack text did not preserve the signed aging amount:\n%s", body.Text)
	}
}

func TestHandleDailyReportRejectsInvalidPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("invalid payload reached the Slack network")
	}))
	defer server.Close()
	client, err := NewClient(ClientOptions{
		BaseURL:  server.URL,
		BotToken: "xoxb-test-token",
		Clock:    clock.Real{},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	handlers := &Handlers{client: client, channelID: "C0123456789",
		logger: slog.New(slog.NewTextHandler(io.Discard, nil))}

	cases := []struct {
		name string
		msg  outbox.Message
	}{
		{"unknown field", outbox.Message{
			ID: dailyReportMessageID, Payload: []byte(`{"date":"2026-11-27","unknown":true}`),
		}},
		{"bad side", outbox.Message{
			ID:      dailyReportMessageID,
			Payload: []byte(`{"date":"2026-11-27","totals":{"ledger_candidates":0,"external_candidates":0,"matched":0,"unmatched_external":0,"unmatched_ledger":0},"match_rate_bps":null,"top_causes":[{"side":"root_cause","detected":1}],"aging_total":0,"aging_amount_minor":0,"integrity_status":"passed"}`),
		}},
		{"bad message id", outbox.Message{
			ID: "not-a-uuid", Payload: dailyReportPayload(t),
		}},
	}
	for _, test := range cases {
		if err := handlers.HandleDailyReport(context.Background(), test.msg); err == nil {
			t.Fatalf("%s: payload accepted", test.name)
		}
	}
}

func TestHandlersMapRegistersDailyReport(t *testing.T) {
	handlers := (&Handlers{}).Map()
	if len(handlers) != 5 {
		t.Fatalf("handler count = %d, want 5", len(handlers))
	}
	if handlers[reports.TopicDailyReport] == nil {
		t.Fatal("report.daily handler is not registered")
	}
}
