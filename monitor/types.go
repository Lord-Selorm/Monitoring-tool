package monitor

// Config represents the application configuration
type Config struct {
	Sites   []SiteConfig `yaml:"sites"`
	Alerting AlertConfig `yaml:"alerting"`
}

// SiteConfig represents configuration for a single site to monitor
type SiteConfig struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// AlertConfig represents alerting configuration
type AlertConfig struct {
	Enabled        bool           `yaml:"enabled"`
	Type           string         `yaml:"type"` // "email" or "telegram"
	EmailConfig    EmailConfig    `yaml:"email,omitempty"`
	TelegramConfig TelegramConfig `yaml:"telegram,omitempty"`
}

// EmailConfig contains email alert configuration
type EmailConfig struct {
	From     string   `yaml:"from"`
	To       []string `yaml:"to"`
	SMTPHost string   `yaml:"smtp_host"`
	SMTPPort int      `yaml:"smtp_port"`
	Username string   `yaml:"username"`
	Password string   `yaml:"password"`
}

// TelegramConfig contains Telegram bot configuration
type TelegramConfig struct {
	BotToken string  `yaml:"bot_token"`
	ChatIDs  []int64 `yaml:"chat_ids"`
}
