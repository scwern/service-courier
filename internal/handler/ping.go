package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

func Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	msg, err := json.Marshal(map[string]string{"message": "pong"})
	if err != nil {
		http.Error(w, "failed to marshal response", http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(msg); err != nil {
		log.Printf("write ping response: %v", err)
	}
}
