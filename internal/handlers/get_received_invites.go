package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

// Trả về danh sách lời mời đã nhận
func GetReceivedInvites(db *sql.DB, jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		var currentUserId int
		if tokenString != "" {
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				return []byte(jwtSecret), nil
			})
			if err == nil && token.Valid {
				if claims, ok := token.Claims.(jwt.MapClaims); ok {
					if uid, ok := claims["user_id"].(float64); ok {
						currentUserId = int(uid)
					}
				}
			} else {
				log.Println("JWT parse error:", err)
			}
		}

		if currentUserId == 0 {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
			return
		}

		rows, err := db.Query(`
			SELECT f.id, f.user_id, u.name as sender_name, f.status, f.created_at
			FROM friends f
			JOIN users u ON f.user_id = u.user_id
			WHERE f.friend_id = ? AND f.status = 'pending'
		`, currentUserId)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Database error"})
			return
		}
		defer rows.Close()

		var invites []map[string]interface{}
		for rows.Next() {
			var id, userId int
			var senderName, status string
			var createdAt string
			if err := rows.Scan(&id, &userId, &senderName, &status, &createdAt); err == nil {
				invites = append(invites, map[string]interface{}{
					"id": id,
					"user_id": userId,
					"sender_name": senderName,
					"status": status,
					"created_at": createdAt,
				})
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(invites)
	}
}
