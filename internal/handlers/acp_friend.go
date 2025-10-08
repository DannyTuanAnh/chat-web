package handlers

import (
	websocketmanager "chatwebsocket/pkg"
	"database/sql"
	"encoding/json"
	"net/http"
)

type AcpFriend struct {
	ID       int    `json:"id"` 
	UserID   int    `json:"user_id"`
	FriendID int    `json:"friend_id"`
	Status   string `json:"status,omitempty"`
}

// Xử lý yêu cầu kết bạn
func AcceptFriendRequest(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req AcpFriend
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

		_, err := db.Exec("update friends set user_id = ?, friend_id = ?, status = ? where id = ? ", req.UserID, req.FriendID, status, req.ID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Database error"})
			return
		}

		// Gửi thông báo WebSocket cho cả hai người
		websocketmanager.SendWSMessage(req.UserID, map[string]interface{}{
			"type": "friend_accepted",
			"from": req.FriendID,
		})
		websocketmanager.SendWSMessage(req.FriendID, map[string]interface{}{
			"type": "friend_accepted",
			"from": req.UserID,
		})

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Friend request sent"})
	}
}
