package handlers

import (
	"database/sql"
	"finproject/internal/db"
	"finproject/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GET /transactions → all
func GetAllTransactions(c *gin.Context) {
	rows, err := db.DB.Query("SELECT transaction_id, date, category, amount, type, department FROM transactions")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.TransactionID, &t.Date, &t.Category, &t.Amount, &t.Type, &t.Department); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		transactions = append(transactions, t)
	}
	c.JSON(http.StatusOK, transactions)
}

// GET /transactions/:id → by ID
func GetTransactionByID(c *gin.Context) {
	id := c.Param("id")
	var t models.Transaction
	err := db.DB.QueryRow("SELECT transaction_id, date, category, amount, type, department FROM transactions WHERE transaction_id=$1", id).
		Scan(&t.TransactionID, &t.Date, &t.Category, &t.Amount, &t.Type, &t.Department)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

// GET /analysis/expenses → total & predicted
func GetExpenseAnalysis(c *gin.Context) {
	var res models.AnalysisResult
	err := db.DB.QueryRow("SELECT total_expense, predicted_expense FROM analysis_results ORDER BY created_at DESC LIMIT 1").
		Scan(&res.TotalExpense, &res.PredictedExpense)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// GET /analysis/department → total per department
func GetDepartmentSpending(c *gin.Context) {
	rows, err := db.DB.Query("SELECT department, SUM(amount) as total FROM transactions GROUP BY department")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var result []models.DepartmentSpending
	for rows.Next() {
		var d models.DepartmentSpending
		if err := rows.Scan(&d.Department, &d.Total); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		result = append(result, d)
	}
	c.JSON(http.StatusOK, result)
}

// -------------------- Anomaly Detection --------------------

// Simple example: detect transactions exceeding threshold
func DetectAnomalies(c *gin.Context) {
	const threshold = 10000.0 // e.g., any transaction > 10,000 is anomalous

	rows, err := db.DB.Query("SELECT transaction_id, amount, category, department FROM transactions WHERE amount > $1", threshold)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var anomalies []models.Anomaly
	for rows.Next() {
		var a models.Anomaly
		if err := rows.Scan(&a.TransactionID, &a.Amount, &a.Category, &a.Department); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		a.DetectedAt = time.Now().Format(time.RFC3339)
		anomalies = append(anomalies, a)

		// Optional: insert into anomalies table
		_, _ = db.DB.Exec("INSERT INTO anomalies(transaction_id, amount, category, department) VALUES($1,$2,$3,$4)",
			a.TransactionID, a.Amount, a.Category, a.Department)
	}

	c.JSON(http.StatusOK, anomalies)
}
