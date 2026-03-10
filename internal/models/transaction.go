package models

type Transaction struct {
	TransactionID string  `json:"transaction_id"`
	Date          string  `json:"date"`
	Category      string  `json:"category"`
	Amount        float64 `json:"amount"`
	Type          string  `json:"type"`
	Department    string  `json:"department"`
}
