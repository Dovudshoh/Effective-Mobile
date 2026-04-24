package repository

import (
	"github.com/Dovudshoh/Effective-Mobile/internal/model"

	"github.com/jmoiron/sqlx"
)

type SubscriptionRepo struct {
	db *sqlx.DB
}

func NewSubscriptionRepo(db *sqlx.DB) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

func (r *SubscriptionRepo) Create(sub model.Subscription) error {
	query := `INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date) 
              VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.Exec(query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate)
	return err
}

func (r *SubscriptionRepo) GetTotalCost(userID, serviceName, start, end string) (int, error) {
	var total int
	query := `
		SELECT COALESCE(SUM(price), 0) 
		FROM subscriptions 
		WHERE user_id = $1 
		  AND ($2 = '' OR service_name ILIKE $2)
		  AND start_date >= $3 
		  AND (end_date IS NULL OR end_date <= $4)`

	err := r.db.Get(&total, query, userID, "%"+serviceName+"%", start, end)
	return total, err
}
