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
	"github.com/Dovudshoh/Effective-Mobile/internal/handler" // Добавили
	"github.com/Dovudshoh/Effective-Mobile/internal/repository"
)

func main() {
	// 1. Загружаем конфигурацию
	cfg := config.MustLoad()

	// 2. Подключаемся к базе данных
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

	// --- Инициализируем логику (слои) ---
	repo := repository.NewSubscriptionRepo(db)
	h := handler.NewHandler(repo)

	// 3. Инициализируем роутер Gin
	router := gin.Default()

	// --- Регистрируем маршруты ---
	router.POST("/subscriptions", h.CreateSubscription) // Пункт 1 ТЗ
	router.GET("/subscriptions/total", h.GetTotalCost)  // Пункт 2 ТЗ

	// 5. Настройка и запуск HTTP-сервера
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

	// 5. Graceful Shutdown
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
