package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// handleAPIMessages handles GET /api/messages
func (ws *WebServer) handleAPIMessages(w http.ResponseWriter, r *http.Request) {
	// Check authentication
	_, valid := ws.getSessionUser(r)
	if !valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get since parameter
	since := r.URL.Query().Get("since")
	sinceID := 0
	if since != "" {
		var err error
		sinceID, err = strconv.Atoi(since)
		if err != nil {
			sinceID = 0
		}
	}

	ws.mu.RLock()
	defer ws.mu.RUnlock()

	// Filter messages since the given ID
	messages := make([]map[string]interface{}, 0)
	for i, msg := range ws.messages {
		messageID := i + 1
		if messageID > sinceID {
			messageData := map[string]interface{}{
				"id":        messageID,
				"sender":    msg.Sender,
				"content":   msg.Content,
				"timestamp": msg.Timestamp,
				"type":      msg.Type,
			}
			messages = append(messages, messageData)
		}
	}

	response := map[string]interface{}{
		"messages": messages,
		"count":    len(messages),
		"time":     time.Now().Format("15:04:05"),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleAPIUsers handles GET /api/users
func (ws *WebServer) handleAPIUsers(w http.ResponseWriter, r *http.Request) {
	// Check authentication
	_, valid := ws.getSessionUser(r)
	if !valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	ws.mu.RLock()
	defer ws.mu.RUnlock()

	// Prepare user list
	users := make([]map[string]interface{}, 0)
	for username, client := range ws.clients {
		userData := map[string]interface{}{
			"name":   username,
			"typing": client.IsTyping(),
			"active": time.Since(client.LastActivity) < 5*time.Minute,
			"joined": client.LastActivity.Format("15:04:05"),
		}
		users = append(users, userData)
	}

	response := map[string]interface{}{
		"users":     users,
		"total":     len(users),
		"timestamp": time.Now().Format("15:04:05"),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleSend handles POST /send
func (ws *WebServer) handleSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check authentication
	username, valid := ws.getSessionUser(r)
	if !valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get message
	message := r.FormValue("message")
	if message == "" {
		http.Error(w, "Message cannot be empty", http.StatusBadRequest)
		return
	}

	// Trim and validate
	message = trimMessage(message)
	if len(message) > 1000 {
		http.Error(w, "Message too long", http.StatusBadRequest)
		return
	}

	// Store message
	msg := Message{
		Sender:    username,
		Content:   message,
		Timestamp: time.Now().Format("15:04:05"),
		Type:      "message",
	}

	ws.mu.Lock()
	ws.messages = append(ws.messages, msg)
	ws.mu.Unlock()

	// Send to chat room
	ws.mu.RLock()
	client, exists := ws.clients[username]
	ws.mu.RUnlock()

	if exists {
		encrypted, err := Encrypt(fmt.Sprintf("MSG:%s:%s", username, message))
		if err == nil {
			select {
			case client.Incoming <- encrypted:
				// Success
			case <-time.After(100 * time.Millisecond):
				// Timeout
			}
		}
	}

	// Return success
	response := map[string]interface{}{
		"status":  "success",
		"message": "Message sent",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleTyping handles POST /typing
func (ws *WebServer) handleTyping(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check authentication
	username, valid := ws.getSessionUser(r)
	if !valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get typing status
	typing := r.FormValue("typing") == "true"

	// Update client
	ws.mu.RLock()
	client, exists := ws.clients[username]
	ws.mu.RUnlock()

	if exists {
		client.SetTyping(typing)

		// Send to chat room
		encrypted, err := Encrypt(fmt.Sprintf("TYPING:%v", typing))
		if err == nil {
			select {
			case client.Incoming <- encrypted:
				// Success
			case <-time.After(100 * time.Millisecond):
				// Timeout
			}
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// trimMessage removes extra whitespace
func trimMessage(msg string) string {
	// Trim and collapse multiple spaces
	msg = strings.TrimSpace(msg)
	msg = strings.Join(strings.Fields(msg), " ")
	return msg
}
