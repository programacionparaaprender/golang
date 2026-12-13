package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/microsoft/go-mssqldb"
)

func main2() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("load .env file: %v", err)
	}

	connectionString := strings.TrimSpace(os.Getenv("SQLSERVER_CONNECTION_STRING"))
	if connectionString == "" {
		log.Fatal("SQLSERVER_CONNECTION_STRING is required in .env or the environment")
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	db, err := sql.Open("sqlserver", connectionString)
	if err != nil {
		log.Fatalf("open SQL Server connection: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	pingContext, cancelPing := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelPing()
	if err := db.PingContext(pingContext); err != nil {
		log.Fatalf("connect to SQL Server: %v", err)
	}

	repository := &ProductRepository{db: db}
	handler := NewProductHandler(repository)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/products", handler.GetAll)
	mux.HandleFunc("GET /api/products/{id}", handler.GetByID)
	mux.HandleFunc("POST /api/products", handler.Create)
	mux.HandleFunc("PUT /api/products/{id}", handler.Update)
	mux.HandleFunc("DELETE /api/products/{id}", handler.Delete)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("shut down HTTP server: %v", err)
		}
	}()

	log.Printf("Products API listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("run HTTP server: %v", err)
	}
}
