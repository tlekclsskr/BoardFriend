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

type KnownPlayer struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ShownRole string `json:"shown_role"`
}

// getKnownPlayers returns players that a given role can identify
func getKnownPlayers(game *models.GameState, me *models.Player) []KnownPlayer {
	var known []KnownPlayer

	for _, p := range game.Players {
		if p.ID == me.ID {
			continue
		}

		switch me.Role.Name {
		case "Merlin":
			// Merlin เห็น Evil ทุกคน ยกเว้น Mordred
			if p.Role.Alignment == models.Evil && p.Role.Name != "Mordred" {
				known = append(known, KnownPlayer{p.ID, p.Name, "Evil"})
			}

		case "Percival":
			// Percival เห็น Merlin กับ Morgana แต่ไม่รู้ว่าใครคือใคร
			if p.Role.Name == "Merlin" || p.Role.Name == "Morgana" {
				known = append(known, KnownPlayer{p.ID, p.Name, "Merlin?"})
			}

		case "Assassin", "Morgana", "Mordred", "Minion":
			// Evil เห็นกันเอง ยกเว้น Oberon
			if p.Role.Alignment == models.Evil && p.Role.Name != "Oberon" {
				known = append(known, KnownPlayer{p.ID, p.Name, p.Role.Name})
			}

		case "Oberon":
			// Oberon ไม่เห็นใครเลย
		}
	}

	return known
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

			if game.Phase == models.Voting {
				autoVoteDisconnected(game)
				checkVoteComplete(game)
			}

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
			if websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("👋 Player %s left normally", currentPlayerID)
			} else {
				log.Println("Read Error:", err)
			}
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
				// RECONNECT
				log.Printf("🔄 Player %s reconnected to room %s", playerName, roomID)
				existing.Conn = conn
				existing.IsConnected = true
				phase := game.Phase
				role := existing.Role
				isLeader := existing.IsLeader
				knownPlayers := getKnownPlayers(game, existing)
				game.Unlock()

				if phase != models.Lobby {
					existing.SendJSON(map[string]interface{}{
						"action":         "game_started",
						"your_role":      role.Name,
						"your_role_desc": role.Description,
						"side":           role.Alignment,
						"is_leader":      isLeader,
						"known_players":  knownPlayers,
					})
				}
			} else {
				// NEW PLAYER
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

			// ส่ง role + known players ให้แต่ละคน
			game.RLock()
			for _, player := range game.Players {
				knownPlayers := getKnownPlayers(game, player)
				_ = player.SendJSON(map[string]interface{}{
					"action":         "game_started",
					"your_role":      player.Role.Name,
					"your_role_desc": player.Role.Description,
					"side":           player.Role.Alignment,
					"is_leader":      player.IsLeader,
					"known_players":  knownPlayers,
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

		case "assassinate":
			targetID, _ := msg["target_id"].(string)

			game.Lock()
			if currentPlayerID == game.AssassinID {
				if target, ok := game.Players[targetID]; ok {
					if target.Role.Name == "Merlin" {
						game.WinnerSide = "Evil"
						log.Printf("💀 Assassin killed Merlin! Evil wins!")
					} else {
						game.WinnerSide = "Good"
						log.Printf("🎉 Assassin missed! Good wins!")
					}
					game.Phase = models.End
				}
			}
			game.Unlock()

			hub.Broadcast(roomID, map[string]interface{}{
				"action": "update_state",
				"data":   game,
			})
		}
	}
}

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
		game.WinnerSide = "Evil"
		game.Phase = models.End
	}

	game.Votes = make(map[string]bool)
}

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
	// Round 4 กับ 7+ players ต้องมี 2 fail
	if len(game.Players) >= 7 && game.CurrentRound == 4 {
		missionFailed = failCount >= 2
	}

	// บันทึก mission result
	result := models.MissionResultData{
		Round:     game.CurrentRound,
		Success:   !missionFailed,
		FailCount: failCount,
	}
	game.MissionHistory = append(game.MissionHistory, result)

	if missionFailed {
		game.EvilScore++
	} else {
		game.GoodScore++
	}

	// เช็ค win condition
	if game.EvilScore >= 3 {
		game.WinnerSide = "Evil"
		game.Phase = models.End
	} else if game.GoodScore >= 3 {
		// Good ชนะ mission แต่ยังต้องผ่าน Assassination
		game.Phase = models.Assassination
	} else {
		game.CurrentRound++
		game.Phase = models.Proposing
		game.NextLeader()
		game.RequiredPlayers = game.GetRequiredPlayers()
	}

	game.MissionVotes = make(map[string]bool)
	game.CurrentTeam = []string{}
	game.Votes = make(map[string]bool)
	game.VoteTrack = 0
}