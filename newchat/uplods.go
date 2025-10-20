package newchat

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"naevis/db"
	"naevis/middleware"
	"naevis/utils"

	"github.com/julienschmidt/httprouter"
)

func UploadHandler(hub *Hub) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		// 1) Validate JWT
		token, err := extractToken(r)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		claims, err := middleware.ValidateJWT(token)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// 2) Parse JSON body
		var payload struct {
			Chat  string       `json:"chat"`
			Files []Attachment `json:"files"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if payload.Chat == "" {
			http.Error(w, "chat missing", http.StatusBadRequest)
			return
		}

		// 3) Convert to attachments
		var attachments []Attachment
		for _, f := range payload.Files {
			attachments = append(attachments, Attachment{
				Filename: f.Filename,
				Path:     f.Path,
			})
		}

		// 4) Save DB message
		ts := time.Now().Unix()
		msg := Message{
			MessageID: utils.GenerateRandomString(16),
			Room:      payload.Chat,
			SenderID:  claims.UserID,
			Content:   "",
			Files:     attachments,
			Timestamp: ts,
		}
		if _, err := db.MessagesCollection.InsertOne(context.Background(), msg); err != nil {
			log.Println("db error:", err)
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}

		// 5) Broadcast
		out := outboundPayload{
			Action:    "chat",
			ID:        msg.MessageID,
			Room:      msg.Room,
			SenderID:  msg.SenderID,
			Content:   msg.Content,
			Files:     msg.Files,
			Timestamp: msg.Timestamp,
		}
		data, _ := json.Marshal(out)
		hub.broadcast <- broadcastMsg{Room: msg.Room, Data: data}

		// 6) Respond
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}
}
