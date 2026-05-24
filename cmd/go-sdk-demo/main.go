package main

import (
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	sdklogger "github.com/scribd/go-sdk/pkg/logger"
	sdkmiddleware "github.com/scribd/go-sdk/pkg/middleware"
)

var (
	// Logger is SDK-powered application logger.
	Logger sdklogger.Logger

	// Version is set at build time via -ldflags.
	Version string

	//go:embed index.html
	indexHTML string
)

const DB_FILE = "go-sdk-demo.db"

type Guest struct {
	gorm.Model
	Name string
}

// pageData holds data passed to the HTML template.
type pageData struct {
	Guests     []Guest
	TotalCount int
	Flash      string
	FlashClass string
}

func newCookie(name, value string) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

func main() {
	loggerConfig, err := sdklogger.NewConfig()
	if err != nil {
		log.Fatalf("Failed to initialize SDK logger configuration: %s", err.Error())
	}

	Logger, err = sdklogger.NewBuilder(loggerConfig).Build()
	if err != nil {
		log.Fatalf("Failed to load SDK logger: %s", err.Error())
	}

	Logger.Infof("SDK logger configuration initialized successfully.")
	Logger.Infof("Application version: %s", Version)

	// Connect to SQLite database
	db, err := gorm.Open(sqlite.Open(DB_FILE), &gorm.Config{})
	if err != nil {
		Logger.Panicf("failed to connect database: %s", err.Error())
	}

	if err := db.AutoMigrate(&Guest{}); err != nil {
		Logger.Panicf("failed to migrate database: %s", err.Error())
	}

	tmpl := template.Must(template.New("index.html").Parse(indexHTML))

	// SDK logging middleware
	loggingMiddleware := sdkmiddleware.NewLoggingMiddleware(Logger)

	// Router
	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}).Methods("GET")

	// Guest book routes
	r.HandleFunc("/", handleIndex(db, tmpl)).Methods("GET")
	r.HandleFunc("/sign", handleSign(db)).Methods("POST")

	// Mount middleware
	handler := loggingMiddleware.Handler(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Listen on all interfaces
	addr := "0.0.0.0:" + port

	// Server with timeouts
	server := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		Logger.Infof("Shutting down server on %s...", addr)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			Logger.Errorf("Server shutdown error: %s", err.Error())
		}
	}()

	Logger.Infof("Listening on %s", addr)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		Logger.Panicf("server failed: %s", err.Error())
	}

	Logger.Infof("Server stopped.")
}

func handleIndex(db *gorm.DB, tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var total int64
		db.Model(&Guest{}).Count(&total)

		var guests []Guest
		db.Order("created_at DESC").Limit(10).Find(&guests)

		data := pageData{
			Guests:     guests,
			TotalCount: int(total),
		}

		// Pull flash from cookie if present
		if cookie, err := r.Cookie("flash"); err == nil {
			data.Flash = cookie.Value
			data.FlashClass = "success"
		}
		if cookie, err := r.Cookie("flash_error"); err == nil {
			data.Flash = cookie.Value
			data.FlashClass = "error"
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			Logger.Errorf("Failed to execute template: %s", err.Error())
		}
	}
}

func handleSign(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSpace(r.FormValue("name"))

		if name == "" {
			http.SetCookie(w, newCookie("flash_error", "Name is required"))
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		if len(name) > 100 {
			http.SetCookie(w, newCookie("flash_error", "Name is too long"))
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		guest := Guest{Name: name}
		if result := db.Create(&guest); result.Error != nil {
			Logger.Errorf("Failed to create guest: %s", result.Error.Error())
			http.SetCookie(w, newCookie("flash_error", "Failed to sign guest book"))
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		Logger.Infof("Guest signed: %s", guest.Name)
		http.SetCookie(w, newCookie("flash", fmt.Sprintf("Welcome, %s!", guest.Name)))
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
