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

func SaveMessage(db *gorm.DB, senderID uint, receiverID uint, text string) (*models.Message, error) {
	var convo models.Conversation

	// find existing conversation (either direction)
	err := db.Where(
		"(user1_id = ? AND user2_id = ?) OR (user1_id = ? AND user2_id = ?)",
		senderID, receiverID,
		receiverID, senderID,
	).First(&convo).Error

	// if not found → create one
	if errors.Is(err, gorm.ErrRecordNotFound) {
		convo = models.Conversation{
			User1ID: senderID,
			User2ID: receiverID,
		}

		if err := db.Create(&convo).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	// create message
	msg := models.Message{
		ConversationID: convo.ID,
		SenderID:       senderID,
		Content:        text,
	}

	if err := db.Create(&msg).Error; err != nil {
		return nil, err
	}

	return &msg, nil
}

type Hub struct {
	clients map[string]*websocket.Conn // userID → socket
	mu      sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]*websocket.Conn),
	}
}

func (h *Hub) Add(userID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[userID] = conn
}

func (h *Hub) Remove(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, userID)
}

func (h *Hub) Send(userID string, msg []byte) {
	h.mu.RLock()
	conn := h.clients[userID]
	h.mu.RUnlock()

	if conn != nil {
		conn.WriteMessage(websocket.TextMessage, msg)
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *Handler) WebSocketHandler(c *gin.Context) {

	// get authenticated user id from middleware
	uid, exists := c.Get("user_id")
	if !exists {
		return
	}

	userID := uint(uid.(float64))

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	h.Hub.Add(fmt.Sprint(userID), conn)
	defer h.Hub.Remove(fmt.Sprint(userID))

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var payload models.MessagePayload
		if err := json.Unmarshal(msg, &payload); err != nil {
			continue
		}

		if payload.To == "" || payload.Text == "" {
			continue
		}

		// convert receiver id string → uint
		rid, err := strconv.Atoi(payload.To)
		if err != nil {
			continue
		}

		receiverID := uint(rid)

		// save message
		savedMsg, err := SaveMessage(h.DB, userID, receiverID, payload.Text)
		if err != nil {
			continue
		}

		response := map[string]any{
			"id":         savedMsg.ID,
			"from":       userID,
			"to":         receiverID,
			"text":       savedMsg.Content,
			"created_at": savedMsg.CreatedAt,
		}

		data, _ := json.Marshal(response)

		// send to receiver
		h.Hub.Send(fmt.Sprint(receiverID), data)

		// send confirmation to sender
		h.Hub.Send(fmt.Sprint(userID), data)
	}
}
