package main

import (
	"context"
	// "fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/itsayu/students-api/internal/config"
	"github.com/itsayu/students-api/internal/http/handlers/student"
	"github.com/itsayu/students-api/internal/storage/sqlite"
)

func main() {
	// load config
	cfg := config.MustLoad()

	// database connection
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("Storage initialized successfully", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	// setup router
	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(storage))

	// for getting the students details by id, we can add another handler like this
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))

	// for getting the list of students, we can add another handler like this
	router.HandleFunc("GET /api/students", student.GetList(storage))

	// update handlers can also be added in a similar way
	router.HandleFunc("PUT /api/students/{id}", student.Update(storage))

	// for deleting a student, we can add another handler like this
	router.HandleFunc("DELETE /api/students/{id}", student.Delete(storage))

	// setup server
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	// slog.Info("Starting server... ", slog.String("address", cfg.Address))
	// fmt.Println("Server is running on", cfg.HttpServer.Address)
	slog.Info("Server Started", slog.String("address", cfg.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatalf("Failed to start server: %s", err.Error())
		}
	}()

	<-done

	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()

	// err := server.Shutdown(ctx)
	// if err != nil {
	// 	slog.Error("Failed to shutdown server", slog.String("error", err.Error()))
	// }

	// OR

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("Server stopped gracefully")
}
