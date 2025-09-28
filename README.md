# URL Monitor

A lightweight CLI tool that monitors multiple endpoints concurrently and alerts if any go down.

## Features

- Concurrent monitoring of multiple URLs
- Real-time status dashboard in the terminal
- Configurable check intervals
- Email and Telegram alerts (optional)
- Simple YAML configuration

## Installation

1. Make sure you have Go installed (version 1.16 or later)
2. Clone this repository
3. Build the project:
   ```
   go build -o urlmonitor
   ```

## Configuration

1. Create a `config.yaml` file:
   ```bash
   # Generate default config
   ./urlmonitor -generate-config
   ```

2. Edit the generated `config.yaml` file to add your sites and alerting preferences.

## Usage

```bash
# Start monitoring with default config (config.yaml)
./urlmonitor

# Specify a custom config file
./urlmonitor -config custom-config.yaml

# Set custom check interval (default: 30s)
./urlmonitor -interval 1m
```

## Configuration Example

```yaml
sites:
  - name: Google
    url: https://www.google.com
  - name: GitHub
    url: https://github.com

alerting:
  enabled: true
  type: email  # or "telegram"
  email:
    from: "monitor@example.com"
    to:
      - "admin@example.com"
    smtp_host: "smtp.example.com"
    smtp_port: 587
    username: "user@example.com"
    password: "your-password"
  telegram:
    bot_token: "your-bot-token"
    chat_ids:
      - 123456789
```

## Dependencies

- `github.com/olekukonko/tablewriter` - For pretty console output
- `gopkg.in/yaml.v3` - For YAML configuration parsing

## License

MIT
