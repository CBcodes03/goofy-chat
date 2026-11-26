package models

import (
	"gorm.io/gorm"
)

type Conversation struct {
	gorm.Model

	UserList []int `gorm:"serializer:json"`
}

type Message struct {
	gorm.Model

	ConversationID uint   `gorm:"not null;index"`
	SenderID       uint   `gorm:"not null;index"`
	Content        string `gorm:"type:text;not null"`
}
