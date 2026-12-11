// Package service contains the business logic of the order service.
package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"example.com/order-service/internal/order"
)

// allowedTransitions describes which statuses an order can move to.
// "completed" and "cancelled" are final, so they have no entries.
var allowedTransitions = map[order.Status][]order.Status{
	order.StatusNew:        {order.StatusProcessing, order.StatusCancelled},
	order.StatusProcessing: {order.StatusCompleted, order.StatusCancelled},
}

type OrderService struct {
	repository order.Repository
}

func NewOrderService(repository order.Repository) *OrderService {
	return &OrderService{repository: repository}
}

// Create validates the input, calculates the total price and saves a new order.
func (s *OrderService) Create(ctx context.Context, input order.CreateOrderInput) (order.Order, error) {
	if len(input.Items) == 0 {
		return order.Order{}, &order.ValidationError{Message: "order must contain at least one item"}
	}

	var total int64
	for _, item := range input.Items {
		switch {
		case strings.TrimSpace(item.Name) == "":
			return order.Order{}, &order.ValidationError{Message: "item name must not be empty"}
		case item.Quantity <= 0:
			return order.Order{}, &order.ValidationError{Message: "item quantity must be greater than zero"}
		case item.Price <= 0:
			return order.Order{}, &order.ValidationError{Message: "item price must be greater than zero"}
		}
		total += item.Price * int64(item.Quantity)
	}

	now := time.Now().UTC()

	return s.repository.Create(ctx, order.Order{
		Items:      slices.Clone(input.Items),
		TotalPrice: total,
		Status:     order.StatusNew,
		CreatedAt:  now,
		History:    []order.StatusChange{{Status: order.StatusNew, ChangedAt: now}},
	})
}

func (s *OrderService) GetByID(ctx context.Context, id int64) (order.Order, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *OrderService) List(ctx context.Context) ([]order.Order, error) {
	return s.repository.List(ctx)
}

// UpdateStatus changes the status if the transition is allowed and adds a history record.
func (s *OrderService) UpdateStatus(ctx context.Context, id int64, status order.Status) (order.Order, error) {
	if !status.IsValid() {
		return order.Order{}, order.ErrInvalidStatus
	}

	current, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}

	if !slices.Contains(allowedTransitions[current.Status], status) {
		return order.Order{}, order.ErrInvalidStatusTransition
	}

	current.Status = status
	current.History = append(current.History, order.StatusChange{Status: status, ChangedAt: time.Now().UTC()})

	return s.repository.Update(ctx, current)
}

// History returns status changes in chronological order.
func (s *OrderService) History(ctx context.Context, id int64) ([]order.StatusChange, error) {
	current, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return current.History, nil
}
