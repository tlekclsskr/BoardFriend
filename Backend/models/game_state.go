package models

import "sync"

type GamePhase string 

const (
	Lobby 			GamePhase = "LOBBY"
	Proposing 		GamePhase = "PROPOSING"
	Voting 			GamePhase = "VOTING"
	Mission 		GamePhase = "MISSION"
	Assassination 	GamePhase = "ASSASSINATION"
	End 			GamePhase = "END"
)

type GameState struct {
	sync.RWMutex	`json:"-"`
	RoomID			string				`json:"room_id"`
	Players			map[string]*Player	`json:"players"`
	PlayerOrder		[]string			`json:"player_order"`
	Phase			GamePhase			`json:"phase"`
	CurrentRound	int					`json:"current_round"`
	VoteTrack		int					`json:"vote_track"`
	FailCount		int					`json:"fail_count"`

	GoodScore		int					`json:"good_score"`
	EvilScore		int 				`json:"evil_score"`

	CurrentTeam		[]string			`json:"current_team"`
	Votes			map[string]bool		`json:"votes"`
	RequiredPlayers	int					`json:"required_players"`
	MissionVotes	map[string]bool		`json:"mission_votes"`
}

// New Game
func NewGame(id string) *GameState {
	return &GameState{
		RoomID:			id,
		Players: 		make(map[string]*Player),
		PlayerOrder: 	[]string{},
		Phase: 			Lobby,
		CurrentRound: 	1,
		Votes: 			make(map[string]bool),
		CurrentTeam: 	[]string{},
	}
}

// AddPlayer
func (g *GameState) AddPlayer(p *Player) {
	g.Lock()
	defer g.Unlock()

	if _, exists := g.Players[p.ID]; !exists {
		g.Players[p.ID] = p
		g.PlayerOrder = append(g.PlayerOrder, p.ID)
	}
}

// Start
func (g *GameState) Start() {
	g.Lock()
	defer g.Unlock()

	// 1. change the lobby status to Proposing (Leader select team phase)
	g.Phase = Proposing

	// 2. Setting the 1st round
	g.CurrentRound = 1
	g.VoteTrack = 0

	// 3. Random the 1st Leader
	if len(g.PlayerOrder) > 0 {
		firstLeaderID := g.PlayerOrder[0]
		g.Players[firstLeaderID].IsLeader = true
	}
}

var missionConfigs = map[int][]int {
	5:	{2, 3, 2, 3, 3},
	6: 	{2, 3, 4, 3, 4},
	7: 	{2, 3, 3, 4, 4},
	8: 	{3, 4, 4, 5, 5},
	9: 	{3, 4, 4, 5, 5},
	10: {3, 4, 4, 5, 5},
}

func (g *GameState) GetRequiredPlayers() int {
	config := missionConfigs[len(g.Players)]
	if g.CurrentRound > 0 && g.CurrentRound <= 5 {
		return config[g.CurrentRound-1]
	}
	return 0
}

func (g *GameState) NextLeader() {
	var currentIdx int
	for i, id := range g.PlayerOrder {
		if g.Players[id].IsLeader {
			currentIdx = i
			g.Players[id].IsLeader = false
			break
		}
	}

	nextIdx := (currentIdx + 1) % len(g.PlayerOrder)
	nextLeaderID := g.PlayerOrder[nextIdx]
	g.Players[nextLeaderID].IsLeader = true
}