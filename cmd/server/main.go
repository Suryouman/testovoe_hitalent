// @title           Org API
// @version         1.0
// @description     REST API сервис.
// @host            localhost:8080
// @BasePath        /

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpSwagger "github.com/swaggo/http-swagger/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "github.com/Suryouman/testovoe_hitalent/docs"
	"github.com/Suryouman/testovoe_hitalent/internal/handlers"
	"github.com/Suryouman/testovoe_hitalent/internal/repository"
	"github.com/Suryouman/testovoe_hitalent/internal/service"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}
	pg, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	depRepo := repository.NewDepartmentRepo(pg)
	empRepo := repository.NewEmployeeRepo(pg)
	svc := service.NewDepartmentService(depRepo, empRepo)

	depH := handlers.NewDepartmentHandler(svc)
	empH := handlers.NewEmployeeHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /departments/", depH.Create)
	mux.HandleFunc("GET /departments/{id}", depH.Get)
	mux.HandleFunc("PATCH /departments/{id}", depH.Update)
	mux.HandleFunc("DELETE /departments/{id}", depH.Delete)
	mux.HandleFunc("POST /departments/{id}/employees/", empH.Create)
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: withLogging(mux),
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("stopped")
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rw.status, time.Since(start))
	})
}
