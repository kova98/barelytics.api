package data

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type User struct {
	ID          uuid.UUID `db:"id"`
	Name        string    `db:"name"`
	DisplayName string    `db:"display_name"`
	Email       string    `db:"email"`
	Avatar      string    `db:"avatar"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

type Event struct {
	ID            uuid.UUID `db:"id"`
	SessionID     string    `db:"session_id"`
	URL           string    `db:"url"`
	Domain        string    `db:"domain"`
	Referrer      string    `db:"referrer"`
	UserAgent     string    `db:"user_agent"`
	Timestamp     time.Time `db:"timestamp"`
	Target        string    `db:"target"`
	DistinctID    uuid.UUID `db:"distinct_id"`
	Country       string    `db:"country"`
	City          string    `db:"city"`
	DeviceType    string    `db:"device_type"`
	DeviceOS      string    `db:"device_os"`
	DeviceBrowser string    `db:"device_browser"`
	Type          string    `db:"type"`
	Name          string    `db:"name"`
	ClientID      uuid.UUID `db:"client_id"`
}

type Goal struct {
	ID        uuid.UUID      `db:"id"`
	ClientID  uuid.UUID      `db:"client_id"`
	Name      string         `db:"name"`
	Domain    string         `db:"domain"`
	Events    pq.StringArray `db:"events"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt time.Time      `db:"updated_at"`
}

type Replay struct {
	ID         int       `db:"id"`
	SessionID  uuid.UUID `db:"session_id"`
	ClientID   uuid.UUID `db:"client_id"`
	DistinctID uuid.UUID `db:"distinct_id"`
	Timestamp  time.Time `db:"timestamp"`
	Country    string    `db:"country"`
	Browser    string    `db:"browser"`
	OS         string    `db:"os"`
	Device     string    `db:"device"`
}
