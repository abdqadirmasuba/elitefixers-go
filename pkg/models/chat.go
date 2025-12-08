package models

import (
	"time"
)

type Conversation struct {
	ConversationID string    `json:"conversation_id"`
	RequestID      string    `json:"request_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	LastMessageAt  time.Time `json:"last_message_at"`
}

type Message struct {
	MessageID      string    `json:"message_id"`
	ConversationID string    `json:"conversation_id"`
	SenderID       string    `json:"sender_id"`
	MessageText    string    `json:"message_text"`
	MessageType    string    `json:"message_type"` // text, image, file, system
	MediaURL       string    `json:"media_url,omitempty"`
	IsRead         bool      `json:"is_read"`
	SentAt         time.Time `json:"sent_at"`
}

type SendMessageRequest struct {
	ConversationID string `json:"conversation_id" binding:"required"`
	MessageText    string `json:"message_text" binding:"required"`
	MessageType    string `json:"message_type" binding:"oneof=text image file system"`
	MediaURL       string `json:"media_url,omitempty"`
}

type WebSocketMessage struct {
	Type    string      `json:"type"` // message, typing, read_receipt
	Payload interface{} `json:"payload"`
	UserID  string      `json:"user_id,omitempty"`
}

type ChatMessagePayload struct {
	MessageID      string    `json:"message_id"`
	ConversationID string    `json:"conversation_id"`
	SenderID       string    `json:"sender_id"`
	MessageText    string    `json:"message_text"`
	MessageType    string    `json:"message_type"`
	SentAt         time.Time `json:"sent_at"`
	SenderName     string    `json:"sender_name,omitempty"`
}
