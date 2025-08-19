package main

import (
	"log"
	"net/http"
	"subscriptions-service/internal/config"
	"subscriptions-service/internal/db"
	"subscriptions-service/internal/handler"

	_ "subscriptions-service/docs"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
)

// @title Subscriptions Service API
// @version 1.0
// @description API для управления подписками пользователей (на русском)
// @host localhost:8080
// @BasePath /
func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Не удалось создать логгер: %v", err)
	}
	defer logger.Sync()

	cfg := config.LoadConfig()

	database, err := db.Connect(cfg)
	if err != nil {
		logger.Fatal("Не удалось подключиться к БД", zap.Error(err))
	}
	defer database.Close()

	subHandler := &handler.SubscriptionHandler{
		DB:     database,
		Logger: logger,
	}

	r := mux.NewRouter()

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	r.HandleFunc("/subscriptions", subHandler.CreateSubscription).Methods("POST")
	r.HandleFunc("/subscriptions", subHandler.GetSubscriptions).Methods("GET")
	r.HandleFunc("/subscriptions/total", subHandler.GetTotal).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", subHandler.GetSubscriptionByID).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", subHandler.UpdateSubscription).Methods("PUT")
	r.HandleFunc("/subscriptions/{id}", subHandler.DeleteSubscription).Methods("DELETE")

	logger.Info("Сервис запущен", zap.String("port", cfg.Port))
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		logger.Fatal("Не удалось запустить сервер", zap.Error(err))
	}
}
