package models

type Stats struct {
	Days    []StatsDay    `json:"days" `
	Sources []StatsSource `json:"sources" `
	Paths   []StatsPath   `json:"paths" `
}

type StatsDay struct {
	Date            string  `json:"date" db:"date"`
	PageViews       int     `json:"pageViews" db:"page_views"`
	Visitors        int     `json:"visitors" db:"visitors"`
	Sessions        int     `json:"sessions" db:"sessions"`
	SessionDuration int     `json:"sessionDuration" db:"session_duration"`
	BounceRate      float64 `json:"bounceRate" db:"bounce_rate"`
}

type StatsSource struct {
	Source string `json:"source"`
	Views  int    `json:"views"`
}

type StatsPath struct {
	Path       string  `json:"path"`
	Views      int     `json:"views"`
	BounceRate float64 `json:"bounceRate" db:"bounce_rate"`
}
