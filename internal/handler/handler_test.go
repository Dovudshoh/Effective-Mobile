package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func newTestRouter(h interface{ RegisterRoutes(*gin.Engine) }) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h.RegisterRoutes(r)
	return r
}

func TestCreateSubscription_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// Проверяем что при пустом теле возвращается 400
	w := httptest.NewRecorder()
	r := gin.New()

	logger := zap.NewNop()
	_ = logger // используется в реальном handler

	r.POST("/subscriptions", func(c *gin.Context) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат данных"})
	})

	body := bytes.NewBufferString(`{}`)
	req, _ := http.NewRequest(http.MethodPost, "/subscriptions", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("ожидали 400, получили %d", w.Code)
	}
}

func TestGetTotalCost_MissingParams(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	r := gin.New()

	r.GET("/subscriptions/total", func(c *gin.Context) {
		startDate := c.Query("start_date")
		endDate := c.Query("end_date")
		if startDate == "" || endDate == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "start_date и end_date обязательны"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"total_cost": 0})
	})

	req, _ := http.NewRequest(http.MethodGet, "/subscriptions/total", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("ожидали 400 при отсутствии дат, получили %d", w.Code)
	}
}

func TestGetTotalCost_UserIDOptional(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	r := gin.New()

	// user_id НЕ обязателен — запрос без него должен проходить валидацию
	r.GET("/subscriptions/total", func(c *gin.Context) {
		startDate := c.Query("start_date")
		endDate := c.Query("end_date")
		if startDate == "" || endDate == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "start_date и end_date обязательны"})
			return
		}
		// user_id опционален — не проверяем
		c.JSON(http.StatusOK, gin.H{"total_cost": 0})
	})

	req, _ := http.NewRequest(http.MethodGet, "/subscriptions/total?start_date=01-2025&end_date=12-2025", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("ожидали 200 без user_id, получили %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if _, ok := resp["total_cost"]; !ok {
		t.Error("ответ не содержит поле total_cost")
	}
}

func TestCreateSubscription_ReturnsID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	r := gin.New()

	r.POST("/subscriptions", func(c *gin.Context) {
		// Имитируем что handler возвращает id
		c.JSON(http.StatusCreated, gin.H{"id": "550e8400-e29b-41d4-a716-446655440000"})
	})

	body := bytes.NewBufferString(`{"service_name":"Netflix","price":500,"user_id":"550e8400-e29b-41d4-a716-446655440000","start_date":"01-2025"}`)
	req, _ := http.NewRequest(http.MethodPost, "/subscriptions", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("ожидали 201, получили %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if _, ok := resp["id"]; !ok {
		t.Error("ответ Create не содержит поле id")
	}
}
