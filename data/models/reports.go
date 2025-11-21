package models

type Stats struct {
	Days           []StatsDay             `json:"days" `
	Sources        []StatsSource          `json:"sources" `
	Paths          []StatsPath            `json:"paths" `
	DeviceTypes    []StatsDeviceType      `json:"deviceTypes" `
	DeviceOS       []StatsOperatingSystem `json:"deviceOS"`
	DeviceBrowsers []StatsBrowser         `json:"deviceBrowsers"`
	Countries      []StatsCountry         `json:"countries"`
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

type StatsDeviceType struct {
	Type     string `json:"type"`
	Visitors int    `json:"visitors"`
}

type StatsOperatingSystem struct {
	OS       string `json:"os"`
	Visitors int    `json:"visitors"`
}

type StatsBrowser struct {
	Browser  string `json:"browser"`
	Visitors int    `json:"visitors"`
}

type StatsCountry struct {
	Country  string `json:"country"`
	Visitors int    `json:"visitors"`
}

type StatsBounceRate struct {
	Date          string  `db:"date"`
	TotalSessions int     `db:"total_sessions"`
	BounceRate    float64 `db:"bounce_rate"`
}

type StatsPageViewsVisitors struct {
	Date      string `db:"date"`
	PageViews int    `db:"page_views"`
	Visitors  int    `db:"visitors"`
}

type StatsSessionDuration struct {
	Date     string `db:"date"`
	Duration int    `db:"avg_duration_seconds"`
}
