package api

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"crossborder/backend/internal/domain"
	"crossborder/backend/internal/ledger"
)

func NewRouter(service *ledger.Service) *gin.Engine {
	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/api/institutions", func(c *gin.Context) {
		c.JSON(http.StatusOK, service.ListInstitutions())
	})
	
	r.GET("/api/accounts", func(c *gin.Context) {
		c.JSON(http.StatusOK, service.ListAccounts())
	})

	r.GET("/api/transfers", func(c *gin.Context) {
		c.JSON(http.StatusOK, service.ListTransfers())
	})

	r.GET("/api/ledger", func(c *gin.Context) {
		c.JSON(http.StatusOK, service.ListEntries())
	})

	r.GET("/api/metrics", func(c *gin.Context) {
		c.JSON(http.StatusOK, service.Metrics())
	})

	r.GET("/api/quote", func(c *gin.Context) {
		from := c.Query("from")
		to := c.Query("to")
		quote, err := service.Quote(from, to)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, quote)
	})

	r.POST("/api/transfers", func(c *gin.Context) {
		var req domain.TransferRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		transfer, err := service.CreateTransfer(req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, transfer)
	})

	return r
}
