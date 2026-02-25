package main

import (
	"log/slog"
	"net/http"
	"os"
	"print-simulator/internal/handlers"
	"print-simulator/internal/logger"
	"time"

	"github.com/julienschmidt/httprouter"
)

func routes(router *httprouter.Router) {
	router.GET("/", handlers.StartPageHandler)
	router.GET("/cpp", handlers.CppHandler)
	router.GET("/go", handlers.GoHandler)
	router.GET("/c", handlers.CHandler)
	router.GET("/python", handlers.PythonHandler)
	router.ServeFiles("/static/*filepath", http.Dir("internal/public"))
}

func main() {
	appLog, err := logger.New(logger.Config{
		Level: "debug",
		AddSource: false,
		JSON: false,
		FilePath: "logs/app.log",
		Pretty: true,
	})
	if err != nil {
		slog.Error("Failed to create logger", "error", err)
		os.Exit(1)
	}

	appLog.Info("Starting server")

	slog.SetDefault(appLog.Logger)

	router := httprouter.New()
	routes(router)

	handler := logger.Middleware(appLog.Logger)(router)

	server := &http.Server{
		Addr: "localhost:7777",
		Handler: handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	appLog.Info("Server listening", "addr", server.Addr)

	err = http.ListenAndServe("localhost:7777", router)
	if err != nil && err != http.ErrServerClosed {
		appLog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}