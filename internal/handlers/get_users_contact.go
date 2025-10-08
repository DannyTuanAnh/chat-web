package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

// Trả về danh sách user (id và fullname)
func GetUsersContact(db *sql.DB, jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Lấy token từ header Authorization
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

		// Truy vấn loại trừ user hiện tại nếu có user_id
		var rows *sql.Rows
		var err error
		if currentUserId > 0 {
			rows, err = db.Query(`
				SELECT 
    				u.user_id, 
    				u.name, 
					f.friend_id,
    				f.status
				FROM users u
				LEFT JOIN friends f 
    				ON (
        				(f.user_id = ? AND f.friend_id = u.user_id) 
        				OR 
        				(f.friend_id = ? AND f.user_id = u.user_id)
    				)				
				WHERE u.user_id != ?
  					AND (f.status IS NULL OR f.status != 'accepted');
`, currentUserId, currentUserId, currentUserId)
		} else {
			rows, err = db.Query("SELECT user_id, name FROM users")
		}
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Database error"})
			return
		}
		defer rows.Close()

		var users []map[string]interface{}
		for rows.Next() {
			var id int
			var friendID sql.NullInt64
			var name string
			var status sql.NullString
			if err := rows.Scan(&id, &name, &friendID, &status); err == nil {
				users = append(users, map[string]interface{}{
					"user_id": id,
					"friend_id": friendID.Int64,
					"fullname": name,
					"status": status.String,
				})
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	}
}
