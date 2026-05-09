package models

import "encoding/json"

type Alignment int

const (
	Good Alignment = iota
	Evil
)

func (a Alignment) String() string {
	if a == Good {
		return "Good"
	}
	return "Evil"
}

func (a Alignment) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.String())
}

type Role struct {
	Name        string    `json:"name"`
	Alignment   Alignment `json:"alignment"`
	Description string    `json:"description"`
}

var (
	// Good
	Merlin       = Role{Name: "Merlin", Alignment: Good, Description: "Knows who the Evil players are, but must stay hidden from the Assassin."}
	Percival     = Role{Name: "Percival", Alignment: Good, Description: "Knows who Merlin and Morgana are, but cannot tell them apart."}
	LoyalServant = Role{Name: "Loyal Servant", Alignment: Good, Description: "A loyal servant of Arthur. Has no special knowledge."}

	// Evil
	Assassin = Role{Name: "Assassin", Alignment: Evil, Description: "If Good wins 3 missions, the Assassin may attempt to kill Merlin to steal victory."}
	Morgana  = Role{Name: "Morgana", Alignment: Evil, Description: "Appears as Merlin to Percival, sowing confusion."}
	Mordred  = Role{Name: "Mordred", Alignment: Evil, Description: "Hidden from Merlin. Merlin does not know who Mordred is."}
	Oberon   = Role{Name: "Oberon", Alignment: Evil, Description: "Does not know other Evil players, and they do not know Oberon."}
	Minion   = Role{Name: "Minion", Alignment: Evil, Description: "A minion of Mordred. Knows who other Evil players are."}
)