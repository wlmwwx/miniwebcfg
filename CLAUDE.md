# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

miniwebcfg is a web-based network configuration tool for Ubuntu/Debian that wraps NetworkManager's `nmcli` command. It provides a browser UI similar to `nmtui` for managing network connections, devices, WiFi, and routes.

## Build Commands

```bash
make build          # Build for current platform
make build-arm64     # Build for Linux ARM64
make build-x86_64    # Build for Linux AMD64
make dev             # Run locally without auth (ENABLE_AUTH=false)
make install         # Build and install as systemd service
make start/stop/restart/enable/status  # systemctl commands
```

## Architecture

```
cmd/main.go          # Entry point, Gin router setup, middleware, API routes
handlers/
  network.go         # Network API handlers (devices, WiFi, connections, routes)
  settings.go        # Settings and APN handlers
nmcli/nmcli.go       # nmcli wrapper - executes NetworkManager CLI commands
config/config.go     # JSON config file loader/saver with singleton pattern
middleware/auth.go   # Basic auth middleware with thread-safe credential storage
static/              # Embedded static files (go:embed)
```

### Key Patterns

- **nmcli package**: All network operations go through `execNmcli()` which wraps `nmcli` CLI invocations
- **Handler response format**: All API responses use `{success: bool, data: ..., error: ...}` via `APIResponse` struct
- **Config singleton**: Uses `sync.Once` for single-load config pattern
- **Auth middleware**: Thread-safe credential storage with `sync.RWMutex`

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/devices | List NetworkManager devices |
| GET | /api/wifi/networks | Scan WiFi networks |
| GET | /api/wifi/status | Get WiFi enabled state |
| POST | /api/wifi/connect | Connect to WiFi by SSID |
| POST | /api/wifi/toggle | Enable/disable WiFi |
| GET | /api/connections | List saved connections |
| GET | /api/connections/:name | Get connection details |
| POST | /api/connections | Create new connection (wifi/ethernet) |
| PUT | /api/connections/:name | Modify connection |
| DELETE | /api/connections/:name | Delete connection |
| POST | /api/connections/:name/up | Activate connection |
| POST | /api/connections/:name/down | Deactivate connection |
| GET | /api/routes | List routes (optional ?interface= filter) |
| POST | /api/routes | Add route (uses `ip route add`) |
| DELETE | /api/routes | Delete route |
| GET/PUT | /api/settings | Server configuration |
| GET/PUT | /api/apn | APN list (.env file) |

## Configuration

Config loaded from `/etc/miniwebcfg/config.json` with environment variable overrides:

| Env Var | Default | Description |
|---------|---------|-------------|
| CONFIG_PATH | /etc/miniwebcfg/config.json | Config file path |
| PORT | 8080 | HTTP server port |
| BIND_ADDR | auto-detected | Bind address |
| HTTP_USER | admin | Basic auth username |
| HTTP_PASS | admin | Basic auth password |
| ENABLE_AUTH | true | Enable/disable auth |
| STATIC_PATH | (embedded) | Override static files path |

## Important Notes

- Routes use `ip route` commands directly for immediate effect, plus `nmcli connection modify` to persist
- APN settings are stored in `/root/calltest/app/current/.env` file (hardcoded path)
- Static UI is embedded at compile time via `go:embed static`
- The service requires root privileges for network operations
