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
	return "Evill"
}

func (a Alignment) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.String())
}

type Role struct {
	Name        string		`json:"name"`
	Alignment   Alignment	`json:"alignment"`
	Description string		`json:"description"`
}

var (
	Merlin       = Role{Name: "Merlin", Alignment: Good}
	Assassin     = Role{Name: "Assassin", Alignment: Evil}
	Percival     = Role{Name: "Percival", Alignment: Good}
	Morgana      = Role{Name: "Morgana", Alignment: Evil}
	LoyalServant = Role{Name: "Loyal Servant", Alignment: Good}
	Minion       = Role{Name: "Minion", Alignment: Evil}
)
