package models

type DepartmentSpending struct {
	Department string  `json:"department"`
	Total      float64 `json:"total"`
}
