package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type WeeklySummary struct {
	BudgetCents         int    `json:"budget_cents"`
	SpentCents          int    `json:"spent_cents"`
	RemainingCents      int    `json:"remaining_cents"`
	DailyAllowanceCents int    `json:"daily_allowance_cents"`
	LastSyncedAt        string `json:"last_synced_at"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func weekHandler(w http.ResponseWriter, r *http.Request) {
	weeklySummary := WeeklySummary{
		BudgetCents:         50000,
		SpentCents:          31600,
		RemainingCents:      18400,
		DailyAllowanceCents: 4600,
		LastSyncedAt:        "2026-12-21T06:00:00Z",
	}

	encoding, encodingErr := json.Marshal(weeklySummary)
	if encodingErr != nil {
		http.Error(w, "failed to encode summary", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(encoding)
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /v1/week", weekHandler)
	return mux
}

func main() {
	mux := newMux()

	fmt.Println("server listening on :8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
