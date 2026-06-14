package main

import (
    "context"
    "fmt"
    "log"
    "net"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/joho/godotenv"
    "go-chat-server/internal/server"
)

func main() {
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using defaults")
    }

    port := os.Getenv("SERVER_PORT")
    if port == "" {
        port = "8080"
    }

    host := os.Getenv("SERVER_HOST")
    if host == "" {
        host = "0.0.0.0"
    }

    hub := server.NewHub()
    go hub.Run()

    http.HandleFunc("/ws", hub.HandleWebSocket)
    http.HandleFunc("/health", healthCheckHandler)
    http.Handle("/", http.FileServer(http.Dir("./web/static")))

    http.HandleFunc("/api/rooms", hub.GetRoomsHandler)
    http.HandleFunc("/api/stats", hub.GetStatsHandler)

    srv := &http.Server{
        Addr:         fmt.Sprintf("%s:%s", host, port),
        ReadTimeout:  60 * time.Second,
        WriteTimeout: 60 * time.Second,
        IdleTimeout:  120 * time.Second,
    }

    localIPs := getLocalIPs()

    go func() {
        log.Printf("[START] Chat server starting on %s", srv.Addr)
        log.Printf("[WEBSOCKET] Endpoint: ws://%s:%s/ws", host, port)
        
        log.Printf("\n[ACCESS] Connect from:")
        log.Printf("   Local:     http://localhost:%s", port)
        for _, ip := range localIPs {
            log.Printf("   Network:   http://%s:%s", ip, port)
        }
        log.Printf("\n")
        
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("[ERROR] Server failed to start: %v", err)
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    log.Println("\n[SHUTDOWN] Shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("[ERROR] Server forced to shutdown: %v", err)
    }

    log.Println("[SHUTDOWN] Server exited gracefully")
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
}

func getLocalIPs() []string {
    var ips []string
    
    interfaces, err := net.Interfaces()
    if err != nil {
        return ips
    }
    
    for _, iface := range interfaces {
        if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
            continue
        }
        
        addrs, err := iface.Addrs()
        if err != nil {
            continue
        }
        
        for _, addr := range addrs {
            var ip net.IP
            switch v := addr.(type) {
            case *net.IPNet:
                ip = v.IP
            case *net.IPAddr:
                ip = v.IP
            }
            
            if ip != nil && ip.To4() != nil {
                ips = append(ips, ip.String())
            }
        }
    }
    
    return ips
}
