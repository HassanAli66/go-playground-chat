package protocol

import "time"

// MessageType defines the type of message
type MessageType string

const (
    MsgTypeChat    MessageType = "chat"
    MsgTypeSystem  MessageType = "system"
    MsgTypeCommand MessageType = "command"
    MsgTypePrivate MessageType = "private"
    MsgTypeTyping  MessageType = "typing"
)

// Message represents a chat message
type Message struct {
    Type      MessageType `json:"type"`
    Content   string      `json:"content"`
    Sender    string      `json:"sender"`
    Room      string      `json:"room"`
    Recipient string      `json:"recipient,omitempty"`
    Timestamp time.Time   `json:"timestamp"`
}

// User represents a connected user
type User struct {
    Username    string    `json:"username"`
    CurrentRoom string    `json:"current_room"`
    JoinedAt    time.Time `json:"joined_at"`
    LastActive  time.Time `json:"last_active"`
}

// Room represents a chat room
type Room struct {
    Name        string    `json:"name"`
    UserCount   int       `json:"user_count"`
    CreatedAt   time.Time `json:"created_at"`
    Description string    `json:"description"`
}
