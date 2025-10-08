package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
    Name string `json:"fullname"`
    Email    string `json:"email"`
    Password string `json:"password"`
}



type LoginRequest struct {
    Email string `json:"email"`
    Password string `json:"password"`
}

// Đăng ký user
func Register(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        
        var req RegisterRequest
        json.NewDecoder(r.Body).Decode(&req)

        hashed, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
        _, err := db.Exec("INSERT INTO users (name, email, password) VALUES (?, ?, ?)", req.Name, req.Email, string(hashed))
        if err != nil {
            http.Error(w, "User already exists", http.StatusBadRequest)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(map[string]string{
        "message": "Registered successfully",
})
    }
}

// Đăng nhập user
func Login(db *sql.DB, jwtSecret string) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req LoginRequest
        json.NewDecoder(r.Body).Decode(&req)

        var userID int
        var hashed string
        err := db.QueryRow("SELECT user_id, password FROM users WHERE email = ?", req.Email).Scan(&userID, &hashed)
        if err != nil {
            http.Error(w, "User not found", http.StatusUnauthorized)
            return
        }
        if bcrypt.CompareHashAndPassword([]byte(hashed), []byte(req.Password)) != nil {
            http.Error(w, "Invalid password", http.StatusUnauthorized)
            return
        }

        // Tạo JWT
        token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
            "user_id": userID,
            "email": req.Email,
            "exp": time.Now().Add(time.Hour * 72).Unix(),
        })
        tokenString, err := token.SignedString([]byte(jwtSecret))
        if err != nil {
            http.Error(w, "Could not create token", http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(map[string]string{
            "token": tokenString,
            "message": "Login successfully",
        })
    }
}
