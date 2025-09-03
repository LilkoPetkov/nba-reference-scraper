package main

import (
	"fmt"
	"log/slog"
	l "nbaRefScraper/logger"
	"nbaRefScraper/requests"
	"regexp"

	"github.com/gocolly/colly"
)

func main() {
	c := colly.NewCollector(
		colly.AllowedDomains("www.basketball-reference.com"),
		colly.Async(false),
	)
	headers := map[string]string{"Content-Type": "application/json"}
	positionPattern, err := regexp.Compile(`Position:\s+(?P<position>.*)\s`)
	if err != nil {
		l.Logger.Error(fmt.Sprintf("Regex pattern for 'Position' cannot be compiled: %s", err))
		return
	}
	requests.FetchLinkToPlayerPage(c)

	for r := 'a'; r <= 'z'; r++ {
		indexURL := fmt.Sprintf("https://www.basketball-reference.com/players/%c/", r)

		err := c.Visit(indexURL)
		if err != nil {
			l.Logger.Error(fmt.Sprintf("Error vising URL: %s", err), slog.String("url", indexURL))
			return
		}

		l.Logger.Info("fetched url successfully", slog.String("url", indexURL))
	}

	c.Wait()

	requests.ProcessData(c, requests.AllPlayerPageURLs, headers, positionPattern)

	l.Close()
}
