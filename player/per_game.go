package player

import (
	"log"
	m "nbaRefScraper/models"
	"strconv"
	"strings"

	"github.com/gocolly/colly"
)

func ProcessStatsPerGame(perGameStats *m.Seasons, selector string, c *colly.Collector) {
	c.OnHTML(selector, func(e *colly.HTMLElement) {
		e.ForEach("tr", func(trIndex int, tableRow *colly.HTMLElement) {
			b := m.BaseStatsPerGame{}
			season := tableRow.ChildText("th")
			b.Season = season

			tableRow.ForEach("td", func(tableDefinitionIndex int, tableDefinition *colly.HTMLElement) {
				value := tableDefinition.Text
				attr := tableDefinition.Attr("data-stat")

				switch attr {
				case "age":
					toInt, _ := strconv.Atoi(value)
					b.Age = toInt

				case "team_name_abbr":
					b.Team = value

				case "comp_name_abbr":
					b.League = value

				case "pos":
					b.Position = value

				case "games":
					games, _ := strconv.Atoi(value)
					b.Games = games

				case "games_started":
					gamesStarted, _ := strconv.Atoi(value)
					b.GamesStarted = gamesStarted

				case "mp_per_g":
					minutesPlayed, _ := strconv.ParseFloat(value, 64)
					b.MinutesPlayed = minutesPlayed

				case "fg_per_g":
					fieldGoals, _ := strconv.ParseFloat(value, 64)
					b.FieldGoals = fieldGoals

				case "fga_per_g":
					fieldGoalsAttempted, _ := strconv.ParseFloat(value, 64)
					b.FieldGoalsAttempted = fieldGoalsAttempted

				case "fg_pct":
					fieldGoalPercentage, _ := strconv.ParseFloat(value, 64)
					b.FieldGoalPercentage = fieldGoalPercentage

				case "fg3_per_g":
					threePoints, _ := strconv.ParseFloat(value, 64)
					b.ThreePoints = threePoints

				case "fg3a_per_g":
					threePointsAttempted, _ := strconv.ParseFloat(value, 64)
					b.ThreePointsAttempted = threePointsAttempted

				case "fg3_pct":
					threePointsPercentage, _ := strconv.ParseFloat(value, 64)
					b.ThreePointsFieldGoalPercentage = threePointsPercentage

				case "fg2_per_g":
					twoPoints, _ := strconv.ParseFloat(value, 64)
					b.TwoPoints = twoPoints

				case "fg2a_per_g":
					twoPointAttempts, _ := strconv.ParseFloat(value, 64)
					b.TwoPointsAttempted = twoPointAttempts

				case "fg2_pct":
					twoPointPercentage, _ := strconv.ParseFloat(value, 64)
					b.TwoPointsFieldGoalPercentage = twoPointPercentage

				case "efg_pct":
					effectiveFgPercentage, _ := strconv.ParseFloat(value, 64)
					b.EffectiveFieldGoalPercentage = effectiveFgPercentage

				case "ft_per_g":
					freeThrows, _ := strconv.ParseFloat(value, 64)
					b.FreeThrows = freeThrows

				case "fta_per_g":
					freeThrowsAttempted, _ := strconv.ParseFloat(value, 64)
					b.FreeThrowsAttempted = freeThrowsAttempted

				case "ft_pct":
					freeThrowsPercentage, _ := strconv.ParseFloat(value, 64)
					b.FreeThrowPercentage = freeThrowsPercentage

				case "orb_per_g":
					offensiveRebounds, _ := strconv.ParseFloat(value, 64)
					b.OffensiveRebounds = offensiveRebounds

				case "drb_per_g":
					defensiveRebounds, _ := strconv.ParseFloat(value, 64)
					b.DevensiveRebounds = defensiveRebounds

				case "trb_per_g":
					totalRebounds, _ := strconv.ParseFloat(value, 64)
					b.TotalRebounds = totalRebounds

				case "ast_per_g":
					assists, _ := strconv.ParseFloat(value, 64)
					b.Assists = assists

				case "stl_per_g":
					steals, _ := strconv.ParseFloat(value, 64)
					b.Steals = steals

				case "blk_per_g":
					blocks, _ := strconv.ParseFloat(value, 64)
					b.Blocks = blocks

				case "tov_per_g":
					turnovers, _ := strconv.ParseFloat(value, 64)
					b.TurnOvers = turnovers

				case "pf_per_g":
					personalFouls, _ := strconv.ParseFloat(value, 64)
					b.PersonalFouls = personalFouls

				case "pts_per_g":
					totalPointsPerGame, _ := strconv.ParseFloat(value, 64)
					b.Points = totalPointsPerGame
				}
			})

			switch true {
			case strings.Contains(selector, "_post"):
				perGameStats.AllPSeasonsPG = append(perGameStats.AllPSeasonsPG, b)
			case strings.Contains(selector, "per_game_stats"):
				perGameStats.AllRgSeasonsPG = append(perGameStats.AllRgSeasonsPG, b)
			default:
				log.Println("No season found that could be appended.")
			}
		})
	})
}
