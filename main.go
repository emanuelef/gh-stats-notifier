package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type GitHubRepo struct {
	StargazersCount int `json:"stargazers_count"`
}

type TelegramMessage struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode,omitempty"`
}

type Config struct {
	GitHubToken    string
	GitHubRepo     string
	TelegramToken  string
	TelegramChatID string
	CheckInterval  time.Duration
	StateFile      string
	APIStateFile   string
}

type APIStats struct {
	Date         string `json:"date"`
	RequestCount int    `json:"requestCount"`
	UniqueIPs    int    `json:"uniqueIPs"`
	UniqueRepos  int    `json:"uniqueRepos"`
}

func loadConfig() (*Config, error) {
	config := &Config{
		GitHubToken:    os.Getenv("GITHUB_TOKEN"),
		GitHubRepo:     os.Getenv("GITHUB_REPO"),
		TelegramToken:  os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID: os.Getenv("TELEGRAM_CHAT_ID"),
		StateFile:      getEnvWithDefault("STATE_FILE", "data/state.txt"),
		APIStateFile:   getEnvWithDefault("API_STATE_FILE", "data/api_state.json"),
	}

	// Parse check interval (default 10 minutes)
	intervalStr := getEnvWithDefault("CHECK_INTERVAL_MINUTES", "10")
	intervalMin, err := strconv.Atoi(intervalStr)
	if err != nil {
		return nil, fmt.Errorf("invalid CHECK_INTERVAL_MINUTES: %w", err)
	}
	config.CheckInterval = time.Duration(intervalMin) * time.Minute

	// Validate required fields
	if config.GitHubRepo == "" {
		return nil, fmt.Errorf("GITHUB_REPO environment variable is required (format: owner/repo)")
	}
	if config.TelegramToken == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN environment variable is required")
	}
	if config.TelegramChatID == "" {
		return nil, fmt.Errorf("TELEGRAM_CHAT_ID environment variable is required")
	}

	return config, nil
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getGitHubStars(config *Config) (int, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s", config.GitHubRepo)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	if config.GitHubToken != "" {
		req.Header.Set("Authorization", fmt.Sprintf("token %s", config.GitHubToken))
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch GitHub data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var repo GitHubRepo
	if err := json.NewDecoder(resp.Body).Decode(&repo); err != nil {
		return 0, fmt.Errorf("failed to decode GitHub response: %w", err)
	}

	return repo.StargazersCount, nil
}

func sendTelegramMessage(config *Config, message string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", config.TelegramToken)

	msg := TelegramMessage{
		ChatID:    config.TelegramChatID,
		Text:      message,
		ParseMode: "Markdown",
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal telegram message: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create telegram request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send telegram message: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram API returned status %d", resp.StatusCode)
	}

	return nil
}

func loadPreviousStars(stateFile string) (int, error) {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return -1, nil // First run
		}
		return 0, fmt.Errorf("failed to read state file: %w", err)
	}

	stars, err := strconv.Atoi(string(bytes.TrimSpace(data)))
	if err != nil {
		return 0, fmt.Errorf("failed to parse state file: %w", err)
	}

	return stars, nil
}

func savePreviousStars(stateFile string, stars int) error {
	// Ensure directory exists
	dir := stateFile[:len(stateFile)-len("/state.txt")]
	if dir != "" && dir != stateFile {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create state directory: %w", err)
		}
	}

	data := []byte(strconv.Itoa(stars))
	if err := os.WriteFile(stateFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}

func checkAndNotify(config *Config) error {
	currentStars, err := getGitHubStars(config)
	if err != nil {
		return fmt.Errorf("failed to get GitHub stars: %w", err)
	}

	log.Printf("Current stars: %d", currentStars)

	previousStars, err := loadPreviousStars(config.StateFile)
	if err != nil {
		return fmt.Errorf("failed to load previous stars: %w", err)
	}

	// Save current state
	if err := savePreviousStars(config.StateFile, currentStars); err != nil {
		return fmt.Errorf("failed to save current stars: %w", err)
	}

	// Check if stars increased
	if previousStars != -1 && currentStars > previousStars {
		diff := currentStars - previousStars
		message := fmt.Sprintf("⭐️ *GitHub Stars Update!*\n\n"+
			"Repository: `%s`\n"+
			"Previous: %d ⭐️\n"+
			"Current: %d ⭐️\n"+
			"Increase: +%d 🎉",
			config.GitHubRepo, previousStars, currentStars, diff)

		log.Printf("Stars increased from %d to %d! Sending notification...", previousStars, currentStars)
		if err := sendTelegramMessage(config, message); err != nil {
			return fmt.Errorf("failed to send telegram notification: %w", err)
		}
		log.Println("Notification sent successfully!")
	} else if previousStars == -1 {
		// First run
		message := fmt.Sprintf("🚀 *GitHub Stars Monitoring Started!*\n\n"+
			"Repository: `%s`\n"+
			"Current stars: %d ⭐️\n\n"+
			"You'll be notified when the star count increases!",
			config.GitHubRepo, currentStars)

		log.Println("First run - sending initial notification...")
		if err := sendTelegramMessage(config, message); err != nil {
			log.Printf("Warning: failed to send initial notification: %v", err)
		}
	} else if currentStars < previousStars {
		log.Printf("Stars decreased from %d to %d", previousStars, currentStars)
	} else {
		log.Println("No change in stars")
	}

	return nil
}

func getAPIStats() (*APIStats, error) {
	url := "https://emafuma.mywire.org:8090/allStarsRequestStats"
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch API stats: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API stats returned status %d", resp.StatusCode)
	}

	var stats APIStats
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, fmt.Errorf("failed to decode API stats: %w", err)
	}

	return &stats, nil

}

func loadPreviousAPIStats(stateFile string) (*APIStats, error) {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // First run
		}
		return nil, fmt.Errorf("failed to read API state file: %w", err)
	}

	var stats APIStats
	if err := json.Unmarshal(data, &stats); err != nil {
		return nil, fmt.Errorf("failed to parse API state file: %w", err)
	}

	return &stats, nil
}

func savePreviousAPIStats(stateFile string, stats *APIStats) error {
	// Ensure directory exists
	lastSlash := -1
	for i := len(stateFile) - 1; i >= 0; i-- {
		if stateFile[i] == '/' || stateFile[i] == os.PathSeparator {
			lastSlash = i
			break
		}
	}

	if lastSlash != -1 {
		dir := stateFile[:lastSlash]
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create state directory: %w", err)
		}
	}

	data, err := json.Marshal(stats)
	if err != nil {
		return fmt.Errorf("failed to marshal API stats: %w", err)
	}

	if err := os.WriteFile(stateFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write API state file: %w", err)
	}

	return nil
}

func checkAndNotifyAPIStats(config *Config) error {
	current, err := getAPIStats()
	if err != nil {
		return fmt.Errorf("failed to get API stats: %w", err)
	}

	previous, err := loadPreviousAPIStats(config.APIStateFile)
	if err != nil {
		return fmt.Errorf("failed to load previous API stats: %w", err)
	}

	shouldNotify := false
	shouldSave := false
	deltaIPs := 0
	deltaRepos := 0

	if previous == nil {
		// First run
		log.Println("First run for API stats. Saving current state.")
		shouldSave = true
		// Optionally notify monitoring started
		msg := fmt.Sprintf("🚀 *API Stats Monitoring Started!*\n\nDate: %s\nUnique IPs: %d\nUnique Repos: %d",
			current.Date, current.UniqueIPs, current.UniqueRepos)
		if err := sendTelegramMessage(config, msg); err != nil {
			log.Printf("Warning: failed to send initial API notification: %v", err)
		}
	} else if current.Date != previous.Date {
		log.Printf("API Stats: New day detected (%s vs %s). Resetting baseline.", current.Date, previous.Date)
		shouldSave = true
		// Calculate deltas from 0 for the new day
		deltaIPs = current.UniqueIPs
		deltaRepos = current.UniqueRepos

		if deltaIPs > 3 || deltaRepos > 3 {
			shouldNotify = true
		}
	} else {
		// Same day check
		if current.UniqueIPs < previous.UniqueIPs || current.UniqueRepos < previous.UniqueRepos {
			// Weird case: stats decreased same day? Maybe service restart?
			// Just update baseline to be safe
			log.Println("API Stats: Counts decreased on same day. Updating baseline.")
			shouldSave = true
		} else {
			deltaIPs = current.UniqueIPs - previous.UniqueIPs
			deltaRepos = current.UniqueRepos - previous.UniqueRepos

			if deltaIPs > 3 || deltaRepos > 3 {
				shouldNotify = true
				shouldSave = true
			}
		}
	}

	if shouldNotify {
		message := fmt.Sprintf("📊 *API Stats Update!*\n\n"+
			"Date: %s\n"+
			"New IPs: +%d (Total: %d)\n"+
			"New Repos: +%d (Total: %d)\n"+
			"Request Count: %d",
			current.Date, deltaIPs, current.UniqueIPs, deltaRepos, current.UniqueRepos, current.RequestCount)

		log.Printf("API Stats significant change detected. IPs +%d, Repos +%d. Sending...", deltaIPs, deltaRepos)
		if err := sendTelegramMessage(config, message); err != nil {
			return fmt.Errorf("failed to send API telegram notification: %w", err)
		}
	}

	if shouldSave {
		if err := savePreviousAPIStats(config.APIStateFile, current); err != nil {
			return fmt.Errorf("failed to save API stats: %w", err)
		}
	}

	return nil
}

func main() {
	log.Println("GitHub Stars Notifier starting...")

	// Load .env file if present
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or failed to load .env (this is fine if running with exported variables)")
	}

	config, err := loadConfig()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	log.Printf("Monitoring repository: %s", config.GitHubRepo)
	log.Printf("Check interval: %v", config.CheckInterval)

	// Initial check
	if err := checkAndNotify(config); err != nil {
		log.Printf("Error during initial check: %v", err)
	}
	if err := checkAndNotifyAPIStats(config); err != nil {
		log.Printf("Error during initial API check: %v", err)
	}

	// Set up ticker for periodic checks
	ticker := time.NewTicker(config.CheckInterval)
	defer ticker.Stop()

	log.Println("Monitoring active. Press Ctrl+C to stop.")

	for range ticker.C {
		if err := checkAndNotify(config); err != nil {
			log.Printf("Error during check: %v", err)
		}
		if err := checkAndNotifyAPIStats(config); err != nil {
			log.Printf("Error during API check: %v", err)
		}
	}
}
