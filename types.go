package main

import (
	"sync"
	"time"
)

type Message struct {
	ID        int    `json:"id"`
	Sender    string `json:"sender"`
	Content   string `json:"content"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"` // "message", "system", "typing", "join", "leave"
}

type Client struct {
	ID           string
	Name         string
	Incoming     chan []byte
	Outgoing     chan []byte
	LastActivity time.Time
	Typing       bool
	mu           sync.RWMutex
}

type ChatRoom struct {
	clients  map[string]*Client
	messages chan Message
	mu       sync.RWMutex
}

func (c *Client) SetTyping(typing bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Typing = typing
	c.LastActivity = time.Now()
}

func (c *Client) IsTyping() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Typing
}
