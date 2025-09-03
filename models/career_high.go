package models

type CareerHigh struct {
	Points        int     `json:"points"`
	Rebounds      int     `json:"rebounds"`
	Assists       int     `json:"assists"`
	Steals        int     `json:"steals"`
	Blocks        int     `json:"blocks"`
	GameScore     float64 `json:"game_score"`
	TripleDoubles int     `json:"triple_doubles"`
}
