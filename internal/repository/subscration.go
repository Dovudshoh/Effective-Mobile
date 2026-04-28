package repository

import (
	"fmt"
	"strings"

	"github.com/Dovudshoh/Effective-Mobile/internal/model"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type SubscriptionRepo struct {
	db *sqlx.DB
}

func NewSubscriptionRepo(db *sqlx.DB) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

// Create — создаёт подписку и возвращает её ID
func (r *SubscriptionRepo) Create(sub model.Subscription) (uuid.UUID, error) {
	var id uuid.UUID
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`
	err := r.db.QueryRow(query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate).Scan(&id)
	return id, err
}

// GetByID — возвращает подписку по ID
func (r *SubscriptionRepo) GetByID(id uuid.UUID) (*model.Subscription, error) {
	var sub model.Subscription
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1`
	err := r.db.Get(&sub, query, id)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// Update — обновляет поля подписки по ID (только переданные поля)
func (r *SubscriptionRepo) Update(id uuid.UUID, input model.UpdateSubscriptionInput) error {
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if input.ServiceName != nil {
		setClauses = append(setClauses, fmt.Sprintf("service_name = $%d", argIdx))
		args = append(args, *input.ServiceName)
		argIdx++
	}
	if input.Price != nil {
		setClauses = append(setClauses, fmt.Sprintf("price = $%d", argIdx))
		args = append(args, *input.Price)
		argIdx++
	}
	if input.UserID != nil {
		setClauses = append(setClauses, fmt.Sprintf("user_id = $%d", argIdx))
		args = append(args, *input.UserID)
		argIdx++
	}
	if input.StartDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("start_date = $%d", argIdx))
		args = append(args, *input.StartDate)
		argIdx++
	}
	if input.EndDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("end_date = $%d", argIdx))
		args = append(args, *input.EndDate)
		argIdx++
	}

	if len(setClauses) == 0 {
		return fmt.Errorf("нет полей для обновления")
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE subscriptions SET %s WHERE id = $%d", strings.Join(setClauses, ", "), argIdx)
	result, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("подписка не найдена")
	}
	return nil
}

// Delete — удаляет подписку по ID
func (r *SubscriptionRepo) Delete(id uuid.UUID) error {
	result, err := r.db.Exec("DELETE FROM subscriptions WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("подписка не найдена")
	}
	return nil
}

// List — возвращает список подписок (с опциональной фильтрацией по user_id)
func (r *SubscriptionRepo) List(userID string) ([]model.Subscription, error) {
	var subs []model.Subscription
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`
	args := []interface{}{}

	if userID != "" {
		query += " WHERE user_id = $1"
		args = append(args, userID)
	}
	query += " ORDER BY start_date DESC"

	err := r.db.Select(&subs, query, args...)
	if err != nil {
		return nil, err
	}
	return subs, nil
}

// GetTotalCost — считает суммарную стоимость с учётом количества месяцев и пересечений периодов.
//
// Формат дат: MM-YYYY. user_id и service_name — опциональные фильтры.
//
// Логика: для каждой подписки вычисляем пересечение её периода [start_date, end_date]
// с запрошенным диапазоном [filterStart, filterEnd], считаем количество месяцев
// в пересечении и умножаем на price.
func (r *SubscriptionRepo) GetTotalCost(f model.TotalCostFilter) (int, error) {
	// Конвертируем строки MM-YYYY в первое число месяца для сравнения
	// Используем to_date для работы с форматом MM-YYYY
	query := `
		SELECT COALESCE(SUM(
			price * (
				-- количество месяцев пересечения
				(
					EXTRACT(YEAR FROM age(
						LEAST(
							to_date(COALESCE(end_date, $4), 'MM-YYYY'),
							to_date($4, 'MM-YYYY')
						),
						GREATEST(
							to_date(start_date, 'MM-YYYY'),
							to_date($3, 'MM-YYYY')
						)
					)) * 12 +
					EXTRACT(MONTH FROM age(
						LEAST(
							to_date(COALESCE(end_date, $4), 'MM-YYYY'),
							to_date($4, 'MM-YYYY')
						),
						GREATEST(
							to_date(start_date, 'MM-YYYY'),
							to_date($3, 'MM-YYYY')
						)
					))
				)::int + 1
			)
		), 0)
		FROM subscriptions
		WHERE
			-- пересечение периодов: подписка не заканчивает ДО начала фильтра
			-- и не начинает ПОСЛЕ конца фильтра
			to_date(start_date, 'MM-YYYY') <= to_date($4, 'MM-YYYY')
			AND (end_date IS NULL OR to_date(end_date, 'MM-YYYY') >= to_date($3, 'MM-YYYY'))
			AND ($1 = '' OR user_id::text = $1)
			AND ($2 = '' OR service_name ILIKE $2)
	`

	serviceLike := ""
	if f.ServiceName != "" {
		serviceLike = "%" + f.ServiceName + "%"
	}

	var total int
	err := r.db.Get(&total, query, f.UserID, serviceLike, f.StartDate, f.EndDate)
	return total, err
}
