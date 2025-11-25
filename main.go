package main

import (
	"context"
	"embed"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Nerzal/gocloak/v13"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/ip2location/ip2location-go/v9"
	"github.com/jmoiron/sqlx"
	_ "github.com/joho/godotenv/autoload"
	"github.com/kova98/barelytics.api/config"
	"github.com/kova98/barelytics.api/data"
	"github.com/kova98/barelytics.api/data/repos"
	"github.com/kova98/barelytics.api/handlers"
	_ "github.com/lib/pq"
)

var (
	auth           *handlers.AuthHandler
	UserContextKey = "user"
)

//go:embed data/migrations/*.sql
var embedMigrations embed.FS

func main() {
	config.LoadConfig()

	opts := slog.HandlerOptions{Level: config.Config.LogLevel}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &opts))
	slog.SetDefault(logger)

	db, err := sqlx.Connect("postgres", config.Config.PostgresURL)
	if err != nil {
		slog.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}

	db.SetMaxOpenConns(90)                 // Max 90 connections (under Postgres limit of 100)
	db.SetMaxIdleConns(25)                 // Keep 25 idle connections ready
	db.SetConnMaxLifetime(5 * time.Minute) // Recycle connections every 5 minutes
	db.SetConnMaxIdleTime(1 * time.Minute) // Close idle connections after 1 minute
	if err := data.RunMigrations(db.DB, embedMigrations); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	locDB, err := ip2location.OpenDB("./loc.BIN")
	if err != nil {
		slog.Error("failed to open IP2Location database", "error", err)
		os.Exit(1)
	}

	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String("eu-central-1"),
		Endpoint:         aws.String(config.Config.StorageURL),
		S3ForcePathStyle: aws.Bool(true),
		Credentials:      credentials.NewStaticCredentials(config.Config.StorageID, config.Config.StorageSecret, ""),
	})
	if err != nil {
		slog.Error("Failed to create S3 replay", "error", err)
		os.Exit(1)
	}
	s3 := s3.New(sess)

	keycloakClient := gocloak.NewClient(config.Config.KeycloakURL)

	usersRepo := repos.NewUserRepo(db)
	eventRepo := repos.NewEventRepo(db)
	goalRepo := repos.NewGoalRepo(db)
	replayRepo := repos.NewReplayRepo(db)

	users := handlers.NewUserHandler(usersRepo)
	event := handlers.NewEventHandler(eventRepo, locDB)
	auth = handlers.NewAuthHandler(keycloakClient)
	goal := handlers.NewGoalHandler(goalRepo)
	replay := handlers.NewReplayHandler(replayRepo, s3)
	ingest := handlers.NewIngestHandler(locDB, event, replay)
	demo := handlers.NewDemoHandler(eventRepo, goalRepo, replayRepo, s3)
	onboarding := handlers.NewOnboardingHandler(eventRepo)

	go auth.StartTokenTicker()

	mux := http.NewServeMux()

	// public
	mux.HandleFunc("POST /i", public(ingest.Ingest))
	// 	 demo endpoints
	mux.HandleFunc("GET /demo/stats", public(demo.GetStats))
	mux.HandleFunc("GET /demo/domains", public(demo.GetDomains))
	mux.HandleFunc("GET /demo/goals", public(demo.GetGoals))
	mux.HandleFunc("GET /demo/goals/data", public(demo.GetGoalsData))
	mux.HandleFunc("GET /demo/goals/{goalId}", public(demo.GetGoal))
	mux.HandleFunc("GET /demo/goals/{goalId}/data", public(demo.GetGoalData))
	mux.HandleFunc("GET /demo/replays", public(demo.GetReplays))
	mux.HandleFunc("GET /demo/replays/ended-at-event", public(demo.GetReplayEndedAtEvent))
	mux.HandleFunc("GET /demo/replays/{id}/data", public(demo.GetReplayData))

	// private
	mux.HandleFunc("GET /event/names", private(event.GetEventNames))
	mux.HandleFunc("GET /stats", private(event.GetStats))
	mux.HandleFunc("GET /domains", private(event.GetDomains))
	mux.HandleFunc("POST /users/init", private(users.InitializeUser))

	mux.HandleFunc("POST /goals", private(goal.CreateGoal))
	mux.HandleFunc("GET /goals", private(goal.GetGoals))
	mux.HandleFunc("GET /goals/data", private(goal.GetGoalsData))
	mux.HandleFunc("GET /goals/{id}", private(goal.GetGoal))
	mux.HandleFunc("GET /goals/{id}/data", private(goal.GetGoalData))
	mux.HandleFunc("PUT /goals/{id}", private(goal.UpdateGoal))
	mux.HandleFunc("DELETE /goals/{id}", private(goal.DeleteGoal))

	mux.HandleFunc("GET /replays", private(replay.GetReplays))
	mux.HandleFunc("GET /replays/{id}/data", private(replay.GetReplayData))
	mux.HandleFunc("GET /replays/ended-at-event", private(replay.GetReplayEndedAtEvent))

	mux.HandleFunc("GET /onboarding/event", private(onboarding.CheckEventOnboarding))

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	go func() {
		<-sigCh
		slog.Info("Shutting down...")
		if err := db.Close(); err != nil {
			slog.Error("failed to close database connection", "error", err)
		}
		os.Exit(0)
	}()

	slog.Info("Starting server on port 8080")
	err = http.ListenAndServe(":8080", withCORS(mux))
	if err != nil {
		slog.Error("failed to start server", "error", err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, x-api-key")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func private(handler handlers.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		keyHeader := r.Header.Get("x-api-key")
		authHeader := r.Header.Get("Authorization")
		result := auth.GetUser(r.Context(), keyHeader, authHeader)
		if result.Code != http.StatusOK {
			writeResult(w, result)
			return
		}

		user := result.Body.(data.User)
		ctx := context.WithValue(r.Context(), UserContextKey, user)

		public(handler)(w, r.WithContext(ctx))
	}
}

func public(handler handlers.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ts := time.Now()
		res := handler(w, r)
		elapsedMs := time.Since(ts).Milliseconds()
		slog.Info("req", "method", r.Method, "path", r.URL.Path, "code", res.Code, "elapsed", elapsedMs)
		writeResult(w, res)
	}
}

func writeResult(w http.ResponseWriter, res handlers.Result) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Code)
	if res.Body != nil {
		if err := json.NewEncoder(w).Encode(res.Body); err != nil {
			slog.Error("failed to encode response", "error", err)
		}
	}
	if res.Code == http.StatusInternalServerError {
		slog.Error("internal error", "error", res.Error.Error())
	}
}
