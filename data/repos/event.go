package repos

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kova98/barelytics.api/data"
	datamodels "github.com/kova98/barelytics.api/data/models"
	"golang.org/x/sync/errgroup"
)

type EventRepo struct {
	db *sqlx.DB
}

func NewEventRepo(db *sqlx.DB) *EventRepo {
	return &EventRepo{db}
}

func (r *EventRepo) InsertEvent(user data.Event) (uuid.UUID, error) {
	query := `
		INSERT INTO events (id, session_id, url, domain, referrer, user_agent, timestamp, target, distinct_id, country, city,
		                   device_os, device_type, device_browser, type, name, client_id)
		VALUES (:id, :session_id, :url, :domain, :referrer, :user_agent, :timestamp, :target, :distinct_id, :country, :city,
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

func (r *EventRepo) GetStats(start, end, domain string, clientID uuid.UUID) (datamodels.Stats, error) {
	limit := 5
	var bounce []datamodels.StatsBounceRate
	var other []datamodels.StatsPageViewsVisitors
	var sessionDuration []datamodels.StatsSessionDuration
	var paths []datamodels.StatsPath
	var sources []datamodels.StatsSource
	var deviceTypes []datamodels.StatsDeviceType
	var operatingSystems []datamodels.StatsOperatingSystem
	var browsers []datamodels.StatsBrowser
	var countries []datamodels.StatsCountry
	var g errgroup.Group

	g.Go(func() error {
		var err error
		bounce, err = r.getBounceRates(start, end, domain, clientID)
		return err
	})
	g.Go(func() error {
		var err error
		other, err = r.getPageViewsVisitors(start, end, domain, clientID)
		return err
	})
	g.Go(func() error {
		var err error
		sessionDuration, err = r.getSessionDurations(start, end, domain, clientID)
		return err
	})
	g.Go(func() error {
		var err error
		paths, err = r.getTopPaths(start, end, domain, limit, clientID)
		return err
	})
	g.Go(func() error {
		var err error
		sources, err = r.getTopSources(start, end, domain, limit, clientID)
		return err
	})
	g.Go(func() error {
		var err error
		deviceTypes, err = r.getTopDeviceTypes(start, end, domain, limit, clientID)
		return err
	})
	g.Go(func() error {
		var err error
		operatingSystems, err = r.getTopOperatingSystems(start, end, domain, limit, clientID)
		return err
	})
	g.Go(func() error {
		var err error
		browsers, err = r.getTopBrowsers(start, end, domain, limit, clientID)
		return err
	})
	g.Go(func() error {
		var err error
		countries, err = r.getTopCountries(start, end, domain, limit, clientID)
		return err
	})

	if err := g.Wait(); err != nil {
		return datamodels.Stats{}, err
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

func (r *EventRepo) getTopPaths(start, end, domain string, limit int, clientID uuid.UUID) ([]datamodels.StatsPath, error) {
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
	  AND ($3 = '' OR domain = $3)
	  AND client_id = $5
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
	err := r.db.Select(&paths, query, start, end, domain, limit, clientID)
	if err != nil {
		return nil, fmt.Errorf("get top paths: %w", err)
	}

	if len(paths) == 0 {
		paths = []datamodels.StatsPath{}
	}

	return paths, nil
}

func (r *EventRepo) getTopSources(start, end, domain string, limit int, clientID uuid.UUID) ([]datamodels.StatsSource, error) {
	query := `
	  SELECT
		  CASE
			  WHEN referrer IS NULL OR referrer = '' THEN 'direct'
			  ELSE split_part(split_part(referrer, '://', 2), '/', 1)
		  END as source,
		  COUNT(*) as views
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR domain = $3)
	  AND client_id = $5
	  AND type = 'page_view'
	  GROUP BY source
	  ORDER BY views DESC
	  LIMIT $4
`
	var sources []datamodels.StatsSource
	err := r.db.Select(&sources, query, start, end, domain, limit, clientID)
	if err != nil {
		return nil, fmt.Errorf("get top sources: %w", err)
	}

	if len(sources) == 0 {
		sources = []datamodels.StatsSource{}
	}

	return sources, nil
}

func (r *EventRepo) GetDomains(clientID uuid.UUID) ([]string, error) {
	query := `
		SELECT DISTINCT domain
		FROM events
		WHERE domain IS NOT NULL AND domain <> ''
		AND client_id = $1
		ORDER BY domain
	`

	var domains []string
	err := r.db.Select(&domains, query, clientID)
	if err != nil {
		return nil, fmt.Errorf("get domains: %w", err)
	}

	return domains, nil
}

func (r *EventRepo) getTopDeviceTypes(start string, end string, domain string, limit int, clientID uuid.UUID) ([]datamodels.StatsDeviceType, error) {
	query := `
	  SELECT
		  COALESCE(device_type, 'unknown') as type,
		  COUNT(DISTINCT distinct_id) as visitors
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR domain = $3)
	  AND client_id = $5
	  AND type = 'page_view'
	  GROUP BY device_type
	  ORDER BY visitors DESC
	  LIMIT $4
	`

	var deviceTypes []datamodels.StatsDeviceType
	err := r.db.Select(&deviceTypes, query, start, end, domain, limit, clientID)
	if err != nil {
		return nil, fmt.Errorf("get top device types: %w", err)
	}

	if len(deviceTypes) == 0 {
		deviceTypes = []datamodels.StatsDeviceType{}
	}

	return deviceTypes, nil
}

func (r *EventRepo) getTopOperatingSystems(start string, end string, domain string, limit int, clientID uuid.UUID) ([]datamodels.StatsOperatingSystem, error) {
	query := `
	  SELECT
		  COALESCE(device_os, 'unknown') as os,
		  COUNT(DISTINCT distinct_id) as visitors
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR domain = $3)
	  AND client_id = $5
	  AND type = 'page_view'
	  GROUP BY device_os
	  ORDER BY visitors DESC
	  LIMIT $4
	`

	var operatingSystems []datamodels.StatsOperatingSystem
	err := r.db.Select(&operatingSystems, query, start, end, domain, limit, clientID)
	if err != nil {
		return nil, fmt.Errorf("get top operating systems: %w", err)
	}

	if len(operatingSystems) == 0 {
		operatingSystems = []datamodels.StatsOperatingSystem{}
	}

	return operatingSystems, nil
}

func (r *EventRepo) getTopBrowsers(start string, end string, domain string, limit int, clientID uuid.UUID) ([]datamodels.StatsBrowser, error) {
	query := `
	  SELECT
		  COALESCE(device_browser, 'unknown') as browser,
		  COUNT(DISTINCT distinct_id) as visitors
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR domain = $3)
	  AND client_id = $5
	  AND type = 'page_view'
	  GROUP BY device_browser
	  ORDER BY visitors DESC
	  LIMIT $4
	`

	var browsers []datamodels.StatsBrowser
	err := r.db.Select(&browsers, query, start, end, domain, limit, clientID)
	if err != nil {
		return nil, fmt.Errorf("get top browsers: %w", err)
	}

	if len(browsers) == 0 {
		browsers = []datamodels.StatsBrowser{}
	}

	return browsers, nil
}

func (r *EventRepo) getTopCountries(start string, end string, domain string, limit int, clientID uuid.UUID) ([]datamodels.StatsCountry, error) {
	query := `
	  SELECT
		  COALESCE(country, 'unknown') as country,
		  COUNT(DISTINCT distinct_id) as visitors
	  FROM events
	  WHERE timestamp BETWEEN $1 AND $2
	  AND ($3 = '' OR domain = $3)
	  AND client_id = $5
	  AND type = 'page_view'
	  GROUP BY country
	  ORDER BY visitors DESC
	  LIMIT $4
	`

	var countries []datamodels.StatsCountry
	err := r.db.Select(&countries, query, start, end, domain, limit, clientID)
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
		AND ($2 = '' OR domain = $2)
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

func (r *EventRepo) getSessionDurations(start string, end string, domain string, clientID uuid.UUID) ([]datamodels.StatsSessionDuration, error) {
	query := `
			WITH session_durations AS (
				SELECT
				  DATE(timestamp) as date,
				  session_id,
				  EXTRACT(EPOCH FROM (MAX(timestamp) - MIN(timestamp))) as duration_seconds
				FROM events
				WHERE timestamp BETWEEN $1 AND $2
				AND ($3 = '' OR domain = $3)
				AND client_id = $4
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
	var sessionDuration []datamodels.StatsSessionDuration
	if err := r.db.Select(&sessionDuration, query, start, end, domain, clientID); err != nil {
		return nil, fmt.Errorf("get session durations: %w", err)
	}

	return sessionDuration, nil
}

func (r *EventRepo) getBounceRates(start string, end string, domain string, clientID uuid.UUID) ([]datamodels.StatsBounceRate, error) {
	query := `
		  WITH daily_session_stats AS (
			SELECT
			  DATE(timestamp) as date,
			  session_id,
			  COUNT(*) as page_views
			FROM events
			WHERE timestamp BETWEEN $1 AND $2
			AND ($3 = '' OR domain = $3)
			AND client_id = $4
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
	var bounceRates []datamodels.StatsBounceRate
	if err := r.db.Select(&bounceRates, query, start, end, domain, clientID); err != nil {
		return nil, fmt.Errorf("get bounce rates: %w", err)
	}

	return bounceRates, nil
}

func (r *EventRepo) getPageViewsVisitors(start string, end string, domain string, clientID uuid.UUID) ([]datamodels.StatsPageViewsVisitors, error) {
	query := `
			SELECT
				DATE(timestamp) as date,
				COUNT(*) AS page_views,
				COUNT(DISTINCT distinct_id) AS visitors
			FROM events
			WHERE timestamp BETWEEN $1 AND $2
			AND ($3 = '' OR domain = $3)
			AND client_id = $4
			AND type = 'page_view'
			GROUP BY date
			ORDER BY date
		`
	var pageViewsVisitors []datamodels.StatsPageViewsVisitors
	if err := r.db.Select(&pageViewsVisitors, query, start, end, domain, clientID); err != nil {
		return nil, fmt.Errorf("get page views & visitors: %w", err)
	}

	return pageViewsVisitors, nil
}

func (r *EventRepo) AnyEventExists(id uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM events
			WHERE client_id = $1
		) AS exists
	`

	var exists bool
	err := r.db.Get(&exists, query, id)
	return exists, err
}
