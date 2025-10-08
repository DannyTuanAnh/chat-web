package websocketmanager

import (
	"encoding/json"

	"github.com/gorilla/websocket"
)

var Clients = make(map[int]*websocket.Conn) // userID -> connection

func SendWSMessage(userID int, msg interface{}) {
    conn, ok := Clients[userID]
    if !ok || conn == nil {
        return
    }
    data, _ := json.Marshal(msg)
    conn.WriteMessage(websocket.TextMessage, data)
}