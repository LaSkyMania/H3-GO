package controllers

import (
	"bytes"
	"encoding/json"
	"h3-travel/database"
	"h3-travel/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSignUp(t *testing.T) {
	gin.SetMode(gin.TestMode)

	database.Connect()

	database.DB.Exec("DELETE FROM users")

	reqBody := signupReq{
		Email:    "testuser@example.com",
		Password: "Password123",
	}
	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	r := gin.Default()
	r.POST("/auth/signup", SignUp)

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var user models.User
	err := database.DB.Where("email = ?", "testuser@example.com").First(&user).Error
	assert.Nil(t, err)
	assert.Equal(t, "testuser@example.com", user.Email)
	assert.Equal(t, "user", user.Role)
}
