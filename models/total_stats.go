package models

type BaseStatsTotal struct {
	Season                         string  `json:"season"`
	Age                            int     `json:"age"`
	Team                           string  `json:"team"`
	League                         string  `json:"league"`
	Position                       string  `json:"position"`
	Games                          int     `json:"games"`
	GamesStarted                   int     `json:"games_started"`
	MinutesPlayed                  int     `json:"minutes_played"`
	FieldGoals                     int     `json:"field_goals"`
	FieldGoalsAttempted            int     `json:"field_goals_attempted"`
	FieldGoalPercentage            float64 `json:"field_goal_percentage"`
	ThreePoints                    int     `json:"three_points"`
	ThreePointsAttempted           int     `json:"three_points_attempted"`
	ThreePointsFieldGoalPercentage float64 `json:"three_points_field_goal_percentage"`
	TwoPoints                      int     `json:"two_points"`
	TwoPointsAttempted             int     `json:"two_points_attempted"`
	TwoPointsFieldGoalPercentage   float64 `json:"two_points_field_goal_percentage"`
	EffectiveFieldGoalPercentage   float64 `json:"effective_field_goal_percentage"`
	FreeThrows                     int     `json:"free_throws"`
	FreeThrowsAttempted            int     `json:"free_throws_attempted"`
	FreeThrowPercentage            float64 `json:"free_throw_percentage"`
	OffensiveRebounds              int     `json:"offensive_rebounds"`
	DefensiveRebounds              int     `json:"defensive_rebounds"`
	TotalRebounds                  int     `json:"total_rebounds"`
	Assists                        int     `json:"assists"`
	Steals                         int     `json:"steals"`
	Blocks                         int     `json:"blocks"`
	TurnOvers                      int     `json:"turn_overs"`
	PersonalFouls                  int     `json:"personal_fouls"`
	Points                         int     `json:"points"`
	TripleDoubles                  int     `json:"triple_doubles"`
}
