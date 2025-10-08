package handlers

import (
	websocketmanager "chatwebsocket/pkg"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true },
}

// ...existing code...

func HandleConnections(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Lấy token từ query
        tokenString := r.URL.Query().Get("token")
        claims := jwt.MapClaims{}
        _, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
            return []byte("keychatwebsocket"), nil // Thay bằng biến jwtSecret của bạn
        })
        if err != nil {
            log.Println("JWT parse error:", err)
            return
        }
        userID, ok := claims["user_id"].(float64)
        if !ok {
            log.Println("user_id not found in token claims")
            return
        }
        intUserID := int(userID)
        conn, err := upgrader.Upgrade(w, r, nil)
        if err != nil {
            return
        }
        websocketmanager.Clients[intUserID] = conn
        defer func() {
            delete(websocketmanager.Clients, intUserID)
            conn.Close()
        }()
        for {
            _, msgBytes, err := conn.ReadMessage()
            if err != nil {
                log.Println("WebSocket read error:", err)
                delete(websocketmanager.Clients, intUserID)
                break
            }
            var m map[string]interface{}
            if err := json.Unmarshal(msgBytes, &m); err != nil {
                log.Println("JSON Unmarshal error:", err, string(msgBytes))
                continue
            }
            msgType, _ := m["type"].(string)
            if msgType == "chat_message" {
                receiverID, ok := m["receiver_id"].(float64)
                content, ok2 := m["content"].(string)
                if !ok || !ok2 {
                    log.Println("Invalid chat message format", m)
                    continue
                }
                // Lưu vào DB
                _, err := db.Exec(
                    "INSERT INTO private_messages (sender_id, receiver_id, content) VALUES (?, ?, ?)",
                    intUserID, int(receiverID), content,
                )
                if err != nil {
                    log.Println("SQL error:", err)
                    continue
                }
                m["sender_id"] = intUserID
                m["created_at"] = time.Now().Format("2006-01-02 15:04:05")
                m["type"] = "chat_message" // Đổi type để frontend nhận đúng
                // Gửi cho cả người gửi và nhận
                for _, uid := range []int{intUserID, int(receiverID)} {
                    websocketmanager.SendWSMessage(uid, m)
                }
                log.Printf("Nhận tin nhắn từ %d đến %d: %s", intUserID, int(receiverID), content)
                continue
            }
            if msgType == "friend_request" {
                toID, ok := m["to"].(float64)
                if !ok {
                    continue
                }
                friendID := int(toID)
                // Lưu vào DB: INSERT INTO friends (user_id, friend_id, status) VALUES (intUserID, friendID, 'pending')
                _, err := db.Exec("INSERT INTO friends (user_id, friend_id, status) VALUES (?, ?, ?)", intUserID, friendID, "pending")
                if err == nil {
                    websocketmanager.SendWSMessage(friendID, map[string]interface{}{
                        "type": "friend_request_received",
                        "from": intUserID,
                    })
                }
            }
        }
    }
}
// ...existing code...