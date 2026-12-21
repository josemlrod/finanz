package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWeekEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/week", nil)
	rec := httptest.NewRecorder()

	newMux().ServeHTTP(rec, req)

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
		DailyAllowanceCents: 4600,
		LastSyncedAt:        "2026-12-21T06:00:00Z",
	}
	if got != want {
		t.Fatalf("unexpected weekly summary: got %+v, want %+v", got, want)
	}
}
