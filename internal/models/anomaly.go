package models

type Anomaly struct {
	ID            int     `json:"id"`
	TransactionID string  `json:"transaction_id"`
	Amount        float64 `json:"amount"`
	Category      string  `json:"category"`
	Department    string  `json:"department"`
	DetectedAt    string  `json:"detected_at"`
}
