# murdermittens

A general-purpose Telegram bot written in Go. The bot (`@KittisMeowBot`) polls a Telegram supergroup for mentions and routes messages to plugins (agents) via an in-memory message bus.

## Features

- Polls Telegram for `@KittisMeowBot` mentions in a supergroup
- Routes messages to plugins via an in-memory pub/sub message bus
- Supports Telegram forum topics (extracts topic name from messages)
- Health check HTTP API at `GET /health` with per-agent status
- Plugins are compiled in at build time from the `plugins/` directory

## Prerequisites

- Go 1.21+
- A Telegram bot token from [@BotFather](https://t.me/BotFather)
- The bot added as an **admin** to the target supergroup (required for forum topic access)
- [just](https://github.com/casey/just) (optional, for convenience commands)

## Configuration

All configuration is via environment variables:

| Variable             | Required | Default | Description                              |
|----------------------|----------|---------|------------------------------------------|
| `TELEGRAM_BOT_TOKEN` | Yes      | —       | Bot token from @BotFather                |
| `TELEGRAM_CHAT_ID`   | Yes      | —       | Supergroup chat ID (e.g. `-1001234567890`) |
| `POLL_INTERVAL`      | No       | `1s`    | How often to poll Telegram for updates   |

## Running locally

```bash
export TELEGRAM_BOT_TOKEN=your_token_here
export TELEGRAM_CHAT_ID=-1001234567890

# Build and run
just run

# Or manually
go build -o murdermittens .
./murdermittens
```

## Running tests

```bash
just test

# With verbose output
just test-verbose
```

## Docker

```bash
# Build and push to ghcr.io
just docker-build-push
```

Or build manually:

```bash
docker build -t murdermittens:latest .
docker run -e TELEGRAM_BOT_TOKEN=your_token -e TELEGRAM_CHAT_ID=-1001234567890 murdermittens:latest
```

## Health check

Once running, the health check endpoint is available at:

```
GET http://localhost:8080/health
```

Returns a JSON response with overall status and per-agent status.

## Adding a plugin

1. Create a new directory under `plugins/`, e.g. `plugins/myplugin/`
2. Implement the `agent.Agent` interface:

```go
type Agent interface {
    Name() string
    Start() error
    Stop() error
}
```

3. Register the plugin in `main.go` alongside the existing echo plugin.

## Project structure

```
murdermittens/
├── main.go                      # Entry point
├── go.mod
├── Dockerfile
├── justfile
├── config/
│   └── config.go                # Env var configuration
├── agent/
│   ├── agent.go                 # Agent interface
│   ├── registry.go              # Agent registry
│   └── runner.go                # Main loop runner
├── bus/
│   └── messagebus.go            # In-memory pub/sub
├── telegram/
│   ├── client.go                # Telegram Bot API client
│   └── poller.go                # Polls for mentions
├── api/
│   └── server.go                # Health check HTTP server
└── plugins/
    └── echo/
        └── echo.go              # Echo plugin
```
