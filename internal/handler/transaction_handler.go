package handler

import (
	"SubscriptionTracker/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	txService service.TransactionService
}

func NewTransactionHandler(txService service.TransactionService) *TransactionHandler{
	return &TransactionHandler{txService: txService}
}

func getUserIDFromContext(c *gin.Context) (uint, bool){
	val, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	if floatID, ok := val.(float64); ok {
		return uint(floatID), true
	}

	if uintID, ok := val.(uint); ok {
			return uintID, true
	}

	return 0, false
}

type categoryRequest struct {
	Name string `json:"name" binding:"required"`
}

type transactionRequest struct {
	CategoryID uint `json:"category_id" binding:"required"`
	Title string `json:"title" binding:"required"`
	Amount float64 `json:"amount" binding:"required"`
	Type string `json:"type" binding:"required"`
	TransactionDate string `json:"transaction_date" binding:"required"`
}

func (h *TransactionHandler) CreateCategory(c *gin.Context){
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak terautentikasi"})
		return
	}

	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	category, err := h.txService.CreateCategory(userID, req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Kategori berhasil dibuat",
		"data": category,
	})
}

func (h *TransactionHandler) GetCategories(c *gin.Context){
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User tidak terautentikasi",
		})
		return
	}

	categories, err := h.txService.GetCategories(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": categories,
	})
}

func (h *TransactionHandler) DeleteCategory(c *gin.Context){
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User tidak terautentikasi",
		})
		return
	}

	categoryID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID kategori tidak valid",
		})
		return
	}

	if err := h.txService.DeleteCategory(userID, uint(categoryID)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Kategori berhasil dihapus",
	})
}

func (h*TransactionHandler) CreateTransaction(c *gin.Context){
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User tidak terauntentikasi",
		})
		return
	}

	var req transactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	tx, err := h.txService.CreateTransaction(
		userID,
		req.CategoryID,
		req.Title,
		req.Amount,
		req.Type,
		req.TransactionDate,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Transaksi berhasil dibuat",
		"data": tx,
	})
}

func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User tidak terautentikasi",
		})
		return
	}

	txType := c.Query("type")
	transactions, err := h.txService.GetTransactions(userID, txType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": transactions,
	})
}

func (h *TransactionHandler) GetTransactionByID(c *gin.Context){
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User tidak terautentikasi",
		})
		return
	}

	txID, err := strconv.ParseUint(c.Param("id"),10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID transaksi tidak valid",
		})
		return
	}

	tx, err := h.txService.GetTransactionByID(userID, uint(txID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": tx,
	})
}

func (h *TransactionHandler) UpdateTransaction(c *gin.Context){
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user tidak terautentikasi",
		})
		return
	}

	txID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID transaksi tidak valid",
		})
		return
	}

	var req transactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	tx, err := h.txService.UpdateTransaction(
		userID,
		uint(txID),
		req.CategoryID,
		req.Title,
		req.Amount,
		req.Type,
		req.TransactionDate,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "transaksi berhasil diperbarui",
		"data": tx,
	})
}

func (h *TransactionHandler) DeleteTransaction(c *gin.Context){
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user tidak terautentikasi",
		})
		return
	}

	txID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID Transaksi tidak valid",
		})
		return
	}

	if err := h.txService.DeleteTransaction(userID, uint(txID)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "transaksi berhasil dihapus",
	})
}

func (h *TransactionHandler) GetSummary(c *gin.Context){
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user tidak terautentikasi",
		})
		return
	}

	summary, err := h.txService.GetSummary(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": summary,
	})
}