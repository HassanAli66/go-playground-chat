package server

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strings"
    "sync"
    "time"

    "github.com/gorilla/websocket"
    "go-chat-server/internal/auth"
    "go-chat-server/internal/protocol"
)

type Hub struct {
    clients        map[*Client]bool
    rooms          map[string]map[*Client]bool
    register       chan *Client
    unregister     chan *Client
    broadcast      chan *protocol.Message
    mu             sync.RWMutex
    messageHistory map[string][]*protocol.Message
    upgrader       websocket.Upgrader
}

func NewHub() *Hub {
    return &Hub{
        clients:        make(map[*Client]bool),
        rooms:          make(map[string]map[*Client]bool),
        register:       make(chan *Client),
        unregister:     make(chan *Client),
        broadcast:      make(chan *protocol.Message, 256),
        messageHistory: make(map[string][]*protocol.Message),
        upgrader: websocket.Upgrader{
            CheckOrigin: func(r *http.Request) bool { return true },
            ReadBufferSize:  1024,
            WriteBufferSize: 1024,
        },
    }
}

func (h *Hub) Run() {
    h.initDefaultRooms()
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()

    for {
        select {
        case client := <-h.register:
            h.handleRegister(client)
        case client := <-h.unregister:
            h.handleUnregister(client)
        case message := <-h.broadcast:
            h.handleBroadcast(message)
        case <-ticker.C:
            h.cleanupInactiveClients()
        }
    }
}

func (h *Hub) initDefaultRooms() {
    defaultRooms := []string{"general", "technology", "random"}
    for _, room := range defaultRooms {
        h.rooms[room] = make(map[*Client]bool)
        h.messageHistory[room] = make([]*protocol.Message, 0, 100)
        log.Printf("[INFO] Initialized room: #%s", room)
    }
}

func (h *Hub) handleRegister(client *Client) {
    h.mu.Lock()
    defer h.mu.Unlock()

    h.clients[client] = true
    defaultRoom := "general"
    h.rooms[defaultRoom][client] = true
    client.currentRoom = defaultRoom

    if history, exists := h.messageHistory[defaultRoom]; exists && len(history) > 0 {
        log.Printf("[HISTORY] Sending %d historical messages to %s", len(history), client.username)
        
        historyMsg := &protocol.Message{
            Type:      protocol.MsgTypeSystem,
            Content:   fmt.Sprintf("[History] Loading last %d messages...", len(history)),
            Sender:    "system",
            Room:      defaultRoom,
            Timestamp: time.Now(),
        }
        client.send <- historyMsg
        
        for _, msg := range history {
            client.send <- msg
        }
        
        doneMsg := &protocol.Message{
            Type:      protocol.MsgTypeSystem,
            Content:   "[History] You're caught up. Start chatting!",
            Sender:    "system",
            Room:      defaultRoom,
            Timestamp: time.Now(),
        }
        client.send <- doneMsg
    }

    joinMsg := &protocol.Message{
        Type:      protocol.MsgTypeSystem,
        Content:   client.username + " joined the room",
        Sender:    "system",
        Room:      defaultRoom,
        Timestamp: time.Now(),
    }
    h.broadcastToRoom(defaultRoom, joinMsg, client)
    
    log.Printf("[CLIENT] %s registered (Total: %d)", client.username, len(h.clients))
}

func (h *Hub) handleUnregister(client *Client) {
    h.mu.Lock()
    defer h.mu.Unlock()

    if _, exists := h.clients[client]; exists {
        delete(h.clients, client)
        close(client.send)

        for _, room := range h.rooms {
            delete(room, client)
        }

        leaveMsg := &protocol.Message{
            Type:      protocol.MsgTypeSystem,
            Content:   client.username + " left the chat",
            Sender:    "system",
            Room:      client.currentRoom,
            Timestamp: time.Now(),
        }
        h.broadcastToRoom(client.currentRoom, leaveMsg, nil)
        log.Printf("[CLIENT] %s unregistered", client.username)
    }
}

func (h *Hub) handleBroadcast(message *protocol.Message) {
    if strings.TrimSpace(message.Content) == "" {
        log.Printf("[WARN] Skipping broadcast of empty message")
        return
    }

    h.mu.Lock()
    defer h.mu.Unlock()

    if history, exists := h.messageHistory[message.Room]; exists {
        if len(history) >= 100 {
            h.messageHistory[message.Room] = history[1:]
        }
        h.messageHistory[message.Room] = append(h.messageHistory[message.Room], message)
        log.Printf("[STORE] Message stored in %s (total: %d)", message.Room, len(h.messageHistory[message.Room]))
    }

    h.broadcastToRoom(message.Room, message, nil)
}

func (h *Hub) broadcastToRoom(room string, message *protocol.Message, excludeClient *Client) {
    if clients, exists := h.rooms[room]; exists {
        for client := range clients {
            if client != excludeClient {
                select {
                case client.send <- message:
                default:
                    close(client.send)
                    delete(h.clients, client)
                }
            }
        }
    }
}

func (h *Hub) cleanupInactiveClients() {
    h.mu.Lock()
    defer h.mu.Unlock()

    for client := range h.clients {
        if !client.active {
            h.unregister <- client
        }
        client.active = false
    }
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
    username := r.URL.Query().Get("username")
    if username == "" {
        username = "anonymous_" + time.Now().Format("150405")
    }

    token := r.URL.Query().Get("token")
    if token != "" {
        claims, err := auth.ValidateToken(token)
        if err == nil {
            username = claims.Username
        }
    }

    conn, err := h.upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("[ERROR] WebSocket upgrade failed: %v", err)
        return
    }

    client := &Client{
        hub:         h,
        conn:        conn,
        send:        make(chan *protocol.Message, 256),
        username:    username,
        currentRoom: "general",
        active:      true,
    }

    h.register <- client
    go client.writePump()
    go client.readPump()
}

func (h *Hub) GetRoomsHandler(w http.ResponseWriter, r *http.Request) {
    h.mu.RLock()
    defer h.mu.RUnlock()

    rooms := make([]map[string]interface{}, 0)
    for name, clients := range h.rooms {
        rooms = append(rooms, map[string]interface{}{
            "name":    name,
            "users":   len(clients),
            "history": len(h.messageHistory[name]),
        })
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(rooms)
}

func (h *Hub) GetStatsHandler(w http.ResponseWriter, r *http.Request) {
    h.mu.RLock()
    defer h.mu.RUnlock()

    totalMessages := 0
    for _, messages := range h.messageHistory {
        totalMessages += len(messages)
    }

    stats := map[string]interface{}{
        "total_clients":  len(h.clients),
        "total_rooms":    len(h.rooms),
        "total_messages": totalMessages,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(stats)
}
