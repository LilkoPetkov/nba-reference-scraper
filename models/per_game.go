package models

type BaseStatsPerGame struct {
	Season                         string  `json:"season"`
	Age                            int     `json:"age"`
	Team                           string  `json:"team"`
	League                         string  `json:"league"`
	Position                       string  `json:"position"`
	Games                          int     `json:"games"`
	GamesStarted                   int     `json:"games_started"`
	MinutesPlayed                  float64 `json:"minutes_played"`
	FieldGoals                     float64 `json:"field_goals"`
	FieldGoalsAttempted            float64 `json:"field_goals_attempted"`
	FieldGoalPercentage            float64 `json:"field_goal_percentage"`
	ThreePoints                    float64 `json:"three_points"`
	ThreePointsAttempted           float64 `json:"three_points_attempted"`
	ThreePointsFieldGoalPercentage float64 `json:"three_points_field_goal_percentage"`
	TwoPoints                      float64 `json:"two_points"`
	TwoPointsAttempted             float64 `json:"two_points_attempted"`
	TwoPointsFieldGoalPercentage   float64 `json:"two_points_field_goal_percentage"`
	EffectiveFieldGoalPercentage   float64 `json:"effective_field_goal_percentage"`
	FreeThrows                     float64 `json:"free_throws"`
	FreeThrowsAttempted            float64 `json:"free_throws_attempted"`
	FreeThrowPercentage            float64 `json:"free_throw_percentage"`
	OffensiveRebounds              float64 `json:"offensive_rebounds"`
	DevensiveRebounds              float64 `json:"defensive_rebounds"`
	TotalRebounds                  float64 `json:"total_rebounds"`
	Assists                        float64 `json:"assists"`
	Steals                         float64 `json:"steals"`
	Blocks                         float64 `json:"blocks"`
	TurnOvers                      float64 `json:"turn_overs"`
	PersonalFouls                  float64 `json:"personal_fouls"`
	Points                         float64 `json:"points"`
}
