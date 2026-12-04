package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"
)

func main() {
	userService := services.NewUserService()

	integrationSvc, err := services.NewIntegrationService()
	if err != nil {
		log.Fatalf("S3 init failed: %v", err)
	}
	userHandler := handlers.NewUserHandler(userService, integrationSvc)

	// Роутер.
	router := mux.NewRouter()

	// Регистрация маршрутов.
	api := router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/users", userHandler.GetAllUsers).Methods(http.MethodGet)
	api.HandleFunc("/users", userHandler.CreateUser).Methods(http.MethodPost)
	api.HandleFunc("/users/{id}", userHandler.GetUser).Methods(http.MethodGet)
	api.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods(http.MethodPut)
	api.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods(http.MethodDelete)

	// Health-check.
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}).Methods(http.MethodGet)

	// /metrics для Prometheus (регистрируем ДО оборачивания в middleware, чтобы Prometheus мог скрейпить даже под нагрузкой).
	router.Handle("/metrics", metrics.Handler()).Methods(http.MethodGet)

	// Лимитер из ENV RATE_LIMIT / RATE_BURST.
	limiter := utils.NewRateLimiterFromEnv()
	handler := metrics.MetricsMiddleware(utils.RateLimitMiddleware(limiter)(router))

	addr := ":8080"
	fmt.Printf("Server started on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}