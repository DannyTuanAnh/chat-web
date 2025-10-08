package models

import "time"

type User struct {
    ID        int       `json:"user_id"`
    Fullname  string    `json:"fullname"`
    Email  	  string    `json:"email"`
    Password  string    `json:"-"`
    CreatedAt time.Time `json:"created_at"`
}

type Friend struct {
    ID        int       `json:"id"`
    UserID    int       `json:"user_id"`
    FriendID  int       `json:"friend_id"`
    Status	  string    `json:"status"`
    CreatedAt time.Time `json:"created_at"`
}

type Group struct {
    ID        int       `json:"group_id"`
    Name      string    `json:"name"`
    Owner_ID      int    `json:"owner_id"`
    CreatedAt time.Time `json:"created_at"`
}

type GroupMember struct {
    ID      int `json:"group_member_id"`
    GroupID int `json:"group_id"`
    UserID  int `json:"user_id"`
	Role    string `json:"role"` // "admin", "member"
	Joined_at time.Time `json:"joined_at"`
}

type MessagePrivate struct {
    ID         int       `json:"private_message_id"`
    SenderID   int       `json:"sender_id"`
    ReceiverID *int      `json:"receiver_id,omitempty"`
    GroupID    *int      `json:"group_id,omitempty"`
    Content    string    `json:"content"`
    CreatedAt  time.Time `json:"created_at"`
}

type MessageGroup struct {
    ID         int       `json:"group_message_id"`
    SenderID   int       `json:"sender_id"`
    GroupID    *int      `json:"group_id,omitempty"`
    Content    string    `json:"content"`
    CreatedAt  time.Time `json:"created_at"`
}
