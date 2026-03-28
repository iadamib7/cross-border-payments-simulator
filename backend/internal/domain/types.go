package domain

import "time"

type Institution struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Country string    `json:"country"`
	Type    string    `json:"type"`
	Created time.Time `json:"created_at"`
}

type Account struct {
	ID            string             `json:"id"`
	InstitutionID string             `json:"institution_id"`
	Owner         string             `json:"owner"`
	Balances      map[string]float64 `json:"balances"`
	Created       time.Time          `json:"created_at"`
}

type FXQuote struct {
	From string  `json:"from"`
	To   string  `json:"to"`
	Rate float64 `json:"rate"`
}

type PaymentStatus string

const (
	StatusPending   PaymentStatus = "PENDING"
	StatusSettling  PaymentStatus = "SETTLING"
	StatusCompleted PaymentStatus = "COMPLETED"
	StatusFailed    PaymentStatus = "FAILED"
)

type TransferRequest struct {
	SourceAccountID      string  `json:"source_account_id" binding:"required"`
	DestinationAccountID string  `json:"destination_account_id" binding:"required"`
	SourceCurrency       string  `json:"source_currency" binding:"required"`
	DestinationCurrency  string  `json:"destination_currency" binding:"required"`
	Amount               float64 `json:"amount" binding:"required,gt=0"`
	RoutePreference      string  `json:"route_preference"`
}

type Transfer struct {
	ID                   string        `json:"id"`
	SourceAccountID      string        `json:"source_account_id"`
	DestinationAccountID string        `json:"destination_account_id"`
	SourceCurrency       string        `json:"source_currency"`
	DestinationCurrency  string        `json:"destination_currency"`
	SourceAmount         float64       `json:"source_amount"`
	DestinationAmount    float64       `json:"destination_amount"`
	FXRate               float64       `json:"fx_rate"`
	Route                string        `json:"route"`
	Fee                  float64       `json:"fee"`
	Status               PaymentStatus `json:"status"`
	FailureReason        string        `json:"failure_reason,omitempty"`
	Created              time.Time     `json:"created_at"`
	Updated              time.Time     `json:"updated_at"`
}

type LedgerEntry struct {
	ID          string    `json:"id"`
	TransferID  string    `json:"transfer_id"`
	AccountID   string    `json:"account_id"`
	Currency    string    `json:"currency"`
	Delta       float64   `json:"delta"`
	Description string    `json:"description"`
	Created     time.Time `json:"created_at"`
}

type DashboardMetrics struct {
	Institutions      int                `json:"institutions"`
	Accounts          int                `json:"accounts"`
	Transfers         int                `json:"transfers"`
	SettledVolumeUSD  float64            `json:"settled_volume_usd"`
	FailedTransfers   int                `json:"failed_transfers"`
	StatusBreakdown   map[PaymentStatus]int `json:"status_breakdown"`
}
