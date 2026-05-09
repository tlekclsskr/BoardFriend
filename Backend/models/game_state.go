package models

import "sync"

type GamePhase string

const (
	Lobby         GamePhase = "LOBBY"
	Proposing     GamePhase = "PROPOSING"
	Voting        GamePhase = "VOTING"
	Mission       GamePhase = "MISSION"
	MissionResult GamePhase = "MISSION_RESULT"
	Assassination GamePhase = "ASSASSINATION"
	End           GamePhase = "END"
)

type MissionResultData struct {
	Round     int  `json:"round"`
	Success   bool `json:"success"`
	FailCount int  `json:"fail_count"`
}

type GameState struct {
	sync.RWMutex  `json:"-"`
	RoomID        string             `json:"room_id"`
	Players       map[string]*Player `json:"players"`
	PlayerOrder   []string           `json:"player_order"`
	Phase         GamePhase          `json:"phase"`
	CurrentRound  int                `json:"current_round"`
	VoteTrack     int                `json:"vote_track"`
	FailCount     int                `json:"fail_count"`

	GoodScore int `json:"good_score"`
	EvilScore int `json:"evil_score"`

	CurrentTeam    []string           `json:"current_team"`
	Votes          map[string]bool    `json:"votes"`
	RequiredPlayers int               `json:"required_players"`
	MissionVotes   map[string]bool    `json:"mission_votes"`
	MissionHistory []MissionResultData `json:"mission_history"`

	// Assassination
	AssassinID  string `json:"assassin_id"`
	WinnerSide  string `json:"winner_side"`
}

func NewGame(id string) *GameState {
	return &GameState{
		RoomID:         id,
		Players:        make(map[string]*Player),
		PlayerOrder:    []string{},
		Phase:          Lobby,
		CurrentRound:   1,
		Votes:          make(map[string]bool),
		CurrentTeam:    []string{},
		MissionHistory: []MissionResultData{},
	}
}

func (g *GameState) AddPlayer(p *Player) {
	g.Lock()
	defer g.Unlock()

	if _, exists := g.Players[p.ID]; !exists {
		g.Players[p.ID] = p
		g.PlayerOrder = append(g.PlayerOrder, p.ID)
	}
}

// Start (caller must hold game.Lock)
func (g *GameState) Start() {
	g.Phase = Proposing
	g.CurrentRound = 1
	g.VoteTrack = 0

	if len(g.PlayerOrder) > 0 {
		firstLeaderID := g.PlayerOrder[0]
		g.Players[firstLeaderID].IsLeader = true
	}

	// หา Assassin ID สำหรับ Assassination phase
	for _, p := range g.Players {
		if p.Role.Name == "Assassin" {
			g.AssassinID = p.ID
			break
		}
	}
}

var missionConfigs = map[int][]int{
	5:  {2, 3, 2, 3, 3},
	6:  {2, 3, 4, 3, 4},
	7:  {2, 3, 3, 4, 4},
	8:  {3, 4, 4, 5, 5},
	9:  {3, 4, 4, 5, 5},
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