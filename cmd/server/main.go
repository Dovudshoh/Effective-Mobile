package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Dovudshoh/Effective-Mobile/internal/config"
	"github.com/Dovudshoh/Effective-Mobile/internal/handler"
	"github.com/Dovudshoh/Effective-Mobile/internal/repository"
)

func main() {
	cfg := config.MustLoad()

	db, err := repository.NewPostgresDB(
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.User,
		cfg.DB.Password,
		cfg.DB.Name,
		cfg.DB.SSLMode,
	)
	if err != nil {
		log.Fatalf("Критическая ошибка: не удалось подключиться к БД: %s", err)
	}
	defer db.Close()
	log.Printf("Успешное подключение к БД: %s", cfg.DB.Name)

	repo := repository.NewSubscriptionRepo(db)
	h := handler.NewHandler(repo)

	router := gin.Default()

	router.POST("/subscriptions", h.CreateSubscription)
	router.GET("/subscriptions/total", h.GetTotalCost) 

	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: router,
	}

	go func() {
		log.Printf("Сервер запущен на порту %s", cfg.App.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка сервера: %s", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Начинаем процесс завершения работы...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Сервер остановлен принудительно:", err)
	}

	log.Println("Сервер успешно остановлен")
}
