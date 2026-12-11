package memory_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/repository/memory"
)

func newOrder() order.Order {
	return order.Order{
		Items:  []order.Item{{Name: "Keyboard", Quantity: 1, Price: 500000}},
		Status: order.StatusNew,
	}
}

func TestCreateAndList(t *testing.T) {
	repo := memory.NewOrderRepository()

	for i := 1; i <= 3; i++ {
		created, err := repo.Create(context.Background(), newOrder())
		require.NoError(t, err)
		assert.Equal(t, int64(i), created.ID)
	}

	list, err := repo.List(context.Background())

	require.NoError(t, err)
	require.Len(t, list, 3)
	assert.Equal(t, int64(1), list[0].ID)
	assert.Equal(t, int64(3), list[2].ID)
}

func TestGetByID(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
		{name: "existing", id: 1},
		{name: "missing", id: 2, wantErr: order.ErrOrderNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewOrderRepository()
			_, err := repo.Create(context.Background(), newOrder())
			require.NoError(t, err)

			got, err := repo.GetByID(context.Background(), tt.id)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.id, got.ID)
		})
	}
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
		{name: "existing", id: 1},
		{name: "missing", id: 10, wantErr: order.ErrOrderNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewOrderRepository()
			_, err := repo.Create(context.Background(), newOrder())
			require.NoError(t, err)

			_, err = repo.Update(context.Background(), order.Order{ID: tt.id, Status: order.StatusProcessing})

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			got, err := repo.GetByID(context.Background(), tt.id)
			require.NoError(t, err)
			assert.Equal(t, order.StatusProcessing, got.Status)
		})
	}
}

func TestStoredDataIsCopied(t *testing.T) {
	repo := memory.NewOrderRepository()
	created, err := repo.Create(context.Background(), newOrder())
	require.NoError(t, err)

	created.Items[0].Name = "changed"

	got, err := repo.GetByID(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Keyboard", got.Items[0].Name)
}
