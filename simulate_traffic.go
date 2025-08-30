package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	SessionID string `json:"session_id"`
	Type      string `json:"type"`
	URL       string `json:"url"`
	Referrer  string `json:"referrer"`
	UserAgent string `json:"user_agent"`
	Timestamp string `json:"timestamp"`
	UserID    string `json:"user_id"`
}

func main() {
	baseURL := "http://localhost:8080/event"

	urls := []string{
		"http://localhost:3000/",
		"http://localhost:3000/stats",
	}

	referrers := []string{
		"",
		"https://google.com",
		"https://github.com",
		"https://twitter.com",
		"http://localhost:3000/",
	}

	userAgents := []string{
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
	}

	now := time.Now()
	start := now.AddDate(0, -1, 0) // 1 month ago

	fmt.Printf("Simulating traffic from %s to %s\n", start.Format("2006-01-02"), now.Format("2006-01-02"))

	// Generate random sessions and users
	sessionCount := rand.Intn(50) + 20 // 20-70 sessions
	userCount := rand.Intn(30) + 10    // 10-40 users

	sessions := make([]string, sessionCount)
	users := make([]string, userCount)

	for i := range sessions {
		sessions[i] = uuid.New().String()
	}

	for i := range users {
		users[i] = uuid.New().String()
	}

	eventCount := 0

	// Generate events for each day
	for d := start; d.Before(now); d = d.AddDate(0, 0, 1) {
		dailyEvents := rand.Intn(100) + 50 // 50-150 events per day

		for i := 0; i < dailyEvents; i++ {
			// Random time during the day
			hour := rand.Intn(24)
			minute := rand.Intn(60)
			second := rand.Intn(60)
			eventTime := time.Date(d.Year(), d.Month(), d.Day(), hour, minute, second, 0, time.UTC)

			event := Event{
				SessionID: sessions[rand.Intn(len(sessions))],
				Type:      "page_view",
				URL:       urls[rand.Intn(len(urls))],
				Referrer:  referrers[rand.Intn(len(referrers))],
				UserAgent: userAgents[rand.Intn(len(userAgents))],
				Timestamp: eventTime.Format(time.RFC3339),
				UserID:    users[rand.Intn(len(users))],
			}

			if err := sendEvent(baseURL, event); err != nil {
				fmt.Printf("Error sending event: %v\n", err)
				continue
			}

			eventCount++
			if eventCount%100 == 0 {
				fmt.Printf("Sent %d events...\n", eventCount)
			}

			// Small delay to avoid overwhelming the server
			time.Sleep(10 * time.Millisecond)
		}
	}

	fmt.Printf("Simulation complete! Sent %d events\n", eventCount)
}

func sendEvent(baseURL string, event Event) error {
	jsonData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	resp, err := http.Post(baseURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("post request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}
