package coupon

import (
	"context"
	"errors"

	"ubersnaptest/internal/models"
)

// CouponService defines the interface for coupon operations
type CouponService interface {
	CreateCoupon(ctx context.Context, coupon *models.Coupon) error
	ClaimCoupon(ctx context.Context, userID, couponName string) (*models.Claim, error)
	GetCouponDetails(ctx context.Context, name string) (*models.CouponDetails, error)
}

type Service struct {
	repository *Repository
}

var _ CouponService = (*Service)(nil)

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

// CreateCoupon creates a new coupon
func (s *Service) CreateCoupon(ctx context.Context, coupon *models.Coupon) error {
	return s.repository.CreateCoupon(ctx, coupon)
}

// ClaimCoupon attempts to claim a coupon for a user with atomic transaction
func (s *Service) ClaimCoupon(ctx context.Context, userID, couponName string) (*models.Claim, error) {
	// Check if already claimed
	alreadyClaimed, err := s.repository.IsAlreadyClaimed(ctx, userID, couponName)
	if err != nil {
		return nil, err
	}
	if alreadyClaimed {
		return nil, errors.New("already claimed")
	}

	// Get coupon and check stock
	coupon, err := s.repository.GetCoupon(ctx, couponName)
	if err != nil {
		return nil, err
	}
	if coupon == nil {
		return nil, errors.New("coupon not found")
	}

	// Check stock atomically and claim
	claim, err := s.repository.ClaimCouponAtomic(ctx, userID, couponName)
	if err != nil {
		if err.Error() == "no stock" {
			return nil, errors.New("no stock")
		}
		return nil, err
	}

	return claim, nil
}

// GetCouponDetails retrieves coupon details with claim history
func (s *Service) GetCouponDetails(ctx context.Context, name string) (*models.CouponDetails, error) {
	coupon, err := s.repository.GetCoupon(ctx, name)
	if err != nil {
		return nil, err
	}
	if coupon == nil {
		return nil, errors.New("coupon not found")
	}

	claims, err := s.repository.GetClaims(ctx, name)
	if err != nil {
		return nil, err
	}

	claimedBy := make([]string, len(claims))
	for i, claim := range claims {
		claimedBy[i] = claim.UserID
	}

	return &models.CouponDetails{
		Name:            coupon.Name,
		Amount:          coupon.Amount,
		RemainingAmount: coupon.Amount - len(claims),
		ClaimedBy:       claimedBy,
	}, nil
}
