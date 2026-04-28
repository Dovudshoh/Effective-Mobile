package repository_test

import (
	"testing"

	"github.com/Dovudshoh/Effective-Mobile/internal/model"
	"github.com/Dovudshoh/Effective-Mobile/internal/repository"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)


func integrationDB(t *testing.T) *sqlx.DB {
	t.Helper()
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=subscriptions_test sslmode=disable"
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Skipf("пропуск интеграционного теста: не удалось подключиться к БД: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestCreateAndGetByID(t *testing.T) {
	db := integrationDB(t)
	repo := repository.NewSubscriptionRepo(db)

	endDate := "12-2025"
	sub := model.Subscription{
		ServiceName: "TestService",
		Price:       500,
		UserID:      uuid.New(),
		StartDate:   "01-2025",
		EndDate:     &endDate,
	}

	id, err := repo.Create(sub)
	if err != nil {
		t.Fatalf("Create вернул ошибку: %v", err)
	}
	if id == uuid.Nil {
		t.Fatal("Create вернул nil UUID")
	}

	got, err := repo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID вернул ошибку: %v", err)
	}
	if got.ServiceName != sub.ServiceName {
		t.Errorf("ожидали service_name=%q, получили %q", sub.ServiceName, got.ServiceName)
	}
	if got.Price != sub.Price {
		t.Errorf("ожидали price=%d, получили %d", sub.Price, got.Price)
	}

	_ = repo.Delete(id)
}

func TestUpdateSubscription(t *testing.T) {
	db := integrationDB(t)
	repo := repository.NewSubscriptionRepo(db)

	sub := model.Subscription{
		ServiceName: "OldName",
		Price:       100,
		UserID:      uuid.New(),
		StartDate:   "01-2025",
	}
	id, _ := repo.Create(sub)
	defer repo.Delete(id)

	newName := "NewName"
	newPrice := 200
	err := repo.Update(id, model.UpdateSubscriptionInput{
		ServiceName: &newName,
		Price:       &newPrice,
	})
	if err != nil {
		t.Fatalf("Update вернул ошибку: %v", err)
	}

	got, _ := repo.GetByID(id)
	if got.ServiceName != newName {
		t.Errorf("ожидали service_name=%q, получили %q", newName, got.ServiceName)
	}
	if got.Price != newPrice {
		t.Errorf("ожидали price=%d, получили %d", newPrice, got.Price)
	}
}

func TestDeleteSubscription(t *testing.T) {
	db := integrationDB(t)
	repo := repository.NewSubscriptionRepo(db)

	sub := model.Subscription{
		ServiceName: "ToDelete",
		Price:       50,
		UserID:      uuid.New(),
		StartDate:   "03-2025",
	}
	id, _ := repo.Create(sub)

	err := repo.Delete(id)
	if err != nil {
		t.Fatalf("Delete вернул ошибку: %v", err)
	}

	_, err = repo.GetByID(id)
	if err == nil {
		t.Fatal("ожидали ошибку после удаления, но получили nil")
	}
}

func TestListSubscriptions(t *testing.T) {
	db := integrationDB(t)
	repo := repository.NewSubscriptionRepo(db)

	userID := uuid.New()
	ids := []uuid.UUID{}
	for i := 0; i < 3; i++ {
		sub := model.Subscription{
			ServiceName: "Service",
			Price:       100,
			UserID:      userID,
			StartDate:   "01-2025",
		}
		id, _ := repo.Create(sub)
		ids = append(ids, id)
	}
	defer func() {
		for _, id := range ids {
			repo.Delete(id)
		}
	}()

	subs, err := repo.List(userID.String())
	if err != nil {
		t.Fatalf("List вернул ошибку: %v", err)
	}
	if len(subs) < 3 {
		t.Errorf("ожидали минимум 3 подписки, получили %d", len(subs))
	}
}

func TestGetTotalCost_WithMonths(t *testing.T) {
	db := integrationDB(t)
	repo := repository.NewSubscriptionRepo(db)

	userID := uuid.New()

	endDate := "03-2025"
	sub := model.Subscription{
		ServiceName: "Netflix",
		Price:       100,
		UserID:      userID,
		StartDate:   "01-2025",
		EndDate:     &endDate,
	}
	id, _ := repo.Create(sub)
	defer repo.Delete(id)

	total, err := repo.GetTotalCost(model.TotalCostFilter{
		UserID:    userID.String(),
		StartDate: "01-2025",
		EndDate:   "12-2025",
	})
	if err != nil {
		t.Fatalf("GetTotalCost вернул ошибку: %v", err)
	}

	if total != 300 {
		t.Errorf("ожидали 300, получили %d", total)
	}
}

func TestGetTotalCost_OptionalFilters(t *testing.T) {
	db := integrationDB(t)
	repo := repository.NewSubscriptionRepo(db)

	// user_id и service_name опциональны — запрос без них должен работать
	_, err := repo.GetTotalCost(model.TotalCostFilter{
		StartDate: "01-2025",
		EndDate:   "12-2025",
	})
	if err != nil {
		t.Fatalf("GetTotalCost без фильтров вернул ошибку: %v", err)
	}
}

func TestGetTotalCost_PeriodIntersection(t *testing.T) {
	db := integrationDB(t)
	repo := repository.NewSubscriptionRepo(db)

	userID := uuid.New()

	endDate := "02-2025"
	sub := model.Subscription{
		ServiceName: "Spotify",
		Price:       200,
		UserID:      userID,
		StartDate:   "11-2024",
		EndDate:     &endDate,
	}
	id, _ := repo.Create(sub)
	defer repo.Delete(id)

	total, err := repo.GetTotalCost(model.TotalCostFilter{
		UserID:    userID.String(),
		StartDate: "01-2025",
		EndDate:   "03-2025",
	})
	if err != nil {
		t.Fatalf("GetTotalCost вернул ошибку: %v", err)
	}
	if total != 400 {
		t.Errorf("ожидали 400 (2 месяца пересечения), получили %d", total)
	}
}
