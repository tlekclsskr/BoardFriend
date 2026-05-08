package models

import (
	"sync"
	"github.com/gorilla/websocket"
)

type Player struct {
	ID			string			`json:"id"`
	Name		string			`json:"name"`
	Role		Role			`json:"-"`
	IsLeader	bool			`json:"is_leader"`
	Conn		*websocket.Conn	`json:"-"`
	mu sync.Mutex
}

// Send individual message
func (p *Player) SendJSON(data interface{}) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Conn !=nil {
		return p.Conn.WriteJSON(data)
	}
	return nil
}