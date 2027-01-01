package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Category string

type Transaction struct {
	ID          string
	AmountCents int
	Category    Category
	Date        time.Time
	Pending     bool
}

const (
	CategoryTransfer          Category = "transfer"
	CategoryCreditCardPayment Category = "credit_card_payment"
	CategoryPurchase          Category = "purchase"
	CategoryRefund            Category = "refund"
)

type WeeklySummary struct {
	BudgetCents         int    `json:"budget_cents"`
	SpentCents          int    `json:"spent_cents"`
	RemainingCents      int    `json:"remaining_cents"`
	DailyAllowanceCents int    `json:"daily_allowance_cents"`
	LastSyncedAt        string `json:"last_synced_at"`
}

func calculateAllowance(budget, spent, daysLeft int) (remaining, allowance int) {
	remaining = budget - spent
	overspent := remaining < 0
	noDaysLeft := daysLeft <= 0

	if overspent || noDaysLeft {
		return
	}

	allowance = remaining / daysLeft
	return
}

func calculateSpending(trans []Transaction) int {
	total := 0

	for _, t := range trans {
		total += t.AmountCents
	}

	return total
}

func filterTransactions(trans []Transaction, weekStart, weekEnd time.Time) []Transaction {
	res := []Transaction{}

	for _, t := range trans {
		outsideWeek := t.Date.Before(weekStart) || !t.Date.Before(weekEnd)

		if t.Pending || outsideWeek {
			continue
		}

		if t.Category == CategoryPurchase || t.Category == CategoryRefund {
			res = append(res, t)
		}
	}

	return res
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func weekBounds(today time.Time) (weekStart, weekEnd time.Time) {
	for today.Weekday() != time.Monday {
		today = today.AddDate(0, 0, -1)
	}

	weekStart = today
	weekEnd = today.AddDate(0, 0, 7)

	return
}

func daysRemaining(today, weekEnd time.Time) (days int) {
	for today.Before(weekEnd) {
		days++
		today = today.AddDate(0, 0, 1)
	}

	return
}

func weekHandler(w http.ResponseWriter, r *http.Request, now time.Time) {
	location, locationError := time.LoadLocation("America/New_York")

	if locationError != nil {
		http.Error(w, "failed to load location", http.StatusInternalServerError)
		return
	}

	today := now.In(location)
	todayAtMidnight := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location)
	weekStart, weekEnd := weekBounds(todayAtMidnight)
	transactions := []Transaction{
		{ID: "tx_1", AmountCents: 20000, Category: CategoryPurchase, Date: weekStart},
		{ID: "tx_2", AmountCents: 15000, Category: CategoryPurchase, Date: weekStart.AddDate(0, 0, 1)},
		{ID: "tx_3", AmountCents: -3400, Category: CategoryRefund, Date: weekStart.AddDate(0, 0, 2)},
		{ID: "tx_4", AmountCents: 5000, Category: CategoryTransfer, Date: weekStart},
		{ID: "tx_5", AmountCents: 8000, Category: CategoryCreditCardPayment, Date: weekStart},
		{ID: "tx_6", AmountCents: 12000, Category: CategoryPurchase, Date: weekStart, Pending: true},
		{ID: "tx_7", AmountCents: 9000, Category: CategoryPurchase, Date: weekEnd},
		{ID: "tx_8", AmountCents: 7000, Category: CategoryPurchase, Date: weekStart.AddDate(0, 0, -1)},
	}

	budget := 50000
	filtered := filterTransactions(transactions, weekStart, weekEnd)
	spent := calculateSpending(filtered)
	daysLeft := daysRemaining(todayAtMidnight, weekEnd)

	remaining, allowance := calculateAllowance(budget, spent, daysLeft)

	weeklySummary := WeeklySummary{
		BudgetCents:         budget,
		SpentCents:          spent,
		RemainingCents:      remaining,
		DailyAllowanceCents: allowance,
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

func newMux(now func() time.Time) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /v1/week", func(w http.ResponseWriter, r *http.Request) {
		weekHandler(w, r, now())
	})
	return mux
}

func main() {
	mux := newMux(time.Now)

	fmt.Println("server listening on :8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
