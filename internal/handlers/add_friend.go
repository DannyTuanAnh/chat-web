package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"chatwebsocket/pkg"
)

type AddFriendRequest struct {
	UserID   int    `json:"user_id"`
	FriendID int    `json:"friend_id"`
	Status   string `json:"status,omitempty"`
}

// Xử lý yêu cầu kết bạn
func AddFriend(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req AddFriendRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request"})
			return
		}

		if req.UserID == 0 || req.FriendID == 0 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Missing user_id or friend_id"})
			return
		}

		status := req.Status
		if status == "" {
			status = "pending"
		}

		_, err := db.Exec("INSERT INTO friends (user_id, friend_id, status) VALUES (?, ?, ?)", req.UserID, req.FriendID, status)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Database error"})
			return
		}

		// Gửi thông báo WebSocket cho người nhận lời mời
		websocketmanager.SendWSMessage(req.FriendID, map[string]interface{}{
			"type": "friend_invite",
			"from": req.UserID,
			"status": status,
		})

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Friend request sent"})
	}
}
