package monitor

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/olekukonko/tablewriter"
)

type Monitor struct {
	config   *Config
	interval time.Duration
	results  map[string]*SiteStatus
	mu       sync.RWMutex
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

type SiteStatus struct {
	URL       string
	Status    string
	Code      int
	LastCheck time.Time
	Error     error
}

func NewMonitor(config *Config, interval time.Duration) *Monitor {
	return &Monitor{
		config:   config,
		interval: interval,
		results:  make(map[string]*SiteStatus),
	}
}

func (m *Monitor) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel

	// Initial check
	m.checkAllSites()

	// Start periodic checks
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		ticker := time.NewTicker(m.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.checkAllSites()
				m.printStatus()
			}
		}
	}()
}

func (m *Monitor) Stop() {
	if m.cancel != nil {
		m.cancel()
	}
	m.wg.Wait()
}

func (m *Monitor) checkAllSites() {
	var wg sync.WaitGroup

	for _, site := range m.config.Sites {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			m.checkSite(url)
		}(site.URL)
	}

	wg.Wait()
}

func (m *Monitor) checkSite(url string) {
	status := &SiteStatus{
		URL:       url,
		LastCheck: time.Now(),
	}

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		status.Status = "DOWN"
		status.Error = err
	} else {
		defer resp.Body.Close()
		status.Code = resp.StatusCode
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			status.Status = "UP"
		} else {
			status.Status = "ERROR"
		}
	}

	m.mu.Lock()
	m.results[url] = status
	m.mu.Unlock()

	// Trigger alert if site is down
	if status.Status != "UP" && m.config.Alerting.Enabled {
		m.triggerAlert(status)
	}
}

func (m *Monitor) triggerAlert(status *SiteStatus) {
	// TODO: Implement alerting (email/Telegram)
	// This is where you would add code to send alerts
}

func (m *Monitor) printStatus() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Clear the terminal
	fmt.Print("\033[H\033[2J")

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"URL", "Status", "Code", "Last Check"})
	table.SetBorder(false)
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgGreenColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgGreenColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgGreenColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgGreenColor},
	)

	for _, status := range m.results {
		statusText := status.Status
		color := tablewriter.FgWhiteColor

		switch status.Status {
		case "UP":
			color = tablewriter.FgGreenColor
		case "DOWN":
			color = tablewriter.FgRedColor
		case "ERROR":
			color = tablewriter.FgYellowColor
		}

		code := "-"
		if status.Code != 0 {
			code = fmt.Sprintf("%d", status.Code)
		}

		table.Rich([]string{
			status.URL,
			statusText,
			code,
			status.LastCheck.Format("2006-01-02 15:04:05"),
		}, []tablewriter.Colors{
			{},
			{color},
			{color},
			{},
		})
	}

	table.Render()
	fmt.Println("\nPress Ctrl+C to stop monitoring...")
}
