package player

import (
	"fmt"
	l "nbaRefScraper/logger"
	m "nbaRefScraper/models"
	"strconv"

	"github.com/gocolly/colly"
)

func ProcessCareerStats(career *m.CareerStats, c *colly.Collector) {
	c.OnHTML("#info > div.stats_pullout", func(e *colly.HTMLElement) {
		e.ForEach("div", func(index int, divElement *colly.HTMLElement) {
			class := divElement.Attr("class")

			switch class {
			case "p1":
				divElement.ForEach("div", func(dIndex int, statElement *colly.HTMLElement) {
					attributeName := statElement.ChildAttr("span.poptip", "data-tip")
					attributeValue := statElement.ChildText("p:nth-of-type(2)")

					switch attributeName {
					case "Games":
						asInt, err := strconv.Atoi(attributeValue)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.Games = asInt
					case "Points":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.Points = asFloat
					case "Total Rebounds":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.Rebounds = asFloat
					case "Assists":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.Assists = asFloat
					}
				})

			case "p2":
				divElement.ForEach("div", func(dIndex int, statElement *colly.HTMLElement) {
					attributeName := statElement.ChildAttr("span.poptip", "data-tip")
					attributeValue := statElement.ChildText("p:nth-of-type(2)")

					switch attributeName {
					case "Field Goal Percentage":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.FieldGoalPercentage = asFloat
					case "3-Point Field Goal Percentage":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.ThreePointFieldGoalPercentage = asFloat
					case "Free Throw Percentage":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.FreeThrowPercentage = asFloat

					case "<strong>Effective Field Goal Percentage</strong><br>This statistic adjusts for the fact that a 3-point field goal is worth one more point than a 2-point field goal.":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.EffectiveFieldGoalPercentage = asFloat
					}
				})

			case "p3":
				divElement.ForEach("div", func(dIndex int, statElement *colly.HTMLElement) {
					attributeName := statElement.ChildAttr("span.poptip", "data-tip")
					attributeValue := statElement.ChildText("p:nth-of-type(2)")

					switch attributeName {
					case "<b>Player Efficiency Rating</b><br>A measure of per-minute production standardized such that the league average is 15.":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.PlayerEfficiencyRating = asFloat
					case "<b>Win Shares</b><br>An estimate of the number of wins contributed by a player.":
						asFloat, err := strconv.ParseFloat(attributeValue, 64)
						if err != nil {
							l.Logger.Info(fmt.Sprintf("could not parse value: %s", err))
						}
						career.WinShares = asFloat
					}
				})
			}
		})
	})
}
