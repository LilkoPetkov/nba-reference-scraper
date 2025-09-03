# NBA Reference Scraper 🏀

This is a Go-based web scraper for [basketball-reference.com](https://www.basketball-reference.com/) that extracts NBA player statistics.

## 📜 Disclaimer

**This project is for educational purposes only.** Scraping `basketball-reference.com` is against their terms of service. The author of this project does not condone the use of this scraper for any purpose other than education. By using this software, you agree to take full responsibility for your actions.

## ✨ Features

*   Scrapes player information (name, position).
*   Scrapes career stats.
*   Scrapes career highs.
*   Scrapes per-game and total stats for regular and post-season.
*   Sends scraped data to a local API.

## 🛠️ Installation

1.  Clone the repository:
    ```bash
    git clone https://github.com/your-username/nba_ref_scraper.git
    ```
2.  Navigate to the project directory:
    ```bash
    cd nba_ref_scraper
    ```
3.  Install the dependencies:
    ```bash
    go mod tidy
    ```

## 🚀 Usage

To run the scraper, execute the following command:

```bash
go run main.go
```

The scraper will then start fetching data from `basketball-reference.com` and sending it to a local API endpoint.

## ⚙️ Configuration

The API endpoints are currently hardcoded in `requests/requests.go`. Before running the application, ensure your local API is running and accessible at `http://localhost:8080` and that the endpoints match yours.

The following endpoints are used:

*   `POST /players/player`: Adds a new player.
*   `POST /players/{id}/career-stats`: Adds career stats for a player.
*   `POST /players/{id}/career-high`: Adds career high stats for a player.
*   `POST /players/{id}/per-game-regular-season-stats`: Adds regular season per-game stats.
*   `POST /players/{id}/per-game-post-season-stats`: Adds post-season per-game stats.
*   `POST /players/{id}/total-regular-season-stats`: Adds regular season total stats.
*   `POST /players/{id}/total-post-season-stats`: Adds post-season total stats.

## 📦 Dependencies

This project relies on the following external Go modules:

*   [github.com/gocolly/colly](https://github.com/gocolly/colly): A powerful and elegant web scraping framework.

All other dependencies are indirect and are managed by Go modules.

## 📂 Project Structure

```
.
├── app.log
├── go.mod
├── go.sum
├── main.go
├── logger/
│   └── logger.go
├── models/
│   ├── all_seasons.go
│   ├── career_high.go
│   ├── career_stats.go
│   ├── per_game.go
│   ├── player_info.go
│   └── total_stats.go
├── player/
│   ├── career_high.go
│   ├── per_game.go
│   ├── player_career.go
│   ├── player_info.go
│   └── total_stats.go
└── requests/
    └── requests.go
```

*   **main.go**: The entry point of the application.
*   **logger/**: Contains the logging configuration.
*   **models/**: Defines the data structures for the scraped information.
*   **player/**: Contains the core scraping logic for player data.
*   **requests/**: Handles the HTTP requests to the local API.

## 🤝 Contributing

Contributions are welcome! If you'd like to contribute, please fork the repository and create a pull request. You can also open an issue if you find a bug or have a feature request.

## 📄 License

This project is not licensed. Please add a license if you plan to use it in a production environment.
