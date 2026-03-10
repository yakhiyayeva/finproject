package models

type AnalysisResult struct {
	TotalExpense     float64 `json:"total_expense"`
	PredictedExpense float64 `json:"predicted_expense"`
}
