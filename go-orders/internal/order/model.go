package order

import "time"

// Status is the current state of an order.
type Status string

const (
	StatusNew        Status = "new"
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusCancelled  Status = "cancelled"
)

// IsValid reports whether s is one of the known statuses.
func (s Status) IsValid() bool {
	switch s {
	case StatusNew, StatusProcessing, StatusCompleted, StatusCancelled:
		return true
	default:
		return false
	}
}

// Item is a single order position. Price is stored in minor currency units (e.g. kopecks).
type Item struct {
	Name     string `json:"name" example:"Keyboard"`
	Quantity int    `json:"quantity" example:"1"`
	Price    int64  `json:"price" example:"500000"`
}

// StatusChange is a record of the status history.
type StatusChange struct {
	Status    Status    `json:"status" enums:"new,processing,completed,cancelled" example:"processing"`
	ChangedAt time.Time `json:"changed_at" example:"2026-12-11T10:15:30Z"`
}

// Order is the aggregate of the service. The history is exposed by a separate endpoint.
type Order struct {
	ID         int64          `json:"id" example:"1"`
	Items      []Item         `json:"items"`
	TotalPrice int64          `json:"total_price" example:"500000"`
	Status     Status         `json:"status" enums:"new,processing,completed,cancelled" example:"new"`
	CreatedAt  time.Time      `json:"created_at" example:"2026-12-11T10:15:30Z"`
	History    []StatusChange `json:"-"`
}

// CreateOrderInput is the request body of order creation.
type CreateOrderInput struct {
	Items []Item `json:"items"`
}

// UpdateStatusInput is the request body of status change.
type UpdateStatusInput struct {
	Status Status `json:"status" enums:"new,processing,completed,cancelled" example:"processing"`
}
