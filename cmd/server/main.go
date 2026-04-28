package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/Dovudshoh/Effective-Mobile/docs" // swagger docs
	"github.com/Dovudshoh/Effective-Mobile/internal/config"
	"github.com/Dovudshoh/Effective-Mobile/internal/handler"
	"github.com/Dovudshoh/Effective-Mobile/internal/repository"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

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
		logger.Fatal("Не удалось подключиться к БД", zap.Error(err))
	}
	defer db.Close()
	logger.Info("Успешное подключение к БД", zap.String("db", cfg.DB.Name))

	repo := repository.NewSubscriptionRepo(db)
	h := handler.NewHandler(repo, logger)

	router := gin.Default()

	// Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// CRUDL маршруты
	router.POST("/subscriptions", h.CreateSubscription)
	router.GET("/subscriptions", h.ListSubscriptions)
	router.GET("/subscriptions/total", h.GetTotalCost)
	router.GET("/subscriptions/:id", h.GetSubscription)
	router.PUT("/subscriptions/:id", h.UpdateSubscription)
	router.DELETE("/subscriptions/:id", h.DeleteSubscription)

	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: router,
	}

	go func() {
		logger.Info("Сервер запущен", zap.String("port", cfg.App.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Ошибка сервера", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Начинаем graceful shutdown...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Принудительная остановка сервера", zap.Error(err))
	}
	logger.Info("Сервер остановлен")
}
