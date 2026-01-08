package models

import "time"

// Coupon represents a coupon in the system
type Coupon struct {
	Name      string    `json:"name"`
	Amount    int       `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

// Claim represents a claim record
type Claim struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	CouponName string    `json:"coupon_name"`
	ClaimedAt  time.Time `json:"claimed_at"`
}

// CouponDetails represents the response for GET /api/coupons/{name}
type CouponDetails struct {
	Name            string   `json:"name"`
	Amount          int      `json:"amount"`
	RemainingAmount int      `json:"remaining_amount"`
	ClaimedBy       []string `json:"claimed_by"`
}
