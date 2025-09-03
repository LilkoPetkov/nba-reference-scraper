package player

import (
	"fmt"
	l "nbaRefScraper/logger"
	m "nbaRefScraper/models"
	"regexp"
	"strings"

	"github.com/gocolly/colly"
)

func ProcessPlayerInformation(c *colly.Collector, playerInfo *m.PlayerInfo, positionPattern regexp.Regexp) {
	c.OnHTML("#meta", func(e *colly.HTMLElement) {
		name := e.ChildText("h1")
		playerInfo.Name = name

		e.ForEach("p", func(dIndex int, element *colly.HTMLElement) {
			par := element.Text

			switch true {
			case strings.Contains(par, "Position"):
				position, err := extractPattern(par, positionPattern)
				if err != nil {
					l.Logger.Info(fmt.Sprintf("No 'Position' found for player: %s", err))
				}

				playerInfo.Position = position
			}
		})
	})
}

func extractPattern(text string, positionPattern regexp.Regexp) (string, error) {
	matches := positionPattern.FindStringSubmatch(text)

	if len(matches) < 2 {
		return "", fmt.Errorf("No match found for 'Position'")
	}

	return matches[1], nil
}
