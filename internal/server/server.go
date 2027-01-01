package server

import (
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"splunk-ticketing/internal/app"
	"splunk-ticketing/web"
)

// Run starts the local ticketing server. Configuration comes from TICKETS_DIR,
// CTF_CONTENT_DIR, HOST, and PORT environment variables.
func Run() error {
	cfg, err := app.LoadConfig()
	if err != nil {
		return err
	}
	a := app.New(cfg)

	if cfg.TicketsRepo == "" {
		log.Printf("WARNING: auto-commit disabled for tickets dir %s: no git repo found (%s)", cfg.TicketsDir, cfg.TicketsRepoErr)
	} else {
		log.Printf("Tickets dir: %s", cfg.TicketsDir)
		log.Printf("Tickets git repo: %s", cfg.TicketsRepo)
	}

	hydrated := true
	if err := a.HydrateFromPortfolio(); err != nil {
		hydrated = false
		log.Printf("WARNING: could not restore ticket data from portfolio: %v", err)
	} else {
		log.Printf("Ticket data hydrated from portfolio: %s", cfg.PortfolioDir)
	}
	if !hydrated {
		log.Printf("WARNING: portfolio auto-sync skipped to avoid removing data in %s", cfg.PortfolioDir)
	} else if warn := a.SyncPortfolioNow("sync portfolio"); warn != "" {
		log.Printf("WARNING: portfolio auto-sync: %s", warn)
	} else if cfg.PortfolioDir != "" {
		log.Printf("Portfolio writeups ready: %s", cfg.PortfolioDir)
	}

	if err := a.CTFError(); err != nil {
		log.Printf("WARNING: CTF mode disabled: %v", err)
	} else if questions, maxScore, ok := a.CTFSummary(); ok {
		log.Printf("CTF content: %s (%d questions, max %d pts)", cfg.CTFContentDir, questions, maxScore)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	host := strings.TrimSpace(os.Getenv("HOST"))
	if host == "" {
		host = "127.0.0.1"
	}
	addr := net.JoinHostPort(host, port)
	webDir := strings.TrimSpace(os.Getenv("WEB_DIR"))
	if webDir != "" {
		if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
			return fmt.Errorf("WEB_DIR %s: %w", webDir, err)
		}
		log.Printf("Serving UI from disk: %s (no-store, for development)", webDir)
	}
	log.Printf("Ticketing running at http://%s (tickets: %s)", addr, cfg.TicketsDir)
	return http.ListenAndServe(addr, NewWithWebDir(a, webDir))
}

// Server adapts HTTP requests to the app.
type Server struct {
	app *app.App
}

// New returns the HTTP handler for the UI, embedded assets, screenshot files, and API.
func New(a *app.App) http.Handler {
	return NewWithWebDir(a, os.Getenv("WEB_DIR"))
}

// NewWithWebDir returns the HTTP handler serving the UI from webDir on disk
// when it is non-empty (development mode; changes show on refresh without a
// rebuild). When webDir is empty, the embedded production assets are used.
func NewWithWebDir(a *app.App, webDir string) http.Handler {
	webDir = strings.TrimSpace(webDir)
	var assets http.Handler
	if webDir != "" {
		assets = noStore(http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(webDir, "assets")))))
	} else {
		assetFS, err := fs.Sub(web.Assets, "assets")
		if err != nil {
			panic(fmt.Errorf("resolve embedded assets: %w", err))
		}
		assets = http.StripPrefix("/assets/", http.FileServer(http.FS(assetFS)))
	}
	s := &Server{app: a}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", s.api)
	mux.Handle("/assets/", assets)
	mux.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.Split(strings.TrimPrefix(r.URL.Path, "/files/"), "/")
		if len(p) < 4 || p[len(p)-2] != "screenshots" {
			http.NotFound(w, r)
			return
		}
		key := strings.Join(p[:len(p)-2], "/")
		path, ok := s.app.ScreenshotFile(key, p[len(p)-1])
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, path)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if webDir != "" {
			page, err := os.ReadFile(filepath.Join(webDir, "index.html"))
			if err != nil {
				http.Error(w, "read index.html: "+err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(page)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(web.IndexHTML)
	})
	return guard(mux)
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, _, _ := net.SplitHostPort(r.Host)
		if h != "localhost" && h != "127.0.0.1" {
			http.Error(w, "forbidden", 403)
			return
		}
		if r.Method == "POST" && r.Header.Get("X-Requested-With") != "ticketing" {
			http.Error(w, "forbidden", 403)
			return
		}
		next.ServeHTTP(w, r)
	})
}
