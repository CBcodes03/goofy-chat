package handlers

import (
	"chatsystem/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var jwtKey = []byte("secret")

// Create a struct to hold the DB dependency
type Handler struct {
	DB  *gorm.DB
	Hub *Hub
}

// Attach Register to the Handler struct
func (h *Handler) Register(c *gin.Context) {
	var body struct {
		Email    string
		Password string
	}
	c.BindJSON(&body)
	var existingUser models.User
	h.DB.Where("email = ?", body.Email).First(&existingUser)

	if existingUser.ID != 0 {
		c.JSON(400, gin.H{"error": "user already exists"})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	user := models.User{
		Email:        body.Email,
		PasswordHash: string(hash),
	}

	// Use h.DB instead of a global variable
	h.DB.Create(&user)
	c.JSON(http.StatusOK, gin.H{"message": "registered"})
}

// Attach Login to the Handler struct
func (h *Handler) Login(c *gin.Context) {
	var body struct {
		Email    string
		Password string
	}
	c.BindJSON(&body)

	var user models.User
	h.DB.Where("email = ?", body.Email).First(&user)

	if user.ID == 0 {
		c.JSON(400, gin.H{"error": "user not found"})
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password))
	if err != nil {
		c.JSON(400, gin.H{"error": "wrong password"})
		return
	}

	claims := jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, _ := token.SignedString(jwtKey)

	c.JSON(200, gin.H{"token": tokenStr})
}

func (h *Handler) Profile(c *gin.Context) {
	user_id, exists := c.Get("user_id")

	if !exists {
		c.JSON(401, gin.H{"error": "user not found"})
		return
	}

	c.JSON(200, gin.H{
		"user_id": user_id,
	})
}
