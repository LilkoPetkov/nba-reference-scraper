package player

import (
	"log"
	m "nbaRefScraper/models"
	"strconv"
	"strings"

	"github.com/gocolly/colly"
)

func ProcessStatsTotal(totalStats *m.Seasons, selector string, c *colly.Collector) {
	c.OnHTML(selector, func(e *colly.HTMLElement) {
		e.ForEach("tr", func(trIndex int, tableRow *colly.HTMLElement) {
			b := m.BaseStatsTotal{}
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

				case "mp":
					minutesPlayed, _ := strconv.Atoi(value)
					b.MinutesPlayed = minutesPlayed

				case "fg":
					fieldGoals, _ := strconv.Atoi(value)
					b.FieldGoals = fieldGoals

				case "fga":
					fieldGoalsAttempted, _ := strconv.Atoi(value)
					b.FieldGoalsAttempted = fieldGoalsAttempted

				case "fg_pct":
					fieldGoalPercentage, _ := strconv.ParseFloat(value, 64)
					b.FieldGoalPercentage = fieldGoalPercentage

				case "fg3":
					threePoints, _ := strconv.Atoi(value)
					b.ThreePoints = threePoints

				case "fg3a":
					threePointsAttempted, _ := strconv.Atoi(value)
					b.ThreePointsAttempted = threePointsAttempted

				case "fg3_pct":
					threePointsPercentage, _ := strconv.ParseFloat(value, 64)
					b.ThreePointsFieldGoalPercentage = threePointsPercentage

				case "fg2":
					twoPoints, _ := strconv.Atoi(value)
					b.TwoPoints = twoPoints

				case "fg2a":
					twoPointAttempts, _ := strconv.Atoi(value)
					b.TwoPointsAttempted = twoPointAttempts

				case "fg2_pct":
					twoPointPercentage, _ := strconv.ParseFloat(value, 64)
					b.TwoPointsFieldGoalPercentage = twoPointPercentage

				case "efg_pct":
					effectiveFgPercentage, _ := strconv.ParseFloat(value, 64)
					b.EffectiveFieldGoalPercentage = effectiveFgPercentage

				case "ft":
					freeThrows, _ := strconv.Atoi(value)
					b.FreeThrows = freeThrows

				case "fta":
					freeThrowsAttempted, _ := strconv.Atoi(value)
					b.FreeThrowsAttempted = freeThrowsAttempted

				case "ft_pct":
					freeThrowsPercentage, _ := strconv.ParseFloat(value, 64)
					b.FreeThrowPercentage = freeThrowsPercentage

				case "orb":
					offensiveRebounds, _ := strconv.Atoi(value)
					b.OffensiveRebounds = offensiveRebounds

				case "drb":
					defensiveRebounds, _ := strconv.Atoi(value)
					b.DefensiveRebounds = defensiveRebounds

				case "trb":
					totalRebounds, _ := strconv.Atoi(value)
					b.TotalRebounds = totalRebounds

				case "ast":
					assists, _ := strconv.Atoi(value)
					b.Assists = assists

				case "stl":
					steals, _ := strconv.Atoi(value)
					b.Steals = steals

				case "blk":
					blocks, _ := strconv.Atoi(value)
					b.Blocks = blocks

				case "tov":
					turnovers, _ := strconv.Atoi(value)
					b.TurnOvers = turnovers

				case "pf":
					personalFouls, _ := strconv.Atoi(value)
					b.PersonalFouls = personalFouls

				case "pts":
					totalPointsTotal, _ := strconv.Atoi(value)
					b.Points = totalPointsTotal

				case "tpl_dbl":
					tripleDoubles, _ := strconv.Atoi(value)
					b.TripleDoubles = tripleDoubles
				}
			})

			switch true {
			case strings.Contains(selector, "_post"):
				totalStats.AllPSeasonsTotal = append(totalStats.AllPSeasonsTotal, b)
			case strings.Contains(selector, "totals_stats"):
				totalStats.AllRgSeasonsTotal = append(totalStats.AllRgSeasonsTotal, b)
			default:
				log.Println("No season found that could be appended.")
			}
		})
	})
}
