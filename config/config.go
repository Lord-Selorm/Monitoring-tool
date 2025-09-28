package config

import (
	"io/ioutil"
	"os"

	"gopkg.in/yaml.v3"
	"urlmonitor/monitor"
)

// LoadConfig loads the configuration from a YAML file
func LoadConfig(filename string) (*monitor.Config, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config monitor.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// CreateDefaultConfig creates a default configuration file
func CreateDefaultConfig(filename string) error {
	defaultConfig := monitor.Config{
		Sites: []monitor.SiteConfig{
			{Name: "Google", URL: "https://www.google.com"},
			{Name: "GitHub", URL: "https://github.com"},
		},
		Alerting: monitor.AlertConfig{
			Enabled: false,
			Type:    "email",
			EmailConfig: monitor.EmailConfig{
				SMTPHost: "smtp.example.com",
				SMTPPort: 587,
				From:     "monitor@example.com",
				To:       []string{"admin@example.com"},
			},
		},
	}

	data, err := yaml.Marshal(&defaultConfig)
	if err != nil {
		return err
	}

	return ioutil.WriteFile(filename, data, 0644)
}
