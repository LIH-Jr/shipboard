// Shipboard: every deploy, one board.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/LIH-Jr/shipboard/internal/api"
	"github.com/LIH-Jr/shipboard/internal/demo"
	"github.com/LIH-Jr/shipboard/internal/github"
	"github.com/LIH-Jr/shipboard/internal/store"
	"github.com/LIH-Jr/shipboard/internal/web"
)

func main() {
	// The image has no shell or curl, so the binary checks itself.
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		slog.Error("shipboard stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	demoMode := os.Getenv("DEMO") == "1"
	dbPath := env("DB_PATH", "shipboard.db")
	if demoMode {
		dbPath = ":memory:" // made-up data never touches disk
	}
	db, err := store.Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	deploy, err := regexp.Compile("(?i)" + env("DEPLOY_PATTERN", "deploy|release"))
	if err != nil {
		return err
	}

	srv := &api.Server{
		Store:         db,
		Hub:           api.NewHub(),
		IsDeploy:      func(r store.Run) bool { return deploy.MatchString(r.Workflow) },
		WebhookSecret: os.Getenv("WEBHOOK_SECRET"),
		Demo:          demoMode,
		UI:            web.FS(),
	}

	// Where runs come from: made-up data, or real repos.
	if srv.Demo {
		go demo.Run(ctx, srv.Ingest)
	} else if repos := list(os.Getenv("REPOS")); len(repos) > 0 {
		every, err := time.ParseDuration(env("POLL_INTERVAL", "2m"))
		if err != nil {
			return err
		}
		go github.NewClient(os.Getenv("GITHUB_TOKEN")).Poll(ctx, repos, every, srv.Ingest)
	}

	httpSrv := &http.Server{
		Addr:              env("ADDR", ":8080"),
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx }, // ends live streams on shutdown
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpSrv.Shutdown(shutdown)
	}()

	slog.Info("shipboard up", "addr", httpSrv.Addr, "demo", srv.Demo)
	if err := httpSrv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func healthcheck() int {
	_, port, _ := net.SplitHostPort(env("ADDR", ":8080"))
	c := http.Client{Timeout: 2 * time.Second}
	res, err := c.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil || res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func list(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
