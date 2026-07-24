package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"server/types"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type roomHub struct {
	mu    sync.Mutex                          // For synchronization of go routines
	rooms map[string]map[*websocket.Conn]bool // List of rooms
}

var hub = roomHub{
	rooms: make(map[string]map[*websocket.Conn]bool),
}

func (h *roomHub) add(chatID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[chatID] == nil {
		h.rooms[chatID] = make(map[*websocket.Conn]bool)
	}
	h.rooms[chatID][conn] = true
}

// Closing the terminal, room
func (h *roomHub) remove(chatID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.rooms[chatID], conn)
}

func (h *roomHub) broadcast(chatID string, msg types.ChatMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()

	data, err := json.Marshal(msg)
	if err != nil {
		log.Println("marshal error:", err)
		return
	}

	for conn := range h.rooms[chatID] {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Println("write error:", err)
			conn.Close()
			delete(h.rooms[chatID], conn)
		}
	}
}

func HandleWebSocket(res http.ResponseWriter, req *http.Request) {
	chatID := req.PathValue("chatID")

	if !isValidName(chatID) {
		http.Error(res, "Invalid chat ID.", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(res, req, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()

	hub.add(chatID, conn)
	defer hub.remove(chatID, conn)

	fmt.Println("Connected to room:", chatID)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var chatMsg types.ChatMessage
		if err := json.Unmarshal(msg, &chatMsg); err != nil {
			log.Println("invalid message format:", err)
			continue
		}

		if err := appendMessageToLog(chatID, chatMsg); err != nil {
			log.Println("error saving message:", err)
		}

		// Broadcast to all participating connections
		hub.broadcast(chatID, chatMsg)
	}
}

func appendMessageToLog(chatID string, msg types.ChatMessage) error {
	roomDir := filepath.Join("logs", chatID)
	if err := os.MkdirAll(roomDir, 0755); err != nil {
		return err
	}

	filePath := filepath.Join(roomDir, chatID+".txt")

	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	_, err = file.WriteString(string(data) + "\n")
	return err
}
