package chat

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

func GetChatHistory(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        userID := r.URL.Query().Get("user_id")
        friendID := r.URL.Query().Get("friend_id")
        rows, err := db.Query(
            `SELECT sender_id, receiver_id, content, created_at FROM private_messages
            WHERE (sender_id=? AND receiver_id=?) OR (sender_id=? AND receiver_id=?)
            ORDER BY created_at ASC`, userID, friendID, friendID, userID)
        if err != nil {
            http.Error(w, "DB error", 500)
            return
        }
        defer rows.Close()
        var messages []map[string]interface{}
        for rows.Next() {
            var senderID, receiverID int
            var content, createdAt string
            rows.Scan(&senderID, &receiverID, &content, &createdAt)
            messages = append(messages, map[string]interface{}{
                "sender_id":   senderID,
                "receiver_id": receiverID,
                "content":     content,
                "created_at":  createdAt,
            })
        }
        json.NewEncoder(w).Encode(messages)
    }
}

func GetLastMessage(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        userID := r.URL.Query().Get("user_id")
        friendID := r.URL.Query().Get("friend_id")
        row := db.QueryRow(
            `SELECT content FROM private_messages
            WHERE (sender_id=? AND receiver_id=?) OR (sender_id=? AND receiver_id=?)
            ORDER BY created_at DESC LIMIT 1`, userID, friendID, friendID, userID)
        var content string
        err := row.Scan(&content)
        if err != nil {
            json.NewEncoder(w).Encode(map[string]string{"message": ""})
            return
        }
        json.NewEncoder(w).Encode(map[string]string{"message": content})
    }
}