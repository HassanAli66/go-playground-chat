package server

import (
    "encoding/json"
    "log"
    "strings"
    "time"

    "github.com/gorilla/websocket"
    "go-chat-server/internal/protocol"
)

const (
    writeWait      = 10 * time.Second
    pongWait       = 60 * time.Second
    pingPeriod     = (pongWait * 9) / 10
    maxMessageSize = 512
)

type Client struct {
    hub         *Hub
    conn        *websocket.Conn
    send        chan *protocol.Message
    username    string
    currentRoom string
    active      bool
}

func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c
        c.conn.Close()
    }()

    c.conn.SetReadLimit(maxMessageSize)
    c.conn.SetReadDeadline(time.Now().Add(pongWait))
    c.conn.SetPongHandler(func(string) error {
        c.conn.SetReadDeadline(time.Now().Add(pongWait))
        c.active = true
        return nil
    })

    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                log.Printf("❌ WebSocket read error: %v", err)
            }
            break
        }

        var msg protocol.Message
        if err := json.Unmarshal(message, &msg); err != nil {
            log.Printf("⚠️ Failed to parse message: %v", err)
            continue
        }

        // Skip empty messages
        if strings.TrimSpace(msg.Content) == "" {
            continue
        }

        msg.Sender = c.username
        msg.Timestamp = time.Now()

        // Handle commands
        if msg.Type == protocol.MsgTypeCommand {
            c.handleCommand(msg.Content)
            continue
        }

        // Set room if not specified
        if msg.Room == "" {
            msg.Room = c.currentRoom
        }

        // Ensure message type is set to 'chat' for regular messages
        if msg.Type != protocol.MsgTypeSystem {
            msg.Type = protocol.MsgTypeChat
        }

        log.Printf("💬 Message from %s in %s: %s", c.username, msg.Room, msg.Content)
        c.hub.broadcast <- &msg
    }
}

func (c *Client) writePump() {
    ticker := time.NewTicker(pingPeriod)
    defer func() {
        ticker.Stop()
        c.conn.Close()
    }()

    for {
        select {
        case message, ok := <-c.send:
            c.conn.SetWriteDeadline(time.Now().Add(writeWait))
            if !ok {
                c.conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }

            data, err := json.Marshal(message)
            if err != nil {
                log.Printf("⚠️ Failed to marshal message: %v", err)
                continue
            }

            if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
                return
            }

        case <-ticker.C:
            c.conn.SetWriteDeadline(time.Now().Add(writeWait))
            if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return
            }
        }
    }
}

func (c *Client) handleCommand(content string) {
    content = strings.TrimSpace(content)
    
    commands := map[string]func(){
        "/help":  c.showHelp,
        "/users": c.listUsers,
        "/room":  c.showCurrentRoom,
    }

    if cmd, exists := commands[content]; exists {
        cmd()
        return
    }

    if strings.HasPrefix(content, "/join") {
        parts := strings.SplitN(content, " ", 2)
        if len(parts) == 2 {
            c.switchRoom(strings.TrimSpace(parts[1]))
        } else {
            c.showHelp()
        }
        return
    }
}

func (c *Client) showHelp() {
    helpMsg := &protocol.Message{
        Type:    protocol.MsgTypeSystem,
        Content: "Available commands:\n/help - Show this help\n/users - List users in room\n/room - Show current room\n/join [room] - Join/create a room",
        Sender:  "system",
        Room:    c.currentRoom,
    }
    c.send <- helpMsg
}

func (c *Client) listUsers() {
    c.hub.mu.RLock()
    defer c.hub.mu.RUnlock()

    users := make([]string, 0)
    if clients, exists := c.hub.rooms[c.currentRoom]; exists {
        for client := range clients {
            users = append(users, client.username)
        }
    }

    userList, _ := json.Marshal(users)
    msg := &protocol.Message{
        Type:    protocol.MsgTypeSystem,
        Content: "Users in room: " + string(userList),
        Sender:  "system",
        Room:    c.currentRoom,
    }
    c.send <- msg
}

func (c *Client) showCurrentRoom() {
    msg := &protocol.Message{
        Type:    protocol.MsgTypeSystem,
        Content: "You are in room: " + c.currentRoom,
        Sender:  "system",
        Room:    c.currentRoom,
    }
    c.send <- msg
}

func (c *Client) switchRoom(roomName string) {
    if roomName == "" || roomName == c.currentRoom {
        return
    }

    c.hub.mu.Lock()
    defer c.hub.mu.Unlock()

    // Remove from old room
    if room, exists := c.hub.rooms[c.currentRoom]; exists {
        delete(room, c)
    }

    // Add to new room
    if _, exists := c.hub.rooms[roomName]; !exists {
        c.hub.rooms[roomName] = make(map[*Client]bool)
    }
    c.hub.rooms[roomName][c] = true
    c.currentRoom = roomName

    msg := &protocol.Message{
        Type:    protocol.MsgTypeSystem,
        Content: "Switched to room: " + roomName,
        Sender:  "system",
        Room:    roomName,
    }
    c.send <- msg
}
