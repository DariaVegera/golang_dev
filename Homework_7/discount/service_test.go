package discount

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidatePercent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		percent int
		wantErr error
	}{
		{
			name:    "zero percent",
			percent: 0,
			wantErr: nil,
		},
		{
			name:    "normal percent",
			percent: 10,
			wantErr: nil,
		},
		{
			name:    "maximum percent",
			percent: 100,
			wantErr: nil,
		},
		{
			name:    "negative percent",
			percent: -1,
			wantErr: ErrInvalidPercent,
		},
		{
			name:    "percent above 100",
			percent: 101,
			wantErr: ErrInvalidPercent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidatePercent(tt.percent)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestApply(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		price   int
		percent int
		want    int
		wantErr error
	}{
		{
			name:    "normal discount",
			price:   1000,
			percent: 10,
			want:    900,
		},
		{
			name:    "zero discount",
			price:   1000,
			percent: 0,
			want:    1000,
		},
		{
			name:    "full discount",
			price:   1000,
			percent: 100,
			want:    0,
		},
		{
			name:    "negative price",
			price:   -100,
			percent: 10,
			want:    0,
			wantErr: ErrNegativePrice,
		},
		{
			name:    "negative discount",
			price:   1000,
			percent: -1,
			want:    0,
			wantErr: ErrInvalidPercent,
		},
		{
			name:    "discount above 100",
			price:   1000,
			percent: 101,
			want:    0,
			wantErr: ErrInvalidPercent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Apply(tt.price, tt.percent)

			require.Equal(t, tt.want, got)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestFinalPrice(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		items   []Item
		want    int
		wantErr error
	}{
		{
			name:  "empty list",
			items: []Item{},
			want:  0,
		},
		{
			name: "multiple valid items",
			items: []Item{
				{Price: 1000, DiscountPercent: 10},
				{Price: 500, DiscountPercent: 20},
				{Price: 200, DiscountPercent: 0},
			},
			want: 1500,
		},
		{
			name: "item with negative price",
			items: []Item{
				{Price: 1000, DiscountPercent: 10},
				{Price: -500, DiscountPercent: 20},
			},
			want:    0,
			wantErr: ErrNegativePrice,
		},
		{
			name: "item with invalid discount",
			items: []Item{
				{Price: 1000, DiscountPercent: 10},
				{Price: 500, DiscountPercent: 150},
			},
			want:    0,
			wantErr: ErrInvalidPercent,
		},
		{
			name:  "nil list",
			items: nil,
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := FinalPrice(tt.items)

			require.Equal(t, tt.want, got)

			if tt.wantErr != nil {
				require.True(t, errors.Is(err, tt.wantErr))
			} else {
				require.NoError(t, err)
			}
		})
	}
}
