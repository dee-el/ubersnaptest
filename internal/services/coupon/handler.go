package coupon

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ubersnaptest/internal/models"
)

type Handler struct {
	service CouponService
}

func NewHandler(service CouponService) *Handler {
	return &Handler{
		service: service,
	}
}

// CreateCoupon handles POST /api/coupons
func (h *Handler) CreateCoupon(c *gin.Context) {
	var req struct {
		Name   string `json:"name" binding:"required"`
		Amount int    `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	coupon := &models.Coupon{
		Name:   req.Name,
		Amount: req.Amount,
	}

	if err := h.service.CreateCoupon(c.Request.Context(), coupon); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, coupon)
}

// ClaimCoupon handles POST /api/coupons/claim
func (h *Handler) ClaimCoupon(c *gin.Context) {
	var req struct {
		UserID     string `json:"user_id" binding:"required"`
		CouponName string `json:"coupon_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claim, err := h.service.ClaimCoupon(c.Request.Context(), req.UserID, req.CouponName)
	if err != nil {
		// Handle specific errors
		if err.Error() == "already claimed" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "no stock" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, claim)
}

// GetCouponDetails handles GET /api/coupons/{name}
func (h *Handler) GetCouponDetails(c *gin.Context) {
	name := c.Param("name")

	couponDetails, err := h.service.GetCouponDetails(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, couponDetails)
}
