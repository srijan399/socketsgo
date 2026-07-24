package types

import "time"

type ResponseBody struct {
	Message string `json:"message"`
	Body    any    `json:"body"`
	Error   string `json:"error"`
}

type Room struct {
	Id       int    `json:"id"`
	RoomName string `json:"roomName"`
}

type ChatMessage struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

type ChatHistoryResponse struct {
	Body []ChatMessage `json:"body"`
}
