package repos

import (
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kova98/barelytics.api/data"
	datamodels "github.com/kova98/barelytics.api/data/models"
)

type EventRepo struct {
	db *sqlx.DB
}

func NewEventRepo(db *sqlx.DB) *EventRepo {
	return &EventRepo{db}
}

func (r *EventRepo) InsertEvent(user data.Event) (uuid.UUID, error) {
	query := `
		INSERT INTO events (id, session_id, url, referrer, user_agent, timestamp, target, distinct_id, country, city, 
		                   device_os, device_type, device_browser, type, name, client_id)
		VALUES (:id, :session_id, :url, :referrer, :user_agent, :timestamp, :target, :distinct_id, :country, :city, 
		        :device_os, :device_type, :device_browser, :type, :name, :client_id)
		RETURNING id`

	rows, err := r.db.NamedQuery(query, user)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert view: %w", err)
	}
	defer rows.Close()

	var id uuid.UUID
	if rows.Next() {
		err = rows.Scan(&id)
		if err != nil {
			return uuid.Nil, fmt.Errorf("scan returned id: %w", err)
		}
	}

	return id, nil
}

func (r *EventRepo) GetStats(start, end, domain string) (datamodels.Stats, error) {
	bounceQuery := `
	  WITH daily_session_stats AS (
		SELECT
		  DATE(timestamp) as date,
		  session_id,
		  COUNT(*) as page_views
		FROM events
		WHERE timestamp BETWEEN $1 AND $2
		AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
		AND type = 'page_view'
		GROUP BY DATE(timestamp), session_id
	  ),
	  daily_bounce_stats AS (
		SELECT
		  date,
		  COUNT(*) as total_sessions,
		  COUNT(*) FILTER (WHERE page_views = 1) as bounce_sessions
		FROM daily_session_stats
		GROUP BY date
	  )
	  SELECT
		date,
		total_sessions,
		(CASE
		  WHEN total_sessions = 0 THEN 0.0
		  ELSE (bounce_sessions::float / total_sessions * 100)
		END) as bounce_rate
	  FROM daily_bounce_stats
	  ORDER BY date
    `

	var bounce []struct {
		Date          string  `db:"date"`
		TotalSessions int     `db:"total_sessions"`
		BounceRate    float64 `db:"bounce_rate"`
	}
	err := r.db.Select(&bounce, bounceQuery, start, end, domain)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get bounce rate: %w", err)
	}

	var other []struct {
		Date      string `db:"date"`
		PageViews int    `db:"page_views"`
		Visitors  int    `db:"visitors"`
	}

	query := `
		SELECT 
		    DATE(timestamp) as date,
			COUNT(*) AS page_views,
			COUNT(DISTINCT distinct_id) AS visitors
		FROM events
		WHERE timestamp BETWEEN $1 AND $2
		AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
		AND type = 'page_view'
		GROUP BY date
		ORDER BY date
	`

	err = r.db.Select(&other, query, start, end, domain)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get stats: %w", err)
	}

	var sessionDuration []struct {
		Date     string `db:"date"`
		Duration int    `db:"avg_duration_seconds"`
	}
	query = `
		WITH session_durations AS (
			SELECT
			  DATE(timestamp) as date,
			  session_id,
			  EXTRACT(EPOCH FROM (MAX(timestamp) - MIN(timestamp))) as duration_seconds
			FROM events
			WHERE timestamp BETWEEN $1 AND $2
			AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
			AND type = 'page_view'
			GROUP BY date, session_id
	    )
	    SELECT 
			date,
			COALESCE(ROUND(AVG(duration_seconds)), 0) as avg_duration_seconds
	    FROM session_durations
		GROUP BY date
		ORDER BY date
	`
	err = r.db.Select(&sessionDuration, query, start, end, domain)
	if err != nil {
		slog.Error("get session duration", "start", start, "end", end)
		return datamodels.Stats{}, fmt.Errorf("get session duration: %w", err)
	}

	limit := 5

	paths, err := r.getTopPaths(start, end, domain, limit)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get top paths: %w", err)
	}

	sources, err := r.getTopSources(start, end, domain, limit)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get top sources: %w", err)
	}

	deviceTypes, err := r.getTopDeviceTypes(start, end, domain, limit)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get top device types: %w", err)
	}

	operatingSystems, err := r.getTopOperatingSystems(start, end, domain, limit)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get top operating systems: %w", err)
	}

	browsers, err := r.getTopBrowsers(start, end, domain, limit)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get top browsers: %w", err)
	}

	countries, err := r.getTopCountries(start, end, domain, limit)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get top countries: %w", err)
	}

	dayStats := make([]datamodels.StatsDay, len(bounce))

	for i := range bounce {
		dayStats[i] = datamodels.StatsDay{
			Date:            bounce[i].Date,
			PageViews:       other[i].PageViews,
			Visitors:        other[i].Visitors,
			Sessions:        bounce[i].TotalSessions,
			SessionDuration: sessionDuration[i].Duration,
			BounceRate:      bounce[i].BounceRate,
		}
	}

	stats := datamodels.Stats{
		Days:           dayStats,
		Paths:          paths,
		Sources:        sources,
		DeviceTypes:    deviceTypes,
		DeviceOS:       operatingSystems,
		DeviceBrowsers: browsers,
		Countries:      countries,
	}

	return stats, nil
}

func (r *EventRepo) getTopPaths(start, end, domain string, limit int) ([]datamodels.StatsPath, error) {
	query := `
  WITH path_sessions AS (
      SELECT
          CASE
              WHEN url ~ '^https?://' THEN
                  rtrim(substring(url from '^https?://[^/]+(/[^?#]*)'), '/')
              ELSE rtrim(url, '/')
          END as path,
          session_id,
          COUNT(*) as page_views
      FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
	  AND type = 'page_view'
      GROUP BY path, session_id
  )
  SELECT
      CASE
          WHEN path = '' THEN '/'
          ELSE path
      END as path,
      SUM(page_views) as views,
      ROUND((COUNT(*) FILTER (WHERE page_views = 1)::numeric / COUNT(*) * 100), 2) as bounce_rate
  FROM path_sessions
  GROUP BY path
  ORDER BY views DESC
  LIMIT $4
	`

	var paths []datamodels.StatsPath
	err := r.db.Select(&paths, query, start, end, domain, limit)
	if err != nil {
		return nil, fmt.Errorf("get top paths: %w", err)
	}

	if len(paths) == 0 {
		paths = []datamodels.StatsPath{}
	}

	return paths, nil
}

func (r *EventRepo) getTopSources(start, end, domain string, limit int) ([]datamodels.StatsSource, error) {
	query := `
	  SELECT
		  CASE
			  WHEN referrer IS NULL OR referrer = '' THEN 'direct'
			  ELSE split_part(split_part(referrer, '://', 2), '/', 1)
		  END as source,
		  COUNT(*) as views
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
	  AND type = 'page_view'
	  GROUP BY source
	  ORDER BY views DESC
	  LIMIT $4
`
	var sources []datamodels.StatsSource
	err := r.db.Select(&sources, query, start, end, domain, limit)
	if err != nil {
		return nil, fmt.Errorf("get top sources: %w", err)
	}

	if len(sources) == 0 {
		sources = []datamodels.StatsSource{}
	}

	return sources, nil
}

func (r *EventRepo) GetDomains() ([]string, error) {
	query := `
		SELECT DISTINCT split_part(split_part(url, '://', 2), '/', 1) as domain
		FROM events
		WHERE url IS NOT NULL AND url <> ''
		ORDER BY domain
	`

	var domains []string
	err := r.db.Select(&domains, query)
	if err != nil {
		return nil, fmt.Errorf("get domains: %w", err)
	}

	return domains, nil
}

func (r *EventRepo) getTopDeviceTypes(start string, end string, domain string, limit int) ([]datamodels.StatsDeviceType, error) {
	query := `
	  SELECT
		  COALESCE(device_type, 'unknown') as type,
		  COUNT(DISTINCT distinct_id) as visitors
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
	  AND type = 'page_view'
	  GROUP BY device_type
	  ORDER BY visitors DESC
	  LIMIT $4
	`

	var deviceTypes []datamodels.StatsDeviceType
	err := r.db.Select(&deviceTypes, query, start, end, domain, limit)
	if err != nil {
		return nil, fmt.Errorf("get top device types: %w", err)
	}

	if len(deviceTypes) == 0 {
		deviceTypes = []datamodels.StatsDeviceType{}
	}

	return deviceTypes, nil
}

func (r *EventRepo) getTopOperatingSystems(start string, end string, domain string, limit int) ([]datamodels.StatsOperatingSystem, error) {
	query := `
	  SELECT
		  COALESCE(device_os, 'unknown') as os,
		  COUNT(DISTINCT distinct_id) as visitors
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
	  AND type = 'page_view'
	  GROUP BY device_os
	  ORDER BY visitors DESC
	  LIMIT $4
	`

	var operatingSystems []datamodels.StatsOperatingSystem
	err := r.db.Select(&operatingSystems, query, start, end, domain, limit)
	if err != nil {
		return nil, fmt.Errorf("get top operating systems: %w", err)
	}

	if len(operatingSystems) == 0 {
		operatingSystems = []datamodels.StatsOperatingSystem{}
	}

	return operatingSystems, nil
}

func (r *EventRepo) getTopBrowsers(start string, end string, domain string, limit int) ([]datamodels.StatsBrowser, error) {
	query := `
	  SELECT
		  COALESCE(device_browser, 'unknown') as browser,
		  COUNT(DISTINCT distinct_id) as visitors
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
	  AND type = 'page_view'
	  GROUP BY device_browser
	  ORDER BY visitors DESC
	  LIMIT $4
	`

	var browsers []datamodels.StatsBrowser
	err := r.db.Select(&browsers, query, start, end, domain, limit)
	if err != nil {
		return nil, fmt.Errorf("get top browsers: %w", err)
	}

	if len(browsers) == 0 {
		browsers = []datamodels.StatsBrowser{}
	}

	return browsers, nil
}

func (r *EventRepo) getTopCountries(start string, end string, domain string, limit int) ([]datamodels.StatsCountry, error) {
	query := `
	  SELECT
		  COALESCE(country, 'unknown') as country,
		  COUNT(DISTINCT distinct_id) as visitors
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $3)
	  AND type = 'page_view'
	  GROUP BY country
	  ORDER BY visitors DESC
	  LIMIT $4
	`

	var countries []datamodels.StatsCountry
	err := r.db.Select(&countries, query, start, end, domain, limit)
	if err != nil {
		return nil, fmt.Errorf("get top countries: %w", err)
	}

	if len(countries) == 0 {
		countries = []datamodels.StatsCountry{}
	}

	return countries, nil
}

func (r *EventRepo) GetEventNames(id uuid.UUID, domain string) ([]string, error) {
	query := `
		SELECT DISTINCT name
		FROM events
		WHERE client_id = $1
		AND name IS NOT NULL AND name != ''
		AND ($2 = '' OR split_part(split_part(url, '://', 2), '/', 1) = $2)
		AND type = 'custom'
		ORDER BY name
	`

	var names []string
	err := r.db.Select(&names, query, id, domain)
	if err != nil {
		return nil, fmt.Errorf("get event names: %w", err)
	}

	if len(names) == 0 {
		names = []string{}
	}

	return names, nil
}
