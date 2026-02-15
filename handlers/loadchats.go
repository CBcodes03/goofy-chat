package handlers

import (
	"chatsystem/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Attach LoadChats to the Handler struct
func (h *Handler) LoadChats(c *gin.Context) {
	var body struct {
		UserID uint
	}
	c.BindJSON(&body)

	var conversations []models.Conversation
	h.DB.Where("user1_id = ? OR user2_id = ?", body.UserID, body.UserID).Find(&conversations)

	c.JSON(http.StatusOK, gin.H{"conversations": conversations})
}

func (h *Handler) LoadMessages(c *gin.Context) {
	var body struct {
		ConversationID uint
	}
	c.BindJSON(&body)

	var messages []models.Message
	h.DB.Where("conversation_id = ?", body.ConversationID).Find(&messages)

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

func (h *Handler) SearchUser(c *gin.Context) {
	var body struct {
		Email string `json:"email"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	h.DB.Where("Email LIKE ?", "%"+body.Email+"%").First(&user)

	c.JSON(http.StatusOK, gin.H{"user": user})
}
