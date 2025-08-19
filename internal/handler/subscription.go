package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"subscriptions-service/internal/model"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type SubscriptionHandler struct {
	DB     *sql.DB
	Logger *zap.Logger
}

// CreateSubscription создает новую подписку
// @Summary Создать новую подписку
// @Description Создает подписку с названием сервиса, стоимостью, ID пользователя и датой начала
// @Tags Подписки
// @Accept json
// @Produce json
// @Param subscription body model.Subscription true "Данные о подписке"
// @Success 201 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions [post]
func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServiceName string `json:"service_name"`
		Price       int    `json:"price"`
		UserID      string `json:"user_id"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Warn("не удалось прочитать тело запроса", zap.Error(err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.ServiceName == "" {
		http.Error(w, "service_name обязателен", http.StatusBadRequest)
		return
	}
	if req.Price <= 0 {
		http.Error(w, "price должен быть больше 0", http.StatusBadRequest)
		return
	}
	if _, err := uuid.Parse(req.UserID); err != nil {
		http.Error(w, "невалидный формат user_id", http.StatusBadRequest)
		return
	}

	start, err := time.Parse("2006-01", req.StartDate)
	if err != nil {
		h.Logger.Warn("невалидный формат start_date", zap.String("start_date", req.StartDate))
		http.Error(w, "Неверный формат start_date, используйте YYYY-MM", http.StatusBadRequest)
		return
	}

	var end *time.Time
	if req.EndDate != "" {
		e, err := time.Parse("2006-01", req.EndDate)
		if err != nil {
			h.Logger.Warn("невалидный формат end_date", zap.String("end_date", req.EndDate))
			http.Error(w, "Неверный формат end_date, используйте YYYY-MM", http.StatusBadRequest)
			return
		}
		end = &e
	}

	sub := model.Subscription{
		ID:          uuid.New().String(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   start,
		EndDate:     end,
	}

	query := `INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
              VALUES ($1, $2, $3, $4, $5, $6)`
	_, err = h.DB.Exec(query, sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate)
	if err != nil {
		h.Logger.Error("не удалось создать подписку", zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.Logger.Info("подписка создана",
		zap.String("id", sub.ID),
		zap.String("service_name", sub.ServiceName),
		zap.String("user_id", sub.UserID),
		zap.Int("price", sub.Price),
	)

	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// GetSubscriptions возвращает все подписки
// @Summary Получить все подписки
// @Description Возвращает список всех подписок из базы данных
// @Tags Подписки
// @Produce json
// @Success 200 {array} model.Subscription
// @Failure 500 {object} map[string]string
// @Router /subscriptions [get]
func (h *SubscriptionHandler) GetSubscriptions(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`)
	if err != nil {
		h.Logger.Error("Не удалось получить подписки из базы", zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate); err != nil {
			h.Logger.Error("Ошибка при чтении подписки из базы", zap.Error(err))
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		subs = append(subs, sub)
	}

	h.Logger.Info("Подписки получены", zap.Int("количество", len(subs)))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

// GetSubscriptionByID возвращает подписку по ID
// @Summary Получить подписку по ID
// @Description Возвращает информацию о подписке по её UUID
// @Tags Подписки
// @Produce json
// @Param id path string true "ID подписки"
// @Success 200 {object} model.Subscription
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetSubscriptionByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var sub model.Subscription
	err := h.DB.QueryRow(
		`SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id=$1`, id,
	).Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate)

	if err == sql.ErrNoRows {
		h.Logger.Warn("Подписка не найдена", zap.String("id", id))
		http.NotFound(w, r)
		return
	} else if err != nil {
		h.Logger.Error("Ошибка при получении подписки по ID", zap.Error(err), zap.String("id", id))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.Logger.Info("Подписка получена", zap.String("id", id))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// UpdateSubscription обновляет существующую подписку
// @Summary Обновить подписку
// @Description Обновляет информацию о подписке по её ID
// @Tags Подписки
// @Accept json
// @Produce json
// @Param id path string true "ID подписки"
// @Param subscription body model.Subscription true "Данные для обновления подписки"
// @Success 200 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req struct {
		ServiceName string `json:"service_name"`
		Price       int    `json:"price"`
		UserID      string `json:"user_id"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.Logger.Warn("не удалось прочитать тело запроса", zap.Error(err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.ServiceName == "" {
		http.Error(w, "service_name обязателен", http.StatusBadRequest)
		return
	}
	if req.Price <= 0 {
		http.Error(w, "price должен быть больше 0", http.StatusBadRequest)
		return
	}
	if _, err := uuid.Parse(req.UserID); err != nil {
		http.Error(w, "невалидный формат user_id", http.StatusBadRequest)
		return
	}

	start, err := time.Parse("2006-01", req.StartDate)
	if err != nil {
		h.Logger.Warn("невалидный формат start_date", zap.String("start_date", req.StartDate))
		http.Error(w, "Неверный формат start_date, используйте YYYY-MM", http.StatusBadRequest)
		return
	}

	var end *time.Time
	if req.EndDate != "" {
		e, err := time.Parse("2006-01", req.EndDate)
		if err != nil {
			h.Logger.Warn("невалидный формат end_date", zap.String("end_date", req.EndDate))
			http.Error(w, "Неверный формат end_date, используйте YYYY-MM", http.StatusBadRequest)
			return
		}
		end = &e
	}

	sub := model.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   start,
		EndDate:     end,
	}

	query := `UPDATE subscriptions 
			  SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5 
			  WHERE id=$6`
	_, err = h.DB.Exec(query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, id)
	if err != nil {
		h.Logger.Error("не удалось обновить подписку", zap.Error(err), zap.String("id", id))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.Logger.Info("подписка обновлена", zap.String("id", id))
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// DeleteSubscription удаляет подписку
// @Summary Удалить подписку
// @Description Удаляет подписку по её ID
// @Tags Подписки
// @Param id path string true "ID подписки"
// @Success 204 {string} string "Нет содержимого"
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := h.DB.Exec(`DELETE FROM subscriptions WHERE id=$1`, id)
	if err != nil {
		h.Logger.Error("Не удалось удалить подписку", zap.Error(err), zap.String("id", id))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.Logger.Info("Подписка удалена", zap.String("id", id))
	w.WriteHeader(http.StatusNoContent)
}

// GetTotal возвращает суммарную стоимость подписок
// @Summary Получить суммарную стоимость подписок
// @Description Вычисляет общую стоимость подписок с фильтрацией по пользователю, названию сервиса и дате
// @Tags Подписки
// @Produce json
// @Param user_id query string false "Фильтр по ID пользователя"
// @Param service_name query string false "Фильтр по названию сервиса"
// @Param start query string false "Дата начала фильтрации YYYY-MM"
// @Param end query string false "Дата окончания фильтрации YYYY-MM"
// @Success 200 {object} map[string]int
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/total [get]
func (h *SubscriptionHandler) GetTotal(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	service := r.URL.Query().Get("service_name")
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")

	query := `SELECT SUM(price) FROM subscriptions WHERE 1=1`
	args := []interface{}{}
	argIndex := 1

	if userID != "" {
		uid, err := uuid.Parse(userID)
		if err != nil {
			h.Logger.Warn("Неверный формат user_id", zap.String("user_id", userID))
			http.Error(w, "Неверный формат user_id", http.StatusBadRequest)
			return
		}
		query += fmt.Sprintf(" AND user_id=$%d", argIndex)
		args = append(args, uid)
		argIndex++
	}

	if service != "" {
		query += fmt.Sprintf(" AND service_name=$%d", argIndex)
		args = append(args, service)
		argIndex++
	}

	if start != "" {
		startDate, err := time.Parse("2006-01", start)
		if err != nil {
			h.Logger.Warn("Неверный формат даты начала", zap.String("start", start))
			http.Error(w, "Неверный формат start, используйте YYYY-MM", http.StatusBadRequest)
			return
		}
		query += fmt.Sprintf(" AND start_date >= $%d", argIndex)
		args = append(args, startDate)
		argIndex++
	}

	if end != "" {
		endDate, err := time.Parse("2006-01", end)
		if err != nil {
			h.Logger.Warn("Неверный формат даты конца", zap.String("end", end))
			http.Error(w, "Неверный формат end, используйте YYYY-MM", http.StatusBadRequest)
			return
		}
		query += fmt.Sprintf(" AND start_date <= $%d", argIndex)
		args = append(args, endDate)
		argIndex++
	}

	var total sql.NullInt64
	err := h.DB.QueryRow(query, args...).Scan(&total)
	if err != nil {
		h.Logger.Error("Не удалось посчитать суммарную стоимость подписок", zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	result := 0
	if total.Valid {
		result = int(total.Int64)
	}

	h.Logger.Info("Суммарная стоимость подписок рассчитана",
		zap.Int("total", result),
		zap.String("user_id", userID),
		zap.String("название_сервиса", service),
		zap.String("start", start),
		zap.String("end", end),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"total": result})
}
