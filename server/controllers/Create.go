package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"server/types"
	"strings"
)

// Only allow alphanumeric, dash, underscore - blocks "../", "/", null bytes, etc.
var validNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func isValidName(name string) bool {
	return name != "" && len(name) <= 128 && validNamePattern.MatchString(name)
}

func CreateRoom(res http.ResponseWriter, req *http.Request) {
	var room types.Room
	err := json.NewDecoder(req.Body).Decode(&room)
	if err != nil {
		http.Error(res, "Input body corrupted.", http.StatusBadRequest)
		return
	}

	if !isValidName(room.RoomName) {
		http.Error(res, "Invalid room name.", http.StatusBadRequest)
		return
	}

	roomNameDir := filepath.Join("logs", room.RoomName)

	if err := os.MkdirAll(roomNameDir, 0755); err != nil {
		res.Header().Set("Content-Type", "application/json")
		res.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(res).Encode(types.ResponseBody{
			Error: fmt.Sprintf("Error creating Room Directory. %v", err),
		})
		return
	}

	res.WriteHeader(http.StatusCreated)
	json.NewEncoder(res).Encode(types.Room{
		RoomName: room.RoomName,
	})
}

func GetChats(res http.ResponseWriter, req *http.Request) {
	chatID := req.PathValue("chatID")

	if !isValidName(chatID) {
		http.Error(res, "Invalid chat ID.", http.StatusBadRequest)
		return
	}

	roomDir := filepath.Join("logs", chatID)
	if err := os.MkdirAll(roomDir, 0755); err != nil {
		http.Error(res, "error preparing room directory", http.StatusInternalServerError)
		return
	}

	filePath := filepath.Join(roomDir, chatID+".txt")

	// ensure file exists
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		http.Error(res, "error opening chat log", http.StatusInternalServerError)
		return
	}
	f.Close()

	data, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(res, "error reading room chats", http.StatusInternalServerError)
		return
	}

	messages := []types.ChatMessage{}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		var msg types.ChatMessage
		if err := json.Unmarshal([]byte(line), &msg); err == nil {
			messages = append(messages, msg)
		}
	}

	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(types.ChatHistoryResponse{Body: messages})
}
