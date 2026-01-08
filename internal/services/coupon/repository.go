package coupon

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ubersnaptest/internal/models"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(dbpool *pgxpool.Pool) *Repository {
	return &Repository{
		db: dbpool,
	}
}

// CreateCoupon inserts a new coupon
func (r *Repository) CreateCoupon(ctx context.Context, coupon *models.Coupon) error {
	query := `
		INSERT INTO coupons (name, amount, created_at)
		VALUES ($1, $2, NOW())
		RETURNING name, amount, created_at
	`
	return r.db.QueryRow(ctx, query, coupon.Name, coupon.Amount).Scan(
		&coupon.Name, &coupon.Amount, &coupon.CreatedAt,
	)
}

// GetCoupon retrieves a coupon by name
func (r *Repository) GetCoupon(ctx context.Context, name string) (*models.Coupon, error) {
	query := `SELECT name, amount, created_at FROM coupons WHERE name = $1`
	coupon := &models.Coupon{}
	err := r.db.QueryRow(ctx, query, name).Scan(&coupon.Name, &coupon.Amount, &coupon.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return coupon, nil
}

// IsAlreadyClaimed checks if a user has already claimed a coupon
func (r *Repository) IsAlreadyClaimed(ctx context.Context, userID, couponName string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM claims WHERE user_id = $1 AND coupon_name = $2)`
	var exists bool
	err := r.db.QueryRow(ctx, query, userID, couponName).Scan(&exists)
	return exists, err
}

// ClaimCouponAtomic performs atomic check, insert, and stock deduction
func (r *Repository) ClaimCouponAtomic(ctx context.Context, userID, couponName string) (*models.Claim, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Check if already claimed within transaction
	var alreadyClaimed bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM claims WHERE user_id = $1 AND coupon_name = $2)`, userID, couponName).Scan(&alreadyClaimed)
	if err != nil {
		return nil, err
	}
	if alreadyClaimed {
		return nil, errors.New("already claimed")
	}

	// Check stock
	var currentStock int
	err = tx.QueryRow(ctx, `
		SELECT amount - COALESCE((SELECT COUNT(*) FROM claims WHERE coupon_name = $1), 0)
		FROM coupons WHERE name = $1
	`, couponName).Scan(&currentStock)
	if err != nil {
		return nil, err
	}
	if currentStock <= 0 {
		return nil, errors.New("no stock")
	}

	// Insert claim
	claim := &models.Claim{
		UserID:     userID,
		CouponName: couponName,
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO claims (user_id, coupon_name, claimed_at)
		VALUES ($1, $2, NOW())
		RETURNING id, user_id, coupon_name, claimed_at
	`, userID, couponName).Scan(&claim.ID, &claim.UserID, &claim.CouponName, &claim.ClaimedAt)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return claim, nil
}

// GetClaims retrieves all claims for a coupon
func (r *Repository) GetClaims(ctx context.Context, couponName string) ([]*models.Claim, error) {
	query := `SELECT id, user_id, coupon_name, claimed_at FROM claims WHERE coupon_name = $1 ORDER BY claimed_at`
	rows, err := r.db.Query(ctx, query, couponName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var claims []*models.Claim
	for rows.Next() {
		claim := &models.Claim{}
		err := rows.Scan(&claim.ID, &claim.UserID, &claim.CouponName, &claim.ClaimedAt)
		if err != nil {
			return nil, err
		}
		claims = append(claims, claim)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return claims, nil
}
