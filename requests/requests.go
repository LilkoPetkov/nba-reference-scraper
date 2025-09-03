package requests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	l "nbaRefScraper/logger"
	"net/http"
	"regexp"
	"time"

	m "nbaRefScraper/models"
	p "nbaRefScraper/player"

	"github.com/gocolly/colly"
)

type PlayerResponse struct {
	Message string `json:"message"`
	Player  struct {
		ID       int    `json:"ID"`
		Name     string `json:"Name"`
		Position string `json:"Position"`
	} `json:"player"`
}

var (
	AddPlayerInfoEndpoint = "http://localhost:8080/players/player"
	AllPlayerPageURLs     []string
)

func HTTPRequest(method, url string, headers map[string]string, body []byte) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewBuffer(body)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{
		Timeout: 25 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return respBody, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return respBody, nil
}

func ProcessData(c *colly.Collector, playerURLs []string, headers map[string]string, positionPattern *regexp.Regexp) {
	for _, url := range AllPlayerPageURLs {
		time.Sleep(15 * time.Second)
		fmt.Println(url)

		l.Logger.Info("fetched url successfully", slog.String("url", url))
		pc := c.Clone()

		playerInfo := ProcessPlayerData[m.PlayerInfo](pc, func(info *m.PlayerInfo, c *colly.Collector) {
			p.ProcessPlayerInformation(c, info, *positionPattern)
		})

		careerStats := ProcessPlayerData[m.CareerStats](pc,
			func(stats *m.CareerStats, c *colly.Collector) {
				p.ProcessCareerStats(stats, c)
			})

		careerHighs := ProcessPlayerData[m.CareerHigh](pc, func(stats *m.CareerHigh, c *colly.Collector) {
			p.ProcessCareerHighs(stats, pc)
		})

		regStatsPerGame := m.Seasons{}
		p.ProcessStatsPerGame(&regStatsPerGame, "#per_game_stats > tbody", pc)

		pStatsPerGame := m.Seasons{}
		p.ProcessStatsPerGame(&pStatsPerGame, "#per_game_stats_post > tbody", pc)

		regStatsTotal := m.Seasons{}
		p.ProcessStatsTotal(&regStatsTotal, "#totals_stats > tbody", pc)

		pStatsTotal := m.Seasons{}
		p.ProcessStatsTotal(&pStatsTotal, "#totals_stats_post > tbody", pc)

		if err := pc.Visit(url); err != nil {
			l.Logger.Error(fmt.Sprintf("Error visiting player page: %v", err), slog.String("url", url))
			continue
		}

		resp, err := postStat[m.PlayerInfo](playerInfo, AddPlayerInfoEndpoint, headers)
		if err != nil {
			l.Logger.Error(fmt.Sprintf("could not post Player Data - %s", err), slog.String("player name", playerInfo.Name), slog.String("player position", playerInfo.Position))
		}
		l.Logger.Info("Posted player", slog.String("name", playerInfo.Name), slog.String("resp", string(resp)))

		var playerData PlayerResponse

		if err := json.Unmarshal(resp, &playerData); err != nil {
			l.Logger.Error(fmt.Sprintf("error unmarshaling player data: %s", err))
			continue
		} else {
			addPlayerCareerStatsEndpoint := fmt.Sprintf("http://localhost:8080/players/%d/career-stats", playerData.Player.ID)
			addPlayerCareerHighEndpoint := fmt.Sprintf("http://localhost:8080/players/%d/career-high", playerData.Player.ID)
			addPlayerRegularSeasonStatPerGame := fmt.Sprintf("http://localhost:8080/players/%d/per-game-regular-season-stats", playerData.Player.ID)
			addPlayerPostSeasonStatPerGame := fmt.Sprintf("http://localhost:8080/players/%d/per-game-post-season-stats", playerData.Player.ID)
			addPlayerRegSeasonStatsTotal := fmt.Sprintf("http://localhost:8080/players/%d/total-regular-season-stats", playerData.Player.ID)
			addPlayerPostSeasonStatsTotal := fmt.Sprintf("http://localhost:8080/players/%d/total-post-season-stats", playerData.Player.ID)

			// Career Stats
			resp, err := postStat[m.CareerStats](careerStats, addPlayerCareerStatsEndpoint, headers)
			if err != nil {
				l.Logger.Error(fmt.Sprintf("could not post stat 'Career Stat' - %s - response: %s", err, resp))
				continue
			}

			// Career High
			resp, err = postStat[m.CareerHigh](careerHighs, addPlayerCareerHighEndpoint, headers)
			if err != nil {
				l.Logger.Error(fmt.Sprintf("could not post stat 'Career High' - %s - response: %s", err, resp))
				continue
			}

			// PG RG Season
			resp, err = postStat[[]m.BaseStatsPerGame](&regStatsPerGame.AllRgSeasonsPG, addPlayerRegularSeasonStatPerGame, headers)
			if err != nil {
				l.Logger.Error(fmt.Sprintf("could not post stat 'Regular Season Stats Per Game'- %s - response: %s", err, resp))
			}

			// PG Post Season
			resp, err = postStat[[]m.BaseStatsPerGame](&pStatsPerGame.AllPSeasonsPG, addPlayerPostSeasonStatPerGame, headers)
			if err != nil {
				l.Logger.Error(fmt.Sprintf("could not post stat 'Post Season Stats Per Game'- %s - response: %s", err, resp))
			}

			// Total RG Season
			resp, err = postStat[[]m.BaseStatsTotal](&regStatsTotal.AllRgSeasonsTotal, addPlayerRegSeasonStatsTotal, headers)
			if err != nil {
				l.Logger.Error(fmt.Sprintf("could not post stat 'Regular Season Stats Total' - %s - response: %s", err, resp))
			}

			// Total P Season
			resp, err = postStat[[]m.BaseStatsTotal](&pStatsTotal.AllPSeasonsTotal, addPlayerPostSeasonStatsTotal, headers)
			if err != nil {
				l.Logger.Error(fmt.Sprintf("could not post stat 'Post Season Stats Total' - %s - response: %s", err, resp))
			}

		}
	}
}

func ProcessPlayerData[T any](collector *colly.Collector,
	processFunc func(*T, *colly.Collector),
) *T {
	playerStat := new(T)
	processFunc(playerStat, collector)

	return playerStat
}

func postStat[T any](stat *T, targetEndpoint string, headers map[string]string) ([]byte, error) {
	payload, err := json.Marshal(stat)
	if err != nil {
		return nil, err
	}

	resp, err := HTTPRequest(http.MethodPost, targetEndpoint, headers, payload)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func FetchLinkToPlayerPage(c *colly.Collector) {
	c.OnHTML("#players tbody tr", func(e *colly.HTMLElement) {
		link := e.ChildAttr("th a", "href")
		if link != "" {
			fullURL := "https://www.basketball-reference.com" + link
			AllPlayerPageURLs = append(AllPlayerPageURLs, fullURL)
		}
	})
}
