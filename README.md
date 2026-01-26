# GitHub Stats Notifier

A Go application that monitors your GitHub repository's star count and sends Telegram notifications when it increases.

## Features

- 🌟 Monitors GitHub repository star count
- 📱 Sends Telegram notifications on star increases
- ⏰ Configurable check interval (default: 10 minutes)
- 💾 Persistent state tracking
- 🐳 Dockerized for easy deployment
- 🔄 Automatic GitHub Container Registry publishing

## Prerequisites

1. **GitHub Repository**: The repository you want to monitor
2. **Telegram Bot**: Create a bot using [@BotFather](https://t.me/botfather)
3. **Telegram Chat ID**: Get your chat ID from [@userinfobot](https://t.me/userinfobot)
4. **GitHub Token** (optional but recommended): For higher API rate limits

## Configuration

The application uses environment variables for configuration:

| Variable | Required | Description | Default |
|----------|----------|-------------|---------|
| `GITHUB_REPO` | Yes | Repository to monitor (format: `owner/repo`) | - |
| `TELEGRAM_BOT_TOKEN` | Yes | Your Telegram bot token | - |
| `TELEGRAM_CHAT_ID` | Yes | Your Telegram chat ID | - |
| `GITHUB_TOKEN` | No | GitHub personal access token (increases rate limit) | - |
| `CHECK_INTERVAL_MINUTES` | No | Minutes between checks | `10` |
| `STATE_FILE` | No | Path to state file | `/data/state.txt` |

## Quick Start

### Using Docker

1. **Pull the image from GitHub Container Registry:**
   ```bash
   docker pull ghcr.io/emanuelefumagalli/gh-stats-notifier:latest
   ```

2. **Run the container:**
   ```bash
   docker run -d \
     --name gh-stats-notifier \
     -e GITHUB_REPO="emanuelefumagalli/your-repo" \
     -e TELEGRAM_BOT_TOKEN="your_bot_token" \
     -e TELEGRAM_CHAT_ID="your_chat_id" \
     -e GITHUB_TOKEN="your_github_token" \
     -v gh-stats-data:/data \
     ghcr.io/emanuelefumagalli/gh-stats-notifier:latest
   ```

### Using Docker Compose

Create a `docker-compose.yml` file:

```yaml
version: '3.8'

services:
  gh-stats-notifier:
    image: ghcr.io/emanuelefumagalli/gh-stats-notifier:latest
    container_name: gh-stats-notifier
    environment:
      - GITHUB_REPO=emanuelefumagalli/your-repo
      - TELEGRAM_BOT_TOKEN=your_bot_token
      - TELEGRAM_CHAT_ID=your_chat_id
      - GITHUB_TOKEN=your_github_token
      - CHECK_INTERVAL_MINUTES=10
    volumes:
      - ./data:/data
    restart: unless-stopped
```

Run with:
```bash
docker-compose up -d
```

### Running Locally

1. **Clone the repository:**
   ```bash
   git clone https://github.com/emanuelefumagalli/gh-stats-notifier.git
   cd gh-stats-notifier
   ```

2. **Set environment variables:**
   ```bash
   export GITHUB_REPO="emanuelefumagalli/your-repo"
   export TELEGRAM_BOT_TOKEN="your_bot_token"
   export TELEGRAM_CHAT_ID="your_chat_id"
   export GITHUB_TOKEN="your_github_token"
   ```

3. **Run the application:**
   ```bash
   go run main.go
   ```

## Building from Source

### Build Binary

```bash
go build -o gh-stats-notifier
```

### Build Docker Image

```bash
docker build -t gh-stats-notifier .
```

## GitHub Actions

The repository includes a GitHub Actions workflow that automatically:

- Builds the Docker image on every push to `main`
- Pushes the image to GitHub Container Registry
- Creates tagged versions on git tags
- Builds multi-architecture images (amd64, arm64)

The workflow runs on:
- Push to `main` branch
- Git tags starting with `v` (e.g., `v1.0.0`)
- Pull requests to `main`

## Setting Up Telegram Bot

1. Open Telegram and search for [@BotFather](https://t.me/botfather)
2. Send `/newbot` and follow the instructions
3. Copy the bot token provided
4. Start a chat with your bot
5. Get your chat ID from [@userinfobot](https://t.me/userinfobot)

## Setting Up GitHub Token (Optional)

1. Go to GitHub Settings → Developer settings → Personal access tokens
2. Generate a new token (classic)
3. No special permissions needed for public repositories
4. For private repositories, enable `repo` scope

## Notification Examples

**Initial Notification:**
```
🚀 GitHub Stars Monitoring Started!

Repository: emanuelefumagalli/your-repo
Current stars: 42 ⭐️

You'll be notified when the star count increases!
```

**Star Increase Notification:**
```
⭐️ GitHub Stars Update!

Repository: emanuelefumagalli/your-repo
Previous: 42 ⭐️
Current: 45 ⭐️
Increase: +3 🎉
```

## Troubleshooting

### Check logs
```bash
docker logs gh-stats-notifier
```

### Verify environment variables
```bash
docker exec gh-stats-notifier env
```

### Test Telegram bot
```bash
curl -X POST "https://api.telegram.org/bot<YOUR_BOT_TOKEN>/sendMessage" \
  -H "Content-Type: application/json" \
  -d '{"chat_id":"<YOUR_CHAT_ID>","text":"Test message"}'
```

## License

MIT License - feel free to use this project for your own repositories!

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
