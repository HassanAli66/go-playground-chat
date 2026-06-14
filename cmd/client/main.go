package main

import (
    "bufio"
    "encoding/json"
    "fmt"
    "log"
    "net/url"
    "os"
    "os/signal"
    "strings"
    "syscall"
    "time"

    "github.com/gorilla/websocket"
)

type Message struct {
    Type      string    `json:"type"`
    Content   string    `json:"content"`
    Sender    string    `json:"sender"`
    Room      string    `json:"room"`
    Timestamp time.Time `json:"timestamp"`
}

func main() {
    fmt.Println("🎯 Go Chat CLI Client")
    fmt.Println("=====================")
    
    // Get username
    fmt.Print("Enter username: ")
    scanner := bufio.NewScanner(os.Stdin)
    scanner.Scan()
    username := scanner.Text()
    
    if username == "" {
        username = "anonymous"
    }
    
    // Connect to server
    u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/ws"}
    q := u.Query()
    q.Set("username", username)
    u.RawQuery = q.Encode()
    
    fmt.Printf("🔌 Connecting to %s...\n", u.String())
    
    conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
    if err != nil {
        log.Fatal("❌ Connection failed:", err)
    }
    defer conn.Close()
    
    fmt.Println("✅ Connected to chat server!")
    fmt.Println("💡 Type /help for commands\n")
    
    // Handle incoming messages
    go func() {
        for {
            _, message, err := conn.ReadMessage()
            if err != nil {
                log.Println("❌ Disconnected:", err)
                os.Exit(1)
            }
            
            var msg Message
            if err := json.Unmarshal(message, &msg); err != nil {
                continue
            }
            
            // Format message
            if msg.Type == "system" {
                fmt.Printf("\n[SYSTEM] %s\n", msg.Content)
            } else {
                timestamp := msg.Timestamp.Format("15:04:05")
                fmt.Printf("\n[%s] %s: %s\n", timestamp, msg.Sender, msg.Content)
            }
            fmt.Print("> ")
        }
    }()
    
    // Handle user input
    go func() {
        for scanner.Scan() {
            text := scanner.Text()
            if text == "" {
                continue
            }
            
            msg := Message{
                Type:    "chat",
                Content: text,
                Sender:  username,
                Room:    "general",
            }
            
            if strings.HasPrefix(text, "/") {
                msg.Type = "command"
            }
            
            data, _ := json.Marshal(msg)
            if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
                log.Println("❌ Failed to send message:", err)
                return
            }
        }
    }()
    
    // Wait for interrupt signal
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan
    
    fmt.Println("\n👋 Goodbye!")
}
