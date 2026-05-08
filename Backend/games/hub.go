package games

import (
	"avalon-backend/models"
	"sync"
)

type Hub struct {
	// collect GameState by use RoomID as Key
	Games map[string]*models.GameState
	// Mutex for security when many user join the game simaltenously
	mu sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		Games: make(map[string]*models.GameState),
	}
}

// GetGame
func (h *Hub) GetGame(roomID string) *models.GameState {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if _, ok := h.Games[roomID]; !ok {
		h.Games[roomID] = models.NewGame(roomID)
	}

	return h.Games[roomID]
}

// Broadcast: send info to everyone in the room
func (h *Hub) Broadcast(roomID string, data interface{}) {
	h.mu.RLock()
	game, ok := h.Games[roomID]
	h.mu.RUnlock()

	if ok {
		game.RLock()
		for _, player := range game.Players {
			player.SendJSON(data)
		}
		game.RUnlock()
	}
}