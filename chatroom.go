package main

import (
	"fmt"
	"log"
	"strings"
	"time"
)

func NewChatRoom() *ChatRoom {
	return &ChatRoom{
		clients:  make(map[string]*Client),
		messages: make(chan Message, 100),
	}
}

func (cr *ChatRoom) Run() {
	for msg := range cr.messages {
		cr.broadcast(msg)
	}
}

func (cr *ChatRoom) broadcast(msg Message) {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	for id, client := range cr.clients {
		select {
		case client.Outgoing <- formatMessage(msg):
		case <-time.After(100 * time.Millisecond):
			log.Printf("Timeout sending to %s", id)
		}
	}
}

func (cr *ChatRoom) AddClient(client *Client) {
	cr.mu.Lock()
	cr.clients[client.ID] = client
	cr.mu.Unlock()

	// Send welcome and join messages
	cr.messages <- Message{
		Sender:    "System",
		Content:   fmt.Sprintf("Welcome %s!", client.Name),
		Timestamp: time.Now().Format("15:04:05"),
		Type:      "system",
	}

	cr.messages <- Message{
		Sender:    client.Name,
		Content:   fmt.Sprintf("%s joined the chat", client.Name),
		Timestamp: time.Now().Format("15:04:05"),
		Type:      "join",
	}

	go cr.handleClient(client)
}

func (cr *ChatRoom) handleClient(client *Client) {
	defer func() {
		cr.mu.Lock()
		delete(cr.clients, client.ID)
		cr.mu.Unlock()

		cr.messages <- Message{
			Sender:    client.Name,
			Content:   fmt.Sprintf("%s left the chat", client.Name),
			Timestamp: time.Now().Format("15:04:05"),
			Type:      "leave",
		}
	}()

	for encrypted := range client.Incoming {
		decrypted, err := decrypt(encrypted)
		if err != nil {
			log.Printf("Decryption error: %v", err)
			continue
		}

		if strings.HasPrefix(decrypted, "MSG:") {
			parts := strings.SplitN(decrypted, ":", 3)
			if len(parts) >= 3 {
				sender := parts[1]
				content := parts[2]
				cr.messages <- Message{
					Sender:    sender,
					Content:   content,
					Timestamp: time.Now().Format("15:04:05"),
					Type:      "message",
				}
			}
			client.SetTyping(false)
		} else if strings.HasPrefix(decrypted, "TYPING:") {
			typing := strings.TrimPrefix(decrypted, "TYPING:")
			isTyping := typing == "true"
			client.SetTyping(isTyping)

			if isTyping {
				cr.messages <- Message{
					Sender:    client.Name,
					Content:   "is typing...",
					Timestamp: time.Now().Format("15:04:05"),
					Type:      "typing",
				}
			}
		}
	}
}

func formatMessage(msg Message) []byte {
	var text string
	switch msg.Type {
	case "typing":
		text = fmt.Sprintf("TYPING:%s", msg.Sender)
	case "join":
		text = fmt.Sprintf("JOIN:%s", msg.Sender)
	case "leave":
		text = fmt.Sprintf("LEAVE:%s", msg.Sender)
	default:
		text = fmt.Sprintf("MSG:%s:%s", msg.Sender, msg.Content)
	}

	encrypted, err := encrypt(text)
	if err != nil {
		log.Printf("Encryption error: %v", err)
		return []byte{}
	}
	return encrypted
}
