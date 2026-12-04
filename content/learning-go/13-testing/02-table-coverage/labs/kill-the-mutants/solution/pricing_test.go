package pricing

import (
	"errors"
	"testing"
)

func TestPrice(t *testing.T) {
	tests := []struct {
		name   string
		qty    int
		unit   int
		coupon string
		want   int
		err    error
	}{
		{"one credit pays shipping", 1, 300, "", 300 + Shipping, nil},
		{"multiplies quantity by unit price", 3, 700, "", 2100 + Shipping, nil},
		{"zero quantity", 0, 100, "", 0, ErrQuantity},
		{"negative quantity", -1, 100, "", 0, ErrQuantity},
		{"9 credits, no discount", 9, 1000, "", 9000, nil},
		{"10 credits, 5 percent", 10, 1000, "", 9500, nil},
		{"99 credits, 5 percent", 99, 100, "", 9405, nil},
		{"100 credits, 10 percent", 100, 100, "", 9000, nil},
		{"welcome coupon", 1, 3000, "WELCOME", 2500 + Shipping, nil},
		{"coupon never goes below zero", 1, 200, "WELCOME", 0 + Shipping, nil},
		{"unknown coupon", 1, 300, "BLACKFRIDAY", 0, ErrCoupon},
		{"just below free shipping", 1, 4999, "", 4999 + Shipping, nil},
		{"free shipping from 5000", 1, 5000, "", 5000, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Price(tt.qty, tt.unit, tt.coupon)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Price(%d, %d, %q) error = %v, want %v", tt.qty, tt.unit, tt.coupon, err, tt.err)
			}
			if got != tt.want {
				t.Errorf("Price(%d, %d, %q) = %d, want %d", tt.qty, tt.unit, tt.coupon, got, tt.want)
			}
		})
	}
}
