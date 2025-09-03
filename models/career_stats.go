package models

type CareerStats struct {
	Games                         int     `json:"games"`
	Points                        float64 `json:"points"`
	Rebounds                      float64 `json:"rebounds"`
	Assists                       float64 `json:"assists"`
	FieldGoalPercentage           float64 `json:"field_goal_percentage"`
	ThreePointFieldGoalPercentage float64 `json:"three_point_field_goal_percentage"`
	FreeThrowPercentage           float64 `json:"free_throw_percentage"`
	EffectiveFieldGoalPercentage  float64 `json:"effective_field_goal_percentage"`
	PlayerEfficiencyRating        float64 `json:"player_efficiency_rating"`
	WinShares                     float64 `json:"win_shares"`
}
