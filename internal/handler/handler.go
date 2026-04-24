package handler

import (
	"net/http"

	"github.com/Dovudshoh/Effective-Mobile/internal/model"
	"github.com/Dovudshoh/Effective-Mobile/internal/repository"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *repository.SubscriptionRepo
}

func NewHandler(repo *repository.SubscriptionRepo) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) CreateSubscription(c *gin.Context) {
	var input model.Subscription

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат данных: " + err.Error()})
		return
	}

	if err := h.repo.Create(input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сохранить подписку: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Подписка успешно создана"})
}


func (h *Handler) GetTotalCost(c *gin.Context) {
	userID := c.Query("user_id")
	serviceName := c.Query("service_name")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if userID == "" || startDate == "" || endDate == "" {
		c.JSON(400, gin.H{"error": "user_id, start_date и end_date обязательны"})
		return
	}

	total, err := h.repo.GetTotalCost(userID, serviceName, startDate, endDate)
	if err != nil {
		c.JSON(500, gin.H{"error": "Ошибка при расчете суммы: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{"total_cost": total})
}
