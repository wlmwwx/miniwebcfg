# miniwebcfg

Web-based network configuration tool for Ubuntu/Debian - similar to nmtui but accessible via browser. Uses NetworkManager's nmcli internally.

## Features

- View and manage network devices (Ethernet, WiFi)
- Scan and connect to WiFi networks
- Create, modify, and delete network connections
- Activate/deactivate connections
- Enable/disable WiFi radio
- Dark terminal-style UI similar to nmtui

## Requirements

- Ubuntu/Debian with NetworkManager installed
- nmcli command available
- Root privileges (for network modifications)

## Quick Start

```bash
# Build
make build

# Run locally (no auth)
make dev

# Or run with auth
./miniwebcfg
```

## Configuration

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 8080 | HTTP server port |
| BIND_ADDR | auto | Bind address |
| HTTP_USER | admin | Basic auth username |
| HTTP_PASS | admin | Basic auth password |
| ENABLE_AUTH | true | Enable basic auth |
| STATIC_PATH | ./static | Static files directory |

## Installation

```bash
sudo make install
sudo systemctl enable miniwebcfg
sudo systemctl start miniwebcfg
```

Access at: http://localhost:8080

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/devices | List network devices |
| GET | /api/wifi/networks | Scan WiFi networks |
| GET | /api/wifi/status | Get WiFi status |
| POST | /api/wifi/connect | Connect to WiFi |
| POST | /api/wifi/toggle | Enable/disable WiFi |
| GET | /api/connections | List saved connections |
| POST | /api/connections | Create new connection |
| DELETE | /api/connections/:name | Delete connection |
| POST | /api/connections/:name/up | Activate connection |
| POST | /api/connections/:name/down | Deactivate connection |

## Security

- Default credentials: admin/admin
- Change with HTTP_USER and HTTP_PASS env vars
- For production, use firewall or disable auth

## License

MIT
