package games

import (
	"avalon-backend/logics"
	"avalon-backend/models"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func HandleWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade Error:", err)
		return
	}

	var currentPlayerID string
	var currentRoomID string

	defer func() {
		if currentPlayerID != "" && currentRoomID != "" {
			log.Printf("🔌 Player %s disconnected from Room %s", currentPlayerID, currentRoomID)

			game := hub.GetGame(currentRoomID)

			game.Lock()
			if p, ok := game.Players[currentPlayerID]; ok {
				p.IsConnected = false
				p.Conn = nil
			}

			// ถ้าหลุดระหว่าง VOTING ให้ auto-vote approve
			if game.Phase == models.Voting {
				autoVoteDisconnected(game)
				checkVoteComplete(game)
			}

			// ถ้าหลุดระหว่าง MISSION ให้ auto-vote success
			if game.Phase == models.Mission {
				autoMissionVoteDisconnected(game)
				checkMissionVoteComplete(game)
			}
			game.Unlock()

			hub.Broadcast(currentRoomID, map[string]interface{}{
				"action": "update_state",
				"data":   game,
			})
		}
		conn.Close()
	}()

	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			log.Println("Read Error:", err)
			break
		}

		action, _ := msg["action"].(string)
		roomID, _ := msg["room"].(string)

		game := hub.GetGame(roomID)
		if game == nil {
			log.Printf("⚠️ Game room %s not found", roomID)
			continue
		}

		switch action {
		case "join":
			playerName, _ := msg["name"].(string)
			currentPlayerID = playerName
			currentRoomID = roomID

			game.Lock()
			existing, exists := game.Players[playerName]

			if exists {
				// --- RECONNECT ---
				log.Printf("🔄 Player %s reconnected to room %s", playerName, roomID)
				existing.Conn = conn
				existing.IsConnected = true
				phase := game.Phase
				role := existing.Role
				isLeader := existing.IsLeader
				game.Unlock()

				// ส่ง role กลับไปให้คนที่ reconnect
				if phase != models.Lobby {
					existing.SendJSON(map[string]interface{}{
						"action":    "game_started",
						"your_role": role.Name,
						"side":      role.Alignment,
						"is_leader": isLeader,
					})
				}
			} else {
				// --- NEW PLAYER ---
				log.Printf("👤 Player %s joined room %s", playerName, roomID)
				p := &models.Player{
					ID:          playerName,
					Name:        playerName,
					Conn:        conn,
					IsConnected: true,
				}
				game.Unlock()
				game.AddPlayer(p)
			}

			hub.Broadcast(roomID, map[string]interface{}{
				"action": "update_state",
				"data":   game,
			})

		case "start":
			log.Printf("🎮 Starting game in room %s", roomID)

			game.Lock()
			logics.AssignRoles(game)
			game.Start()
			game.RequiredPlayers = game.GetRequiredPlayers()
			game.Unlock()

			game.RLock()
			for _, player := range game.Players {
				_ = player.SendJSON(map[string]interface{}{
					"action":    "game_started",
					"your_role": player.Role.Name,
					"side":      player.Role.Alignment,
					"is_leader": player.IsLeader,
				})
			}
			game.RUnlock()

			hub.Broadcast(roomID, map[string]interface{}{
				"action": "update_state",
				"data":   game,
			})

		case "propose_team":
			game.Lock()
			if player, exists := game.Players[currentPlayerID]; exists && player.IsLeader {
				selectedIDs, _ := msg["player_ids"].([]interface{})
				required := game.GetRequiredPlayers()

				if len(selectedIDs) == required {
					game.CurrentTeam = []string{}
					for _, id := range selectedIDs {
						if idStr, ok := id.(string); ok {
							game.CurrentTeam = append(game.CurrentTeam, idStr)
						}
					}
					game.Phase = models.Voting
				}
			}
			game.Unlock()

			hub.Broadcast(roomID, map[string]interface{}{
				"action": "update_state",
				"data":   game,
			})

		case "vote":
			vote, _ := msg["vote"].(bool)

			game.Lock()
			if game.Votes == nil {
				game.Votes = make(map[string]bool)
			}
			game.Votes[currentPlayerID] = vote
			autoVoteDisconnected(game)
			checkVoteComplete(game)
			game.Unlock()

			hub.Broadcast(roomID, map[string]interface{}{
				"action": "update_state",
				"data":   game,
			})

		case "mission_vote":
			vote, _ := msg["vote"].(bool)

			game.Lock()
			if game.MissionVotes == nil {
				game.MissionVotes = make(map[string]bool)
			}

			isInTeam := false
			for _, id := range game.CurrentTeam {
				if id == currentPlayerID {
					isInTeam = true
					break
				}
			}

			if isInTeam {
				game.MissionVotes[currentPlayerID] = vote
				autoMissionVoteDisconnected(game)
				checkMissionVoteComplete(game)
			}
			game.Unlock()

			hub.Broadcast(roomID, map[string]interface{}{
				"action": "update_state",
				"data":   game,
			})
		}
	}
}

// autoVoteDisconnected — คน disconnect โหวต approve อัตโนมัติ
func autoVoteDisconnected(game *models.GameState) {
	for _, id := range game.PlayerOrder {
		p := game.Players[id]
		if !p.IsConnected {
			if _, voted := game.Votes[id]; !voted {
				game.Votes[id] = true
				log.Printf("🤖 Auto-vote APPROVE for disconnected player %s", id)
			}
		}
	}
}

// autoMissionVoteDisconnected — คน disconnect ใน team โหวต success อัตโนมัติ
func autoMissionVoteDisconnected(game *models.GameState) {
	for _, id := range game.CurrentTeam {
		p := game.Players[id]
		if !p.IsConnected {
			if _, voted := game.MissionVotes[id]; !voted {
				game.MissionVotes[id] = true
				log.Printf("🤖 Auto-mission-vote SUCCESS for disconnected player %s", id)
			}
		}
	}
}

// checkVoteComplete — เช็คว่าโหวตครบยัง แล้วเปลี่ยน phase
func checkVoteComplete(game *models.GameState) {
	if len(game.Votes) < len(game.Players) {
		return
	}

	approveCount := 0
	for _, v := range game.Votes {
		if v {
			approveCount++
		}
	}

	if approveCount > len(game.Players)/2 {
		game.Phase = models.Mission
		game.VoteTrack = 0
	} else {
		game.Phase = models.Proposing
		game.NextLeader()
		game.VoteTrack++
	}

	if game.VoteTrack >= 5 {
		game.Phase = models.End
	}
	game.Votes = make(map[string]bool)
}

// checkMissionVoteComplete — เช็คว่า mission โหวตครบยัง แล้วเปลี่ยน phase
func checkMissionVoteComplete(game *models.GameState) {
	if len(game.MissionVotes) < len(game.CurrentTeam) {
		return
	}

	failCount := 0
	for _, v := range game.MissionVotes {
		if !v {
			failCount++
		}
	}

	missionFailed := failCount > 0
	if len(game.Players) >= 7 && game.CurrentRound == 4 {
		missionFailed = failCount >= 2
	}

	if missionFailed {
		game.EvilScore++
	} else {
		game.GoodScore++
	}

	game.CurrentRound++
	game.Phase = models.Proposing
	game.NextLeader()
	game.RequiredPlayers = game.GetRequiredPlayers()

	game.MissionVotes = make(map[string]bool)
	game.CurrentTeam = []string{}
	game.Votes = make(map[string]bool)
	game.VoteTrack = 0

	if game.GoodScore >= 3 || game.EvilScore >= 3 {
		game.Phase = models.End
	}
}