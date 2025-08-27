package models

type Stats struct {
	PageViews       int           `json:"pageViews" db:"page_views"`
	Visitors        int           `json:"visitors" db:"visitors"`
	Sessions        int           `json:"sessions" db:"sessions"`
	SessionDuration int           `json:"sessionDuration" db:"session_duration"`
	BounceRate      float64       `json:"bounceRate" db:"bounce_rate"`
	Sources         []StatsSource `json:"sources" `
	Paths           []StatsPath   `json:"paths" `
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
