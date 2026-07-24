package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"server/controllers"
	"server/types"

	"github.com/rs/cors"
)

func main() {
	root := http.NewServeMux()

	// Cors Support
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(root)

	// health endpoint
	root.HandleFunc("GET /health", func(res http.ResponseWriter, req *http.Request) {
		fmt.Println("Health Checkpoint works!")
		res.WriteHeader(http.StatusOK)

		json.NewEncoder(res).Encode(types.ResponseBody{
			Message: "Health Checkpoint stands!",
		})
	})

	// Create a new room
	root.HandleFunc("POST /createRoom", controllers.CreateRoom)

	// Get Chat
	root.HandleFunc("GET /chat/{chatID}", controllers.GetChats)
	root.HandleFunc("GET /ws/{chatID}", controllers.HandleWebSocket)

	// // Send Chat
	// root.HandleFunc("POST /chat/{chatID}/send", controllers.SendMessage)

	log.Println("Server starting on :3030")
	log.Fatal(http.ListenAndServe(":3030", handler))
}
