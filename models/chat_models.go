package models

import (
	"gorm.io/gorm"
)

type Conversation struct {
	gorm.Model

	User1ID uint `gorm:"not null;index"`
	User2ID uint `gorm:"not null;index"`
}

type Message struct {
	gorm.Model

	ConversationID uint   `gorm:"not null;index"`
	SenderID       uint   `gorm:"not null;index"`
	Content        string `gorm:"type:text;not null"`
}

type MessagePayload struct {
	To   string `json:"to"`
	Text string `json:"text"`
}
