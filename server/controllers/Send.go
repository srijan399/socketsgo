package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"server/types"
)

func SendMessage(res http.ResponseWriter, req *http.Request) {
	id := req.PathValue("chatID")
	fmt.Println("Posting in chat ID:", id)

	var message types.ChatMessage

	err := json.NewDecoder(req.Body).Decode(&message)
	if err != nil {
		http.Error(res, "error reading message from request", 400)
		return
	}

	file, err := os.OpenFile(fmt.Sprintf("logs/%v/%v.txt", id, id), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	_, err = file.WriteString(message.Message + "\n")
	if err != nil {
		http.Error(res, "Error posting message to room", http.StatusInternalServerError)
		return
	}

	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(types.ResponseBody{
		Message: "Message Request processed successfully!",
	})
}
