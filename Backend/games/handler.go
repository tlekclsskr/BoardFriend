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
			
			p := &models.Player{
				ID:   playerName,
				Name: playerName,
				Conn: conn,
			}
			game.AddPlayer(p)
			log.Printf("👤 Player %s joined room %s", playerName, roomID)

			hub.Broadcast(roomID, map[string]interface{}{
				"action": "update_state",
				"data":   game,
			})

		case "start":
            log.Printf("🎮 Starting game in room %s", roomID)
            
            // 1. แก้ไขข้อมูล (ใช้ Lock)
            game.Lock()
            logics.AssignRoles(game)
            game.Start()
            game.RequiredPlayers = game.GetRequiredPlayers()
            game.Unlock() // <--- ต้อง Unlock ให้เสร็จก่อนเริ่มส่งข้อมูล

            // 2. ส่งบทบาทลับ (ใช้ RLock)
            game.RLock()
            for _, player := range game.Players {
                _ = player.SendJSON(map[string]interface{}{
                    "action":    "game_started",
                    "your_role": player.Role.Name,
                    "side":      player.Role.Alignment,
                    "is_leader": player.IsLeader,
                })
            }
            game.RUnlock() // <--- RUnlock ให้เสร็จก่อน Broadcast

            // 3. Broadcast สถานะใหม่ให้ทุกคน
            // (ห้าม Broadcast ข้างใน Lock)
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
					game.Phase = "VOTING"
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

			if len(game.Votes) == len(game.Players) {
				approveCount := 0
				for _, v := range game.Votes {
					if v { approveCount++ }
				}

				if approveCount > len(game.Players)/2 {
					game.Phase = "MISSION"
					game.VoteTrack = 0
				} else {
					game.Phase = "PROPOSING"
					game.NextLeader()
					game.VoteTrack++
				}

				if game.VoteTrack >= 5 {
					game.Phase = "END"
				}   
				game.Votes = make(map[string]bool)
			}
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
				
				if len(game.MissionVotes) == len(game.CurrentTeam) {
					failCount := 0 
					for _, v := range game.MissionVotes {
						if !v { failCount++ }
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
					game.Phase = "PROPOSING"
					game.NextLeader()
					game.RequiredPlayers = game.GetRequiredPlayers()
					
					game.MissionVotes = make(map[string]bool)
					game.CurrentTeam = []string{}
					game.Votes = make(map[string]bool)
					game.VoteTrack = 0

					if game.GoodScore >= 3 || game.EvilScore >= 3 {
						game.Phase = "END"
					}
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