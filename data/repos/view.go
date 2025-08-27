package repos

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/kova98/barelytics.api/data"
	datamodels "github.com/kova98/barelytics.api/data/models"
)

type ViewRepo struct {
	db *sqlx.DB
}

func NewViewRepo(db *sqlx.DB) *ViewRepo {
	return &ViewRepo{db}
}

func (r *ViewRepo) InsertView(user data.View) (uuid.UUID, error) {
	query := `
		INSERT INTO views (id, session_id, url, referrer, user_agent, timestamp, target, user_id) 
		VALUES (:id, :session_id, :url, :referrer, :user_agent, :timestamp, :target, :user_id)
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

func (r *ViewRepo) GetStats() (datamodels.Stats, error) {
	// TODO: date range
	start := "2025-08-20"
	end := "2025-08-30"
	bounceQuery := `
		WITH session_stats AS (
			SELECT
				session_id,
				COUNT(*) as page_views
		  FROM views
		  WHERE timestamp BETWEEN $1 AND $2
		  GROUP BY session_id
		),
		bounce_stats AS (
		  SELECT
			  COUNT(*) as total_sessions,
			  COUNT(*) FILTER (WHERE page_views = 1) as bounce_sessions
		  FROM session_stats
		)
		SELECT
		  total_sessions,
		  (bounce_sessions::float / total_sessions * 100) as bounce_rate
		FROM bounce_stats
    `

	var bounce struct {
		TotalSessions int     `db:"total_sessions"`
		BounceRate    float64 `db:"bounce_rate"`
	}
	err := r.db.Get(&bounce, bounceQuery, start, end)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get bounce rate: %w", err)
	}

	var other struct {
		PageViews int `db:"page_views"`
		Visitors  int `db:"visitors"`
	}

	query := `
		SELECT 
			COUNT(*) AS page_views,
			COUNT(DISTINCT user_id) AS visitors
		FROM views
	`

	err = r.db.Get(&other, query)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get stats: %w", err)
	}

	var sessionDuration int
	query = `
		WITH session_durations AS (
			SELECT
			  session_id,
			  EXTRACT(EPOCH FROM (MAX(timestamp) - MIN(timestamp))) as duration_seconds
			FROM views
			GROUP BY session_id
	    )
	    SELECT ROUND(AVG(duration_seconds)) as avg_duration_seconds
	    FROM session_durations;
	`
	err = r.db.Get(&sessionDuration, query)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get session duration: %w", err)
	}

	// TODO: date range
	query = "SELECT url FROM views"
	var urls []string
	err = r.db.Select(&urls, query)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get urls: %w", err)
	}

	paths, err := r.getTopPaths(5)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get top paths: %w", err)
	}

	sources, err := r.getTopSources(5)
	if err != nil {
		return datamodels.Stats{}, fmt.Errorf("get top sources: %w", err)
	}

	stats := datamodels.Stats{
		PageViews:       other.PageViews,
		Visitors:        other.Visitors,
		Sessions:        bounce.TotalSessions,
		SessionDuration: sessionDuration,
		BounceRate:      bounce.BounceRate,
		Sources:         sources,
		Paths:           paths,
	}

	return stats, nil
}

func (r *ViewRepo) getTopPaths(limit int) ([]datamodels.StatsPath, error) {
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
      FROM views
      WHERE timestamp > NOW() - INTERVAL '1 week'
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
  LIMIT $1
	`

	var paths []datamodels.StatsPath
	err := r.db.Select(&paths, query, limit)
	if err != nil {
		return nil, fmt.Errorf("get top paths: %w", err)
	}

	return paths, nil
}

func (r *ViewRepo) getTopSources(i int) ([]datamodels.StatsSource, error) {
	query := `
	  SELECT
		  CASE
			  WHEN referrer IS NULL OR referrer = '' THEN 'direct'
			  ELSE split_part(split_part(referrer, '://', 2), '/', 1)
		  END as source,
		  COUNT(*) as views
	  FROM views
	  WHERE timestamp > NOW() - INTERVAL '1 week'
	  GROUP BY source
	  ORDER BY views DESC
	  LIMIT $1
`
	var sources []datamodels.StatsSource
	err := r.db.Select(&sources, query, i)
	if err != nil {
		return nil, fmt.Errorf("get top sources: %w", err)
	}
	return sources, nil
}
