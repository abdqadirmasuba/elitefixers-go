package controllers

// import (
// 	"context"

// 	"encoding/json"
// 	"log"
// 	"net/http"
// 	"sync"

// 	"github.com/abdqadirmasuba/elitefixers-go/models"
// 	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
// 	"github.com/abdqadirmasuba/elitefixers-go/utils"
// 	"github.com/gin-gonic/gin"
// 	"github.com/gorilla/websocket"
// )

// var upgrader = websocket.Upgrader{
// 	CheckOrigin: func(r *http.Request) bool {
// 		return true // In production, restrict this to your domains
// 	},
// }

// type WebSocketController struct {
// 	db      *database.Database
// 	clients map[string]*websocket.Conn
// 	mu      sync.RWMutex
// }

// func NewWebSocketController(db *database.Database) *WebSocketController {
// 	return &WebSocketController{
// 		db:      db,
// 		clients: make(map[string]*websocket.Conn),
// 		mu:      sync.RWMutex{},
// 	}
// }

// // HandleWebSocket handles WebSocket connections for real-time chat
// func (wsc *WebSocketController) HandleWebSocket(c *gin.Context) {
// 	userID := c.MustGet("user_id").(string)

// 	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
// 	if err != nil {
// 		log.Printf("WebSocket upgrade error: %v", err)
// 		return
// 	}
// 	defer conn.Close()

// 	// Register client
// 	wsc.mu.Lock()
// 	wsc.clients[userID] = conn
// 	wsc.mu.Unlock()

// 	log.Printf("User %s connected to WebSocket", userID)

// 	// Handle messages
// 	for {
// 		var wsMessage models.WebSocketMessage
// 		err := conn.ReadJSON(&wsMessage)
// 		if err != nil {
// 			log.Printf("WebSocket read error: %v", err)
// 			break
// 		}

// 		switch wsMessage.Type {
// 		case "message":
// 			wsc.handleChatMessage(userID, wsMessage)
// 		case "typing":
// 			wsc.handleTypingIndicator(userID, wsMessage)
// 		case "read_receipt":
// 			wsc.handleReadReceipt(userID, wsMessage)
// 		}
// 	}

// 	// Unregister client
// 	wsc.mu.Lock()
// 	delete(wsc.clients, userID)
// 	wsc.mu.Unlock()
// 	log.Printf("User %s disconnected from WebSocket", userID)
// }

// func (wsc *WebSocketController) handleChatMessage(userID string, wsMessage models.WebSocketMessage) {
// 	// Parse message payload
// 	payloadBytes, _ := json.Marshal(wsMessage.Payload)
// 	var messageReq models.SendMessageRequest
// 	if err := json.Unmarshal(payloadBytes, &messageReq); err != nil {
// 		log.Printf("Error parsing message payload: %v", err)
// 		return
// 	}

// 	// Create message in database
// 	message, err := wsc.db.CreateMessage(context.Background(), database.CreateMessageParams{
// 		ConversationID: messageReq.ConversationID,
// 		SenderID:       userID,
// 		MessageText:    messageReq.MessageText,
// 		MessageType:    database.MessageTypeEnum(messageReq.MessageType),
// 		MediaURL:       utils.ToNullString(messageReq.MediaURL),
// 	})
// 	if err != nil {
// 		log.Printf("Error saving message: %v", err)
// 		return
// 	}

// 	// Get conversation participants
// 	participants, err := wsc.db.GetConversationParticipants(context.Background(), messageReq.ConversationID)
// 	if err != nil {
// 		log.Printf("Error getting participants: %v", err)
// 		return
// 	}

// 	// Prepare message for broadcasting
// 	chatMessage := models.ChatMessagePayload{
// 		MessageID:      message.MessageID,
// 		ConversationID: message.ConversationID,
// 		SenderID:       message.SenderID,
// 		MessageText:    message.MessageText,
// 		MessageType:    string(message.MessageType),
// 		SentAt:         message.SentAt,
// 	}

// 	// Broadcast to all participants
// 	for _, participant := range participants {
// 		wsc.mu.RLock()
// 		clientConn, exists := wsc.clients[participant.UserID]
// 		wsc.mu.RUnlock()

// 		if exists {
// 			broadcastMessage := models.WebSocketMessage{
// 				Type:    "message",
// 				Payload: chatMessage,
// 			}
// 			if err := clientConn.WriteJSON(broadcastMessage); err != nil {
// 				log.Printf("Error broadcasting message to user %s: %v", participant.UserID, err)
// 			}
// 		}
// 	}
// }

// func (wsc *WebSocketController) handleTypingIndicator(userID string, wsMessage models.WebSocketMessage) {
// 	// Broadcast typing indicator to conversation participants
// 	// Similar to handleChatMessage but for typing events
// }

// func (wsc *WebSocketController) handleReadReceipt(userID string, wsMessage models.WebSocketMessage) {
// 	// Update message read status in database
// 	// Broadcast read receipts to other participants
// }
