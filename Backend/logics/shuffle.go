package logics

import (
	"avalon-backend/models"
	"math/rand"
	"time"
)

// GetRolesByPlayerCount returns roles based on player count
// Following official Avalon role distribution
func GetRolesByPlayerCount(count int) []models.Role {
	switch count {
	case 5:
		// 3 Good, 2 Evil
		return []models.Role{
			models.Merlin,
			models.LoyalServant,
			models.LoyalServant,
			models.Assassin,
			models.Morgana,
		}
	case 6:
		// 4 Good, 2 Evil
		return []models.Role{
			models.Merlin,
			models.Percival,
			models.LoyalServant,
			models.LoyalServant,
			models.Assassin,
			models.Morgana,
		}
	case 7:
		// 4 Good, 3 Evil
		return []models.Role{
			models.Merlin,
			models.Percival,
			models.LoyalServant,
			models.LoyalServant,
			models.Assassin,
			models.Morgana,
			models.Mordred,
		}
	case 8:
		// 5 Good, 3 Evil
		return []models.Role{
			models.Merlin,
			models.Percival,
			models.LoyalServant,
			models.LoyalServant,
			models.LoyalServant,
			models.Assassin,
			models.Morgana,
			models.Mordred,
		}
	case 9:
		// 6 Good, 3 Evil
		return []models.Role{
			models.Merlin,
			models.Percival,
			models.LoyalServant,
			models.LoyalServant,
			models.LoyalServant,
			models.LoyalServant,
			models.Assassin,
			models.Morgana,
			models.Mordred,
		}
	case 10:
		// 6 Good, 4 Evil
		return []models.Role{
			models.Merlin,
			models.Percival,
			models.LoyalServant,
			models.LoyalServant,
			models.LoyalServant,
			models.LoyalServant,
			models.Assassin,
			models.Morgana,
			models.Mordred,
			models.Oberon,
		}
	default:
		return []models.Role{}
	}
}

// AssignRoles assigns roles to players (caller must hold game.Lock)
func AssignRoles(game *models.GameState) {
	playerIDs := game.PlayerOrder
	numPlayers := len(playerIDs)

	if numPlayers < 5 {
		return
	}

	roles := GetRolesByPlayerCount(numPlayers)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(roles), func(i, j int) {
		roles[i], roles[j] = roles[j], roles[i]
	})

	for i, id := range playerIDs {
		if player, ok := game.Players[id]; ok {
			player.Role = roles[i]
		}
	}
}