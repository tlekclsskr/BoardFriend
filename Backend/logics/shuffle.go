package logics

import (
	"avalon-backend/models"
	"math/rand"
	"time"
)

//
func GetRolesByPlayerCount(count int) []models.Role {
	roles := []models.Role{
			models.Merlin,
			models.Percival,
			models.LoyalServant,
			models.Assassin,
			models.Morgana,
	}

	if count >= 6 { roles = append(roles, models.LoyalServant) }
	if count >= 7 { roles = append(roles, models.Minion) }
	if count >= 8 { roles = append(roles, models.LoyalServant) }
	if count >= 9 { roles = append(roles, models.LoyalServant) }
	if count >= 10 { roles = append(roles, models.Minion) }

	return roles
}

// Assign Role
func AssignRoles(game *models.GameState) {
	game.Lock()
	defer game.Unlock()
	playerIDs := game.PlayerOrder
	numPlayers := len(playerIDs)

	if numPlayers < 5 {
		return
	}

	// 1. get the recent roles
	roles := GetRolesByPlayerCount(numPlayers)

	// 2. Shuffle Role
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(roles), func(i, j int) {
		roles[i], roles[j] = roles[j], roles[i]
	})

	// 3. Provide the role to player sequencely.
	for i, id := range playerIDs {
		if player, ok := game.Players[id]; ok {
			player.Role = roles[i]
		}
	}
}