package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"
)

// generateSessionToken creates a new random session token
func (ws *WebServer) generateSessionToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// createSession creates a new session for a user
func (ws *WebServer) createSession(username string) (string, error) {
	token := ws.generateSessionToken()

	ws.mu.Lock()
	defer ws.mu.Unlock()

	// Check if user already has a session
	for token, existingUser := range ws.sessions {
		if existingUser == username {
			delete(ws.sessions, token)
		}
	}

	ws.sessions[token] = username
	return token, nil
}

// validateSession checks if a session token is valid
func (ws *WebServer) validateSession(token string) (string, bool) {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	username, exists := ws.sessions[token]
	return username, exists
}

// destroySession removes a session
func (ws *WebServer) destroySession(token string) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	delete(ws.sessions, token)
}

// setSessionCookie sets the session cookie
func (ws *WebServer) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Path:     "/",
		SameSite: http.SameSiteStrictMode,
	})
}

// clearSessionCookie removes the session cookie
func (ws *WebServer) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Path:     "/",
	})
}

// getSessionUser retrieves the username from session
func (ws *WebServer) getSessionUser(r *http.Request) (string, bool) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return "", false
	}

	return ws.validateSession(cookie.Value)
}
