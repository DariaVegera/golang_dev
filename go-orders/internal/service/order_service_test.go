package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/service"
)

var errStorage = errors.New("storage error")

// stubRepository is a simple replacement of the real repository for tests.
type stubRepository struct {
	orders    []order.Order
	createErr error
	getErr    error
	listErr   error
	updateErr error
}

func (r *stubRepository) Create(_ context.Context, value order.Order) (order.Order, error) {
	if r.createErr != nil {
		return order.Order{}, r.createErr
	}
	value.ID = int64(len(r.orders) + 1)
	r.orders = append(r.orders, value)
	return value, nil
}

func (r *stubRepository) GetByID(_ context.Context, id int64) (order.Order, error) {
	if r.getErr != nil {
		return order.Order{}, r.getErr
	}
	for _, o := range r.orders {
		if o.ID == id {
			return o, nil
		}
	}
	return order.Order{}, order.ErrOrderNotFound
}

func (r *stubRepository) List(_ context.Context) ([]order.Order, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	return r.orders, nil
}

func (r *stubRepository) Update(_ context.Context, value order.Order) (order.Order, error) {
	if r.updateErr != nil {
		return order.Order{}, r.updateErr
	}
	for i := range r.orders {
		if r.orders[i].ID == value.ID {
			r.orders[i] = value
			return value, nil
		}
	}
	return order.Order{}, order.ErrOrderNotFound
}

func validItems() []order.Item {
	return []order.Item{{Name: "Keyboard", Quantity: 1, Price: 500000}}
}

// repoWithOrder returns a repository that already contains one order (ID 1) with the given status.
func repoWithOrder(status order.Status) *stubRepository {
	return &stubRepository{orders: []order.Order{{
		ID:         1,
		Items:      validItems(),
		TotalPrice: 500000,
		Status:     status,
		History:    []order.StatusChange{{Status: order.StatusNew, ChangedAt: time.Now()}},
	}}}
}

func TestCreate_Success(t *testing.T) {
	tests := []struct {
		name      string
		items     []order.Item
		wantTotal int64
	}{
		{
			name:      "one item",
			items:     validItems(),
			wantTotal: 500000,
		},
		{
			name: "several items",
			items: []order.Item{
				{Name: "Keyboard", Quantity: 2, Price: 500000},
				{Name: "Mouse", Quantity: 3, Price: 150000},
			},
			wantTotal: 2*500000 + 3*150000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewOrderService(&stubRepository{})

			got, err := svc.Create(context.Background(), order.CreateOrderInput{Items: tt.items})

			require.NoError(t, err)
			assert.Equal(t, int64(1), got.ID)
			assert.Equal(t, tt.wantTotal, got.TotalPrice)
			assert.Equal(t, order.StatusNew, got.Status)
			assert.False(t, got.CreatedAt.IsZero())
			require.Len(t, got.History, 1)
			assert.Equal(t, order.StatusNew, got.History[0].Status)
		})
	}
}

func TestCreate_Validation(t *testing.T) {
	tests := []struct {
		name  string
		items []order.Item
	}{
		{name: "nil items", items: nil},
		{name: "empty items", items: []order.Item{}},
		{name: "empty name", items: []order.Item{{Name: "", Quantity: 1, Price: 100}}},
		{name: "blank name", items: []order.Item{{Name: "   ", Quantity: 1, Price: 100}}},
		{name: "zero quantity", items: []order.Item{{Name: "A", Quantity: 0, Price: 100}}},
		{name: "negative quantity", items: []order.Item{{Name: "A", Quantity: -1, Price: 100}}},
		{name: "zero price", items: []order.Item{{Name: "A", Quantity: 1, Price: 0}}},
		{name: "negative price", items: []order.Item{{Name: "A", Quantity: 1, Price: -100}}},
		{
			name: "second item is invalid",
			items: []order.Item{
				{Name: "A", Quantity: 1, Price: 100},
				{Name: "B", Quantity: 0, Price: 100},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubRepository{}
			svc := service.NewOrderService(repo)

			_, err := svc.Create(context.Background(), order.CreateOrderInput{Items: tt.items})

			assert.ErrorIs(t, err, order.ErrInvalidOrder)
			var validationErr *order.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Empty(t, repo.orders, "invalid order must not be saved")
		})
	}
}

func TestCreate_RepositoryError(t *testing.T) {
	svc := service.NewOrderService(&stubRepository{createErr: errStorage})

	_, err := svc.Create(context.Background(), order.CreateOrderInput{Items: validItems()})

	assert.ErrorIs(t, err, errStorage)
}

func TestGetByID(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		repo    *stubRepository
		wantErr error
	}{
		{name: "existing order", id: 1, repo: repoWithOrder(order.StatusNew)},
		{name: "missing order", id: 2, repo: repoWithOrder(order.StatusNew), wantErr: order.ErrOrderNotFound},
		{name: "repository error", id: 1, repo: &stubRepository{getErr: errStorage}, wantErr: errStorage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewOrderService(tt.repo)

			got, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.id, got.ID)
		})
	}
}

func TestList(t *testing.T) {
	tests := []struct {
		name      string
		repo      *stubRepository
		wantCount int
		wantErr   error
	}{
		{name: "empty list", repo: &stubRepository{}, wantCount: 0},
		{name: "one order", repo: repoWithOrder(order.StatusNew), wantCount: 1},
		{name: "repository error", repo: &stubRepository{listErr: errStorage}, wantErr: errStorage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewOrderService(tt.repo)

			got, err := svc.List(context.Background())

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Len(t, got, tt.wantCount)
		})
	}
}

func TestUpdateStatus(t *testing.T) {
	tests := []struct {
		name    string
		from    order.Status
		to      order.Status
		wantErr error
	}{
		// allowed transitions
		{name: "new to processing", from: order.StatusNew, to: order.StatusProcessing},
		{name: "new to cancelled", from: order.StatusNew, to: order.StatusCancelled},
		{name: "processing to completed", from: order.StatusProcessing, to: order.StatusCompleted},
		{name: "processing to cancelled", from: order.StatusProcessing, to: order.StatusCancelled},
		// not allowed transitions
		{name: "new to completed", from: order.StatusNew, to: order.StatusCompleted, wantErr: order.ErrInvalidStatusTransition},
		{name: "new to new", from: order.StatusNew, to: order.StatusNew, wantErr: order.ErrInvalidStatusTransition},
		{name: "processing to new", from: order.StatusProcessing, to: order.StatusNew, wantErr: order.ErrInvalidStatusTransition},
		// final statuses cannot be changed
		{name: "completed to new", from: order.StatusCompleted, to: order.StatusNew, wantErr: order.ErrInvalidStatusTransition},
		{name: "completed to processing", from: order.StatusCompleted, to: order.StatusProcessing, wantErr: order.ErrInvalidStatusTransition},
		{name: "completed to cancelled", from: order.StatusCompleted, to: order.StatusCancelled, wantErr: order.ErrInvalidStatusTransition},
		{name: "cancelled to new", from: order.StatusCancelled, to: order.StatusNew, wantErr: order.ErrInvalidStatusTransition},
		{name: "cancelled to processing", from: order.StatusCancelled, to: order.StatusProcessing, wantErr: order.ErrInvalidStatusTransition},
		{name: "cancelled to completed", from: order.StatusCancelled, to: order.StatusCompleted, wantErr: order.ErrInvalidStatusTransition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repoWithOrder(tt.from)
			svc := service.NewOrderService(repo)

			got, err := svc.UpdateStatus(context.Background(), 1, tt.to)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Equal(t, tt.from, repo.orders[0].Status, "status must not change")
				assert.Len(t, repo.orders[0].History, 1, "history must not change")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.to, got.Status)
			assert.Len(t, got.History, 2)
		})
	}
}

func TestUpdateStatus_Errors(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		status  order.Status
		repo    *stubRepository
		wantErr error
	}{
		{name: "unknown status", id: 1, status: "shipped", repo: repoWithOrder(order.StatusNew), wantErr: order.ErrInvalidStatus},
		{name: "empty status", id: 1, status: "", repo: repoWithOrder(order.StatusNew), wantErr: order.ErrInvalidStatus},
		{name: "order not found", id: 5, status: order.StatusProcessing, repo: repoWithOrder(order.StatusNew), wantErr: order.ErrOrderNotFound},
		{name: "repository get error", id: 1, status: order.StatusProcessing, repo: &stubRepository{getErr: errStorage}, wantErr: errStorage},
		{
			name:    "repository update error",
			id:      1,
			status:  order.StatusProcessing,
			repo:    func() *stubRepository { r := repoWithOrder(order.StatusNew); r.updateErr = errStorage; return r }(),
			wantErr: errStorage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewOrderService(tt.repo)

			_, err := svc.UpdateStatus(context.Background(), tt.id, tt.status)

			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestHistory(t *testing.T) {
	t.Run("records every status change in chronological order", func(t *testing.T) {
		svc := service.NewOrderService(&stubRepository{})
		created, err := svc.Create(context.Background(), order.CreateOrderInput{Items: validItems()})
		require.NoError(t, err)

		_, err = svc.UpdateStatus(context.Background(), created.ID, order.StatusProcessing)
		require.NoError(t, err)
		_, err = svc.UpdateStatus(context.Background(), created.ID, order.StatusCompleted)
		require.NoError(t, err)

		history, err := svc.History(context.Background(), created.ID)

		require.NoError(t, err)
		require.Len(t, history, 3)
		assert.Equal(t, order.StatusNew, history[0].Status)
		assert.Equal(t, order.StatusProcessing, history[1].Status)
		assert.Equal(t, order.StatusCompleted, history[2].Status)
		for i := 1; i < len(history); i++ {
			assert.False(t, history[i].ChangedAt.Before(history[i-1].ChangedAt), "history must be chronological")
		}
	})

	errorTests := []struct {
		name    string
		repo    *stubRepository
		wantErr error
	}{
		{name: "order not found", repo: &stubRepository{}, wantErr: order.ErrOrderNotFound},
		{name: "repository error", repo: &stubRepository{getErr: errStorage}, wantErr: errStorage},
	}
	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewOrderService(tt.repo)

			_, err := svc.History(context.Background(), 1)

			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
