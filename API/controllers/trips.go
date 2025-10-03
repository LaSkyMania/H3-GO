package controllers

import (
	"h3-travel/database"
	"h3-travel/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

// CreateTrip godoc
// @Summary Crée un voyage
// @Description Crée un nouveau voyage (admin)
// @Tags Admin
// @Accept json
// @Produce json
// @Param input body models.Trip true "Trip details"
// @Success 201 {object} models.Trip
// @Failure 400 {object} map[string]string
// @Router /admin/trips [post]
// @Security Bearer
func CreateTrip(c *gin.Context) {
	var t models.Trip
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := database.DB.Create(&t).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db"})
		return
	}
	c.JSON(http.StatusCreated, t)
}

// UpdateTrip godoc
// @Summary Met à jour un voyage
// @Description Met à jour les informations d'un voyage (admin)
// @Tags Admin
// @Accept json
// @Produce json
// @Param id path int true "Trip ID"
// @Param input body models.Trip true "Trip details"
// @Success 200 {object} models.Trip
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /admin/trips/{id} [put]
// @Security Bearer
func UpdateTrip(c *gin.Context) {
	id := c.Param("id")
	var t models.Trip
	if err := database.DB.First(&t, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Save(&t)
	c.JSON(http.StatusOK, t)
}

// DeleteTrip godoc
// @Summary Supprime un voyage
// @Description Supprime un voyage par son ID (admin)
// @Tags Admin
// @Param id path int true "Trip ID"
// @Success 204 {string} string "No Content"
// @Failure 404 {object} map[string]string
// @Router /admin/trips/{id} [delete]
// @Security Bearer
func DeleteTrip(c *gin.Context) {
	id := c.Param("id")
	if err := database.DB.Delete(&models.Trip{}, id).Error; err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			switch pgErr.Code {
			case "23503":
				c.JSON(http.StatusConflict, gin.H{"error": "cannot delete trip with existing bookings"})
				return
			case "42P01":
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db"})
		return
	}
	c.Status(http.StatusNoContent)
}

// ListTrips godoc
// @Summary Liste des voyages actifs
// @Tags Trips
// @Produce json
// @Param page query int false "Numéro de page" default(1)
// @Param limit query int false "Taille de page" default(10)
// @Success 200 {array} models.Trip
// @Router /trips [get]
func ListTrips(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	var trips []models.Trip
	var total int64

	database.DB.Model(&models.Trip{}).Where("active = ?", true).Count(&total)
	database.DB.Where("active = ?", true).Limit(limit).Offset(offset).Find(&trips)

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"total": total,
		"data":  trips,
	})
}

// GetTrip godoc
// @Summary Détail d'un voyage
// @Description Retourne les infos d'un voyage par son ID
// @Tags Trips
// @Produce json
// @Param id path int true "Trip ID"
// @Success 200 {object} models.Trip
// @Failure 404 {object} map[string]string
// @Router /trips/{id} [get]
func GetTrip(c *gin.Context) {
	id := c.Param("id")
	var t models.Trip
	if err := database.DB.First(&t, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, t)
}
