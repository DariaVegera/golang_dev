// Package memory contains the in-memory implementation of order.Repository.
package memory

import (
	"context"
	"slices"
	"sync"

	"example.com/order-service/internal/order"
)

type OrderRepository struct {
	mu     sync.Mutex
	items  []order.Order
	nextID int64
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		items:  make([]order.Order, 0),
		nextID: 1,
	}
}

func (r *OrderRepository) Create(_ context.Context, value order.Order) (order.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	value.ID = r.nextID
	r.nextID++
	r.items = append(r.items, clone(value))

	return clone(value), nil
}

func (r *OrderRepository) GetByID(_ context.Context, id int64) (order.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	i := r.indexOf(id)
	if i < 0 {
		return order.Order{}, order.ErrOrderNotFound
	}

	return clone(r.items[i]), nil
}

func (r *OrderRepository) List(_ context.Context) ([]order.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	result := make([]order.Order, 0, len(r.items))
	for _, item := range r.items {
		result = append(result, clone(item))
	}

	return result, nil
}

func (r *OrderRepository) Update(_ context.Context, value order.Order) (order.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	i := r.indexOf(value.ID)
	if i < 0 {
		return order.Order{}, order.ErrOrderNotFound
	}
	r.items[i] = clone(value)

	return clone(value), nil
}

func (r *OrderRepository) indexOf(id int64) int {
	return slices.IndexFunc(r.items, func(o order.Order) bool { return o.ID == id })
}

// clone copies the slices so callers cannot change the stored data.
func clone(value order.Order) order.Order {
	value.Items = slices.Clone(value.Items)
	value.History = slices.Clone(value.History)

	return value
}
