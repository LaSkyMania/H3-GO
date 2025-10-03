package controllers

import (
	"h3-travel/database"
	"h3-travel/models"
	"h3-travel/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type orderReq struct {
	TripID     uint   `json:"trip_id" binding:"required"`
	Quantity   int    `json:"quantity" binding:"required,min=1"`
	CardNumber string `json:"card_number" binding:"required"`
}

// CreateOrder godoc
// @Summary Crée une commande
// @Description Passe une commande pour un voyage
// @Tags Orders
// @Accept json
// @Produce json
// @Param input body orderReq true "Order details"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /orders [post]
// @Security Bearer
func CreateOrder(c *gin.Context) {
	var req orderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !utils.ValidateLuhn(req.CardNumber) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid card"})
		return
	}
	var trip models.Trip
	if err := database.DB.First(&trip, req.TripID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "trip not found"})
		return
	}
	if !trip.Active {
		c.JSON(http.StatusBadRequest, gin.H{"error": "trip not available"})
		return
	}
	if trip.Stock < req.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient stock"})
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&trip).Where("id = ? AND stock >= ?", trip.ID, req.Quantity).Update("stock", gorm.Expr("stock - ?", req.Quantity)).Error; err != nil {
			return err
		}
		order := models.Order{UserID: uint(c.GetInt("user_id")), TripID: trip.ID, Quantity: req.Quantity, Amount: float64(req.Quantity) * trip.Price, Status: "paid", CardMask: utils.MaskCard(req.CardNumber)}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create order"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "paid"})
}

// ListUserOrders godoc
// @Summary Liste des commandes utilisateur
// @Description Retourne la liste des commandes passées par l'utilisateur connecté
// @Tags Orders
// @Produce json
// @Success 200 {array} models.Order
// @Router /orders [get]
// @Security Bearer
func ListUserOrders(c *gin.Context) {
	userID := c.GetInt("user_id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	var total int64
	var orders []models.Order

	database.DB.Model(&models.Order{}).Where("user_id = ?", userID).Count(&total)

	database.DB.Preload("Trip").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("ID", "Email", "Role")
		}).
		Where("user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Find(&orders)

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"total": total,
		"data":  orders,
	})
}
