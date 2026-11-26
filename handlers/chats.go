package handlers

import (
	"chatsystem/models"
	"encoding/json"
	"errors"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"

	"fmt"
	"strconv"
)

// Attach LoadChats to the Handler struct
func (h *Handler) LoadChats(c *gin.Context) {
	var body struct {
		UserID uint
	}
	c.BindJSON(&body)

	var conversations []models.Conversation
	if err := h.DB.Where("user_list @> ?", body.UserID).Find(&conversations).Error; err != nil {
		return nil, err
	}
	c.JSON(http.StatusOK, gin.H{"conversations": conversations})
}

func (h *Handler) LoadMessages(c *gin.Context) {
	var body struct {
		ConversationID uint
	}
	c.BindJSON(&body)

	var messages []models.Message
	if err := h.DB.Where("conversation_id = ?", body.ConversationID).Find(&messages).Error; err != nil {
		return nil, err
	}
	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

func (h *Handler) SearchUser(c *gin.Context) {
	var body struct {
		Email string `json:"email"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	err := h.DB.Where("email LIKE ?", "%"+body.Email+"%").First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user_id": user.ID})
}

func (h *Handler) SaveMessage(c *gin.Context) {
	var body struct {
		receiver_id int `json:"receiver_id"`
		conversation_id int `json:"conversation_id"`
	}
	c.BindJSON(&body)
	var convo models.Conversation

	if body.conversation_id != nil {
		if err := db.First(&convo, body.conversation_id).Error; err != nil {
			return nil, err
		}
	} else {
		convo = models.Conversation{
			UserList: []int{int(c.get("user_id")), int(body.receiver_id)},
		}
		if err := db.Create(&convo).Error; err != nil {
			return nil, err
		}
	}

	msg := models.Message{
		ConversationID: convo.ID,
		SenderID:       c.get("user_id"),
		Content:        text,
	}

	if err := db.Create(&msg).Error; err != nil {
		return nil, err
	}

	return &msg, nil
}