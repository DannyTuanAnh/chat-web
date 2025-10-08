package router

import (
	"database/sql"
	"net/http"

	"chatwebsocket/internal/chat"
	"chatwebsocket/internal/config"
	"chatwebsocket/internal/handlers"

	"github.com/gorilla/mux"
)

// Middleware CORS
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Cho phép frontend từ mọi origin (nếu cần có thể đổi thành http://localhost hoặc http://localhost:8080)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Nếu là preflight request thì trả về luôn
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func Setup(db *sql.DB, cfg *config.Config) *mux.Router {
	
	r := mux.NewRouter()
	
	// Gắn middleware CORS cho toàn bộ router
	r.Use(corsMiddleware)
	
	
	// Auth routes
	r.HandleFunc("/api/register", handlers.Register(db)).Methods("POST","OPTIONS")
	r.HandleFunc("/api/login", handlers.Login(db, cfg.JWTSecret)).Methods("POST","OPTIONS")
	
	// User contact list
	r.HandleFunc("/api/usersContact", handlers.GetUsersContact(db, cfg.JWTSecret)).Methods("GET", "OPTIONS")
	
	// Add friend
	r.HandleFunc("/api/addFriends", handlers.AddFriend(db)).Methods("POST", "OPTIONS")

	// Friends list
	r.HandleFunc("/api/friends", handlers.GetFriends(db)).Methods("GET", "OPTIONS")
	
	// Accept friend request
	r.HandleFunc("/api/acpFriends", handlers.AcceptFriendRequest(db)).Methods("POST", "OPTIONS")

	// Received invites
	r.HandleFunc("/api/received-invites", handlers.GetReceivedInvites(db, cfg.JWTSecret)).Methods("GET", "OPTIONS")
	
	// Delete invite
	r.HandleFunc("/api/delete-invite", handlers.DeleteInvite(db)).Methods("POST", "OPTIONS")

	// 
	
	r.HandleFunc("/ws", handlers.HandleConnections(db))
	// Chat WebSocket
	r.HandleFunc("/api/chat", chat.GetChatHistory(db)).Methods("GET", "OPTIONS")
	r.HandleFunc("/api/chat/last", chat.GetLastMessage(db)).Methods("GET", "OPTIONS")
	// r.HandleFunc("/ws", chat.HandleConnections(db))

	// Static or health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	return r
}
