package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Wastedyouth225/Task_Processing_Service/internal/handler"
	"github.com/Wastedyouth225/Task_Processing_Service/internal/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	taskService := service.NewTaskService()
	taskService.StartWorkers(ctx, 3)

	taskHandler := handler.NewTaskHandler(taskService)

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", taskHandler.CreateTask) // POST
	mux.HandleFunc("/tasks/", taskHandler.GetTask)   // GET /tasks/{id}

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Println("Server started on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(shutdownCtx)

	log.Println("Stopping workers...")
	taskService.Stop()
	log.Println("Application stopped gracefully")
}
