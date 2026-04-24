package model

import (
	"github.com/google/uuid"
)

// Subscription описывает запись о подписке в системе
type Subscription struct {
	ID          uuid.UUID `json:"id" db:"id"`
	ServiceName string    `json:"service_name" db:"service_name" binding:"required"`
	Price       int       `json:"price" db:"price" binding:"required"`
	UserID      uuid.UUID `json:"user_id" db:"user_id" binding:"required"`
	StartDate   string    `json:"start_date" db:"start_date" binding:"required"` // Формат "MM-YYYY"
	EndDate     *string   `json:"end_date,omitempty" db:"end_date"`              // Опционально
}

// TotalCostRequest структура для запроса подсчета стоимости (пункт 2 ТЗ)
type TotalCostRequest struct {
	UserID      uuid.UUID `json:"user_id"`
	ServiceName string    `json:"service_name"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date"`
}
