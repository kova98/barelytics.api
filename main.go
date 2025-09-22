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
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	config.LoadConfig()

	db, err := sqlx.Connect("postgres", config.Config.PostgresURL)
	if err != nil {
		slog.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}
	if err := data.RunMigrations(db.DB, embedMigrations); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	locDB, err := ip2location.OpenDB("./loc.BIN")
	if err != nil {
		slog.Error("failed to open IP2Location database", "error", err)
		os.Exit(1)
	}

	keycloakClient := gocloak.NewClient(config.Config.KeycloakURL)

	usersRepo := repos.NewUserRepo(db)
	viewRepo := repos.NewViewRepo(db)
	goalRepo := repos.NewGoalRepo(db)
	sessionRepo := repos.NewReplayRepo(db)

	users := handlers.NewUserHandler(usersRepo)
	view := handlers.NewViewHandler(viewRepo, locDB)
	auth = handlers.NewAuthHandler(keycloakClient)
	goal := handlers.NewGoalHandler(goalRepo)
	session := handlers.NewReplayHandler(sessionRepo)

	go auth.StartTokenTicker()

	mux := http.NewServeMux()
	mux.HandleFunc("OPTIONS /", cors)

	mux.HandleFunc("POST /event", public(view.PostView))
	mux.HandleFunc("GET /event/names", private(view.GetEventNames))
	mux.HandleFunc("GET /stats", private(view.GetStats))
	mux.HandleFunc("GET /domains", private(view.GetDomains))
	mux.HandleFunc("POST /users/init", private(users.InitializeUser))

	mux.HandleFunc("POST /goals", private(goal.CreateGoal))
	mux.HandleFunc("GET /goals", private(goal.GetGoals))
	mux.HandleFunc("GET /goals/data", private(goal.GetGoalsData))
	mux.HandleFunc("GET /goals/{id}", private(goal.GetGoal))
	mux.HandleFunc("GET /goals/{id}/data", private(goal.GetGoalData))
	mux.HandleFunc("PUT /goals/{id}", private(goal.UpdateGoal))
	mux.HandleFunc("DELETE /goals/{id}", private(goal.DeleteGoal))

	mux.HandleFunc("POST /replays", public(session.CreateReplay))
	mux.HandleFunc("GET /replays", private(session.GetSessions))
	mux.HandleFunc("GET /replays/{id}/data", private(session.GetReplayData))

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
	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		slog.Error("failed to start server", "error", err)
	}
}

func cors(w http.ResponseWriter, r *http.Request) {
	//origin := r.Header.Get("Origin")
	//if origin == "" {
	//	return
	//}
	//
	//var allowed = map[string]bool{
	//	"http://localhost:3000":     true,
	//	"https://app.barelytics.io": true,
	//}
	//
	//if !allowed[origin] {
	//	slog.Warn("CORS request from unallowed origin", "origin", origin, "allowed", allowed)
	//	return
	//}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func private(handler handlers.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cors(w, r)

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
		cors(w, r)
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
