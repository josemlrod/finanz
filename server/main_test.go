package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWeekEndpoint(t *testing.T) {
	monday := time.Date(2027, time.January, 4, 5, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name      string
		now       time.Time
		allowance int
	}{
		{"Thursday", monday.AddDate(0, 0, -4), 4600},
		{"Sunday 23:59 in New York", monday.Add(-time.Minute), 18400},
		{"Monday 00:00 in New York", monday, 2628},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkWeekResponse(t, tc.now, tc.allowance)
		})
	}
}

func checkWeekResponse(t *testing.T, now time.Time, allowance int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/week", nil)
	rec := httptest.NewRecorder()

	mux := newMux(func() time.Time { return now })
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	contentType := rec.Header().Get("Content-Type")
	if !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("expected Content-Type application/json, got %q", contentType)
	}

	var got WeeklySummary
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}

	want := WeeklySummary{
		BudgetCents:         50000,
		SpentCents:          31600,
		RemainingCents:      18400,
		DailyAllowanceCents: allowance,
		LastSyncedAt:        "2026-12-21T06:00:00Z",
	}
	if got != want {
		t.Fatalf("unexpected weekly summary: got %+v, want %+v", got, want)
	}
}
