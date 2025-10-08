package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

// Trả về danh sách bạn bè đã accepted
func GetFriends(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := r.URL.Query().Get("user_id")
		if userId == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Missing user_id"})
			return
		}
		rows, err := db.Query(`
			SELECT u.user_id, u.name
			FROM users u
			JOIN friends f ON (
				(f.user_id = ? AND f.friend_id = u.user_id)
				OR (f.friend_id = ? AND f.user_id = u.user_id)
			)
			WHERE f.status = 'accepted'
		`, userId, userId)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Database error"})
			return
		}
		defer rows.Close()
		var friends []map[string]interface{}
		for rows.Next() {
			var id int
			var name string
			if err := rows.Scan(&id, &name); err == nil {
				friends = append(friends, map[string]interface{}{
					"user_id": id,
					"fullname": name,
				})
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(friends)
	}
}
