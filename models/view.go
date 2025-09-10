package models

import "github.com/kova98/barelytics.api/data/models"

type View struct {
	URL           string `json:"url"`
	Referrer      string `json:"referrer"`
	UserAgent     string `json:"user_agent"`
	Target        string `json:"target,omitempty"`
	SessionID     string `json:"session_id"`
	Timestamp     string `json:"timestamp"`
	UserID        string `json:"user_id"`
	DeviceType    string `json:"device_type,omitempty"`
	DeviceOS      string `json:"device_os,omitempty"`
	DeviceBrowser string `json:"device_browser,omitempty"`
}

type GetStatsResponse struct {
	Previous models.Stats `json:"previous"`
	Current  models.Stats `json:"current"`
}
