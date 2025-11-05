package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"go-subscription-aggregator/internal/model"
	repo "go-subscription-aggregator/internal/repository"
	"go-subscription-aggregator/internal/service"
	"go-subscription-aggregator/internal/utils"
)

type Handler struct {
	log zerolog.Logger
	svc *service.SubscriptionService
}

func NewHandler(l zerolog.Logger, s *service.SubscriptionService) *Handler {
	return &Handler{log: l, svc: s}
}

// ==== DTOs ====

type createUpdateReq struct {
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date"`
}

type subscriptionResp struct {
	ID          uuid.UUID `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date"`
}

type listResp struct {
	Total int                `json:"total"`
	Items []subscriptionResp `json:"items"`
}

type totalCostResp struct {
	Currency    string `json:"currency"`
	MonthsCount int    `json:"months_count"`
	Total       int    `json:"total"`
}

type errResp struct {
	Error string `json:"error"`
}

// ==== helpers ====

func toResp(m *model.Subscription) subscriptionResp {
	var end *string
	if m.EndMonth != nil {
		v := utils.MonthString(*m.EndMonth)
		end = &v
	}
	return subscriptionResp{
		ID:          m.ID,
		ServiceName: m.ServiceName,
		Price:       m.Price,
		UserID:      m.UserID,
		StartDate:   utils.MonthString(m.StartMonth),
		EndDate:     end,
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, errResp{Error: err.Error()})
}

func toInt(s string, def int) int {
	if s == "" {
		return def
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return i
}

// ==== Handlers ====

// @Summary Create subscription
// @Description Создать новую подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param payload body createUpdateReq true "Subscription data"
// @Success 201 {object} subscriptionResp
// @Failure 400 {object} errResp
// @Router /subscriptions [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUpdateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	// Парсинг дат
	start, err := utils.ParseMonth(req.StartDate)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var end *time.Time
	if req.EndDate != nil {
		e, err := utils.ParseMonth(*req.EndDate)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		end = &e
	}
	m := &model.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartMonth:  start,
		EndMonth:    end,
	}
	m, err = h.svc.Create(r.Context(), m)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, toResp(m))
}

// @Summary List subscriptions
// @Description Получить список подписок
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "Filter by user UUID"
// @Param service_name query string false "Filter by service name"
// @Param active_on query string false "Filter active on month (YYYY-MM)"
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} listResp
// @Failure 400 {object} errResp
// @Router /subscriptions [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var userID *uuid.UUID
	if v := q.Get("user_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		userID = &id
	}
	var serviceName *string
	if v := q.Get("service_name"); v != "" {
		serviceName = &v
	}
	var activeOn *time.Time
	if v := q.Get("active_on"); v != "" {
		d, err := utils.ParseMonth(v)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		activeOn = &d
	}
	limit := toInt(q.Get("limit"), 50)
	offset := toInt(q.Get("offset"), 0)

	items, total, err := h.svc.List(r.Context(), repo.ListParams{
		UserID:      userID,
		ServiceName: serviceName,
		ActiveOn:    activeOn,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	resp := listResp{Total: total}
	for _, m := range items {
		resp.Items = append(resp.Items, toResp(&m))
	}
	writeJSON(w, http.StatusOK, resp)
}

// @Summary Total cost for period
// @Description Рассчитывает общую стоимость активных подписок за период (сумма price по месяцам).
// @Tags subscriptions
// @Produce json
// @Param period_start query string true "Start month inclusive (YYYY-MM)"
// @Param period_end query string true "End month inclusive (YYYY-MM)"
// @Param user_id query string false "Filter by user UUID"
// @Param service_name query string false "Filter by service name"
// @Success 200 {object} totalCostResp
// @Failure 400 {object} errResp
// @Router /subscriptions/total_cost [get]
func (h *Handler) TotalCost(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	ps, err := utils.ParseMonth(q.Get("period_start"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	pe, err := utils.ParseMonth(q.Get("period_end"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var userID *uuid.UUID
	if v := q.Get("user_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		userID = &id
	}
	var serviceName *string
	if v := q.Get("service_name"); v != "" {
		serviceName = &v
	}

	months, total, err := h.svc.TotalCost(r.Context(), ps, pe, userID, serviceName)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, totalCostResp{Currency: "RUB", MonthsCount: months, Total: total})
}

// @Summary Get subscription
// @Description Получить подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID (UUID)"
// @Success 200 {object} subscriptionResp
// @Failure 404 {object} errResp
// @Router /subscriptions/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	m, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, toResp(m))
}

// @Summary Update subscription
// @Description Обновить подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID (UUID)"
// @Param payload body createUpdateReq true "Update data"
// @Success 200 {object} subscriptionResp
// @Failure 400 {object} errResp
// @Router /subscriptions/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var req createUpdateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	m, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	m.ServiceName = req.ServiceName
	m.Price = req.Price
	m.UserID = req.UserID
	start, err := utils.ParseMonth(req.StartDate)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	m.StartMonth = start
	if req.EndDate != nil {
		e, err := utils.ParseMonth(*req.EndDate)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		m.EndMonth = &e
	}
	m, err = h.svc.Update(r.Context(), m)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, toResp(m))
}

// @Summary Delete subscription
// @Description Удалить подписку
// @Tags subscriptions
// @Param id path string true "Subscription ID (UUID)"
// @Success 204 {string} string "No content"
// @Failure 404 {object} errResp
// @Router /subscriptions/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	err = h.svc.Delete(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusNotFound, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
