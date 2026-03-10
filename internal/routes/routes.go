package routes

import (
	"finproject/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Transactions
	r.GET("/transactions", handlers.GetAllTransactions)
	r.GET("/transactions/:id", handlers.GetTransactionByID)

	// Analysis
	r.GET("/analysis/expenses", handlers.GetExpenseAnalysis)
	r.GET("/analysis/department", handlers.GetDepartmentSpending)

	// Anomalies
	r.GET("/analysis/anomalies", handlers.DetectAnomalies)
}
