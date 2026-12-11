package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"example.com/order-service/internal/order"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

// health godoc
//
//	@Summary		Health check
//	@Description	Returns 200 when the service is available.
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	HealthResponse
//	@Router			/health [get]
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

// createOrder godoc
//
//	@Summary		Create an order
//	@Description	Validates the items, calculates total_price and creates an order with the status "new".
//	@Tags			orders
//	@Accept			json
//	@Produce		json
//	@Param			order	body		order.CreateOrderInput	true	"Order items"
//	@Success		201		{object}	order.Order
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/api/v1/orders [post]
func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	var input order.CreateOrderInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "invalid JSON body")
		return
	}

	created, err := h.service.Create(r.Context(), input)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

// listOrders godoc
//
//	@Summary		List orders
//	@Description	Returns all orders in creation order.
//	@Tags			orders
//	@Produce		json
//	@Success		200	{array}		order.Order
//	@Failure		500	{object}	ErrorResponse
//	@Router			/api/v1/orders [get]
func (h *Handler) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.service.List(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	if orders == nil {
		orders = []order.Order{}
	}

	writeJSON(w, http.StatusOK, orders)
}

// getOrder godoc
//
//	@Summary		Get an order
//	@Tags			orders
//	@Produce		json
//	@Param			id	path		int	true	"Order ID"	minimum(1)
//	@Success		200	{object}	order.Order
//	@Failure		400	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/api/v1/orders/{id} [get]
func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	found, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, found)
}

// updateStatus godoc
//
//	@Summary		Change the order status
//	@Description	Allowed transitions: new → processing, new → cancelled, processing → completed, processing → cancelled.
//	@Description	The statuses "completed" and "cancelled" are final.
//	@Tags			orders
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int						true	"Order ID"	minimum(1)
//	@Param			status	body		order.UpdateStatusInput	true	"New status"
//	@Success		200		{object}	order.Order
//	@Failure		400		{object}	ErrorResponse
//	@Failure		404		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/api/v1/orders/{id}/status [patch]
func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	var input order.UpdateStatusInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, "invalid JSON body")
		return
	}

	updated, err := h.service.UpdateStatus(r.Context(), id, input.Status)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

// orderHistory godoc
//
//	@Summary		Get the status history
//	@Description	Returns status changes in chronological order, starting with the initial "new" status.
//	@Tags			orders
//	@Produce		json
//	@Param			id	path		int	true	"Order ID"	minimum(1)
//	@Success		200	{array}		order.StatusChange
//	@Failure		400	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Router			/api/v1/orders/{id}/history [get]
func (h *Handler) orderHistory(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	history, err := h.service.History(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	if history == nil {
		history = []order.StatusChange{}
	}

	writeJSON(w, http.StatusOK, history)
}

// writeServiceError maps domain errors to HTTP codes without leaking internal details.
func (h *Handler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var validationErr *order.ValidationError

	switch {
	case errors.As(err, &validationErr):
		writeError(w, http.StatusBadRequest, codeValidationError, validationErr.Error())
	case errors.Is(err, order.ErrInvalidStatus):
		writeError(w, http.StatusBadRequest, codeInvalidStatus, "invalid status")
	case errors.Is(err, order.ErrOrderNotFound):
		writeError(w, http.StatusNotFound, codeOrderNotFound, "order not found")
	case errors.Is(err, order.ErrInvalidStatusTransition):
		writeError(w, http.StatusConflict, codeInvalidStatusTransition, "status transition is not allowed")
	default:
		h.logger.ErrorContext(r.Context(), "unexpected error",
			slog.String("error", err.Error()),
			slog.String("request_id", chimw.GetReqID(r.Context())),
		)
		writeError(w, http.StatusInternalServerError, codeInternalError, "internal server error")
	}
}

// parseID reads the {id} path parameter and writes a 400 response when it is invalid.
func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, codeInvalidID, "invalid order id")
		return 0, false
	}

	return id, true
}

// decodeJSON reads the JSON request body into dst.
func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}
