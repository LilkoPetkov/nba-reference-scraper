package player

import (
	m "nbaRefScraper/models"
	"strconv"
	"strings"

	"github.com/gocolly/colly"
)

func ProcessCareerHighs(careerHighs *m.CareerHigh, c *colly.Collector) {
	c.OnHTML("#stathead_insights > tbody", func(e *colly.HTMLElement) {
		e.ForEach("tr", func(tableRowIndex int, tableRow *colly.HTMLElement) {
			attr := tableRow.ChildText("th")
			value := tableRow.ChildText("td.right")

			switch true {
			case strings.Contains(attr, "Points"):
				points, _ := strconv.Atoi(value)
				careerHighs.Points = points
			case strings.Contains(attr, "Rebounds"):
				rebounds, _ := strconv.Atoi(value)
				careerHighs.Rebounds = rebounds

			case strings.Contains(attr, "Assists"):
				assists, _ := strconv.Atoi(value)
				careerHighs.Assists = assists

			case strings.Contains(attr, "Steals"):
				steals, _ := strconv.Atoi(value)
				careerHighs.Steals = steals

			case strings.Contains(attr, "Blocks"):
				blocks, _ := strconv.Atoi(value)
				careerHighs.Blocks = blocks

			case strings.Contains(attr, "Game Score"):
				gameScore, _ := strconv.ParseFloat(value, 64)
				careerHighs.GameScore = gameScore

			case strings.Contains(attr, "Triple-Doubles"):
				tripleDoubles, _ := strconv.Atoi(value)
				careerHighs.TripleDoubles = tripleDoubles
			}
		})
	})
}
