package handler

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/Dovudshoh/Effective-Mobile/internal/model"
	"github.com/Dovudshoh/Effective-Mobile/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Handler struct {
	repo   *repository.SubscriptionRepo
	logger *zap.Logger
}

func NewHandler(repo *repository.SubscriptionRepo, logger *zap.Logger) *Handler {
	return &Handler{repo: repo, logger: logger}
}


func (h *Handler) CreateSubscription(c *gin.Context) {
	var input model.Subscription
	if err := c.ShouldBindJSON(&input); err != nil {
		h.logger.Warn("CreateSubscription: invalid input", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат данных: " + err.Error()})
		return
	}

	id, err := h.repo.Create(input)
	if err != nil {
		h.logger.Error("CreateSubscription: db error", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сохранить подписку: " + err.Error()})
		return
	}

	h.logger.Info("CreateSubscription: created", zap.String("id", id.String()))
	c.JSON(http.StatusCreated, gin.H{"id": id})
}


func (h *Handler) GetSubscription(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат UUID"})
		return
	}

	sub, err := h.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Подписка не найдена"})
			return
		}
		h.logger.Error("GetSubscription: db error", zap.String("id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении подписки"})
		return
	}

	c.JSON(http.StatusOK, sub)
}


func (h *Handler) UpdateSubscription(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат UUID"})
		return
	}

	var input model.UpdateSubscriptionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат данных: " + err.Error()})
		return
	}

	if err := h.repo.Update(id, input); err != nil {
		if err.Error() == "подписка не найдена" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("UpdateSubscription: db error", zap.String("id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при обновлении подписки"})
		return
	}

	h.logger.Info("UpdateSubscription: updated", zap.String("id", id.String()))
	c.JSON(http.StatusOK, gin.H{"message": "Подписка обновлена"})
}

func (h *Handler) DeleteSubscription(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат UUID"})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		if err.Error() == "подписка не найдена" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		h.logger.Error("DeleteSubscription: db error", zap.String("id", id.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при удалении подписки"})
		return
	}

	h.logger.Info("DeleteSubscription: deleted", zap.String("id", id.String()))
	c.JSON(http.StatusOK, gin.H{"message": "Подписка удалена"})
}


func (h *Handler) ListSubscriptions(c *gin.Context) {
	userID := c.Query("user_id")

	subs, err := h.repo.List(userID)
	if err != nil {
		h.logger.Error("ListSubscriptions: db error", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при получении списка подписок"})
		return
	}

	c.JSON(http.StatusOK, subs)
}

func (h *Handler) GetTotalCost(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if startDate == "" || endDate == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_date и end_date обязательны"})
		return
	}

	filter := model.TotalCostFilter{
		UserID:      c.Query("user_id"),
		ServiceName: c.Query("service_name"),
		StartDate:   startDate,
		EndDate:     endDate,
	}

	total, err := h.repo.GetTotalCost(filter)
	if err != nil {
		h.logger.Error("GetTotalCost: db error", zap.Any("filter", filter), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при расчёте суммы: " + err.Error()})
		return
	}

	h.logger.Info("GetTotalCost", zap.Any("filter", filter), zap.Int("total", total))
	c.JSON(http.StatusOK, gin.H{"total_cost": total})
}
