package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// handleLogin handles POST /login
func (ws *WebServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))

	// Validate username
	if !ValidateUsername(username) {
		ws.templates.ExecuteTemplate(w, "login.html", map[string]interface{}{
			"Error": "Username must be 3-20 characters (letters, numbers, _, - only)",
		})
		return
	}

	// Create session
	token, err := ws.createSession(username)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Create client if it doesn't exist
	ws.mu.Lock()
	if _, exists := ws.clients[username]; !exists {
		client := &Client{
			ID:           GenerateID(),
			Name:         username,
			Incoming:     make(chan []byte, 10),
			Outgoing:     make(chan []byte, 10),
			LastActivity: time.Now(),
		}
		ws.clients[username] = client

		// Add client to chat room
		ws.room.AddClient(client)

		// Store join message
		joinMsg := Message{
			Sender:    username,
			Content:   fmt.Sprintf("%s joined the chat", username),
			Timestamp: time.Now().Format("15:04:05"),
			Type:      "join",
		}
		ws.messages = append(ws.messages, joinMsg)
	}
	ws.mu.Unlock()

	// Set cookie and redirect
	ws.setSessionCookie(w, token)
	http.Redirect(w, r, "/chat", http.StatusSeeOther)
}

// handleLogout handles POST /logout
func (ws *WebServer) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/chat", http.StatusSeeOther)
		return
	}

	// Get session
	cookie, err := r.Cookie("session")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Remove from sessions and clients
	ws.mu.Lock()
	if username, exists := ws.sessions[cookie.Value]; exists {
		// Remove client
		if client, ok := ws.clients[username]; ok {
			close(client.Incoming)
			delete(ws.clients, username)

			// Add leave message
			leaveMsg := Message{
				Sender:    username,
				Content:   fmt.Sprintf("%s left the chat", username),
				Timestamp: time.Now().Format("15:04:05"),
				Type:      "leave",
			}
			ws.messages = append(ws.messages, leaveMsg)
		}
		delete(ws.sessions, cookie.Value)
	}
	ws.mu.Unlock()

	// Clear cookie and redirect
	ws.clearSessionCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// handleHome handles GET /
func (ws *WebServer) handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Check if already logged in - use blank identifier for unused variable
	if _, valid := ws.getSessionUser(r); valid {
		// Redirect to chat
		http.Redirect(w, r, "/chat", http.StatusSeeOther)
		return
	}

	// Show login page
	ws.templates.ExecuteTemplate(w, "login.html", nil)
}

// handleChat handles GET /chat
func (ws *WebServer) handleChat(w http.ResponseWriter, r *http.Request) {
	// Check authentication
	username, valid := ws.getSessionUser(r)
	if !valid {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Update last activity
	ws.mu.RLock()
	if client, exists := ws.clients[username]; exists {
		client.LastActivity = time.Now()
	}
	ws.mu.RUnlock()

	// Render chat page
	data := struct {
		Username string
		Time     string
	}{
		Username: username,
		Time:     time.Now().Format("15:04:05"),
	}

	w.Header().Set("Content-Type", "text/html")
	ws.templates.ExecuteTemplate(w, "chat.html", data)
}
