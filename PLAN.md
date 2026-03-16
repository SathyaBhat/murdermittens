# MurdermittensBot - General Purpose Agent

## Architecture
- Main loop polls Telegram for mentions of @KittisMeowBot in supergroup
- Routes messages to sub-agents via in-memory message bus
- Sub-agents are plugins in `plugins/` directory (compile-time registration)
- Health check API on `GET /health`

## File Structure
```
murdermittens/
├── main.go
├── go.mod
├── config/config.go
├── agent/{agent.go, registry.go, runner.go}
├── bus/messagebus.go
├── telegram/{client.go, poller.go}
├── api/server.go
└── plugins/{plugins.go, echo/echo.go}
```

## Config (env vars)
- `TELEGRAM_BOT_TOKEN` - Bot token from @BotFather
- `TELEGRAM_CHAT_ID` - Supergroup ID (e.g., -1001234567890)
- `POLL_INTERVAL` - Poll frequency (default: 1s)

## Behavior
- Trigger: User mentions @KittisMeowBot in supergroup
- Echo agent replies to the message in same group
