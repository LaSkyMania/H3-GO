package controllers

import (
	"h3-travel/database"
	"h3-travel/models"
	"h3-travel/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

type signupReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role     string `json:"role"`
}

// SignUp godoc
// @Summary Crée un utilisateur
// @Description Permet à un utilisateur de s'inscrire
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body signupReq true "User credentials"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Router /auth/signup [post]
func SignUp(c *gin.Context) {
	var req signupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash := utils.HashPassword(req.Password)
	role := "user"
	if req.Role == "admin" {
		secret := c.GetHeader("X-ADMIN-KEY")
		if secret == "Hfnjq<JHefhjqz" {
			role = "admin"
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": "invalid admin key"})
			return
		}
	}
	user := models.User{Email: req.Email, PasswordHash: hash, Role: role}
	if err := database.DB.Create(&user).Error; err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {
				c.JSON(http.StatusConflict, gin.H{"error": "email already in use"})
				return
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
				return
			}
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": user.ID, "email": user.Email})
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login godoc
// @Summary Connexion utilisateur
// @Description Authentifie un utilisateur et retourne un JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body loginReq true "Login credentials"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}
